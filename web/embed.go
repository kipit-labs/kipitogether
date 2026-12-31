// Package web embeds the built React SPA (web/dist) into the binary.
package web

import (
	"io/fs"
	"net/http"
	"strings"
)

// Dist is the built web app; it may hold only a stub index.html (make ui-stub).
func Dist() fs.FS {
	dist, err := fs.Sub(distFS, "dist")
	if err != nil {
		panic(err)
	}
	return dist
}

// Handler serves static assets and falls back to index.html for SPA routes.
func Handler() http.Handler {
	return handler(Dist())
}

func handler(dist fs.FS) http.Handler {
	files := http.FileServer(http.FS(dist))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := strings.TrimPrefix(r.URL.Path, "/")
		if p != "" {
			if _, err := fs.Stat(dist, p); err == nil {
				if strings.HasPrefix(p, "assets/") { // Vite hashes these filenames
					w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
				} else { // sw.js, the manifest, icons: same names across releases, so checked each time
					w.Header().Set("Cache-Control", "no-cache")
				}
				files.ServeHTTP(w, r)
				return
			}
		}
		if strings.HasPrefix(p, "assets/") { // another release's file: index.html under its name would be cached for good
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-cache")
		r2 := r.Clone(r.Context())
		r2.URL.Path = "/"
		files.ServeHTTP(w, r2)
	})
}
