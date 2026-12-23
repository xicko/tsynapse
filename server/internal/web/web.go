package web

import (
	"io/fs"
	"net/http"
	"path"
	"strings"
)

func Handler(root fs.FS) http.Handler {
	files := http.FileServerFS(root)
	small := newCompressor(root)
	page := func(response http.ResponseWriter, request *http.Request, name string) {
		if !small.serve(response, request, name) {
			http.ServeFileFS(response, request, root, name)
		}
	}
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
		switch {
		case name != "" && exists(root, name):
			if !small.serve(response, request, name) {
				files.ServeHTTP(response, request)
			}
		case name != "" && exists(root, name+".html"):
			page(response, request, name+".html")
		default:
			page(response, request, "index.html")
		}
	})
}

func exists(root fs.FS, name string) bool {
	info, err := fs.Stat(root, name)
	return err == nil && !info.IsDir()
}
