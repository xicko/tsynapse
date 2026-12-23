package web

import (
	"compress/gzip"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"
)

const script = "_expo/static/js/main.js"

var longText = strings.Repeat("a long script ", 500)

func get(t *testing.T, handler http.Handler, path string, headers map[string]string) *http.Response {
	t.Helper()
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
	for name, value := range headers {
		request.Header.Set(name, value)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder.Result()
}

func unpacked(t *testing.T, response *http.Response) string {
	t.Helper()
	reader, err := gzip.NewReader(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	content, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func TestSendsTextCompressed(t *testing.T) {
	modified := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	handler := Handler(fstest.MapFS{
		"index.html":    {Data: []byte(longText), ModTime: modified},
		"settings.html": {Data: []byte(longText), ModTime: modified},
		script:          {Data: []byte(longText), ModTime: modified},
	})
	for path, contentType := range map[string]string{
		"/":           "text/html; charset=utf-8",
		"/settings":   "text/html; charset=utf-8",
		"/devices/n1": "text/html; charset=utf-8",
		"/" + script:  "text/javascript; charset=utf-8",
	} {
		response := get(t, handler, path, map[string]string{"Accept-Encoding": "br, gzip;q=0.8"})
		header := response.Header
		if response.StatusCode != http.StatusOK || header.Get("Content-Encoding") != "gzip" || header.Get("Vary") != "Accept-Encoding" || header.Get("Content-Type") != contentType {
			t.Fatalf("%s: %d %v", path, response.StatusCode, header)
		}
		if length, err := strconv.Atoi(header.Get("Content-Length")); err != nil || length >= len(longText)/10 {
			t.Fatalf("%s has %s bytes", path, header.Get("Content-Length"))
		}
		if unpacked(t, response) != longText {
			t.Fatalf("%s changed on the way", path)
		}
	}
	again := get(t, handler, "/"+script, map[string]string{"Accept-Encoding": "gzip", "If-Modified-Since": modified.Format(http.TimeFormat)})
	if again.StatusCode != http.StatusNotModified || again.Header.Get("Content-Encoding") != "" {
		t.Fatalf("again: %d %v", again.StatusCode, again.Header)
	}
}

func TestSendsTheRestAsItIs(t *testing.T) {
	handler := Handler(fstest.MapFS{
		"index.html": {Data: []byte("short")},
		script:       {Data: []byte(longText)},
		"photo.png":  {Data: []byte(longText)},
	})
	for name, request := range map[string]struct {
		path    string
		headers map[string]string
		want    string
	}{
		"nothing accepted": {"/" + script, nil, longText},
		"gzip refused":     {"/" + script, map[string]string{"Accept-Encoding": "gzip;q=0, br"}, longText},
		"another coding":   {"/" + script, map[string]string{"Accept-Encoding": "br"}, longText},
		"a part":           {"/" + script, map[string]string{"Accept-Encoding": "gzip", "Range": "bytes=2-5"}, longText[2:6]},
		"a short file":     {"/", map[string]string{"Accept-Encoding": "gzip"}, "short"},
		"a picture":        {"/photo.png", map[string]string{"Accept-Encoding": "gzip"}, longText},
	} {
		response := get(t, handler, request.path, request.headers)
		content, err := io.ReadAll(response.Body)
		if err != nil || string(content) != request.want || response.Header.Get("Content-Encoding") != "" {
			t.Errorf("%s: %d bytes, %v, %v", name, len(content), response.Header, err)
		}
	}
}

type countedFS struct {
	fstest.MapFS
	opened atomic.Int32
}

func (c *countedFS) Open(name string) (fs.File, error) {
	c.opened.Add(1)
	return c.MapFS.Open(name)
}

func TestCompressesAFileOnceUntilItChanges(t *testing.T) {
	root := &countedFS{MapFS: fstest.MapFS{script: {Data: []byte(longText)}}}
	handler := Handler(root)
	gzipped := map[string]string{"Accept-Encoding": "gzip"}
	var readers sync.WaitGroup
	for range 20 {
		readers.Go(func() { get(t, handler, "/"+script, gzipped) })
	}
	readers.Wait()
	if opened := root.opened.Load(); opened != 1 {
		t.Fatalf("read the file %d times", opened)
	}
	root.MapFS[script] = &fstest.MapFile{Data: []byte(longText + "new"), ModTime: time.Unix(1, 0)}
	if content := unpacked(t, get(t, handler, "/"+script, gzipped)); content != longText+"new" {
		t.Fatal("sent the old file after a change")
	}
}
