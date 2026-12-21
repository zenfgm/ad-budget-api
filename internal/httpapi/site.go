package httpapi

import (
	"embed"
	"net/http"
)

//go:embed web/*
var assets embed.FS

// Site bundles the campaign manager in the same executable.
func Site(api http.Handler) http.Handler {
	mux := http.NewServeMux()
	for path, file := range map[string]string{"/{$}": "index.html", "/app.js": "app.js", "/style.css": "style.css"} {
		raw, err := assets.ReadFile("web/" + file)
		if err != nil {
			panic(err)
		}
		mimeType := map[string]string{"index.html": "text/html", "app.js": "text/javascript", "style.css": "text/css"}[file]
		mux.HandleFunc("GET "+path, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("Content-Type", mimeType+"; charset=utf-8")
			w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'; base-uri 'none'")
			w.Write(raw)
		})
	}
	mux.Handle("/", api)
	return mux
}
