package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestHandler(t *testing.T) {
	handler := Handler(fstest.MapFS{
		"index.html":              {Data: []byte("home")},
		"settings.html":           {Data: []byte("settings")},
		"_expo/static/js/main.js": {Data: []byte("script")},
	})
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
	Handler(fstest.MapFS{"index.html": {Data: []byte("home")}}).ServeHTTP(recorder, request)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
}
