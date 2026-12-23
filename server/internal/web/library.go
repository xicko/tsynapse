package web

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	smallestCompressed = 1 << 10
	largestCompressed  = 32 << 20
)

var compressedTypes = map[string]string{
	".css":  "text/css; charset=utf-8",
	".html": "text/html; charset=utf-8",
	".js":   "text/javascript; charset=utf-8",
	".json": "application/json",
	".svg":  "image/svg+xml",
	".ttf":  "font/ttf",
	".wasm": "application/wasm",
}

type known struct {
	size     int64
	modified time.Time
	read     func() (contents, error)
}

type contents struct {
	hash   string
	packed []byte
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
	info, err := fs.Stat(l.root, name)
	if err != nil {
		return err
	}
	found, err := l.contents(name, info)
	if err != nil {
		return err
	}
	header := response.Header()
	if contentType, shrinks := compressedTypes[path.Ext(name)]; shrinks {
		header.Set("Content-Type", contentType)
		header.Set("Vary", "Accept-Encoding")
	}
	if found.packed != nil && takesGzip(request) && request.Header.Get("Range") == "" {
		header.Set("Cache-Control", cache)
		header.Set("ETag", `"`+found.hash+`-gzip"`)
		header.Set("Content-Encoding", "gzip")
		header.Set("Content-Length", strconv.Itoa(len(found.packed)))
		http.ServeContent(response, request, name, time.Time{}, bytes.NewReader(found.packed))
		return nil
	}
	file, err := l.root.Open(name)
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()
	content, seeks := file.(io.ReadSeeker)
	if !seeks {
		return errors.New("the file cannot be read in parts")
	}
	header.Set("Cache-Control", cache)
	header.Set("ETag", `"`+found.hash+`"`)
	http.ServeContent(response, request, name, time.Time{}, content)
	return nil
}

func (l *library) contents(name string, info fs.FileInfo) (contents, error) {
	l.mutex.Lock()
	file, found := l.files[name]
	if !found || file.size != info.Size() || !file.modified.Equal(info.ModTime()) {
		file = known{size: info.Size(), modified: info.ModTime(), read: sync.OnceValues(func() (contents, error) {
			return read(l.root, name, info.Size())
		})}
		l.files[name] = file
	}
	l.mutex.Unlock()
	content, err := file.read()
	if err != nil {
		l.mutex.Lock()
		delete(l.files, name)
		l.mutex.Unlock()
	}
	return content, err
}

func read(root fs.FS, name string, size int64) (contents, error) {
	file, err := root.Open(name)
	if err != nil {
		return contents{}, err
	}
	defer func() { _ = file.Close() }()
	hash := sha256.New()
	_, shrinks := compressedTypes[path.Ext(name)]
	if !shrinks || size < smallestCompressed || size > largestCompressed {
		_, err := io.Copy(hash, file)
		return contents{hash: hex.EncodeToString(hash.Sum(nil))}, err
	}
	var packed bytes.Buffer
	writer, err := gzip.NewWriterLevel(&packed, gzip.BestCompression)
	if err != nil {
		return contents{}, err
	}
	if _, err := io.Copy(io.MultiWriter(hash, writer), file); err != nil {
		return contents{}, err
	}
	if err := writer.Close(); err != nil {
		return contents{}, err
	}
	return contents{hash: hex.EncodeToString(hash.Sum(nil)), packed: bytes.Clone(packed.Bytes())}, nil
}

func takesGzip(request *http.Request) bool {
	for _, offer := range strings.Split(strings.Join(request.Header.Values("Accept-Encoding"), ","), ",") {
		coding, quality, _ := strings.Cut(offer, ";")
		if !strings.EqualFold(strings.TrimSpace(coding), "gzip") {
			continue
		}
		value, weighted := strings.CutPrefix(strings.ReplaceAll(quality, " ", ""), "q=")
		if !weighted {
			return true
		}
		weight, err := strconv.ParseFloat(value, 64)
		return err == nil && weight > 0
	}
	return false
}
