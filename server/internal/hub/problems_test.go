package hub

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/care"
	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
)

func TestEveryKindOfProblemIsLookedFor(t *testing.T) {
	t.Parallel()
	running := New(config.Hub{Environment: config.Development, FilesDir: t.TempDir()}, databasetest.New(t), slog.New(slog.DiscardHandler))
	handler, _, err := running.Handler(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/problems", nil)
	request.Host = "localhost"
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	coretest.WantStatus(t, recorder.Code, http.StatusOK)
	list := coretest.Decode[care.ProblemList](t, recorder.Body.Bytes())
	var kinds []string
	for _, kind := range list.Kinds {
		if kind.Label == "" || kind.Muted {
			t.Errorf("a kind is %+v", kind)
		}
		kinds = append(kinds, kind.Kind)
	}
	want := []string{"agent-messages", "backup", "backup-copies", "battery", "computer-disk", "computer-gone", "computer-heat", "disk", "files-folder", "folders-apart", "hub-unwatched", "key", "node-link", "not-back", "phone-storage", "place-offline", "push", "restarts", "restored", "silent-phone", "tailnet"}
	if slices.Sort(kinds); !slices.Equal(kinds, want) {
		t.Errorf("the hub looks for %q, want %q", kinds, want)
	}
}
