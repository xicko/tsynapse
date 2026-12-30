package web

import (
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/identity"
)

func afterUpdate(t *testing.T) (handler http.Handler, old http.Header) {
	t.Helper()
	folder := t.TempDir()
	if _, err := Keep(folder, Release{"one", 1000}, pageOf("one")); err != nil {
		t.Fatal(err)
	}
	page := pageOf("two")
	delete(page, oldScript)
	before, err := Keep(folder, Release{"two", 2000}, page)
	if err != nil {
		t.Fatal(err)
	}
	return Handler(page, before), get(t, Handler(before, nil), "/", map[string]string{"Accept-Encoding": "gzip"}).Header
}

func visitOf(t *testing.T, handler http.Handler, device, path string, headers map[string]string) *http.Response {
	t.Helper()
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
	for name, value := range headers {
		request.Header.Set(name, value)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request.WithContext(identity.WithCaller(request.Context(), identity.Caller{DeviceID: device})))
	return recorder.Result()
}

func with(headers map[string]string, name, value string) map[string]string {
	more := maps.Clone(headers)
	more[name] = value
	return more
}

func TestTheOldPageBeginsOnceAfterAnUpdate(t *testing.T) {
	handler, old := afterUpdate(t)
	knows := map[string]string{"Accept-Encoding": "gzip", "If-None-Match": old.Get("ETag")}
	begun := visitOf(t, handler, "phone", "/devices/n1", knows)
	if begun.StatusCode != http.StatusNotModified || begun.Header.Get("ETag") != old.Get("ETag") || begun.Header.Get("Cache-Control") != askAgain {
		t.Errorf("the first visit: %d %v", begun.StatusCode, begun.Header)
	}
	if again := visitOf(t, handler, "phone", "/", knows); again.StatusCode != http.StatusOK || textOf(t, again) != "two in gzip" {
		t.Errorf("the second visit still begins with the old page: %d", again.StatusCode)
	}
	if other := visitOf(t, handler, "laptop", "/", with(knows, "If-None-Match", `W/"x", `+old.Get("ETag"))); other.StatusCode != http.StatusNotModified {
		t.Errorf("another device: %d", other.StatusCode)
	}
}

func TestOnlyAVisitWithTheOldPageBeginsWithIt(t *testing.T) {
	handler, old := afterUpdate(t)
	knows := map[string]string{"Accept-Encoding": "gzip", "If-None-Match": old.Get("ETag")}
	for name, headers := range map[string]map[string]string{
		"a page that is loaded again":  with(knows, "Cache-Control", "max-age=0"),
		"a page that is loaded anew":   with(knows, "Pragma", "no-cache"),
		"a browser without a page":     {"Accept-Encoding": "gzip"},
		"a browser with an older page": with(knows, "If-None-Match", `"older"`),
	} {
		if got := visitOf(t, handler, "phone", "/", headers); got.StatusCode != http.StatusOK || textOf(t, got) != "two in gzip" {
			t.Errorf("%s: %d", name, got.StatusCode)
		}
	}
	if stranger := get(t, handler, "/", knows); stranger.StatusCode != http.StatusOK {
		t.Errorf("a visit without a device: %d", stranger.StatusCode)
	}
	if first := visitOf(t, handler, "phone", "/", knows); first.StatusCode != http.StatusNotModified {
		t.Errorf("none of them was the first visit, but it gives %d", first.StatusCode)
	}
}

func TestTheScriptsOfTheOldPageStay(t *testing.T) {
	handler, _ := afterUpdate(t)
	script := get(t, handler, "/"+oldScript, nil)
	if text := textOf(t, script); script.StatusCode != http.StatusOK || text != "script of one" || !strings.Contains(script.Header.Get("Cache-Control"), "immutable") {
		t.Errorf("%d %q %v", script.StatusCode, text, script.Header)
	}
	part := get(t, handler, "/"+oldScript, map[string]string{"Range": "bytes=10-"})
	if text := textOf(t, part); part.StatusCode != http.StatusPartialContent || text != "one" {
		t.Errorf("the rest: %d %q", part.StatusCode, text)
	}
	if gone := get(t, handler, "/_expo/static/js/older.js", nil); gone.StatusCode != http.StatusNotFound {
		t.Errorf("a script of no version: %d", gone.StatusCode)
	}
}
