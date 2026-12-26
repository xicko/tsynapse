package files

import (
	"bytes"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
)

type notebook struct {
	mutex sync.Mutex
	text  bytes.Buffer
}

func (n *notebook) Write(line []byte) (int, error) {
	n.mutex.Lock()
	defer n.mutex.Unlock()
	return n.text.Write(line)
}

func (n *notebook) String() string {
	n.mutex.Lock()
	defer n.mutex.Unlock()
	return n.text.String()
}

func TestUnexpectedErrorsStayOnTheHub(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	log := &notebook{}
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
