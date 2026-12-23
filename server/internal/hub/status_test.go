package hub

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
)

func TestTheStatusHasNoPrivateText(t *testing.T) {
	t.Parallel()
	running := New(config.Hub{Environment: config.Development, FilesDir: t.TempDir()}, databasetest.New(t), slog.New(slog.DiscardHandler))
	handler, _, err := running.Handler(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	ask := func(method, path, body string) string {
		request := httptest.NewRequestWithContext(t.Context(), method, "/api/v1"+path, strings.NewReader(body))
		request.Host = "localhost"
		request.Header.Set("Content-Type", "application/json")
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		if recorder.Code >= http.StatusBadRequest {
			t.Fatalf("%s %s gave %d %s", method, path, recorder.Code, recorder.Body)
		}
		return recorder.Body.String()
	}
	ask(http.MethodPost, "/notes", `{"body":"the code is 4711"}`)
	if status := ask(http.MethodGet, "/hub/status", ""); strings.Contains(status, "4711") || strings.Contains(status, "dev@localhost") {
		t.Fatalf("the status says %s", status)
	}
}
