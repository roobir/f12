package api

import (
	"io/fs"
	"net/http"
	"path"
	"strings"
)

// webHandler serves the built interface. Paths without a file belong to the client-side router,
// so they get the start page. Hashed assets never change and may be cached for good.
func webHandler(files fs.FS) http.Handler {
	server := http.FileServerFS(files)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// files is embedded in the binary and io/fs refuses "..", so no path can leave it.
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/") // nosemgrep: filepath-clean-misuse
		if info, err := fs.Stat(files, name); name != "" && err == nil && !info.IsDir() {
			if strings.HasPrefix(name, "assets/") {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			}
			server.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-cache")
		if _, err := fs.Stat(files, "index.html"); err != nil {
			http.Error(w, "This build has no web interface. Run `npm run build` in web/ and build again.", http.StatusNotFound)
			return
		}
		http.ServeFileFS(w, r, files, "index.html")
	})
}
