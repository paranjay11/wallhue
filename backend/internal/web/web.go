// Package web serves the compiled Flutter web app alongside the API.
package web

import (
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// NewHandler serves API requests through apiHandler and all other GET/HEAD
// requests from root. Unknown non-API paths return index.html so Flutter
// client-side routes survive a refresh.
func NewHandler(apiHandler http.Handler, root string) http.Handler {
	files := http.FileServer(http.Dir(root))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health" || r.URL.Path == "/api" || strings.HasPrefix(r.URL.Path, "/api/") {
			apiHandler.ServeHTTP(w, r)
			return
		}

		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		cleanPath := path.Clean("/" + r.URL.Path)
		relativePath := strings.TrimPrefix(cleanPath, "/")
		fileName := filepath.Join(root, filepath.FromSlash(relativePath))
		if info, err := os.Stat(fileName); err == nil && info.Mode().IsRegular() {
			files.ServeHTTP(w, r)
			return
		}
		if path.Ext(cleanPath) != "" {
			http.NotFound(w, r)
			return
		}

		http.ServeFile(w, r, filepath.Join(root, "index.html"))
	})
}
