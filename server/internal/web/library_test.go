package web

import (
	"compress/gzip"
	"errors"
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
	first := get(t, handler, "/"+script, map[string]string{"Accept-Encoding": "gzip"})
	again := get(t, handler, "/"+script, map[string]string{"Accept-Encoding": "gzip", "If-None-Match": first.Header.Get("ETag")})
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

type failingFS struct {
	fstest.MapFS
	failing atomic.Bool
}

func (f *failingFS) Open(name string) (fs.File, error) {
	if f.failing.Load() {
		return nil, errors.New("too many open files")
	}
	return f.MapFS.Open(name)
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

func TestAFileThatCouldNotBeReadIsTriedAgain(t *testing.T) {
	root := &failingFS{MapFS: fstest.MapFS{"index.html": {Data: []byte("home")}}}
	handler := Handler(root)
	root.failing.Store(true)
	if failed := get(t, handler, "/", nil); failed.StatusCode != http.StatusInternalServerError || failed.Header.Get("Cache-Control") != "no-store" {
		t.Errorf("a file that cannot be read gives %d %v", failed.StatusCode, failed.Header)
	}
	root.failing.Store(false)
	if again := get(t, handler, "/", nil); again.StatusCode != http.StatusOK {
		t.Errorf("afterwards it gives %d", again.StatusCode)
	}
}

func TestAnOlderVersionReplacesANewerOneInABrowser(t *testing.T) {
	for name, page := range map[string]string{"short": "page", "compressed": longText} {
		newer := Handler(fstest.MapFS{"index.html": {Data: []byte(page + " two"), ModTime: time.Unix(2000, 0)}})
		older := Handler(fstest.MapFS{"index.html": {Data: []byte(page + " one"), ModTime: time.Unix(1000, 0)}})
		kept := get(t, newer, "/", map[string]string{"Accept-Encoding": "gzip"}).Header
		if kept.Get("ETag") == "" || kept.Get("Last-Modified") != "" {
			t.Fatalf("%s: a browser would keep %v", name, kept)
		}
		asked := map[string]string{"Accept-Encoding": "gzip", "If-None-Match": kept.Get("ETag")}
		if again := get(t, newer, "/", asked); again.StatusCode != http.StatusNotModified {
			t.Errorf("%s: the same version gives %d", name, again.StatusCode)
		}
		if back := get(t, older, "/", asked); back.StatusCode != http.StatusOK {
			t.Errorf("%s: the older version gives %d", name, back.StatusCode)
		}
	}
}

func TestAMissingFileIsNotStored(t *testing.T) {
	handler := Handler(fstest.MapFS{"index.html": {Data: []byte("home")}, "assets/font.ttf": {Data: []byte("font")}})
	for _, path := range []string{"/" + script, "/assets/gone.ttf"} {
		missing := get(t, handler, path, nil)
		if missing.StatusCode != http.StatusNotFound || missing.Header.Get("Cache-Control") != "no-store" {
			t.Errorf("%s: %d %v", path, missing.StatusCode, missing.Header)
		}
	}
	if kept := get(t, handler, "/assets/font.ttf", nil).Header.Get("Cache-Control"); !strings.Contains(kept, "immutable") {
		t.Errorf("a font is kept with %q", kept)
	}
}
