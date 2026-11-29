// Package internal wires the HTTP router.
package internal

import (
	"net/http"
	"net/netip"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/cinefilodelcazzo/api/internal/auth"
	"github.com/cinefilodelcazzo/api/internal/films"
	"github.com/cinefilodelcazzo/api/internal/httpx"
	"github.com/cinefilodelcazzo/api/internal/push"
	"github.com/cinefilodelcazzo/api/internal/tmdb"
	"github.com/cinefilodelcazzo/api/internal/version"
	"github.com/cinefilodelcazzo/api/internal/webui"
)

// pushes may be nil (tests): the /api/push routes are then not mounted.
func NewRouter(store films.Store, lookup *tmdb.Client, pushes *push.Handler, trusted []netip.Prefix, devUser string) http.Handler {
	r := chi.NewRouter()
	// No RealIP: auth trusts the TCP peer address, which X-Forwarded-For must not override.
	r.Use(middleware.RequestID, middleware.Recoverer, middleware.Timeout(30*time.Second))

	r.Route("/api", func(r chi.Router) {
		r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
			httpx.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
		})
		r.Get("/version", func(w http.ResponseWriter, _ *http.Request) {
			httpx.JSON(w, http.StatusOK, map[string]string{"version": version.Version})
		})
		r.Group(func(r chi.Router) {
			r.Use(auth.Middleware(trusted, devUser))
			r.Get("/me", func(w http.ResponseWriter, r *http.Request) {
				httpx.JSON(w, http.StatusOK, auth.FromContext(r.Context()))
			})
			var (
				posters   films.PosterFetcher
				platforms films.PlatformChecker
			)
			if lookup.Configured() {
				posters, platforms = lookup, lookup
			}
			films.NewHandler(store, posters, platforms).Routes(r)
			lookup.Routes(r)
			if pushes != nil {
				pushes.Routes(r)
			}
		})
	})
	// Everything outside /api is the SPA (embedded build). Auth is the
	// gateway's job: its forward_auth runs before any page is served.
	r.Handle("/*", webui.Handler())
	return r
}
