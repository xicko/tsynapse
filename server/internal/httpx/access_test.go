package httpx

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
)

func TestAPhoneWithoutAccessIsRefusedEverywhere(t *testing.T) {
	t.Parallel()
	var heard, left []string
	end := func() {}
	routerFor := func(deviceID string) http.Handler {
		handler, _ := NewRouter(Options{
			Version:      "test",
			Logger:       slog.New(slog.DiscardHandler),
			Resolver:     identity.Fixed{Caller: identity.Caller{Login: "me@example.com", DeviceID: deviceID}},
			Policy:       identity.Policy{Logins: []string{"me@example.com"}},
			AllowedHosts: []string{"hub"},
			Modules:      []core.Module{probe{}},
			Events: http.HandlerFunc(func(_ http.ResponseWriter, request *http.Request) {
				end()
				<-request.Context().Done()
			}),
			Web:   http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) { _, _ = response.Write([]byte("the app")) }),
			Heard: func(deviceID string) { heard = append(heard, deviceID) },
			Enter: func(ctx context.Context, deviceID string) (visiting context.Context, leave func(), isOpen bool) {
				visiting, end = context.WithCancel(ctx)
				return visiting, func() { left = append(left, deviceID) }, deviceID != "lost"
			},
		})
		return handler
	}
	ask := func(deviceID, path string) *httptest.ResponseRecorder {
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
		request.Host = "hub"
		request.Header.Set("Accept-Language", "mn")
		recorder := httptest.NewRecorder()
		routerFor(deviceID).ServeHTTP(recorder, request)
		return recorder
	}
	for _, path := range []string{"/api/v1/probe", "/api/v1/events", "/api/v1/unknown", "/", "/index.html"} {
		refused := ask("lost", path)
		problem := decodeProblem(t, refused)
		if refused.Code != http.StatusForbidden || problem.Type != core.ProblemType(core.NoAccess) || strings.Contains(problem.Detail, "access") {
			t.Errorf("%s gave %d %+v", path, refused.Code, problem)
		}
	}
	if len(heard)+len(left) != 0 {
		t.Fatalf("a refused phone was noted: %q, %q", heard, left)
	}
	if ended := ask("kept", "/api/v1/events"); ended.Code != http.StatusOK {
		t.Fatalf("an open socket gave %d", ended.Code)
	}
	if want := []string{"kept"}; !slices.Equal(heard, want) || !slices.Equal(left, want) {
		t.Fatalf("heard %q, left %q", heard, left)
	}
}

func decodeProblem(t *testing.T, answered *httptest.ResponseRecorder) huma.ErrorModel {
	t.Helper()
	var problem huma.ErrorModel
	if err := json.Unmarshal(answered.Body.Bytes(), &problem); err != nil {
		t.Fatal(err)
	}
	return problem
}
