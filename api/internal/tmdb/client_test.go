package tmdb

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

var pngBytes = []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR")

// fakeTMDB serves canned TMDB responses and posters.
func fakeTMDB(t *testing.T) (*Client, *httptest.Server) {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/3/search/multi", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" || r.URL.Query().Get("language") != "it-IT" {
			http.Error(w, "bad auth/lang", http.StatusUnauthorized)
			return
		}
		w.Write([]byte(`{"results":[
			{"id":1,"media_type":"movie","title":"La vita è bella","original_title":"La vita è bella","release_date":"1997-12-20","poster_path":"/a.jpg","genre_ids":[35]},
			{"id":2,"media_type":"person","name":"Roberto Benigni"},
			{"id":3,"media_type":"tv","name":"Lupin III","original_name":"ルパン三世","first_air_date":"1971-10-24","genre_ids":[16,10759],"original_language":"ja","origin_country":["JP"]}
		]}`))
	})
	mux.HandleFunc("/3/movie/1", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"title":"La vita è bella","overview":"Guido...","release_date":"1997-12-20","poster_path":"/a.jpg",
			"genres":[{"id":35}],"original_language":"it","external_ids":{"imdb_id":"tt0118799"},
			"release_dates":{"results":[
				{"iso_3166_1":"US","release_dates":[{"release_date":"1998-10-23T00:00:00.000Z","type":3}]},
				{"iso_3166_1":"IT","release_dates":[
					{"release_date":"1997-12-20T00:00:00.000Z","type":3},
					{"release_date":"1997-12-18T00:00:00.000Z","type":1}
				]}
			]}}`))
	})
	mux.HandleFunc("/3/movie/9", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"title":"Nessuna uscita IT","release_date":"2020-01-02","genres":[],"external_ids":{"imdb_id":null},
			"release_dates":{"results":[{"iso_3166_1":"FR","release_dates":[{"release_date":"2020-03-04T00:00:00.000Z","type":3}]}]}}`))
	})
	mux.HandleFunc("/3/tv/3", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"name":"Lupin III","overview":"Il ladro gentiluomo","first_air_date":"1971-10-24","last_air_date":"1972-03-26",
			"status":"Ended","poster_path":"/l.jpg","genres":[{"id":16}],"original_language":"ja","origin_country":["JP"],
			"external_ids":{"imdb_id":"tt0159175"}}`))
	})
	mux.HandleFunc("/3/tv/4", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"name":"In corso","first_air_date":"2020-01-01","last_air_date":"2024-01-01","status":"Returning Series","genres":[],"watch/providers":{"results":{"IT":{"flatrate":[{"provider_name":"Netflix"},{"provider_name":"Amazon Prime Video"},{"provider_name":"Amazon Prime Video with Ads"}]},"US":{"flatrate":[{"provider_name":"Hulu"}]}}}}`))
	})
	mux.HandleFunc("/t/p/w780/l.jpg", func(w http.ResponseWriter, r *http.Request) { w.Write(pngBytes) })
	mux.HandleFunc("/t/p/w780/text.jpg", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("not an image")) })
	mux.HandleFunc("/t/p/w780/redirect.jpg", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://169.254.169.254/latest/meta-data", http.StatusFound)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	c := New("tok")
	c.APIBase, c.ImageBase = srv.URL, srv.URL+"/t/p/"
	return c, srv
}

func TestSearch(t *testing.T) {
	c, _ := fakeTMDB(t)
	res, err := c.Search(context.Background(), "x")
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != 2 {
		t.Fatalf("people must be dropped, got %+v", res)
	}
	if res[0].Year != "1997" || res[0].Anime || res[0].PosterThumb == nil {
		t.Fatalf("movie suggestion: %+v", res[0])
	}
	if res[1].MediaType != "tv" || res[1].Title != "Lupin III" || !res[1].Anime || res[1].PosterThumb != nil {
		t.Fatalf("tv suggestion: %+v", res[1])
	}
}

func TestMovieDetailsPrefersItalianTheatrical(t *testing.T) {
	c, srv := fakeTMDB(t)
	d, err := c.Details(context.Background(), "movie", 1)
	if err != nil {
		t.Fatal(err)
	}
	if d.ReleaseDate != "1997-12-20" || d.Type != "film" || d.EndDate != "" {
		t.Fatalf("details: %+v", d)
	}
	if len(d.Links) != 2 || d.Links[0] != "https://www.imdb.com/title/tt0118799/" || d.Links[1] != "https://www.themoviedb.org/movie/1" {
		t.Fatalf("links: %v", d.Links)
	}
	if d.PosterURL == nil || *d.PosterURL != srv.URL+"/t/p/w780/a.jpg" {
		t.Fatalf("poster: %v", d.PosterURL)
	}
}

func TestMovieDetailsFallsBackToWorldRelease(t *testing.T) {
	c, _ := fakeTMDB(t)
	d, err := c.Details(context.Background(), "movie", 9)
	if err != nil {
		t.Fatal(err)
	}
	if d.ReleaseDate != "2020-01-02" || len(d.Links) != 1 || d.PosterURL != nil {
		t.Fatalf("fallback: %+v", d)
	}
}

func TestTVDetails(t *testing.T) {
	c, _ := fakeTMDB(t)
	d, err := c.Details(context.Background(), "tv", 3)
	if err != nil {
		t.Fatal(err)
	}
	if d.Type != "anime" || d.ReleaseDate != "1971-10-24" || d.EndDate != "1972-03-26" {
		t.Fatalf("ended anime: %+v", d)
	}
	d, _ = c.Details(context.Background(), "tv", 4)
	if d.EndDate != "" || d.Type != "series" {
		t.Fatalf("running series must have no end date: %+v", d)
	}
	if len(d.Platforms) != 2 || d.Platforms[0] != "Netflix" || d.Platforms[1] != "Prime Video" {
		t.Fatalf("italian platforms, normalised and deduplicated: %v", d.Platforms)
	}
	if _, err := c.Details(context.Background(), "tv", 404); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown id: %v", err)
	}
	if _, err := c.Details(context.Background(), "person", 1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("bad media type: %v", err)
	}
}

func TestFetchPoster(t *testing.T) {
	c, srv := fakeTMDB(t)
	data, mime, err := c.FetchPoster(context.Background(), srv.URL+"/t/p/w780/l.jpg")
	if err != nil || mime != "image/png" || len(data) == 0 {
		t.Fatalf("poster: %v %q", err, mime)
	}
	for name, u := range map[string]string{
		"other host":   "https://evil.example/t/p/w780/l.jpg",
		"outside path": srv.URL + "/3/movie/1",
		"traversal":    srv.URL + "/t/p/../3/movie/1",
		"userinfo":     "http://user@" + srv.Listener.Addr().String() + "/t/p/w780/l.jpg",
		"not an image": srv.URL + "/t/p/w780/text.jpg",
	} {
		if _, _, err := c.FetchPoster(context.Background(), u); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
	if _, _, err := c.FetchPoster(context.Background(), srv.URL+"/t/p/w780/redirect.jpg"); err == nil {
		t.Error("redirect to another host must not be followed")
	}
}

func TestNotConfigured(t *testing.T) {
	if _, err := New("").Search(context.Background(), "x"); !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("got %v", err)
	}
}
