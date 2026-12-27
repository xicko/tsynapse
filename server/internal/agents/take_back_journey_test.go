//go:build darwin || linux

package agents_test

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/agents"
	"github.com/xicko/tsynapse/server/internal/apart"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/until"
)

func TestAPhoneTakesTheLastTurnBack(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	s := newSystem(t)
	workshop := agenttest.Install(t)
	s.startNode("workshop", workshop)
	folder := workshop.Repository("app", map[string]string{"main.go": "package main\n"})
	wanted := target("workshop", "claude", folder)
	wanted.WorktreeFrom = "main"
	session := s.start("run echo '// more' >> main.go && echo hi > hidden-name.txt", wanted)[0]
	s.waitForState(session.ID, "idle")
	path := "/agent-sessions/" + session.ID + "/take-back"
	inWorktree := filepath.Join(session.Worktree.Directory, "main.go")
	expect := func(what, text string) {
		t.Helper()
		if content, err := os.ReadFile(inWorktree); err != nil || string(content) != text {
			t.Fatalf("%s the file holds %q, %v", what, content, err)
		}
	}
	for _, text := range []string{"package main\n", "package main\n// more\n"} {
		var look, done agents.AgentTakeBack
		until.True(t, "the turn can be taken back", func() bool {
			coretest.WantStatus(t, s.get(path, &look), http.StatusOK)
			return look.Obstacle == ""
		})
		if look.TakenBack || len(look.Files) != 2 || look.Commits != 0 {
			t.Fatalf("the look gives %+v", look)
		}
		coretest.WantStatus(t, s.request(http.MethodPost, path, map[string]any{"state": look.State}, &done), http.StatusOK)
		if !done.TakenBack {
			t.Fatalf("the taking back gives %+v", done)
		}
		expect("after it", text)
	}
	var list agents.AgentTurnList
	coretest.WantStatus(t, s.get("/agent-sessions/"+session.ID+"/turns", &list), http.StatusOK)
	if len(list.Items) != 3 || list.Items[1].TakesBack != 1 || list.Items[2].TakesBack != 2 {
		t.Fatalf("the turns are %+v", list.Items)
	}
	if status := workshop.Git(folder, "status", "--porcelain"); status != "" {
		t.Fatalf("the main folder has %q", status)
	}
	if strings.Contains(s.log.String(), "hidden-name") {
		t.Error("the log has the name of a file")
	}
}
