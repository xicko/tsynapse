package web

import (
	"io/fs"
	"net/http"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/deadline"
	"github.com/xicko/tsynapse/server/internal/httperror"
)

const (
	entryPage  = "index.html"
	keepForAge = "public, max-age=31536000, immutable"
	askAgain   = "no-cache"
	keepNever  = "no-store"
	patience   = 30 * time.Second
)

var foldersNamedByContent = []string{"_expo/static/", "assets/"}

func Handler(root, before fs.FS) http.Handler {
	files, earlier := newLibrary(root), newVersionBefore(before)
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		header := response.Header()
		header.Set("X-Content-Type-Options", "nosniff")
		header.Set("Referrer-Policy", "no-referrer")
		header.Set("Content-Security-Policy", "frame-ancestors 'none'")
		header.Set("Cache-Control", keepNever)
		if slices.Contains(strings.Split(request.URL.Path, "/"), "..") {
			httperror.WriteFor(response, request, http.StatusBadRequest, "this path leaves its folder")
			return
		}
		name := strings.TrimPrefix(path.Clean(request.URL.Path), "/")
		namedByContent := slices.ContainsFunc(foldersNamedByContent, func(folder string) bool { return strings.HasPrefix(name, folder) })
		source, cache := files, askAgain
		switch {
		case name != "" && exists(root, name):
			if namedByContent {
				cache = keepForAge
			}
		case namedByContent && earlier.has(name):
			source, cache = earlier.files, keepForAge
		case namedByContent:
			httperror.WriteFor(response, request, http.StatusNotFound, "this version of the app has no such file")
			return
		case name != "" && exists(root, name+".html"):
			name += ".html"
		default:
			name = entryPage
			if tag, begins := earlier.begins(request); begins {
				header.Set("Cache-Control", askAgain)
				header.Set("ETag", tag)
				header.Set("Vary", "Accept-Encoding")
				response.WriteHeader(http.StatusNotModified)
				return
			}
		}
		if err := source.serve(deadline.NewResponse(response, patience), request, name, cache); err != nil {
			httperror.WriteFor(response, request, http.StatusInternalServerError, "the file could not be read")
		}
	})
}

func exists(root fs.FS, name string) bool {
	info, err := fs.Stat(root, name)
	return err == nil && !info.IsDir()
}
