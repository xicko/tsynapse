package web

import (
	"crypto/rand"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"testing/synctest"
	"time"
)

func TestHandler(t *testing.T) {
	handler := Handler(fstest.MapFS{
		"index.html":              {Data: []byte("home")},
		"settings.html":           {Data: []byte("settings")},
		"_expo/static/js/main.js": {Data: []byte("script")},
	}, nil)
	cases := map[string]struct {
		body  string
		cache string
	}{
		"/":                        {"home", "no-cache"},
		"/settings":                {"settings", "no-cache"},
		"/devices/n1":              {"home", "no-cache"},
		"/_expo/static/js/main.js": {"script", "immutable"},
	}
	for path, want := range cases {
		t.Run(path, func(t *testing.T) {
			request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
			request.URL.Path = path
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, request)
			if recorder.Code != http.StatusOK || recorder.Body.String() != want.body {
				t.Fatalf("%d %q, want %q", recorder.Code, recorder.Body, want.body)
			}
			if cache := recorder.Header().Get("Cache-Control"); !strings.Contains(cache, want.cache) {
				t.Fatalf("Cache-Control = %q, want %q", cache, want.cache)
			}
		})
	}
}

func TestHandlerRefusesToLeaveItsFolder(t *testing.T) {
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
	request.URL.Path = "/../../etc/passwd"
	recorder := httptest.NewRecorder()
	Handler(fstest.MapFS{"index.html": {Data: []byte("home")}}, nil).ServeHTTP(recorder, request)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
}

type visit struct {
	net.Conn

	head http.Header
}

func (v *visit) Header() http.Header { return v.head }

func (*visit) WriteHeader(int) {}

func fetchThrough(t *testing.T, connection net.Conn, content []byte) {
	t.Helper()
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/assets/large.bin", nil)
	Handler(fstest.MapFS{"assets/large.bin": {Data: content}}, nil).ServeHTTP(&visit{Conn: connection, head: http.Header{}}, request)
	_ = connection.Close()
}

func TestADeviceThatStopsReadingIsLeft(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		here, there := net.Pipe()
		defer func() { _ = there.Close() }()
		began := time.Now()
		fetchThrough(t, here, make([]byte, 1<<20))
		if waited := time.Since(began); waited != patience {
			t.Fatalf("the file stayed open for %s, want %s", waited, patience)
		}
	})
}

func TestASlowDeviceGetsTheWholeFile(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		here, there := net.Pipe()
		content := make([]byte, 256<<10)
		_, _ = rand.Read(content)
		go fetchThrough(t, here, content)
		var got strings.Builder
		for err := error(nil); err == nil; {
			<-time.After(patience - time.Second)
			_, err = io.CopyN(&got, there, 32<<10)
		}
		if got.String() != string(content) {
			t.Fatalf("%d bytes arrived, want %d", got.Len(), len(content))
		}
	})
}
