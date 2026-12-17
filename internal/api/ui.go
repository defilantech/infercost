package api

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"
)

//go:embed ui/*
var uiAssets embed.FS

// registerUI mounts the embedded read-only web dashboard at "/".
// Unknown "/api/" paths return a JSON 404 rather than serving HTML.
func registerUI(mux *http.ServeMux) {
	sub, err := fs.Sub(uiAssets, "ui")
	if err != nil {
		// Embedded directory "ui" is compiled into the binary; failure is impossible
		// unless the embed directive itself is broken.
		panic(err)
	}
	fileServer := http.FileServer(http.FS(sub))

	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			writeJSON(w, http.StatusNotFound, map[string]string{
				"error": "endpoint not found",
			})
			return
		}
		fileServer.ServeHTTP(w, r)
	})
}
