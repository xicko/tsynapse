package web

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"path"
	"strconv"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/httpx"
)

var packedTypes = map[string]string{
	".css":  "text/css; charset=utf-8",
	".html": "text/html; charset=utf-8",
	".js":   "text/javascript; charset=utf-8",
	".json": "application/json",
	".svg":  "image/svg+xml",
	".ttf":  "font/ttf",
	".wasm": "application/wasm",
}

var packings = []struct{ coding, suffix string }{{"br", ".br"}, {"gzip", ".gz"}}

type known struct {
	size     int64
	modified time.Time
	hash     func() (string, error)
}

type library struct {
	root  fs.FS
	mutex sync.Mutex
	files map[string]known
}

func newLibrary(root fs.FS) *library {
	return &library{root: root, files: map[string]known{}}
}

func (l *library) serve(response http.ResponseWriter, request *http.Request, name, cache string) error {
	contentType, isPacked := packedTypes[path.Ext(name)]
	chosen, coding := name, ""
	if isPacked {
		chosen, coding = l.choose(request, name)
	}
	info, err := fs.Stat(l.root, chosen)
	if err != nil {
		return err
	}
	hash, err := l.hash(chosen, info)
	if err != nil {
		return err
	}
	file, err := l.root.Open(chosen)
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()
	content, seeks := file.(io.ReadSeeker)
	if !seeks {
		return errors.New("the file cannot be read in parts")
	}
	header := response.Header()
	header.Set("Cache-Control", cache)
	header.Set("ETag", `"`+hash+`"`)
	if isPacked {
		header.Set("Content-Type", contentType)
		header.Set("Vary", "Accept-Encoding")
	}
	if coding != "" {
		header.Set("Content-Encoding", coding)
		header.Set("Content-Length", strconv.FormatInt(info.Size(), 10))
	}
	http.ServeContent(response, request, name, time.Time{}, content)
	return nil
}

func (l *library) choose(request *http.Request, name string) (chosen, coding string) {
	for _, packing := range packings {
		if httpx.Takes(request, packing.coding) && exists(l.root, name+packing.suffix) {
			return name + packing.suffix, packing.coding
		}
	}
	return name, ""
}

func (l *library) hash(name string, info fs.FileInfo) (string, error) {
	l.mutex.Lock()
	file, found := l.files[name]
	if !found || file.size != info.Size() || !file.modified.Equal(info.ModTime()) {
		file = known{size: info.Size(), modified: info.ModTime(), hash: sync.OnceValues(func() (string, error) {
			return hashOf(l.root, name)
		})}
		l.files[name] = file
	}
	l.mutex.Unlock()
	hash, err := file.hash()
	if err != nil {
		l.mutex.Lock()
		delete(l.files, name)
		l.mutex.Unlock()
	}
	return hash, err
}

func hashOf(root fs.FS, name string) (string, error) {
	file, err := root.Open(name)
	if err != nil {
		return "", err
	}
	defer func() { _ = file.Close() }()
	hash := sha256.New()
	_, err = io.Copy(hash, file)
	return hex.EncodeToString(hash.Sum(nil)), err
}
