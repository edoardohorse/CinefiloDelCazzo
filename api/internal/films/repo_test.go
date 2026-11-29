package films_test

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/cinefilodelcazzo/api/internal"
	"github.com/cinefilodelcazzo/api/internal/films"
)

// newTestRepo opens an emptied disposable database; tests skip when TEST_DATABASE_URL is not set.
func newTestRepo(t *testing.T) (*films.Repo, context.Context) {
	t.Helper()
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
	if _, err := pool.Exec(ctx, "TRUNCATE films RESTART IDENTITY"); err != nil {
		t.Fatal(err)
	}
	return films.NewRepo(pool, "/cinefilodelcazzo"), ctx
}

func TestRepoIntegration(t *testing.T) {
	r, ctx := newTestRepo(t)

	png := []byte("\x89PNG\r\n\x1a\n")
	a, err := r.Create(ctx, "alice", films.Input{Name: "Zeta", Type: films.TypeFilm, Thumbnail: png, ThumbnailMIME: "image/png"})
	if err != nil {
		t.Fatal(err)
	}
	if a.ThumbnailURL == nil || !strings.HasPrefix(*a.ThumbnailURL, "/cinefilodelcazzo/api/films/") {
		t.Fatalf("thumbnail url must carry the base path: %v", a.ThumbnailURL)
	}
	if _, err := r.Create(ctx, "alice", films.Input{Name: "alpha", Type: films.TypeAnime, Links: []string{"x"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Create(ctx, "alice", films.Input{Name: "Zeta", Type: films.TypeFilm}); err != films.ErrDuplicate {
		t.Fatalf("want ErrDuplicate, got %v", err)
	}
	b, err := r.Create(ctx, "bob", films.Input{Name: "Zeta", Type: films.TypeSeries, InLibrary: true, Platforms: []string{"Netflix", "NOW"}})
	if err != nil {
		t.Fatalf("same name for another owner must be allowed: %v", err)
	}
	if !b.InLibrary || len(b.Platforms) != 2 || b.Platforms[1] != "NOW" {
		t.Fatalf("inLibrary/platforms round-trip: %+v", b)
	}
	if a.InLibrary || a.Platforms == nil {
		t.Fatal("defaults: not in library, platforms an empty array")
	}

	list, _ := r.List(ctx, "alice", films.ListQuery{Sort: films.Sort{Field: "name"}})
	if len(list) != 2 || list[0].Name != "alpha" {
		t.Fatalf("sort by name (case-insensitive) failed: %+v", list)
	}
	if _, err := r.Get(ctx, "bob", a.ID); err != films.ErrNotFound {
		t.Fatalf("bob must not see alice's film, got %v", err)
	}

	// Update without a new image keeps the thumbnail.
	u, err := r.Update(ctx, "alice", a.ID, films.Input{Name: "Zeta 2", Type: films.TypeFilm, Seen: true})
	if err != nil || u.ThumbnailURL == nil || !u.Seen {
		t.Fatalf("update keep thumb: %+v %v", u, err)
	}
	u, _ = r.Update(ctx, "alice", a.ID, films.Input{Name: "Zeta 2", Type: films.TypeFilm, RemoveThumbnail: true})
	if u.ThumbnailURL != nil {
		t.Fatal("thumbnail should be removed")
	}
	if err := r.Delete(ctx, "bob", a.ID); err != films.ErrNotFound {
		t.Fatalf("bob delete: %v", err)
	}
	if err := r.Delete(ctx, "alice", a.ID); err != nil {
		t.Fatal(err)
	}
}

func TestQueue(t *testing.T) {
	r, ctx := newTestRepo(t)
	mk := func(owner, name string, typ films.Type) int64 {
		f, err := r.Create(ctx, owner, films.Input{Name: name, Type: typ})
		if err != nil {
			t.Fatal(err)
		}
		return f.ID
	}
	a, b, c := mk("alice", "a", films.TypeFilm), mk("alice", "b", films.TypeFilm), mk("alice", "c", films.TypeFilm)
	anime := mk("alice", "d", films.TypeAnime)
	bobs := mk("bob", "e", films.TypeFilm)

	// Other types and other owners' ids are ignored.
	if err := r.Reorder(ctx, "alice", films.TypeFilm, []int64{c, a, anime, bobs}); err != nil {
		t.Fatal(err)
	}
	pos := func(owner string, id int64) *int {
		f, err := r.Get(ctx, owner, id)
		if err != nil {
			t.Fatal(err)
		}
		return f.QueuePos
	}
	if p := pos("alice", c); p == nil || *p != 1 {
		t.Fatalf("c first: %v", p)
	}
	if p := pos("alice", a); p == nil || *p != 2 {
		t.Fatalf("a second: %v", p)
	}
	if pos("alice", b) != nil || pos("alice", anime) != nil || pos("bob", bobs) != nil {
		t.Fatal("unlisted, other-type and other-owner films must stay unordered")
	}

	list, _ := r.List(ctx, "alice", films.ListQuery{Sort: films.Sort{Field: "queue"}})
	if list[0].ID != c || list[1].ID != a {
		t.Fatalf("queue sort: %+v", list)
	}

	// Reordering again drops films left out; seen or a type change leaves the queue.
	_ = r.Reorder(ctx, "alice", films.TypeFilm, []int64{a, c})
	if _, err := r.SetSeen(ctx, "alice", a, true); err != nil {
		t.Fatal(err)
	}
	if pos("alice", a) != nil {
		t.Fatal("seen film must leave the queue")
	}
	if _, err := r.Update(ctx, "alice", c, films.Input{Name: "c", Type: films.TypeSeries}); err != nil {
		t.Fatal(err)
	}
	if pos("alice", c) != nil {
		t.Fatal("type change must reset the position")
	}
}

func TestRepoListFilters(t *testing.T) {
	r, ctx := newTestRepo(t)
	day := func(d int) *time.Time { v := time.Now().AddDate(0, 0, d); return &v }
	for _, in := range []films.Input{
		{Name: "Dune Parte Due", Type: films.TypeFilm, ReleaseDate: day(-30)},
		{Name: "Dune Messiah", Type: films.TypeFilm, ReleaseDate: day(60)},
		{Name: "Oggi", Type: films.TypeFilm, ReleaseDate: day(0)},
		{Name: "Senza data", Type: films.TypeFilm},
	} {
		if _, err := r.Create(ctx, "alice", in); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := r.Create(ctx, "bob", films.Input{Name: "Dune Bob", Type: films.TypeFilm, ReleaseDate: day(10)}); err != nil {
		t.Fatal(err)
	}
	names := func(q films.ListQuery) string {
		list, err := r.List(ctx, "alice", q)
		if err != nil {
			t.Fatal(err)
		}
		out := []string{}
		for _, f := range list {
			out = append(out, f.Name)
		}
		return strings.Join(out, ",")
	}
	if got := names(films.ListQuery{Q: "dUNE"}); got != "Dune Messiah,Dune Parte Due" {
		t.Fatalf("title search: %s", got)
	}
	if got := names(films.ListQuery{Q: "%"}); got != "" {
		t.Fatalf("q must be literal, not a LIKE pattern: %s", got)
	}
	if got := names(films.ListQuery{Upcoming: true, Sort: films.Sort{Field: "release_date"}}); got != "Oggi,Dune Messiah" {
		t.Fatalf("upcoming: %s", got)
	}
	if got := names(films.ListQuery{Upcoming: true, Q: "dune"}); got != "Dune Messiah" {
		t.Fatalf("upcoming + title: %s", got)
	}
}
