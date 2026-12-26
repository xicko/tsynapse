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

func TestTurningTheClipboardOffAndOnAgainLeavesNothing(t *testing.T) {
	t.Parallel()
	running := New(config.Hub{Environment: config.Development, FilesDir: t.TempDir()}, databasetest.New(t), slog.New(slog.DiscardHandler))
	handler, _, err := running.Handler(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	ask := func(method, path, body string, want int) string {
		t.Helper()
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, requestTo(t, method, path, body))
		if recorder.Code != want {
			t.Fatalf("%s %s gave %d %s", method, path, recorder.Code, recorder.Body)
		}
		return recorder.Body.String()
	}
	ask(http.MethodPatch, "/settings", `{"clipboardShared":true}`, http.StatusOK)
	ask(http.MethodPost, "/clips", `{"text":"copied before"}`, http.StatusCreated)
	if kept := ask(http.MethodGet, "/clips", "", http.StatusOK); !strings.Contains(kept, "copied before") {
		t.Fatalf("the hub has %s", kept)
	}
	ask(http.MethodPatch, "/settings", `{"clipboardShared":false}`, http.StatusOK)
	ask(http.MethodPatch, "/settings", `{"clipboardShared":true}`, http.StatusOK)
	if kept := ask(http.MethodGet, "/clips", "", http.StatusOK); strings.Contains(kept, "copied before") {
		t.Fatalf("the hub still has %s", kept)
	}
}
