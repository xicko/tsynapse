package health

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

func TestRoutes(t *testing.T) {
	cases := map[string]struct {
		path  string
		check error
		want  int
	}{
		"alive while the database is down": {"/livez", errors.New("down"), http.StatusNoContent},
		"ready":                            {"/readyz", nil, http.StatusNoContent},
		"not ready":                        {"/readyz", errors.New("down"), http.StatusServiceUnavailable},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			router := chi.NewRouter()
			Routes(func(context.Context) error { return testCase.check }, slog.New(slog.DiscardHandler))(router)
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), http.MethodGet, testCase.path, nil))
			if recorder.Code != testCase.want {
				t.Fatalf("status = %d, want %d", recorder.Code, testCase.want)
			}
		})
	}
}
