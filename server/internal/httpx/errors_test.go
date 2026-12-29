package httpx

import (
	"context"
	"encoding/json"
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

type taking struct{ probe }

type takenInput struct {
	Limit int `query:"limit"`
	Body  struct {
		Name string `json:"name" maxLength:"5"`
	}
}

func (taking) Register(api huma.API, _ chi.Router) {
	huma.Register(api, core.Operation("take", http.MethodPost, "/take", "test", "Take", http.StatusOK),
		func(context.Context, *takenInput) (*core.Output[string], error) {
			return nil, core.Problem(http.StatusConflict, "taken", "it is taken")
		})
}

type hiding struct{ probe }

func (hiding) Register(api huma.API, _ chi.Router) {
	huma.Register(api, core.WithSecrets(core.Operation("hide", http.MethodPost, "/hide", "test", "Hide", http.StatusOK)),
		func(context.Context, *takenInput) (*core.Output[string], error) { return nil, nil })
}

func TestARefusalDoesNotRepeatASecret(t *testing.T) {
	t.Parallel()
	handler, _ := NewRouter(Options{
		Version:      "test",
		Logger:       slog.New(slog.DiscardHandler),
		Resolver:     identity.Fixed{Caller: identity.Caller{Login: "me@example.com"}},
		Policy:       identity.Policy{Logins: []string{"me@example.com"}},
		AllowedHosts: []string{"hub"},
		Modules:      []core.Module{hiding{}},
	})
	for _, body := range []string{`{"name":"made-up-secret"}`, `{"name":"a","later":"made-up-secret"}`, `{"name":"made-up-secret"`} {
		request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/hide", strings.NewReader(body))
		request.Host = "hub"
		request.Header.Set("Content-Type", "application/json")
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		if recorder.Code < http.StatusBadRequest || strings.Contains(recorder.Body.String(), "made-up-secret") {
			t.Errorf("%s is answered with %d %s", body, recorder.Code, recorder.Body)
		}
	}
}

func TestWhatTheHubDoesNotKnowHasACode(t *testing.T) {
	t.Parallel()
	handler, _ := NewRouter(Options{
		Version:      "test",
		Logger:       slog.New(slog.DiscardHandler),
		Resolver:     identity.Fixed{Caller: identity.Caller{Login: "me@example.com"}},
		Policy:       identity.Policy{Logins: []string{"me@example.com"}},
		AllowedHosts: []string{"hub"},
		Modules:      []core.Module{taking{}},
	})
	for name, test := range map[string]struct{ path, body, kind, words string }{
		"a route":            {"/later", `{}`, "urn:tsynapse:unknown-route", "no route for POST /api/v1/later"},
		"a property":         {"/take", `{"name":"a","later":true}`, "urn:tsynapse:unknown-property", "unexpected property"},
		"a parameter":        {"/take?later=1", `{"name":"a"}`, "urn:tsynapse:unknown-parameter", "unknown query parameter"},
		"another refusal":    {"/take", `{"name":"too long"}`, "", "expected length <= 5"},
		"a code of a module": {"/take", `{"name":"a"}`, "urn:tsynapse:taken", "It is taken"},
	} {
		request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1"+test.path, strings.NewReader(test.body))
		request.Host = "hub"
		request.Header.Set("Content-Type", "application/json")
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		var problem huma.ErrorModel
		if err := json.Unmarshal(recorder.Body.Bytes(), &problem); err != nil {
			t.Fatal(err)
		}
		if problem.Type != test.kind || !strings.Contains(recorder.Body.String(), test.words) {
			t.Errorf("%s is answered with %s, want %q and the words %q", name, recorder.Body, test.kind, test.words)
		}
	}
}
