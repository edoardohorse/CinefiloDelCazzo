package internal

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/cinefilodelcazzo/api/internal/films"
	"github.com/cinefilodelcazzo/api/internal/tmdb"
)

// memStore is an in-memory films.Store keyed by owner.
type memStore struct {
	mu     sync.Mutex
	next   int64
	owners map[int64]string
	films  map[int64]films.Film
	thumbs map[int64]films.Thumbnail
}

func newMem() *memStore {
	return &memStore{owners: map[int64]string{}, films: map[int64]films.Film{}, thumbs: map[int64]films.Thumbnail{}}
}

func (m *memStore) List(_ context.Context, owner string, q films.ListQuery) ([]films.Film, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []films.Film{}
	for id, f := range m.films {
		if m.owners[id] == owner && strings.Contains(strings.ToLower(f.Name), strings.ToLower(q.Q)) {
			out = append(out, f)
		}
	}
	return out, nil
}

func (m *memStore) Get(_ context.Context, owner string, id int64) (films.Film, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.owners[id] != owner {
		return films.Film{}, films.ErrNotFound
	}
	return m.films[id], nil
}

// GetByRef matches the slug (no collision handling in memory) or the numeric id.
func (m *memStore) GetByRef(ctx context.Context, owner, ref string) (films.Film, error) {
	m.mu.Lock()
	for id, f := range m.films {
		if m.owners[id] == owner && f.Slug == ref {
			m.mu.Unlock()
			return f, nil
		}
	}
	m.mu.Unlock()
	id, err := strconv.ParseInt(ref, 10, 64)
	if err != nil {
		return films.Film{}, films.ErrNotFound
	}
	return m.Get(ctx, owner, id)
}

func (m *memStore) Create(_ context.Context, owner string, in films.Input) (films.Film, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for id, f := range m.films {
		if m.owners[id] == owner && f.Name == in.Name {
			return films.Film{}, films.ErrDuplicate
		}
	}
	m.next++
	f := films.Film{ID: m.next, Name: in.Name, Slug: films.Slugify(in.Name), Type: in.Type, Links: in.Links, Seen: in.Seen,
		InLibrary: in.InLibrary, Platforms: in.Platforms, TMDBID: in.TMDBID, TMDBType: in.TMDBType, UpdatedAt: time.Now()}
	m.owners[f.ID], m.films[f.ID] = owner, f
	if in.Thumbnail != nil {
		m.thumbs[f.ID] = films.Thumbnail{Data: in.Thumbnail, MIME: in.ThumbnailMIME, UpdatedAt: f.UpdatedAt}
	}
	return f, nil
}

func (m *memStore) Update(_ context.Context, owner string, id int64, in films.Input) (films.Film, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.owners[id] != owner {
		return films.Film{}, films.ErrNotFound
	}
	f := m.films[id]
	f.Name, f.Slug, f.Type, f.Seen = in.Name, films.Slugify(in.Name), in.Type, in.Seen
	m.films[id] = f
	return f, nil
}

func (m *memStore) SetPlatforms(_ context.Context, owner string, id int64, platforms []string) (films.Film, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.owners[id] != owner {
		return films.Film{}, films.ErrNotFound
	}
	f := m.films[id]
	f.Platforms = platforms
	m.films[id] = f
	return f, nil
}

func (m *memStore) Reorder(_ context.Context, owner string, t films.Type, ids []int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for id, f := range m.films {
		if m.owners[id] == owner && f.Type == t {
			f.QueuePos = nil
			m.films[id] = f
		}
	}
	for i, id := range ids {
		if f, ok := m.films[id]; ok && m.owners[id] == owner && f.Type == t {
			pos := i + 1
			f.QueuePos = &pos
			m.films[id] = f
		}
	}
	return nil
}

func (m *memStore) SetSeen(_ context.Context, owner string, id int64, seen bool) (films.Film, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.owners[id] != owner {
		return films.Film{}, films.ErrNotFound
	}
	f := m.films[id]
	f.Seen = seen
	m.films[id] = f
	return f, nil
}

func (m *memStore) Delete(_ context.Context, owner string, id int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.owners[id] != owner {
		return films.ErrNotFound
	}
	delete(m.films, id)
	delete(m.owners, id)
	return nil
}

func (m *memStore) Thumbnail(_ context.Context, owner string, id int64) (films.Thumbnail, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	t, ok := m.thumbs[id]
	if m.owners[id] != owner || !ok {
		return t, films.ErrNotFound
	}
	return t, nil
}

var loopback = []netip.Prefix{netip.MustParsePrefix("127.0.0.1/32")}

// pngHeader is enough for http.DetectContentType to report image/png.
var pngHeader = []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR")

func do(t *testing.T, h http.Handler, method, path, user string, body *bytes.Buffer, ctype string) *httptest.ResponseRecorder {
	t.Helper()
	if body == nil {
		body = &bytes.Buffer{}
	}
	req := httptest.NewRequest(method, path, body)
	req.RemoteAddr = "127.0.0.1:5555"
	if user != "" {
		req.Header.Set("Remote-User", user)
	}
	if ctype != "" {
		req.Header.Set("Content-Type", ctype)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func filmForm(t *testing.T, name string, thumb []byte) (*bytes.Buffer, string) {
	t.Helper()
	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	_ = w.WriteField("name", name)
	_ = w.WriteField("type", "anime")
	_ = w.WriteField("releaseDate", "2024-05-01")
	_ = w.WriteField("links", "https://a.example")
	_ = w.WriteField("links", "https://b.example")
	_ = w.WriteField("inLibrary", "true")
	_ = w.WriteField("platforms", "Netflix")
	_ = w.WriteField("platforms", " Netflix ")
	_ = w.WriteField("platforms", "RaiPlay")
	if thumb != nil {
		fw, _ := w.CreateFormFile("thumbnail", "c.png")
		_, _ = fw.Write(thumb)
	}
	_ = w.Close()
	return &b, w.FormDataContentType()
}

func TestAuthRequired(t *testing.T) {
	h := NewRouter(newMem(), tmdb.New(""), nil, loopback, "")
	if rec := do(t, h, "GET", "/api/films", "", nil, ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("no header: got %d", rec.Code)
	}
	if rec := do(t, h, "GET", "/api/healthz", "", nil, ""); rec.Code != http.StatusOK {
		t.Fatalf("healthz: got %d", rec.Code)
	}
}

func TestUntrustedProxyRejected(t *testing.T) {
	h := NewRouter(newMem(), tmdb.New(""), nil, loopback, "")
	req := httptest.NewRequest("GET", "/api/films", nil)
	req.RemoteAddr = "10.9.9.9:1234"
	req.Header.Set("Remote-User", "mallory")
	req.Header.Set("X-Forwarded-For", "127.0.0.1")
	req.Header.Set("X-Real-IP", "127.0.0.1")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("spoofed header from untrusted source: got %d", rec.Code)
	}
}

func TestCRUDAndIsolation(t *testing.T) {
	h := NewRouter(newMem(), tmdb.New(""), nil, loopback, "")

	body, ct := filmForm(t, "Lupin", pngHeader)
	rec := do(t, h, "POST", "/api/films", "alice", body, ct)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", rec.Code, rec.Body)
	}
	var f films.Film
	_ = json.Unmarshal(rec.Body.Bytes(), &f)
	if f.Type != films.TypeAnime || len(f.Links) != 2 || !f.InLibrary || len(f.Platforms) != 2 {
		t.Fatalf("unexpected film: %+v", f)
	}

	body, ct = filmForm(t, "Lupin", nil)
	if rec := do(t, h, "POST", "/api/films", "alice", body, ct); rec.Code != http.StatusConflict {
		t.Fatalf("duplicate: got %d", rec.Code)
	}

	if rec := do(t, h, "GET", "/api/films/"+f.Slug, "alice", nil, ""); rec.Code != http.StatusOK || f.Slug == "" {
		t.Fatalf("get by slug %q: %d", f.Slug, rec.Code)
	}
	if rec := do(t, h, "GET", "/api/films/"+f.Slug, "bob", nil, ""); rec.Code != http.StatusNotFound {
		t.Fatalf("bob reading alice's film by slug: got %d", rec.Code)
	}
	path := "/api/films/1"
	if rec := do(t, h, "GET", path, "bob", nil, ""); rec.Code != http.StatusNotFound {
		t.Fatalf("bob reading alice's film: got %d", rec.Code)
	}
	if rec := do(t, h, "DELETE", path, "bob", nil, ""); rec.Code != http.StatusNotFound {
		t.Fatalf("bob deleting alice's film: got %d", rec.Code)
	}
	if rec := do(t, h, "GET", "/api/films?q=+LUP+", "alice", nil, ""); !strings.Contains(rec.Body.String(), "Lupin") {
		t.Fatalf("q must match the title (trimmed, case-insensitive): %s", rec.Body)
	}
	if rec := do(t, h, "GET", "/api/films?q=zzz", "alice", nil, ""); rec.Body.String() != "[]\n" {
		t.Fatalf("q=zzz should match nothing, got %s", rec.Body)
	}
	rec = do(t, h, "GET", "/api/films", "bob", nil, "")
	if rec.Body.String() != "[]\n" {
		t.Fatalf("bob list should be empty, got %s", rec.Body)
	}

	rec = do(t, h, "GET", path+"/thumbnail", "alice", nil, "")
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "image/png" {
		t.Fatalf("thumbnail: %d %s", rec.Code, rec.Header().Get("Content-Type"))
	}
	etag := rec.Header().Get("ETag")
	req := httptest.NewRequest("GET", path+"/thumbnail", nil)
	req.RemoteAddr = "127.0.0.1:1"
	req.Header.Set("Remote-User", "alice")
	req.Header.Set("If-None-Match", etag)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotModified {
		t.Fatalf("etag revalidation: got %d", rec.Code)
	}

	rec = do(t, h, "PATCH", path+"/seen", "alice", bytes.NewBufferString(`{"seen":true}`), "application/json")
	_ = json.Unmarshal(rec.Body.Bytes(), &f)
	if rec.Code != http.StatusOK || !f.Seen {
		t.Fatalf("seen: %d %s", rec.Code, rec.Body)
	}

	if rec := do(t, h, "DELETE", path, "alice", nil, ""); rec.Code != http.StatusNoContent {
		t.Fatalf("delete: got %d", rec.Code)
	}
}

func TestValidation(t *testing.T) {
	h := NewRouter(newMem(), tmdb.New(""), nil, loopback, "")
	cases := map[string]func(*multipart.Writer){
		"missing name": func(w *multipart.Writer) {},
		"bad type":     func(w *multipart.Writer) { _ = w.WriteField("name", "x"); _ = w.WriteField("type", "tvshow") },
		"bad date": func(w *multipart.Writer) {
			_ = w.WriteField("name", "x")
			_ = w.WriteField("releaseDate", "01/02/2024")
		},
		"bad image": func(w *multipart.Writer) {
			_ = w.WriteField("name", "x")
			fw, _ := w.CreateFormFile("thumbnail", "a.txt")
			_, _ = fw.Write([]byte("hello, not an image"))
		},
	}
	for name, fill := range cases {
		t.Run(name, func(t *testing.T) {
			var b bytes.Buffer
			w := multipart.NewWriter(&b)
			fill(w)
			_ = w.Close()
			if rec := do(t, h, "POST", "/api/films", "alice", &b, w.FormDataContentType()); rec.Code != http.StatusBadRequest {
				t.Fatalf("got %d %s", rec.Code, rec.Body)
			}
		})
	}
	if rec := do(t, h, "GET", "/api/films?sort=password", "alice", nil, ""); rec.Code != http.StatusBadRequest {
		t.Fatalf("bad sort: got %d", rec.Code)
	}
}

func TestLookupNotConfigured(t *testing.T) {
	h := NewRouter(newMem(), tmdb.New(""), nil, loopback, "")
	if rec := do(t, h, "GET", "/api/lookup?q=lupin", "alice", nil, ""); rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("got %d", rec.Code)
	}
	body, ct := filmFormPoster(t, "x", "https://image.tmdb.org/t/p/w780/a.jpg", nil)
	if rec := do(t, h, "POST", "/api/films", "alice", body, ct); rec.Code != http.StatusBadRequest {
		t.Fatalf("posterUrl without tmdb: got %d", rec.Code)
	}
}

func filmFormPoster(t *testing.T, name, poster string, upload []byte) (*bytes.Buffer, string) {
	t.Helper()
	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	_ = w.WriteField("name", name)
	_ = w.WriteField("posterUrl", poster)
	if upload != nil {
		fw, _ := w.CreateFormFile("thumbnail", "c.png")
		_, _ = fw.Write(upload)
	}
	_ = w.Close()
	return &b, w.FormDataContentType()
}

func TestCreateWithPosterURL(t *testing.T) {
	jpeg := []byte("\xff\xd8\xff\xe0\x00\x10JFIF\x00")
	images := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(jpeg) }))
	defer images.Close()
	lookup := tmdb.New("tok")
	lookup.ImageBase = images.URL + "/t/p/"
	store := newMem()
	h := NewRouter(store, lookup, nil, loopback, "")

	body, ct := filmFormPoster(t, "Remote", images.URL+"/t/p/w780/a.jpg", nil)
	if rec := do(t, h, "POST", "/api/films", "alice", body, ct); rec.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", rec.Code, rec.Body)
	}
	if got := store.thumbs[1].MIME; got != "image/jpeg" {
		t.Fatalf("poster should be downloaded and stored, mime=%q", got)
	}

	body, ct = filmFormPoster(t, "Uploaded", images.URL+"/t/p/w780/a.jpg", pngHeader)
	if rec := do(t, h, "POST", "/api/films", "alice", body, ct); rec.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", rec.Code, rec.Body)
	}
	if got := store.thumbs[2].MIME; got != "image/png" {
		t.Fatalf("uploaded file must win over posterUrl, mime=%q", got)
	}

	body, ct = filmFormPoster(t, "Evil", "http://169.254.169.254/latest", nil)
	if rec := do(t, h, "POST", "/api/films", "alice", body, ct); rec.Code != http.StatusBadRequest {
		t.Fatalf("foreign posterUrl: got %d", rec.Code)
	}
}

func TestOpeningFilmRefreshesPlatforms(t *testing.T) {
	calls := 0
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.URL.Path != "/3/movie/7" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{"title":"T","watch/providers":{"results":{"IT":{"flatrate":[{"provider_name":"Disney Plus"}]}}}}`))
	}))
	defer api.Close()
	lookup := tmdb.New("tok")
	lookup.APIBase = api.URL
	store := newMem()
	h := NewRouter(store, lookup, nil, loopback, "")

	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	_ = w.WriteField("name", "Linked")
	_ = w.WriteField("platforms", "Netflix")
	_ = w.WriteField("tmdbId", "7")
	_ = w.WriteField("tmdbType", "movie")
	_ = w.Close()
	if rec := do(t, h, "POST", "/api/films", "alice", &b, w.FormDataContentType()); rec.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", rec.Code, rec.Body)
	}

	rec := do(t, h, "GET", "/api/films/1", "alice", nil, "")
	var f films.Film
	_ = json.Unmarshal(rec.Body.Bytes(), &f)
	if len(f.Platforms) != 1 || f.Platforms[0] != "Disney+" {
		t.Fatalf("platforms should be refreshed from TMDB: %+v", f.Platforms)
	}
	do(t, h, "GET", "/api/films/1", "alice", nil, "")
	if calls != 1 {
		t.Fatalf("TMDB answers are cached, got %d calls", calls)
	}

	// TMDB down (new client, so no cache): the stored platforms are still served.
	api.Close()
	down := tmdb.New("tok")
	down.APIBase = api.URL
	rec = do(t, NewRouter(store, down, nil, loopback, ""), "GET", "/api/films/1", "alice", nil, "")
	f = films.Film{}
	_ = json.Unmarshal(rec.Body.Bytes(), &f)
	if rec.Code != http.StatusOK || len(f.Platforms) != 1 || f.Platforms[0] != "Disney+" {
		t.Fatalf("TMDB down: %d %+v", rec.Code, f.Platforms)
	}
}

func TestReorderRoute(t *testing.T) {
	store := newMem()
	h := NewRouter(store, tmdb.New(""), nil, loopback, "")
	for _, name := range []string{"a", "b"} {
		body, ct := filmForm(t, name, nil) // anime
		if rec := do(t, h, "POST", "/api/films", "alice", body, ct); rec.Code != http.StatusCreated {
			t.Fatalf("create: %d", rec.Code)
		}
	}
	if rec := do(t, h, "PUT", "/api/queue/anime", "alice", bytes.NewBufferString(`{"ids":[2,1]}`), "application/json"); rec.Code != http.StatusNoContent {
		t.Fatalf("reorder: %d %s", rec.Code, rec.Body)
	}
	if p := store.films[2].QueuePos; p == nil || *p != 1 {
		t.Fatalf("film 2 should be first: %v", p)
	}
	if rec := do(t, h, "PUT", "/api/queue/anime", "bob", bytes.NewBufferString(`{"ids":[1,2]}`), "application/json"); rec.Code != http.StatusNoContent {
		t.Fatalf("bob reorder: %d", rec.Code)
	}
	if p := store.films[2].QueuePos; p == nil || *p != 1 {
		t.Fatal("bob must not reorder alice's queue")
	}
	for path, body := range map[string]string{"/api/queue/cartoon": `{"ids":[]}`, "/api/queue/anime": `{}`} {
		if rec := do(t, h, "PUT", path, "alice", bytes.NewBufferString(body), "application/json"); rec.Code != http.StatusBadRequest {
			t.Fatalf("%s %s: got %d", path, body, rec.Code)
		}
	}
}
