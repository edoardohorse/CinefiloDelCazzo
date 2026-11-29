package push_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/cinefilodelcazzo/api/internal"
	"github.com/cinefilodelcazzo/api/internal/push"
)

func TestRepo(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := internal.OpenDB(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err := pool.Exec(ctx, `TRUNCATE films, film_slug_aliases, push_sent, push_subscriptions, push_runs RESTART IDENTITY`); err != nil {
		t.Fatal(err)
	}
	// alice: two unseen films in the window, one seen; bob has no subscription.
	if _, err := pool.Exec(ctx, `INSERT INTO films (owner, name, slug, release_date, seen) VALUES
		('alice', 'Dune', 'dune', '2026-12-08', false),
		('alice', 'Alien', 'alien', '2026-12-08', false),
		('alice', 'Seen', 'seen', '2026-12-08', true),
		('alice', 'Far', 'far', '2027-01-01', false),
		('bob', 'Dune', 'dune', '2026-12-08', false)`); err != nil {
		t.Fatal(err)
	}
	r := push.NewRepo(pool)
	var s push.Subscription
	s.Endpoint, s.Keys.P256dh, s.Keys.Auth = "https://push/x", "k", "a"
	if err := r.Subscribe(ctx, "alice", s); err != nil {
		t.Fatal(err)
	}
	if err := r.Subscribe(ctx, "alice", s); err != nil { // same browser again: upsert
		t.Fatal(err)
	}
	if subs, _ := r.Subscriptions(ctx, "alice"); len(subs) != 1 || subs[0].Keys.Auth != "a" {
		t.Fatalf("subscriptions: %+v", subs)
	}
	if err := r.Unsubscribe(ctx, "bob", s.Endpoint); err != nil {
		t.Fatal(err)
	}
	if subs, _ := r.Subscriptions(ctx, "alice"); len(subs) != 1 {
		t.Fatal("bob must not remove alice's subscription")
	}

	day := func(s string) time.Time { d, _ := time.Parse(time.DateOnly, s); return d }
	due, err := r.Due(ctx, day("2026-12-08"), day("2026-12-08"))
	if err != nil || len(due) != 2 || due[0].Name != "Alien" || due[1].Slug != "dune" {
		t.Fatalf("due: %+v %v", due, err)
	}
	if err := r.MarkSent(ctx, []int64{due[0].ID, due[1].ID}); err != nil {
		t.Fatal(err)
	}
	if due, _ := r.Due(ctx, day("2026-12-01"), day("2026-12-31")); len(due) != 0 {
		t.Fatalf("sent films must not come back: %+v", due)
	}

	if _, ok, _ := r.LastRun(ctx); ok {
		t.Fatal("no run yet")
	}
	_ = r.SetLastRun(ctx, day("2026-12-01"))
	_ = r.SetLastRun(ctx, day("2026-12-02"))
	if last, ok, err := r.LastRun(ctx); !ok || err != nil || !last.Equal(day("2026-12-02")) {
		t.Fatalf("last run: %v %v %v", last, ok, err)
	}
}
