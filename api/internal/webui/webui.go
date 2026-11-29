// Package webui serves the SolidJS build embedded in the binary.
//
// The Docker build copies web/dist/client into static/ before `go build`; in a
// plain checkout static/ only holds .gitkeep and Handler answers 404, so the
// API and its tests work without building the frontend.
package webui

import (
	"embed"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

//go:embed all:static
var files embed.FS

// Handler serves the static files and falls back to index.html for SPA routes.
func Handler() http.Handler {
	root, _ := fs.Sub(files, "static")
	return handler(root)
}

func handler(root fs.FS) http.Handler {
	fileServer := http.FileServerFS(root)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if name != "" {
			if info, err := fs.Stat(root, name); err == nil && !info.IsDir() {
				switch {
				case strings.HasPrefix(name, "assets/"):
					// Vite fingerprints these: safe to cache forever.
					w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
				case name == "sw.js" || name == "manifest.webmanifest":
					// Fixed names: always revalidate, or updates never reach installed apps.
					w.Header().Set("Cache-Control", "no-cache")
				}
				if path.Ext(name) == ".webmanifest" {
					w.Header().Set("Content-Type", "application/manifest+json")
				}
				fileServer.ServeHTTP(w, r)
				return
			}
			// A missing asset is a real 404, not a page.
			if path.Ext(name) != "" {
				http.NotFound(w, r)
				return
			}
		}
		index, err := fs.ReadFile(root, "index.html")
		if err != nil {
			http.Error(w, "frontend non incluso in questa build", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		_, _ = w.Write(index)
	})
}
