package web

import (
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

func textOf(t *testing.T, response *http.Response) string {
	t.Helper()
	content, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func builtFiles() fstest.MapFS {
	return fstest.MapFS{
		"index.html":       {Data: []byte("the page")},
		"index.html.br":    {Data: []byte("page in br")},
		"index.html.gz":    {Data: []byte("page in gzip")},
		"settings.html":    {Data: []byte("the settings")},
		"settings.html.gz": {Data: []byte("settings in gzip")},
		script:             {Data: []byte("the script")},
		script + ".br":     {Data: []byte("script in br")},
		script + ".gz":     {Data: []byte("script in gzip")},
		"photo.png":        {Data: []byte("a photo")},
		"photo.png.gz":     {Data: []byte("photo in gzip")},
	}
}

func TestSendsWhatTheBuildHasPacked(t *testing.T) {
	handler := Handler(builtFiles(), nil)
	for name, request := range map[string]struct {
		path, accepts, coding, want, contentType string
	}{
		"https":            {"/" + script, "gzip, deflate, br, zstd", "br", "script in br", "text/javascript; charset=utf-8"},
		"http":             {"/" + script, "gzip, deflate", "gzip", "script in gzip", "text/javascript; charset=utf-8"},
		"the page":         {"/", "gzip, deflate, br", "br", "page in br", "text/html; charset=utf-8"},
		"any address":      {"/devices/n1", "gzip", "gzip", "page in gzip", "text/html; charset=utf-8"},
		"only gzip exists": {"/settings", "br, gzip;q=0.8", "gzip", "settings in gzip", "text/html; charset=utf-8"},
		"gzip refused":     {"/settings", "gzip;q=0, br", "", "the settings", "text/html; charset=utf-8"},
		"nothing accepted": {"/" + script, "", "", "the script", "text/javascript; charset=utf-8"},
	} {
		response := get(t, handler, request.path, map[string]string{"Accept-Encoding": request.accepts})
		header := response.Header
		if content := textOf(t, response); response.StatusCode != http.StatusOK || content != request.want || header.Get("Content-Length") != strconv.Itoa(len(content)) {
			t.Errorf("%s: %d %q %v", name, response.StatusCode, content, header)
		}
		if header.Get("Content-Encoding") != request.coding || header.Get("Content-Type") != request.contentType || header.Get("Vary") != "Accept-Encoding" {
			t.Errorf("%s: %v", name, header)
		}
	}
	photo := get(t, handler, "/photo.png", map[string]string{"Accept-Encoding": "gzip"})
	if content := textOf(t, photo); content != "a photo" || photo.Header.Get("Content-Encoding") != "" || photo.Header.Get("Vary") != "" {
		t.Errorf("a picture: %q %v", content, photo.Header)
	}
}

func TestABrokenOffFileGoesOnWhereItStopped(t *testing.T) {
	handler := Handler(builtFiles(), nil)
	first := get(t, handler, "/"+script, map[string]string{"Accept-Encoding": "gzip"})
	rest := get(t, handler, "/"+script, map[string]string{"Accept-Encoding": "gzip", "Range": "bytes=7-", "If-Range": first.Header.Get("ETag")})
	if content := textOf(t, rest); rest.StatusCode != http.StatusPartialContent || content != "in gzip" || rest.Header.Get("Content-Encoding") != "gzip" || rest.Header.Get("Content-Length") != "7" {
		t.Errorf("the rest: %d %q %v", rest.StatusCode, content, rest.Header)
	}
	other := get(t, handler, "/"+script, map[string]string{"Accept-Encoding": "br", "Range": "bytes=7-", "If-Range": first.Header.Get("ETag")})
	if content := textOf(t, other); other.StatusCode != http.StatusOK || content != "script in br" {
		t.Errorf("in another coding: %d %q", other.StatusCode, content)
	}
	again := get(t, handler, "/"+script, map[string]string{"Accept-Encoding": "gzip", "If-None-Match": first.Header.Get("ETag")})
	if again.StatusCode != http.StatusNotModified || again.Header.Get("Content-Encoding") != "" {
		t.Errorf("again: %d %v", again.StatusCode, again.Header)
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

func TestAFileIsReadOnceForItsHashUntilItChanges(t *testing.T) {
	root := &countedFS{MapFS: fstest.MapFS{script: {Data: []byte("one")}}}
	handler := Handler(root, nil)
	var readers sync.WaitGroup
	for range 20 {
		readers.Go(func() { get(t, handler, "/"+script, nil) })
	}
	readers.Wait()
	if opened := root.opened.Load(); opened != 21 {
		t.Fatalf("opened the file %d times", opened)
	}
	before := get(t, handler, "/"+script, nil).Header.Get("ETag")
	root.MapFS[script] = &fstest.MapFile{Data: []byte("two"), ModTime: time.Unix(1, 0)}
	if after := get(t, handler, "/"+script, map[string]string{"If-None-Match": before}); after.StatusCode != http.StatusOK || textOf(t, after) != "two" {
		t.Fatal("sent the old file after a change")
	}
}

func TestAFileThatCouldNotBeReadIsTriedAgain(t *testing.T) {
	root := &failingFS{MapFS: fstest.MapFS{"index.html": {Data: []byte("home")}}}
	handler := Handler(root, nil)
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
	for name, asked := range map[string]map[string]string{"plain": {}, "packed": {"Accept-Encoding": "gzip"}} {
		release := func(text string, built time.Time) http.Handler {
			return Handler(fstest.MapFS{"index.html": {Data: []byte(text), ModTime: built}, "index.html.gz": {Data: []byte(text), ModTime: built}}, nil)
		}
		newer, older := release("two", time.Unix(2000, 0)), release("one", time.Unix(1000, 0))
		kept := get(t, newer, "/", asked).Header
		if kept.Get("ETag") == "" || kept.Get("Last-Modified") != "" {
			t.Fatalf("%s: a browser would keep %v", name, kept)
		}
		asked["If-None-Match"] = kept.Get("ETag")
		if again := get(t, newer, "/", asked); again.StatusCode != http.StatusNotModified {
			t.Errorf("%s: the same version gives %d", name, again.StatusCode)
		}
		if back := get(t, older, "/", asked); back.StatusCode != http.StatusOK {
			t.Errorf("%s: the older version gives %d", name, back.StatusCode)
		}
	}
}

func TestAMissingFileIsNotStored(t *testing.T) {
	handler := Handler(fstest.MapFS{"index.html": {Data: []byte("home")}, "assets/font.ttf": {Data: []byte("font")}}, nil)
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
