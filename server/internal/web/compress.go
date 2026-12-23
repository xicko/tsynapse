package web

import (
	"bytes"
	"compress/gzip"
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

type compressed struct {
	size     int64
	modified time.Time
	content  func() ([]byte, error)
}

type compressor struct {
	root  fs.FS
	mutex sync.Mutex
	files map[string]compressed
}

func newCompressor(root fs.FS) *compressor {
	return &compressor{root: root, files: map[string]compressed{}}
}

func (c *compressor) serve(response http.ResponseWriter, request *http.Request, name string) bool {
	contentType, shrinks := compressedTypes[path.Ext(name)]
	if !shrinks {
		return false
	}
	response.Header().Set("Vary", "Accept-Encoding")
	if !takesGzip(request) || request.Header.Get("Range") != "" {
		return false
	}
	info, err := fs.Stat(c.root, name)
	if err != nil || info.Size() < smallestCompressed || info.Size() > largestCompressed {
		return false
	}
	content, err := c.content(name, info)
	if err != nil {
		return false
	}
	response.Header().Set("Content-Type", contentType)
	response.Header().Set("Content-Encoding", "gzip")
	response.Header().Set("Content-Length", strconv.Itoa(len(content)))
	http.ServeContent(response, request, name, info.ModTime(), bytes.NewReader(content))
	return true
}

func (c *compressor) content(name string, info fs.FileInfo) ([]byte, error) {
	c.mutex.Lock()
	file, found := c.files[name]
	if !found || file.size != info.Size() || !file.modified.Equal(info.ModTime()) {
		file = compressed{size: info.Size(), modified: info.ModTime(), content: sync.OnceValues(func() ([]byte, error) {
			return compress(c.root, name)
		})}
		c.files[name] = file
	}
	c.mutex.Unlock()
	return file.content()
}

func compress(root fs.FS, name string) ([]byte, error) {
	file, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	var content bytes.Buffer
	writer, err := gzip.NewWriterLevel(&content, gzip.BestCompression)
	if err != nil {
		return nil, err
	}
	if _, err := io.Copy(writer, file); err != nil {
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	return bytes.Clone(content.Bytes()), nil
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
