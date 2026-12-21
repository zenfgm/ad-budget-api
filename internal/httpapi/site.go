package httpapi

import (
	"embed"
	"net/http"
	"path"
)

//go:embed web/*
var assets embed.FS

// Site serves the dashboard, the demo and the API reference without a network dependency.
func Site(api http.Handler) http.Handler {
	mux := http.NewServeMux()
	files := map[string]string{
		"/{$}": "index.html", "/app.js": "app.js", "/style.css": "style.css",
		"/demo": "demo.html", "/demo.js": "demo.js", "/demo.css": "demo.css",
		"/docs": "docs.html", "/docs.js": "docs.js", "/docs.css": "docs.css",
		"/openapi.json": "openapi.json",
	}
	types := map[string]string{
		".html": "text/html", ".js": "text/javascript", ".css": "text/css", ".json": "application/json",
	}
	for route, file := range files {
		raw, err := assets.ReadFile("web/" + file)
		if err != nil {
			panic(err)
		}
		mimeType := types[path.Ext(file)]
		mux.HandleFunc("GET "+route, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("Content-Type", mimeType+"; charset=utf-8")
			w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'; base-uri 'none'")
			w.Write(raw)
		})
	}
	mux.Handle("/", api)
	return mux
}
