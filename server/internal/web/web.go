package web

import (
	"io/fs"
	"net/http"
	"path"
	"strings"
)

func Handler(root fs.FS) http.Handler {
	files := http.FileServerFS(root)
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		name := strings.TrimPrefix(path.Clean(request.URL.Path), "/")
		response.Header().Set("X-Content-Type-Options", "nosniff")
		response.Header().Set("Referrer-Policy", "no-referrer")
		response.Header().Set("Content-Security-Policy", "frame-ancestors 'none'")
		if strings.HasPrefix(name, "_expo/static/") {
			response.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			response.Header().Set("Cache-Control", "no-cache")
		}
		if name == "" || exists(root, name) {
			files.ServeHTTP(response, request)
			return
		}
		if exists(root, name+".html") {
			http.ServeFileFS(response, request, root, name+".html")
			return
		}
		http.ServeFileFS(response, request, root, "index.html")
	})
}

func exists(root fs.FS, name string) bool {
	info, err := fs.Stat(root, name)
	return err == nil && !info.IsDir()
}
