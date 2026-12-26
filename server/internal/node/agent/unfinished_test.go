//go:build darwin || linux

package agent

import (
	"path/filepath"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestUnfinishedWorkIsFoundInTheFoldersForAgents(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Repository("shop", map[string]string{"a.txt": "one\n"})
	b.computer.Git(folder, "remote", "add", "origin", "https://someone:hidden-token@example.com/someone/shop.git")
	agenttest.Write(t, filepath.Join(folder, "a.txt"), "two\n")
	var found nodelink.AgentUnfinished
	if err := b.call(nodelink.MethodAgentUnfinished, struct{}{}, &found); err != nil {
		t.Fatal(err)
	}
	if !found.Complete || len(found.Work) != 1 || found.Work[0].Folder != folder || *found.Work[0].Files != 1 || *found.Work[0].Commits != 1 {
		t.Fatalf("the work is %+v", found)
	}
}
