package webui

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestHandler(t *testing.T) {
	h := handler(fstest.MapFS{
		"index.html":           {Data: []byte("<html>app</html>")},
		"favicon.ico":          {Data: []byte("ico")},
		"assets/app-123.js":    {Data: []byte("js")},
		"sw.js":                {Data: []byte("sw")},
		"manifest.webmanifest": {Data: []byte("{}")},
	})
	cases := []struct {
		path, wantBody string
		wantCode       int
		immutable      bool
	}{
		{"/", "<html>app</html>", 200, false},
		{"/films/3/edit", "<html>app</html>", 200, false}, // SPA route
		{"/assets/app-123.js", "js", 200, true},
		{"/favicon.ico", "ico", 200, false},
		{"/assets/missing.js", "", 404, false},
		{"/../../etc/passwd", "<html>app</html>", 200, false}, // cleaned, never escapes the FS
	}
	for _, c := range cases {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", c.path, nil))
		if rec.Code != c.wantCode || (c.wantBody != "" && rec.Body.String() != c.wantBody) {
			t.Errorf("%s: got %d %q", c.path, rec.Code, rec.Body.String())
		}
		if got := rec.Header().Get("Cache-Control") == "public, max-age=31536000, immutable"; got != c.immutable {
			t.Errorf("%s: immutable cache = %v", c.path, got)
		}
	}
	for path, wantType := range map[string]string{"/sw.js": "javascript", "/manifest.webmanifest": "application/manifest+json"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, wantType) {
			t.Errorf("%s: Content-Type %q", path, ct)
		}
		if cc := rec.Header().Get("Cache-Control"); cc != "no-cache" {
			t.Errorf("%s: Cache-Control %q", path, cc)
		}
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST: got %d", rec.Code)
	}
}

func TestHandlerWithoutBuild(t *testing.T) {
	rec := httptest.NewRecorder()
	Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("plain checkout should answer 404, got %d", rec.Code)
	}
}
