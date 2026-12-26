//go:build darwin || linux

package agents_test

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/agents"
	"github.com/xicko/tsynapse/server/internal/apart"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
)

func TestAPhoneReadsWhatASessionChanged(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	s := newSystem(t)
	workshop := agenttest.Install(t)
	s.startNode("workshop", workshop)
	folder := workshop.Repository("app", map[string]string{"main.go": "package main\n", ".gitignore": ".env\n"})
	id := s.start("run echo '// secret-line' >> main.go\nrun echo key > .env\nrun echo hi > hidden-name.txt", target("workshop", "claude", folder))[0].ID
	s.waitForState(id, "idle")

	var found agents.AgentFolderChanges
	coretest.WantStatus(t, s.get("/agent-sessions/"+id+"/changes", &found), http.StatusOK)
	if len(found.Files) != 2 || found.Files[0].Path != "hidden-name.txt" || found.Files[1].Path != "main.go" || found.Since == nil {
		t.Fatalf("the phone received %+v", found)
	}
	var change agents.AgentChange
	coretest.WantStatus(t, s.get("/agent-sessions/"+id+"/changes/file?path=main.go", &change), http.StatusOK)
	if change.Diff != "@@ -1 +1,2 @@\n package main\n+// secret-line" {
		t.Fatalf("the phone received %+v", change)
	}
	coretest.WantStatus(t, s.get("/agent-sessions/"+id+"/changes/file?path=..%2Fother", nil), http.StatusUnprocessableEntity)
	for _, private := range []string{"secret-line", "hidden-name", "main.go"} {
		if strings.Contains(s.log.String(), private) {
			t.Errorf("the log has %q", private)
		}
	}

	beginnings := filepath.Join(workshop.Home, ".config", "tsynapse", "agents", "changes")
	if _, err := os.Stat(beginnings); err != nil {
		beginnings = filepath.Join(workshop.Home, "Library", "Application Support", "tsynapse", "agents", "changes")
	}
	kept, err := os.ReadDir(beginnings)
	if err != nil || len(kept) != 1 {
		t.Fatalf("the node keeps %v, %v", kept, err)
	}
	coretest.WantStatus(t, s.request(http.MethodDelete, "/agent-sessions/"+id, nil, nil), http.StatusNoContent)
	until.True(t, "the node forgets the session", func() bool {
		left, err := os.ReadDir(beginnings)
		return err == nil && len(left) == 0
	})
}
