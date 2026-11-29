package films

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repo struct {
	db *pgxpool.Pool
	// basePath prefixes public URLs (e.g. "/cinefilodelcazzo" behind the shared gateway).
	basePath string
}

func NewRepo(db *pgxpool.Pool, basePath string) *Repo {
	return &Repo{db: db, basePath: strings.TrimRight(basePath, "/")}
}

// sortColumns whitelists sortable columns; values are interpolated into SQL.
var sortColumns = map[string]string{
	"name":         "lower(name)",
	"release_date": "release_date",
	"created_at":   "created_at",
	"queue":        "queue_pos",
}

const cols = `id, name, COALESCE(slug, ''), description, type, release_date, end_date, links, seen,
	in_library, platforms, tmdb_id, tmdb_type, queue_pos, thumbnail IS NOT NULL, created_at, updated_at`

func (r *Repo) scan(row pgx.Row) (Film, error) {
	var (
		f        Film
		rel, end *time.Time
		hasThumb bool
	)
	err := row.Scan(&f.ID, &f.Name, &f.Slug, &f.Description, &f.Type, &rel, &end, &f.Links, &f.Seen,
		&f.InLibrary, &f.Platforms, &f.TMDBID, &f.TMDBType, &f.QueuePos, &hasThumb, &f.CreatedAt, &f.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return f, ErrNotFound
	}
	if err != nil {
		return f, err
	}
	if rel != nil {
		f.ReleaseDate = &Date{*rel}
	}
	if end != nil {
		f.EndDate = &Date{*end}
	}
	if f.Links == nil {
		f.Links = []string{}
	}
	if f.Platforms == nil {
		f.Platforms = []string{}
	}
	if hasThumb {
		u := r.basePath + "/api/films/" + strconv.FormatInt(f.ID, 10) + "/thumbnail?v=" +
			strconv.FormatInt(f.UpdatedAt.UnixMilli(), 10)
		f.ThumbnailURL = &u
	}
	return f, nil
}

func mapErr(err error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" {
		return ErrDuplicate
	}
	return err
}

func (r *Repo) List(ctx context.Context, owner string, lq ListQuery) ([]Film, error) {
	col, ok := sortColumns[lq.Sort.Field]
	if !ok {
		col = sortColumns["name"]
	}
	dir := "ASC"
	if lq.Sort.Desc {
		dir = "DESC"
	}
	where, args := "owner = $1", []any{owner}
	if lq.Q != "" {
		args = append(args, lq.Q)
		where += fmt.Sprintf(" AND strpos(lower(name), lower($%d)) > 0", len(args))
	}
	if lq.Upcoming {
		where += " AND release_date >= CURRENT_DATE"
	}
	q := fmt.Sprintf(`SELECT %s FROM films WHERE %s ORDER BY %s %s NULLS LAST, id`, cols, where, col, dir)
	rows, err := r.db.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Film{}
	for rows.Next() {
		f, err := r.scan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func (r *Repo) Get(ctx context.Context, owner string, id int64) (Film, error) {
	return r.scan(r.db.QueryRow(ctx, `SELECT `+cols+` FROM films WHERE owner = $1 AND id = $2`, owner, id))
}

// GetByRef finds a film by its current slug, then by a slug it had before a rename,
// then by numeric id (URLs from before CDC-13).
func (r *Repo) GetByRef(ctx context.Context, owner, ref string) (Film, error) {
	f, err := r.scan(r.db.QueryRow(ctx, `
		SELECT `+cols+` FROM films
		WHERE owner = $1 AND (slug = $2 OR id = (SELECT film_id FROM film_slug_aliases WHERE owner = $1 AND slug = $2))
		ORDER BY (slug IS NOT DISTINCT FROM $2) DESC LIMIT 1`, owner, ref))
	if errors.Is(err, ErrNotFound) {
		if id, convErr := strconv.ParseInt(ref, 10, 64); convErr == nil && id > 0 {
			return r.Get(ctx, owner, id)
		}
	}
	return f, err
}

// slugFor picks a free slug for name among the owner's other films (id 0 for a new one).
// cur is the film's current slug: it is kept while it still derives from the same title.
func slugFor(ctx context.Context, tx pgx.Tx, owner, name string, id int64, cur string) (string, error) {
	base := Slugify(name)
	if cur == base || (strings.HasPrefix(cur, base+"-") && isDigits(cur[len(base)+1:])) {
		return cur, nil
	}
	rows, err := tx.Query(ctx,
		`SELECT slug FROM films WHERE owner = $1 AND id <> $2 AND (slug = $3 OR slug LIKE $3 || '-%')`, owner, id, base)
	if err != nil {
		return "", err
	}
	used, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return "", err
	}
	taken := make(map[string]bool, len(used))
	for _, s := range used {
		taken[s] = true
	}
	return freeSlug(base, taken), nil
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// setSlug gives film id the slug for name, remembering the old one as an alias.
func setSlug(ctx context.Context, tx pgx.Tx, owner string, id int64, name string) error {
	var cur *string
	if err := tx.QueryRow(ctx, `SELECT slug FROM films WHERE owner = $1 AND id = $2 FOR UPDATE`, owner, id).Scan(&cur); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	old := ""
	if cur != nil {
		old = *cur
	}
	slug, err := slugFor(ctx, tx, owner, name, id, old)
	if err != nil || slug == old {
		return err
	}
	if old != "" {
		if _, err := tx.Exec(ctx, `
			INSERT INTO film_slug_aliases (owner, slug, film_id) VALUES ($1, $2, $3)
			ON CONFLICT (owner, slug) DO UPDATE SET film_id = EXCLUDED.film_id`, owner, old, id); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(ctx, `DELETE FROM film_slug_aliases WHERE owner = $1 AND slug = $2`, owner, slug); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `UPDATE films SET slug = $3 WHERE owner = $1 AND id = $2`, owner, id, slug)
	return mapErr(err)
}

// BackfillSlugs gives a slug to films created before CDC-13; run once at startup.
func (r *Repo) BackfillSlugs(ctx context.Context) (int, error) {
	rows, err := r.db.Query(ctx, `SELECT id, owner, name FROM films WHERE slug IS NULL ORDER BY id`)
	if err != nil {
		return 0, err
	}
	type todo struct {
		id          int64
		owner, name string
	}
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (todo, error) {
		var t todo
		return t, row.Scan(&t.id, &t.owner, &t.name)
	})
	if err != nil {
		return 0, err
	}
	for _, t := range list {
		if err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
			return setSlug(ctx, tx, t.owner, t.id, t.name)
		}); err != nil {
			return 0, fmt.Errorf("slug for film %d: %w", t.id, err)
		}
	}
	return len(list), nil
}

func linksOrEmpty(l []string) []string {
	if l == nil {
		return []string{}
	}
	return l
}

func (r *Repo) Create(ctx context.Context, owner string, in Input) (Film, error) {
	var mime *string
	if in.Thumbnail != nil {
		mime = &in.ThumbnailMIME
	}
	var f Film
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		slug, err := slugFor(ctx, tx, owner, in.Name, 0, "")
		if err != nil {
			return err
		}
		f, err = r.scan(tx.QueryRow(ctx, `
			INSERT INTO films (owner, name, slug, description, type, release_date, end_date, links, seen, thumbnail, thumbnail_mime, in_library, platforms, tmdb_id, tmdb_type)
			VALUES ($1, $2, $15, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
			RETURNING `+cols,
			owner, in.Name, in.Description, in.Type, in.ReleaseDate, in.EndDate, linksOrEmpty(in.Links), in.Seen,
			in.Thumbnail, mime, in.InLibrary, linksOrEmpty(in.Platforms), in.TMDBID, in.TMDBType, slug))
		return err
	})
	return f, mapErr(err)
}

func (r *Repo) Update(ctx context.Context, owner string, id int64, in Input) (Film, error) {
	var mime *string
	if in.Thumbnail != nil {
		mime = &in.ThumbnailMIME
	}
	var f Film
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		if err := setSlug(ctx, tx, owner, id, in.Name); err != nil {
			return err
		}
		var err error
		f, err = r.scan(tx.QueryRow(ctx, `
		UPDATE films SET
			queue_pos = CASE WHEN $9 OR type <> $5 THEN NULL ELSE queue_pos END,
			name = $3, description = $4, type = $5, release_date = $6, end_date = $7, links = $8, seen = $9,
			in_library = $13, platforms = $14, tmdb_id = $15, tmdb_type = $16,
			thumbnail      = CASE WHEN $12 THEN NULL WHEN $10::bytea IS NOT NULL THEN $10 ELSE thumbnail END,
			thumbnail_mime = CASE WHEN $12 THEN NULL WHEN $10::bytea IS NOT NULL THEN $11 ELSE thumbnail_mime END,
			updated_at = now()
		WHERE owner = $1 AND id = $2
		RETURNING `+cols,
			owner, id, in.Name, in.Description, in.Type, in.ReleaseDate, in.EndDate, linksOrEmpty(in.Links), in.Seen,
			in.Thumbnail, mime, in.RemoveThumbnail, in.InLibrary, linksOrEmpty(in.Platforms),
			in.TMDBID, in.TMDBType))
		return err
	})
	return f, mapErr(err)
}

func (r *Repo) SetSeen(ctx context.Context, owner string, id int64, seen bool) (Film, error) {
	return r.scan(r.db.QueryRow(ctx,
		`UPDATE films SET seen = $3, queue_pos = CASE WHEN $3 THEN NULL ELSE queue_pos END,
			updated_at = now() WHERE owner = $1 AND id = $2 RETURNING `+cols,
		owner, id, seen))
}

// SetPlatforms stores refreshed platforms. updated_at is left alone: it versions the thumbnail URL.
func (r *Repo) SetPlatforms(ctx context.Context, owner string, id int64, platforms []string) (Film, error) {
	return r.scan(r.db.QueryRow(ctx,
		`UPDATE films SET platforms = $3 WHERE owner = $1 AND id = $2 RETURNING `+cols,
		owner, id, linksOrEmpty(platforms)))
}

// Reorder sets the queue of one type to ids, in order; the owner's other films of
// that type lose their position. Ids of other owners or types are ignored.
func (r *Repo) Reorder(ctx context.Context, owner string, t Type, ids []int64) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after Commit
	if _, err := tx.Exec(ctx, `
		UPDATE films SET queue_pos = NULL
		WHERE owner = $1 AND type = $2 AND queue_pos IS NOT NULL AND NOT (id = ANY($3))`,
		owner, t, ids); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE films SET queue_pos = o.pos
		FROM unnest($3::bigint[]) WITH ORDINALITY AS o(id, pos)
		WHERE films.owner = $1 AND films.type = $2 AND films.id = o.id`,
		owner, t, ids); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *Repo) Delete(ctx context.Context, owner string, id int64) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM films WHERE owner = $1 AND id = $2`, owner, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repo) Thumbnail(ctx context.Context, owner string, id int64) (Thumbnail, error) {
	var t Thumbnail
	var mime *string
	err := r.db.QueryRow(ctx,
		`SELECT thumbnail, thumbnail_mime, updated_at FROM films WHERE owner = $1 AND id = $2`, owner, id).
		Scan(&t.Data, &mime, &t.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && t.Data == nil) {
		return t, ErrNotFound
	}
	if mime != nil {
		t.MIME = *mime
	}
	return t, err
}
