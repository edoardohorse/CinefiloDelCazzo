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

const cols = `id, name, description, type, release_date, end_date, links, seen,
	in_library, platforms, tmdb_id, tmdb_type, queue_pos, thumbnail IS NOT NULL, created_at, updated_at`

func (r *Repo) scan(row pgx.Row) (Film, error) {
	var (
		f        Film
		rel, end *time.Time
		hasThumb bool
	)
	err := row.Scan(&f.ID, &f.Name, &f.Description, &f.Type, &rel, &end, &f.Links, &f.Seen,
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
	f, err := r.scan(r.db.QueryRow(ctx, `
		INSERT INTO films (owner, name, description, type, release_date, end_date, links, seen, thumbnail, thumbnail_mime, in_library, platforms, tmdb_id, tmdb_type)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
		RETURNING `+cols,
		owner, in.Name, in.Description, in.Type, in.ReleaseDate, in.EndDate, linksOrEmpty(in.Links), in.Seen,
		in.Thumbnail, mime, in.InLibrary, linksOrEmpty(in.Platforms), in.TMDBID, in.TMDBType))
	return f, mapErr(err)
}

func (r *Repo) Update(ctx context.Context, owner string, id int64, in Input) (Film, error) {
	var mime *string
	if in.Thumbnail != nil {
		mime = &in.ThumbnailMIME
	}
	f, err := r.scan(r.db.QueryRow(ctx, `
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
