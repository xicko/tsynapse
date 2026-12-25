package hub

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
)

func TestTheHubSavesWhatNewAgentsMayDo(t *testing.T) {
	t.Parallel()
	running := New(config.Hub{Environment: config.Development, FilesDir: t.TempDir()}, databasetest.New(t), slog.New(slog.DiscardHandler))
	handler, _, err := running.Handler(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{`{"agentPolicies":{"claude":"auto"}}`, `{"agentPolicyExceptions":{"desk":"ask"}}`} {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, requestTo(t, http.MethodPatch, "/settings", body))
		if recorder.Code != http.StatusOK {
			t.Fatalf("%s gave %d %s", body, recorder.Code, recorder.Body)
		}
	}
}
