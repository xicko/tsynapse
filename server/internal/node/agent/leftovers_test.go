//go:build darwin || linux

package agent

import (
	"os"
	"path/filepath"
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

func TestACacheOfBuildsIsWeighedAndStays(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := filepath.Join(b.computer.Home, "go", "pkg", "mod")
	module := filepath.Join(folder, "module.zip")
	if err := os.MkdirAll(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(module, make([]byte, 1<<20), 0o600); err != nil {
		t.Fatal(err)
	}
	until.True(t, "the cache is weighed", func() bool {
		caches := b.leftovers().Caches
		return len(caches) == 1 && caches[0].Kind == nodelink.CacheGoModules && caches[0].Folder == folder && caches[0].SizeBytes != nil && *caches[0].SizeBytes >= 1<<20
	})
	if err := b.call(nodelink.MethodAgentDone, nil, nil); err != nil {
		t.Fatal(err)
	}
	var cleared nodelink.AgentLeftoverCleared
	if err := b.call(nodelink.MethodAgentClear, nodelink.AgentLeftoverToClear{Folder: folder}, &cleared); err != nil || cleared.Removed {
		t.Fatalf("the computer removes a cache: %t, %v", cleared.Removed, err)
	}
	if _, err := os.Stat(module); err != nil {
		t.Fatal(err)
	}
}
