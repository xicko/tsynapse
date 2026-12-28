package httpx

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
)

const keptForAWeek = "private, max-age=604800, immutable"

type picture struct {
	CacheControl string `header:"Cache-Control"`
	Body         string
}

type pictures struct{ failing }

func (p pictures) Register(api huma.API, router chi.Router) {
	p.failing.Register(api, router)
	p.probe.Register(api, router)
	huma.Register(api, core.Operation("picture", http.MethodGet, "/picture", "test", "Picture", http.StatusOK),
		func(context.Context, *core.Empty) (*picture, error) {
			return &picture{CacheControl: keptForAWeek}, nil
		})
}

func TestABrowserKeepsOnlyWhatItIsToldToKeep(t *testing.T) {
	handler, _ := NewRouter(Options{
		Version:      "test",
		Logger:       slog.New(slog.DiscardHandler),
		Resolver:     identity.Fixed{Caller: identity.Caller{Login: "me@example.com"}},
		Policy:       identity.Policy{Logins: []string{"me@example.com"}},
		AllowedHosts: []string{"hub"},
		Modules:      []core.Module{pictures{}},
	})
	for path, want := range map[string]string{
		"/probe":   "no-store",
		"/fail":    "no-store",
		"/nothing": "no-store",
		"/picture": keptForAWeek,
	} {
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, BasePath+path, nil)
		request.Host = "hub"
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		if kept := recorder.Header().Values("Cache-Control"); len(kept) != 1 || kept[0] != want {
			t.Errorf("%s: Cache-Control = %q, want %q", path, kept, want)
		}
	}
}
