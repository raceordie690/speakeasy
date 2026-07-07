//go:build embedweb

// Package webdist embeds the built frontend (web/dist) into the binary.
// Build with -tags embedweb after `npm run build` (the Makefile build target
// does both); without the tag the server is API-only and Handler is nil.
package webdist

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"
)

//go:embed all:dist
var distFS embed.FS

// Handler serves the SPA with an index.html fallback for client-side routes.
func Handler() http.Handler {
	sub, err := fs.Sub(distFS, "dist")
	if err != nil {
		panic(err)
	}
	fileServer := http.FileServerFS(sub)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/")
		if path != "" {
			if f, err := sub.Open(path); err == nil {
				f.Close()
				fileServer.ServeHTTP(w, r)
				return
			}
		}
		// Client-side route (or /): serve the app shell.
		http.ServeFileFS(w, r, sub, "index.html")
	})
}
