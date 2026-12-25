//go:build darwin || linux

package agents_test

import (
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/agents"
	"github.com/xicko/tsynapse/server/internal/apart"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
)

func TestTwoSessionsOfOneRepositoryWorkSideBySide(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	s := newSystem(t)
	workshop := agenttest.Install(t)
	s.startNode("workshop", workshop)
	folder := workshop.Repository("app", map[string]string{"main.go": "package main\n"})
	first, second := target("workshop", "claude", folder), target("workshop", "codex", folder)
	first.WorktreeFrom, second.WorktreeFrom = "main", "main"
	sessions := s.start("run echo '// more' >> main.go", first, second)
	places := map[string]bool{}
	for _, session := range sessions {
		s.waitForState(session.ID, "idle")
		if session.Worktree == nil || session.Directory != folder {
			t.Fatalf("the session is %+v", session)
		}
		places[session.Worktree.Directory] = true
		var found agents.AgentFolderChanges
		coretest.WantStatus(t, s.get("/agent-sessions/"+session.ID+"/changes", &found), http.StatusOK)
		if len(found.Files) != 1 || found.Files[0].Path != "main.go" || found.Files[0].Added != 1 {
			t.Fatalf("the phone received %+v", found)
		}
	}
	if len(places) != 2 || workshop.Git(folder, "status", "--porcelain") != "" {
		t.Fatalf("the sessions worked in %v", places)
	}
	path := "/agent-sessions/" + sessions[0].ID + "/remove-worktree"
	var removal agents.AgentWorktreeRemoval
	coretest.WantStatus(t, s.request(http.MethodPost, path, map[string]any{}, &removal), http.StatusOK)
	if removal.Removed || removal.Files != 1 || removal.Commits != 0 || removal.IgnoredCount != 0 {
		t.Fatalf("without a yes the answer is %+v", removal)
	}
	coretest.WantStatus(t, s.request(http.MethodPost, path, map[string]any{"force": true}, &removal), http.StatusOK)
	if _, err := os.Stat(filepath.Join(sessions[0].Worktree.Directory, "main.go")); !removal.Removed || !os.IsNotExist(err) {
		t.Fatalf("after a yes the answer is %+v, and the file: %v", removal, err)
	}
	if _, err := os.Stat(filepath.Join(sessions[1].Worktree.Directory, "main.go")); err != nil {
		t.Fatalf("the other worktree: %v", err)
	}
}

func TestCommandsAndFilesComeFromTheWorktree(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	s := newSystem(t)
	workshop := agenttest.Install(t)
	s.startNode("workshop", workshop)
	folder := workshop.Repository("app", map[string]string{"main.go": "package main\n"})
	for _, provider := range []string{"claude", "codex"} {
		wanted := target("workshop", provider, folder)
		wanted.WorktreeFrom = "main"
		session := s.start("run touch plan-of-the-branch.md", wanted)[0]
		s.waitForState(session.ID, "idle")
		var files agents.AgentFileList
		coretest.WantStatus(t, s.get("/agent-sessions/"+session.ID+"/files?query=plan-of", &files), http.StatusOK)
		if len(files.Items) != 1 || files.Items[0].Path != "plan-of-the-branch.md" {
			t.Fatalf("%s: the files are %+v", provider, files.Items)
		}
		var commands agents.AgentCommandList
		coretest.WantStatus(t, s.get("/agent-sessions/"+session.ID+"/commands", &commands), http.StatusOK)
		own := "only-" + filepath.Base(session.Worktree.Directory)
		if !slices.ContainsFunc(commands.Items, func(command agents.AgentCommand) bool { return command.Name == own }) {
			t.Fatalf("%s: the commands are %+v", provider, commands.Items)
		}
	}
}
