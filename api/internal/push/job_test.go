package push

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

type fakeStore struct {
	subs    map[string][]Subscription
	films   []DueFilm
	sent    map[int64]bool
	last    time.Time
	hasLast bool
	deleted []string
}

func (s *fakeStore) Subscribe(context.Context, string, Subscription) error { return nil }
func (s *fakeStore) Unsubscribe(context.Context, string, string) error     { return nil }
func (s *fakeStore) Subscriptions(_ context.Context, owner string) ([]Subscription, error) {
	return s.subs[owner], nil
}
func (s *fakeStore) DeleteEndpoint(_ context.Context, e string) error {
	s.deleted = append(s.deleted, e)
	return nil
}
func (s *fakeStore) LastRun(context.Context) (time.Time, bool, error) { return s.last, s.hasLast, nil }
func (s *fakeStore) SetLastRun(_ context.Context, d time.Time) error {
	s.last, s.hasLast = d, true
	return nil
}
func (s *fakeStore) Due(_ context.Context, from, to time.Time) ([]DueFilm, error) {
	var out []DueFilm
	for _, f := range s.films {
		if !s.sent[f.ID] && !f.ReleaseDate.Before(from) && !f.ReleaseDate.After(to) && len(s.subs[f.Owner]) > 0 {
			out = append(out, f)
		}
	}
	return out, nil
}
func (s *fakeStore) MarkSent(_ context.Context, ids []int64) error {
	for _, id := range ids {
		s.sent[id] = true
	}
	return nil
}

type sent struct {
	endpoint string
	msg      Message
}

type fakeSender struct {
	out  []sent
	gone map[string]bool
	fail bool
}

func (f *fakeSender) Send(_ context.Context, s Subscription, m Message) (bool, error) {
	if f.gone[s.Endpoint] {
		return true, nil
	}
	if f.fail {
		return false, errors.New("push service down")
	}
	f.out = append(f.out, sent{s.Endpoint, m})
	return false, nil
}

func d(s string) time.Time { t, _ := time.Parse(time.DateOnly, s); return t }

func setup(now string) (*Job, *fakeStore, *fakeSender, *time.Time) {
	rome, _ := time.LoadLocation("Europe/Rome")
	clock, _ := time.ParseInLocation("2006-01-02 15:04", now, rome)
	store := &fakeStore{
		subs: map[string][]Subscription{"alice": {{Endpoint: "https://push/a1"}, {Endpoint: "https://push/a2"}}},
		sent: map[int64]bool{},
	}
	sender := &fakeSender{gone: map[string]bool{}}
	job := &Job{Store: store, Sender: sender, Loc: rome, Hour: 9, BasePath: "/cdc", Now: func() time.Time { return clock }}
	return job, store, sender, &clock
}

func TestTickSendsOncePerDay(t *testing.T) {
	job, store, sender, clock := setup("2026-12-01 08:59")
	store.films = []DueFilm{
		{ID: 1, Owner: "alice", Name: "Dune", Slug: "dune", ReleaseDate: d("2026-12-08"), HasCover: true},
		{ID: 2, Owner: "alice", Name: "Later", Slug: "later", ReleaseDate: d("2026-12-09")},
		{ID: 3, Owner: "bob", Name: "No subscription", Slug: "x", ReleaseDate: d("2026-12-08")},
	}
	ctx := context.Background()
	if err := job.Tick(ctx); err != nil || len(sender.out) != 0 {
		t.Fatalf("before 9:00 nothing is sent: %v %v", err, sender.out)
	}
	*clock = clock.Add(time.Minute)
	if err := job.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	if len(sender.out) != 2 { // one message to each of alice's two devices
		t.Fatalf("want 2 deliveries, got %+v", sender.out)
	}
	m := sender.out[0].msg
	if m.Title != "Dune" || m.URL != "/cdc/films/dune" || !strings.Contains(m.Body, "tra una settimana, il 8 dicembre") ||
		!strings.HasPrefix(m.Image, "/cdc/api/films/1/thumbnail") {
		t.Fatalf("message: %+v", m)
	}
	if err := job.Tick(ctx); err != nil || len(sender.out) != 2 {
		t.Fatalf("second tick the same day must not resend: %v", sender.out)
	}
	// Next day: film 2 is due.
	*clock = clock.Add(24 * time.Hour)
	_ = job.Tick(ctx)
	if len(sender.out) != 4 || sender.out[3].msg.Title != "Later" {
		t.Fatalf("next day: %+v", sender.out)
	}
}

func TestTickCatchesUpAndSummarises(t *testing.T) {
	job, store, sender, _ := setup("2026-12-05 10:00")
	store.last, store.hasLast = d("2026-12-02"), true // down for two days
	store.films = []DueFilm{
		{ID: 1, Owner: "alice", Name: "A", ReleaseDate: d("2026-12-10")},   // due on the 3rd, still ahead
		{ID: 2, Owner: "alice", Name: "B", ReleaseDate: d("2026-12-12")},   // due today
		{ID: 3, Owner: "alice", Name: "Old", ReleaseDate: d("2026-12-04")}, // already out
	}
	if err := job.Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
	m := sender.out[0].msg
	if m.Title != "2 uscite tra una settimana" || m.Body != "A · B" || m.URL != "/cdc/?upcoming=true" {
		t.Fatalf("summary: %+v", m)
	}
	if store.sent[3] || !store.last.Equal(d("2026-12-05")) {
		t.Fatalf("released films are skipped and the day is closed: %v %v", store.sent, store.last)
	}
}

func TestTickRetriesFailuresAndDropsGoneSubscriptions(t *testing.T) {
	job, store, sender, _ := setup("2026-12-01 09:30")
	store.films = []DueFilm{{ID: 1, Owner: "alice", Name: "Dune", ReleaseDate: d("2026-12-08")}}
	sender.fail = true
	if err := job.Tick(context.Background()); err == nil || store.hasLast || store.sent[1] {
		t.Fatalf("a failed delivery must leave the day open: %v", err)
	}
	sender.fail = false
	sender.gone["https://push/a1"] = true
	if err := job.Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(sender.out) != 1 || len(store.deleted) != 1 || store.deleted[0] != "https://push/a1" || !store.sent[1] {
		t.Fatalf("retry: out=%v deleted=%v", sender.out, store.deleted)
	}
}
