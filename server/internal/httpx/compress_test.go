package httpx

import (
	"compress/gzip"
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
)

var longText = strings.Repeat("the tests pass now ", 2_000)

type talkative struct{ probe }

func (talkative) Register(api huma.API, _ chi.Router) {
	huma.Register(api, core.Operation("talk", http.MethodGet, "/talk", "test", "Talk", http.StatusOK),
		func(context.Context, *core.Empty) (*core.Output[string], error) {
			return &core.Output[string]{Body: longText}, nil
		})
}

func TestAnswersAreCompressedForWhoeverCanReadIt(t *testing.T) {
	handler, _ := NewRouter(Options{
		Version:      "test",
		Logger:       slog.New(slog.DiscardHandler),
		Resolver:     identity.Fixed{Caller: identity.Caller{Login: "me@example.com"}},
		Policy:       identity.Policy{Logins: []string{"me@example.com"}},
		AllowedHosts: []string{"hub"},
		Modules:      []core.Module{talkative{}},
	})
	ask := func(encoding string) *httptest.ResponseRecorder {
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/talk", nil)
		request.Host = "hub"
		request.Header.Set("Accept-Encoding", encoding)
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		return recorder
	}
	packed := ask("gzip")
	if packed.Header().Get("Content-Encoding") != "gzip" || packed.Body.Len() > len(longText)/10 {
		t.Fatalf("%d bytes with the encoding %q", packed.Body.Len(), packed.Header().Get("Content-Encoding"))
	}
	reader, err := gzip.NewReader(packed.Body)
	if err != nil {
		t.Fatal(err)
	}
	text, err := io.ReadAll(reader)
	if err != nil || !strings.Contains(string(text), longText) {
		t.Fatalf("the answer changed on the way: %v", err)
	}
	if plain := ask(""); plain.Header().Get("Content-Encoding") != "" || !strings.Contains(plain.Body.String(), longText) {
		t.Fatalf("a caller without gzip got the encoding %q", plain.Header().Get("Content-Encoding"))
	}
}
