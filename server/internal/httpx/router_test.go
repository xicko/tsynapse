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

type probe struct{}

func (probe) Register(api huma.API, _ chi.Router) {
	huma.Register(api, core.Operation("probe", http.MethodGet, "/probe", "test", "Probe", http.StatusOK),
		func(ctx context.Context, _ *core.Empty) (*core.Output[string], error) {
			caller, _ := identity.FromContext(ctx)
			return &core.Output[string]{Body: caller.Login}, nil
		})
}

func (probe) Run(context.Context) error { return nil }

type unknownPeer struct{}

func (unknownPeer) Resolve(context.Context, string) (identity.Caller, error) {
	return identity.Caller{}, identity.ErrUnknownPeer
}

func TestGuards(t *testing.T) {
	me := identity.Fixed{Caller: identity.Caller{Login: "me@example.com"}}
	stranger := identity.Fixed{Caller: identity.Caller{Login: "you@example.com"}}
	cases := map[string]struct {
		resolver identity.Resolver
		method   string
		path     string
		headers  map[string]string
		host     string
		want     int
	}{
		"an allowed caller":    {resolver: me, want: http.StatusOK},
		"a stranger":           {resolver: stranger, want: http.StatusForbidden},
		"an unknown peer":      {resolver: unknownPeer{}, want: http.StatusUnauthorized},
		"a rebound host":       {resolver: me, host: "evil.example", want: http.StatusMisdirectedRequest},
		"the hub's own origin": {resolver: me, headers: map[string]string{"Origin": "http://hub:7420"}, want: http.StatusOK},
		"an allowed origin":    {resolver: me, headers: map[string]string{"Origin": "tauri://localhost"}, want: http.StatusOK},
		"another origin":       {resolver: me, headers: map[string]string{"Origin": "http://evil.example"}, want: http.StatusForbidden},
		"a null origin":        {resolver: me, headers: map[string]string{"Origin": "null"}, want: http.StatusForbidden},
		"a forged forwarding header": {
			resolver: unknownPeer{}, headers: map[string]string{"X-Forwarded-For": "127.0.0.1"}, want: http.StatusUnauthorized,
		},
		"a preflight": {
			resolver: unknownPeer{},
			method:   http.MethodOptions,
			headers:  map[string]string{"Origin": "tauri://localhost", "Access-Control-Request-Method": "POST"},
			want:     http.StatusNoContent,
		},
		"a missing route":     {resolver: me, path: "/api/v1/nothing", want: http.StatusNotFound},
		"an unknown argument": {resolver: me, path: "/api/v1/probe?x=1", want: http.StatusUnprocessableEntity},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			handler, _ := NewRouter(Options{
				Version:        "test",
				Logger:         slog.New(slog.DiscardHandler),
				Resolver:       testCase.resolver,
				Policy:         identity.Policy{Logins: []string{"me@example.com"}},
				AllowedOrigins: []string{"tauri://localhost"},
				AllowedHosts:   []string{"hub"},
				Modules:        []core.Module{probe{}},
			})
			method, path, host := testCase.method, testCase.path, testCase.host
			if method == "" {
				method = http.MethodGet
			}
			if path == "" {
				path = "/api/v1/probe"
			}
			if host == "" {
				host = "hub:7420"
			}
			request := httptest.NewRequestWithContext(t.Context(), method, path, nil)
			request.Host = host
			for key, value := range testCase.headers {
				request.Header.Set(key, value)
			}
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, request)
			if recorder.Code != testCase.want {
				t.Fatalf("status = %d, want %d: %s", recorder.Code, testCase.want, recorder.Body)
			}
		})
	}
}
