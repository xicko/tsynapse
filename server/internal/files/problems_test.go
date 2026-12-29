package files

import (
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/printed/printedtest"
)

func TestUnexpectedErrorsStayOnTheHub(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	log := &printedtest.Buffer{}
	h.fixture.Dependencies.Logger = slog.New(slog.NewTextHandler(log, nil))
	blocked := filepath.Join(t.TempDir(), "blocked")
	if err := os.WriteFile(blocked, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	h.fixture.Dependencies.Config.FilesDir = blocked
	h.restart()
	for _, got := range []answer{h.propose(map[string]any{"name": "a", "sizeBytes": 1}), h.get("/file-space")} {
		h.want(got, http.StatusInternalServerError)
		if strings.Contains(string(got.body), blocked) || strings.Contains(string(got.body), "directory") {
			t.Errorf("the answer reveals the error: %s", got.body)
		}
	}
	if count := strings.Count(log.String(), blocked); count != 2 {
		t.Fatalf("the hub logged the error %d times, want 2: %s", count, log)
	}
	problem := coretest.Decode[map[string]any](t, h.get("/file-space").body)
	if problem["detail"] != "Unexpected error occurred" || problem["errors"] != nil {
		t.Fatalf("unexpected problem %v", problem)
	}
}
