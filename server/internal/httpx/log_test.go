package httpx

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
)

func loggedFor(t *testing.T, resolver identity.Resolver, request *http.Request, ready int) []map[string]any {
	t.Helper()
	var logs bytes.Buffer
	handler, _ := NewRouter(Options{
		Version:      "test",
		Logger:       slog.New(slog.NewJSONHandler(&logs, nil)),
		Resolver:     resolver,
		Policy:       identity.Policy{Logins: []string{"me@example.com"}},
		AllowedHosts: []string{"hub"},
		Modules:      []core.Module{probe{}},
		Health: func(router chi.Router) {
			router.Get(readinessPath, func(response http.ResponseWriter, _ *http.Request) { response.WriteHeader(ready) })
		},
	})
	request.Host = "hub"
	handler.ServeHTTP(httptest.NewRecorder(), request)
	var lines []map[string]any
	for line := range strings.Lines(logs.String()) {
		var fields map[string]any
		if err := json.Unmarshal([]byte(line), &fields); err != nil {
			t.Fatal(err)
		}
		lines = append(lines, fields)
	}
	return lines
}

func TestTheLogNamesWhoCalled(t *testing.T) {
	phone := identity.Caller{Login: "me@example.com", DeviceID: "nPHONE", DeviceName: "phone.example.ts.net"}
	stranger := phone
	stranger.Login = "you@example.com"
	for name, test := range map[string]struct {
		resolver identity.Resolver
		status   float64
		device   any
		address  any
	}{
		"a known device":   {identity.Fixed{Caller: phone}, http.StatusOK, "nPHONE", nil},
		"a refused device": {identity.Fixed{Caller: stranger}, http.StatusForbidden, "nPHONE", nil},
		"nobody known":     {unknownPeer{}, http.StatusUnauthorized, nil, "192.0.2.1"},
	} {
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/probe", nil)
		request.Header.Set("User-Agent", strings.Repeat("a", 100))
		lines := loggedFor(t, test.resolver, request, http.StatusNoContent)
		if len(lines) != 1 {
			t.Fatalf("%s: %d lines", name, len(lines))
		}
		line := lines[0]
		if line["status"] != test.status || line["device"] != test.device || line["address"] != test.address {
			t.Errorf("%s: logged %v", name, line)
		}
		if line["path"] != "/api/v1/probe" || len(line["app"].(string)) != longestAppName {
			t.Errorf("%s: logged %v", name, line)
		}
	}
}

type slowComputer struct {
	probe
	asked chan struct{}
}

func (s slowComputer) Register(api huma.API, _ chi.Router) {
	huma.Register(api, core.Operation("ask", http.MethodGet, "/ask", "test", "Ask", http.StatusOK),
		func(ctx context.Context, _ *core.Empty) (*core.Empty, error) {
			close(s.asked)
			<-ctx.Done()
			return nil, core.NodeError(ctx.Err())
		})
}

func TestWhoeverLeavesBeforeTheAnswerMakesNoServerError(t *testing.T) {
	computer := slowComputer{asked: make(chan struct{})}
	lines, logs := io.Pipe()
	handler, _ := NewRouter(Options{
		Version:      "test",
		Logger:       slog.New(slog.NewJSONHandler(logs, nil)),
		Resolver:     identity.Fixed{Caller: identity.Caller{Login: "me@example.com"}},
		Policy:       identity.Policy{Logins: []string{"me@example.com"}},
		AllowedHosts: []string{"127.0.0.1"},
		Modules:      []core.Module{computer},
	})
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	t.Cleanup(func() { _ = lines.Close() })
	ctx, leave := context.WithCancel(t.Context())
	go func() {
		<-computer.asked
		leave()
	}()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+BasePath+"/ask", nil)
	if err != nil {
		t.Fatal(err)
	}
	if response, err := server.Client().Do(request); err == nil {
		_ = response.Body.Close()
		t.Fatal("the asker did not leave")
	}
	var line map[string]any
	if err := json.NewDecoder(lines).Decode(&line); err != nil {
		t.Fatal(err)
	}
	if line["msg"] != "request" || line["status"] != float64(statusOfALeaver) {
		t.Errorf("logged %v", line)
	}
}

func TestOnlyAFailedHealthCheckIsLogged(t *testing.T) {
	for status, want := range map[int]int{http.StatusNoContent: 0, http.StatusServiceUnavailable: 1} {
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, readinessPath, nil)
		if lines := loggedFor(t, unknownPeer{}, request, status); len(lines) != want {
			t.Errorf("a health check with %d made %d lines, want %d", status, len(lines), want)
		}
	}
}

func TestTheLogNeverSaysWhichPartOfTheMapWasShown(t *testing.T) {
	for status, want := range map[int]int{http.StatusOK: 0, http.StatusBadGateway: 1} {
		var logs bytes.Buffer
		handler := logRequests(slog.New(slog.NewJSONHandler(&logs, nil)))(http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) { response.WriteHeader(status) }))
		handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, mapTiles+"planet/14/8800/5374.pbf", nil))
		if strings.Count(logs.String(), "\n") != want || strings.Contains(logs.String(), "8800") {
			t.Errorf("a tile with %d is logged as %s", status, logs.String())
		}
	}
}

func TestASlowRequestIsAWarningAndATransferIsNot(t *testing.T) {
	for name, test := range map[string]struct {
		took  time.Duration
		bytes int
		want  string
	}{
		"quick":    {time.Second, 10, "INFO"},
		"slow":     {3 * time.Second, 10, "WARN"},
		"transfer": {3 * time.Second, largeTransfer + 1, "INFO"},
	} {
		synctest.Test(t, func(t *testing.T) {
			var logs bytes.Buffer
			handler := logRequests(slog.New(slog.NewJSONHandler(&logs, nil)))(http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
				<-time.After(test.took)
				_, _ = response.Write(make([]byte, test.bytes))
			}))
			handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil))
			if !strings.Contains(logs.String(), `"level":"`+test.want+`"`) {
				t.Errorf("%s: logged %s", name, logs.String())
			}
		})
	}
}
