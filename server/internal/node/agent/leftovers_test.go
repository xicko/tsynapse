//go:build darwin || linux

package agent

import (
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

func (b *bench) leftovers() nodelink.AgentLeftovers {
	b.t.Helper()
	var found nodelink.AgentLeftovers
	if err := b.call(nodelink.MethodAgentLeftovers, nil, &found); err != nil {
		b.t.Fatal(err)
	}
	return found
}

func TestAWorktreeWithChangesIsFoundAfterItsSession(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Repository("app", map[string]string{"a.txt": "one\n"})
	request := b.request(claudeName, folder, "run echo two > b.txt")
	place := b.apart(request)
	b.waitForState(request.SessionID, stateIdle)
	b.end(request.SessionID)
	if err := b.call(nodelink.MethodAgentGone, nodelink.AgentGone{SessionID: request.SessionID}, nil); err != nil {
		t.Fatal(err)
	}
	until.True(t, "the worktree is weighed", func() bool {
		found := b.leftovers()
		return !found.Weighing && len(found.Worktrees) == 1 && found.Worktrees[0].SizeBytes != nil
	})
	found := b.leftovers()
	left := found.Worktrees[0]
	if !found.Complete || left.Folder != place.Directory || left.Repository != folder || left.Branch != place.Branch {
		t.Fatalf("the computer tells %+v", found)
	}
	if left.Files != 1 || left.Commits != nil || *left.SizeBytes == 0 || left.ChangedAt.IsZero() || left.Unread {
		t.Fatalf("the worktree is %+v", left)
	}
}
