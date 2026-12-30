package httpx

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
)

type refusing struct{ probe }

func (refusing) Register(api huma.API, _ chi.Router) {
	huma.Register(api, core.Operation("refuse", http.MethodGet, "/refuse", "test", "Refuse", http.StatusOK),
		func(context.Context, *core.Empty) (*core.Output[string], error) {
			return nil, huma.Error422UnprocessableEntity("the text is blank",
				&huma.ErrorDetail{Location: "body.text", Message: "expected text that is not blank"},
				&huma.ErrorDetail{Location: "body.other", Message: "something that nobody translated"})
		})
}

func TestAProblemIsToldInTheLanguageOfTheReader(t *testing.T) {
	t.Parallel()
	handler, _ := NewRouter(Options{
		Version:      "test",
		Logger:       slog.New(slog.DiscardHandler),
		Resolver:     identity.Fixed{Caller: identity.Caller{Login: "me@example.com"}},
		Policy:       identity.Policy{Logins: []string{"me@example.com"}},
		AllowedHosts: []string{"hub"},
		Modules:      []core.Module{refusing{}},
	})
	english := [2]string{"The text is blank", "expected text that is not blank"}
	for wanted, want := range map[string][2]string{
		"": english, "en": english, "ru": english,
		"mn": {"Текст хоосон байна", "хоосон биш текст байх ёстой"},
	} {
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/refuse", nil)
		request.Host = "hub"
		request.Header.Set("Accept-Language", wanted)
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		var problem huma.ErrorModel
		if err := json.Unmarshal(recorder.Body.Bytes(), &problem); err != nil {
			t.Fatal(err)
		}
		if got := [2]string{problem.Detail, problem.Errors[0].Message}; got != want {
			t.Errorf("%q reads %q, want %q", wanted, got, want)
		}
		if other := problem.Errors[1].Message; other != "something that nobody translated" {
			t.Errorf("%q reads %q", wanted, other)
		}
	}
}

func TestAnAccountThatMayNotUseTheHubReadsItInItsLanguage(t *testing.T) {
	t.Parallel()
	handler, _ := NewRouter(Options{
		Version:      "test",
		Logger:       slog.New(slog.DiscardHandler),
		Resolver:     identity.Fixed{Caller: identity.Caller{Login: "other@example.com"}},
		Policy:       identity.Policy{Logins: []string{"me@example.com"}},
		AllowedHosts: []string{"hub"},
	})
	for wanted, want := range map[string]string{
		"":   "This device is logged in to Tailscale as other@example.com, and the hub does not allow this login.",
		"mn": "Энэ төхөөрөмж Tailscale-д other@example.com бүртгэлээр нэвтэрсэн бөгөөд хаб энэ бүртгэлийг зөвшөөрдөггүй.",
	} {
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/refuse", nil)
		request.Host = "hub"
		request.Header.Set("Accept-Language", wanted)
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		var problem huma.ErrorModel
		if err := json.Unmarshal(recorder.Body.Bytes(), &problem); err != nil || problem.Detail != want || recorder.Code != http.StatusForbidden {
			t.Errorf("%q reads %d %q, want %q, error %v", wanted, recorder.Code, problem.Detail, want, err)
		}
	}
}
