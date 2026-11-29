// Package push sends Web Push notifications (CDC-14): a daily reminder of the
// unseen films that come out in a week.
package push

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Subscription is a browser's PushSubscription (endpoint and its keys).
type Subscription struct {
	Endpoint string `json:"endpoint"`
	Keys     struct {
		P256dh string `json:"p256dh"`
		Auth   string `json:"auth"`
	} `json:"keys"`
}

// DueFilm is an unseen film coming out in the notification window.
type DueFilm struct {
	ID          int64
	Owner       string
	Name        string
	Slug        string
	ReleaseDate time.Time
	HasCover    bool
	UpdatedAt   time.Time
}

// Store is what the job and the handlers need from the database.
type Store interface {
	Subscribe(ctx context.Context, owner string, s Subscription) error
	Unsubscribe(ctx context.Context, owner, endpoint string) error
	Subscriptions(ctx context.Context, owner string) ([]Subscription, error)
	DeleteEndpoint(ctx context.Context, endpoint string) error
	// LastRun is the last completed day; ok is false before the first run.
	LastRun(ctx context.Context) (day time.Time, ok bool, err error)
	SetLastRun(ctx context.Context, day time.Time) error
	// Due lists not yet announced unseen films released in [from, to], for owners with a subscription.
	Due(ctx context.Context, from, to time.Time) ([]DueFilm, error)
	MarkSent(ctx context.Context, ids []int64) error
}

type Repo struct{ db *pgxpool.Pool }

func NewRepo(db *pgxpool.Pool) *Repo { return &Repo{db: db} }

func (r *Repo) Subscribe(ctx context.Context, owner string, s Subscription) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO push_subscriptions (endpoint, owner, p256dh, auth) VALUES ($1, $2, $3, $4)
		ON CONFLICT (endpoint) DO UPDATE SET owner = $2, p256dh = $3, auth = $4`,
		s.Endpoint, owner, s.Keys.P256dh, s.Keys.Auth)
	return err
}

func (r *Repo) Unsubscribe(ctx context.Context, owner, endpoint string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM push_subscriptions WHERE owner = $1 AND endpoint = $2`, owner, endpoint)
	return err
}

func (r *Repo) Subscriptions(ctx context.Context, owner string) ([]Subscription, error) {
	rows, err := r.db.Query(ctx, `SELECT endpoint, p256dh, auth FROM push_subscriptions WHERE owner = $1`, owner)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Subscription, error) {
		var s Subscription
		return s, row.Scan(&s.Endpoint, &s.Keys.P256dh, &s.Keys.Auth)
	})
}

func (r *Repo) DeleteEndpoint(ctx context.Context, endpoint string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM push_subscriptions WHERE endpoint = $1`, endpoint)
	return err
}

func (r *Repo) LastRun(ctx context.Context) (time.Time, bool, error) {
	var d time.Time
	err := r.db.QueryRow(ctx, `SELECT last_day FROM push_runs`).Scan(&d)
	if errors.Is(err, pgx.ErrNoRows) {
		return d, false, nil
	}
	return d, err == nil, err
}

func (r *Repo) SetLastRun(ctx context.Context, day time.Time) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO push_runs (last_day) VALUES ($1)
		ON CONFLICT (id) DO UPDATE SET last_day = EXCLUDED.last_day`, day)
	return err
}

func (r *Repo) Due(ctx context.Context, from, to time.Time) ([]DueFilm, error) {
	rows, err := r.db.Query(ctx, `
		SELECT f.id, f.owner, f.name, COALESCE(f.slug, f.id::text), f.release_date, f.thumbnail IS NOT NULL, f.updated_at
		FROM films f
		WHERE NOT f.seen AND f.release_date BETWEEN $1 AND $2
		  AND NOT EXISTS (SELECT 1 FROM push_sent s WHERE s.film_id = f.id)
		  AND EXISTS (SELECT 1 FROM push_subscriptions p WHERE p.owner = f.owner)
		ORDER BY f.owner, f.release_date, lower(f.name)`, from, to)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (DueFilm, error) {
		var f DueFilm
		return f, row.Scan(&f.ID, &f.Owner, &f.Name, &f.Slug, &f.ReleaseDate, &f.HasCover, &f.UpdatedAt)
	})
}

func (r *Repo) MarkSent(ctx context.Context, ids []int64) error {
	_, err := r.db.Exec(ctx, `INSERT INTO push_sent (film_id) SELECT unnest($1::bigint[]) ON CONFLICT DO NOTHING`, ids)
	return err
}
