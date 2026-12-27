//go:build darwin || linux

package agent

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/node/heavy"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const pastConversation = "11111111-1111-4111-8111-111111111111"

func (b *bench) published() string {
	b.t.Helper()
	folder := b.computer.Repository("app", map[string]string{"a.txt": "one\n"})
	remote := filepath.Join(b.computer.Home, "app.git")
	b.computer.Git(folder, "clone", "-q", "--bare", folder, remote)
	b.computer.Git(folder, "remote", "add", "origin", remote)
	b.computer.Git(folder, "fetch", "-q", "origin")
	return folder
}

func (b *bench) letRest(folder string) {
	b.t.Helper()
	private := strings.TrimSpace(b.computer.Git(folder, "rev-parse", "--absolute-git-dir"))
	yesterday := time.Now().Add(-25 * time.Hour)
	for _, top := range []string{folder, private} {
		err := filepath.WalkDir(top, func(path string, _ fs.DirEntry, err error) error {
			return errors.Join(err, os.Chtimes(path, yesterday, yesterday))
		})
		if err != nil {
			b.t.Fatal(err)
		}
	}
}

func (b *bench) finished(folder string) (nodelink.AgentStart, nodelink.AgentWorktree) {
	b.t.Helper()
	request := b.request(claudeName, folder, "say apple")
	place := b.apart(request)
	b.waitForState(request.SessionID, stateIdle)
	b.end(request.SessionID)
	b.letRest(place.Directory)
	return request, place
}

func (b *bench) done() nodelink.AgentDoneLeftovers {
	b.t.Helper()
	var found nodelink.AgentDoneLeftovers
	if err := b.call(nodelink.MethodAgentDone, nil, &found); err != nil {
		b.t.Fatal(err)
	}
	return found
}

func (b *bench) clear(worktrees ...nodelink.AgentDoneLeftover) []string {
	b.t.Helper()
	var folders []string
	for _, worktree := range worktrees {
		var answer nodelink.AgentLeftoverCleared
		if err := b.call(nodelink.MethodAgentClear, nodelink.AgentLeftoverToClear{Folder: worktree.Folder, Commit: worktree.Commit}, &answer); err != nil {
			b.t.Fatal(err)
		}
		if answer.Removed {
			folders = append(folders, worktree.Folder)
		}
	}
	return folders
}

func isThere(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

func TestAFinishedWorktreeGoesAndComesBack(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.published()
	request, place := b.finished(folder)
	commit := strings.TrimSpace(b.computer.Git(folder, "rev-parse", "main"))
	found := b.done()
	if found.Busy || len(found.Worktrees) != 1 || found.Worktrees[0].Folder != place.Directory || found.Worktrees[0].Commit != commit {
		t.Fatalf("the finished worktrees are %+v", found)
	}
	if cleared := b.clear(found.Worktrees...); !slices.Equal(cleared, []string{place.Directory}) || isThere(place.Directory) {
		t.Fatalf("removed are %q, and the folder is there: %t", cleared, isThere(place.Directory))
	}
	list := b.leftovers()
	if len(list.Worktrees) != 0 || len(list.Removed) != 1 {
		t.Fatalf("the list is %+v", list)
	}
	if gone := list.Removed[0]; gone.Folder != place.Directory || gone.Repository != folder || gone.Branch != place.Branch || gone.SizeBytes == 0 || time.Since(gone.RemovedAt) > time.Hour {
		t.Fatalf("what is gone is told as %+v", gone)
	}
	request.Run = 2
	if err := b.call(nodelink.MethodAgentStartWorktree, request, nil); !nodelink.HasCode(err, nodelink.CodeNotFound) {
		t.Fatalf("the session goes on without its folder: %v", err)
	}

	if err := b.call(nodelink.MethodAgentBringBack, nodelink.AgentLeftoverWanted{Folder: place.Directory}, nil); err != nil {
		t.Fatal(err)
	}
	if content, err := os.ReadFile(filepath.Join(place.Directory, "a.txt")); err != nil || string(content) != "one\n" {
		t.Fatalf("its file came back as %q, %v", content, err)
	}
	list = b.leftovers()
	if len(list.Removed) != 0 || len(list.Worktrees) != 1 || list.Worktrees[0].Branch != place.Branch || list.Worktrees[0].Files != 0 {
		t.Fatalf("after it came back the list is %+v", list)
	}
	if err := b.call(nodelink.MethodAgentStartWorktree, request, nil); err != nil {
		t.Fatalf("the session does not go on in its folder: %v", err)
	}
}

func TestTheConversationsThatWorkedInAWorktreeAreTold(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	_, place := b.finished(b.published())
	agenttest.Write(t, filepath.Join(b.computer.Home, "claude", "projects", "app", pastConversation+".jsonl"), `{"type":"user","cwd":"`+place.Directory+`"}`+"\n")
	if found := b.done().Worktrees; len(found) != 1 || !slices.Equal(found[0].Conversations, []string{pastConversation}) {
		t.Fatalf("the finished worktrees are %+v", found)
	}
}

func TestAWorktreeThatAPersonMadeStaysUntilAnAgentWorksInIt(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.published()
	byHand := filepath.Join(filepath.Dir(folder), worktreeHome, "by-hand")
	b.computer.Git(folder, "worktree", "add", "-q", "-b", "agent-by-hand", byHand)
	b.letRest(byHand)
	itself := nodelink.AgentDoneLeftover{Folder: byHand, Commit: strings.TrimSpace(b.computer.Git(byHand, "rev-parse", "HEAD"))}
	if found := b.done().Worktrees; len(found) != 0 {
		t.Fatalf("a worktree of a person is finished: %+v", found)
	}
	if cleared := b.clear(itself); len(cleared) != 0 || !isThere(byHand) {
		t.Fatalf("a worktree of a person was removed: %q", cleared)
	}
	if list := b.leftovers(); len(list.Worktrees) != 1 || list.Worktrees[0].Folder != byHand {
		t.Fatalf("the list for a removal by hand is %+v", list)
	}

	agenttest.Write(t, filepath.Join(b.computer.Home, "claude", "projects", "app", pastConversation+".jsonl"), `{"type":"user","cwd":"`+byHand+`"}`+"\n")
	if cleared := b.clear(b.done().Worktrees...); !slices.Equal(cleared, []string{byHand}) || isThere(byHand) {
		t.Fatalf("an agent worked there, and removed are %q", cleared)
	}
}

func TestNothingIsRemovedThatChangedAfterTheQuestion(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	_, place := b.finished(b.published())
	asked := b.done().Worktrees
	if len(asked) != 1 {
		t.Fatalf("the finished worktrees are %+v", asked)
	}
	agenttest.Write(t, filepath.Join(place.Directory, "new.txt"), "new")
	b.letRest(place.Directory)
	if cleared := b.clear(asked...); len(cleared) != 0 || !isThere(filepath.Join(place.Directory, "new.txt")) {
		t.Fatalf("a new file did not hold %q", cleared)
	}
	if err := os.Remove(filepath.Join(place.Directory, "new.txt")); err != nil {
		t.Fatal(err)
	}
	b.letRest(place.Directory)
	other := nodelink.AgentDoneLeftover{Folder: place.Directory, Commit: "1111111111111111111111111111111111111111"}
	if cleared := b.clear(other); len(cleared) != 0 || !isThere(place.Directory) {
		t.Fatalf("another commit was removed: %q", cleared)
	}
	if list := b.leftovers(); len(list.Removed) != 0 {
		t.Fatalf("what stayed is told as removed: %+v", list.Removed)
	}
}

func TestAnOpenSessionHoldsItsWorktree(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	request := b.request(claudeName, b.published(), "say apple")
	place := b.apart(request)
	b.waitForState(request.SessionID, stateIdle)
	b.letRest(place.Directory)
	if found := b.done().Worktrees; len(found) != 0 {
		t.Fatalf("a session works in %+v", found)
	}
	commit := strings.TrimSpace(b.computer.Git(place.Directory, "rev-parse", "HEAD"))
	if cleared := b.clear(nodelink.AgentDoneLeftover{Folder: place.Directory, Commit: commit}); len(cleared) != 0 || !isThere(place.Directory) {
		t.Fatalf("the folder of an open session was removed: %q", cleared)
	}
}

func TestNothingIsLookedForBesideHeavyWork(t *testing.T) {
	t.Parallel()
	b := startBench(t, func(executor *Executor) { executor.queue = heavy.In(t.TempDir(), 1) })
	b.finished(b.published())
	turn, err := b.executor.queue.Wait(t.Context(), heavy.Work{Command: "make", SessionID: uuid.NewString()}, func(heavy.Line) {})
	if err != nil {
		t.Fatal(err)
	}
	if found := b.done(); !found.Busy || len(found.Worktrees) != 0 {
		t.Errorf("beside heavy work the answer is %+v", found)
	}
	if err := turn.End(); err != nil {
		t.Fatal(err)
	}
	if found := b.done(); found.Busy || len(found.Worktrees) != 1 {
		t.Fatalf("after it the answer is %+v", found)
	}
}

func TestOnlyWhatWasRemovedComesBack(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.published()
	if err := b.call(nodelink.MethodAgentBringBack, nodelink.AgentLeftoverWanted{Folder: filepath.Join(folder, "other")}, nil); !nodelink.HasCode(err, nodelink.CodeNotFound) {
		t.Fatalf("a folder that nobody removed comes back: %v", err)
	}
	_, place := b.finished(folder)
	b.clear(b.done().Worktrees...)
	agenttest.Write(t, filepath.Join(place.Directory, "mine.txt"), "mine")
	if err := b.call(nodelink.MethodAgentBringBack, nodelink.AgentLeftoverWanted{Folder: place.Directory}, nil); !nodelink.HasCode(err, nodelink.CodeInvalid) {
		t.Fatalf("a folder that is in use is written over: %v", err)
	}
	if list := b.leftovers(); len(list.Removed) != 1 {
		t.Fatalf("what did not come back is forgotten: %+v", list)
	}
}
