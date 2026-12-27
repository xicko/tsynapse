package notifications

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const listingPage = `<!doctype html><html><head><title>Chat &amp; more</title>
<script nonce="a">var data = "<b>not this</b>";</script><script type="application/ld+json"></script></head><body>
<script type="application/ld+json" nonce="b">{"@context":"https://schema.org","@type":"SoftwareApplication",
"name":"Chat \u0026 more","url":"https://play.example.com/chat?id\u003dcom.example.chat","image":"https://icons.example.com/chat",
"author":{"@type":"Person","name":"Sample \u0026 Sons","url":"https://sample.example.com"},"applicationCategory":"SOCIAL"}</script>
<p>Text</p></body></html>`

func servePlayStore(t *testing.T, handler http.HandlerFunc) playStore {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	store := newPlayStore()
	store.address = server.URL
	return store
}

func TestPlayStoreReadsAListing(t *testing.T) {
	t.Parallel()
	store := servePlayStore(t, func(response http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/store/apps/details" || request.URL.Query().Get("id") != "com.example.chat" {
			response.WriteHeader(http.StatusBadRequest)
			return
		}
		_, _ = response.Write([]byte(listingPage))
	})
	details, err := store.Find(t.Context(), "com.example.chat")
	if want := (appDetails{Name: "Chat & more", IconURL: "https://icons.example.com/chat", Category: "SOCIAL", Publisher: "Sample & Sons"}); err != nil || details != want {
		t.Fatalf("Find() = %+v, %v, want %+v", details, err, want)
	}
}

func TestPlayStoreFailures(t *testing.T) {
	t.Parallel()
	listing := func(document string) http.HandlerFunc {
		return func(response http.ResponseWriter, _ *http.Request) {
			_, _ = response.Write([]byte(`<script type="application/ld+json">` + document + `</script>`))
		}
	}
	status := func(code int) http.HandlerFunc {
		return func(response http.ResponseWriter, _ *http.Request) { response.WriteHeader(code) }
	}
	for name, test := range map[string]struct {
		handler http.HandlerFunc
		missing bool
	}{
		"not listed":   {status(http.StatusNotFound), true},
		"rate limited": {status(http.StatusTooManyRequests), false},
		"broken":       {status(http.StatusInternalServerError), false},
		"redirected": {func(response http.ResponseWriter, request *http.Request) {
			if request.URL.Path == "/consent" {
				_, _ = response.Write([]byte(listingPage))
				return
			}
			http.Redirect(response, request, "/consent", http.StatusFound)
		}, false},
		"no listing":  {func(response http.ResponseWriter, _ *http.Request) { _, _ = response.Write([]byte("<p>Sign in</p>")) }, false},
		"not json":    {listing(`{"name":`), false},
		"no name":     {listing(`{"image":"https://icons.example.com/chat"}`), false},
		"no icon":     {listing(`{"name":"Chat"}`), false},
		"unsafe icon": {listing(`{"name":"Chat","image":"javascript:alert(1)"}`), false},
		"cut off":     {func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) }, false},
		"endless page": {func(response http.ResponseWriter, _ *http.Request) {
			_, _ = response.Write([]byte(strings.Repeat("<p>", listingSizeLimit/3+100)))
		}, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			details, err := servePlayStore(t, test.handler).Find(t.Context(), "com.example.chat")
			if err == nil || errors.Is(err, errAppNotFound) != test.missing || details != (appDetails{}) {
				t.Fatalf("Find() = %+v, %v", details, err)
			}
		})
	}
}

func TestPlayStoreStopsWaiting(t *testing.T) {
	t.Parallel()
	if timeout := newPlayStore().client.Timeout; timeout <= 0 || timeout > time.Minute {
		t.Fatalf("a lookup may take %s", timeout)
	}
	store := servePlayStore(t, func(_ http.ResponseWriter, request *http.Request) { <-request.Context().Done() })
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	if _, err := store.Find(ctx, "com.example.chat"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Find() = %v", err)
	}
}
