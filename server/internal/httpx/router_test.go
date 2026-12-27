package httpx

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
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

type failing struct{ probe }

func (failing) Register(api huma.API, _ chi.Router) {
	huma.Register(api, core.Operation("fail", http.MethodGet, "/fail", "test", "Fail", http.StatusOK),
		func(context.Context, *core.Empty) (*core.Output[string], error) {
			return nil, errors.New("open /private/secret-path: no space left")
		})
}

func TestUnexpectedErrorsAreLoggedAndConcealed(t *testing.T) {
	var logs bytes.Buffer
	handler, _ := NewRouter(Options{
		Version:      "test",
		Logger:       slog.New(slog.NewTextHandler(&logs, nil)),
		Resolver:     identity.Fixed{Caller: identity.Caller{Login: "me@example.com"}},
		Policy:       identity.Policy{Logins: []string{"me@example.com"}},
		AllowedHosts: []string{"hub"},
		Modules:      []core.Module{failing{}},
	})
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/fail", nil)
	request.Host = "hub"
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
	if strings.Contains(recorder.Body.String(), "secret-path") {
		t.Fatalf("the caller saw the cause: %s", recorder.Body)
	}
	if !strings.Contains(logs.String(), "secret-path") {
		t.Fatalf("the cause was not logged: %s", logs.String())
	}
}

type lostTailscale struct{}

func (lostTailscale) Resolve(context.Context, string) (identity.Caller, error) {
	return identity.Caller{}, errors.New("no answer from tailscale")
}

func TestOnlyACallerThatStillWaitsMakesAnError(t *testing.T) {
	gone, leave := context.WithCancel(t.Context())
	leave()
	for name, testCase := range map[string]struct {
		ctx    context.Context
		logged bool
		status string
	}{
		"waits": {t.Context(), true, "status=503"},
		"left":  {gone, false, "status=499"},
	} {
		t.Run(name, func(t *testing.T) {
			var logs bytes.Buffer
			handler, _ := NewRouter(Options{
				Version:      "test",
				Logger:       slog.New(slog.NewTextHandler(&logs, nil)),
				Resolver:     lostTailscale{},
				AllowedHosts: []string{"hub"},
				Modules:      []core.Module{probe{}},
			})
			request := httptest.NewRequestWithContext(testCase.ctx, http.MethodGet, "/api/v1/probe", nil)
			request.Host = "hub"
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, request)
			if recorder.Code != http.StatusServiceUnavailable {
				t.Fatalf("status = %d", recorder.Code)
			}
			if logged := strings.Contains(logs.String(), "level=ERROR"); logged != testCase.logged {
				t.Fatalf("logged an error = %v: %s", logged, logs.String())
			}
			if !strings.Contains(logs.String(), testCase.status) {
				t.Fatalf("logged %s, want %s", logs.String(), testCase.status)
			}
		})
	}
}

func TestTheDesktopAppCanResumeTransfers(t *testing.T) {
	handler, _ := NewRouter(Options{
		Version:        "test",
		Logger:         slog.New(slog.DiscardHandler),
		Resolver:       unknownPeer{},
		AllowedOrigins: []string{"tauri://localhost"},
		AllowedHosts:   []string{"hub"},
	})
	request := httptest.NewRequestWithContext(t.Context(), http.MethodOptions, "/api/v1/files/1/content", nil)
	request.Host = "hub"
	request.Header.Set("Origin", "tauri://localhost")
	request.Header.Set("Access-Control-Request-Method", http.MethodGet)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	for header, names := range map[string][]string{
		"Access-Control-Allow-Headers":  {"Range", "If-Range", "Upload-Offset"},
		"Access-Control-Expose-Headers": {"ETag", "Upload-Offset", "Upload-Status", "Content-Range"},
	} {
		listed := strings.Split(recorder.Header().Get(header), ", ")
		for _, name := range names {
			if !slices.Contains(listed, name) {
				t.Errorf("%s = %v, want %s", header, listed, name)
			}
		}
	}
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

func TestEveryKnownCallerIsNoted(t *testing.T) {
	var heard []string
	for _, login := range []string{"me@example.com", "other@example.com"} {
		handler, _ := NewRouter(Options{
			Version:      "test",
			Logger:       slog.New(slog.DiscardHandler),
			Resolver:     identity.Fixed{Caller: identity.Caller{Login: login, DeviceID: "phone of " + login}},
			Policy:       identity.Policy{Logins: []string{"me@example.com"}},
			AllowedHosts: []string{"hub"},
			Modules:      []core.Module{probe{}},
			Heard:        func(deviceID string) { heard = append(heard, deviceID) },
		})
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/probe", nil)
		request.Host = "hub"
		handler.ServeHTTP(httptest.NewRecorder(), request)
	}
	if want := []string{"phone of me@example.com"}; !slices.Equal(heard, want) {
		t.Fatalf("heard %q, want %q", heard, want)
	}
}
