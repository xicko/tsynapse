//go:build darwin || linux

package agent

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) startApart(request nodelink.AgentStart, from string) (nodelink.AgentWorktree, error) {
	b.t.Helper()
	request.Worktree = &nodelink.AgentWorktreeWish{Name: "Fix: the Login!", From: from}
	var started nodelink.AgentStarted
	if err := b.call(nodelink.MethodAgentStartWorktree, request, &started); err != nil {
		return nodelink.AgentWorktree{}, err
	}
	return *started.Worktree, nil
}

func (b *bench) apart(request nodelink.AgentStart) nodelink.AgentWorktree {
	b.t.Helper()
	made, err := b.startApart(request, "main")
	if err != nil {
		b.t.Fatal(err)
	}
	return made
}

func (b *bench) end(id string) {
	b.t.Helper()
	if err := b.call(nodelink.MethodAgentStop, nodelink.AgentStop{SessionID: id, Run: 9}, nil); err != nil {
		b.t.Fatal(err)
	}
	until.True(b.t, "the session ends", func() bool { return b.executor.find(id) == nil })
}

func (b *bench) removeWorktree(id string, force bool) nodelink.AgentWorktreeLeft {
	b.t.Helper()
	var left nodelink.AgentWorktreeLeft
	if err := b.call(nodelink.MethodAgentRemoveWorktree, nodelink.AgentWorktreeRemoval{SessionID: id, Force: force}, &left); err != nil {
		b.t.Fatal(err)
	}
	return left
}

func exists(t *testing.T, path string) bool {
	t.Helper()
	_, err := os.Stat(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	return err == nil
}

func TestTwoSessionsWorkApartInOneRepository(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Repository("app", map[string]string{"a.txt": "one\n"})
	agenttest.Write(t, filepath.Join(folder, "mine.txt"), "the owner works here\n")
	first, second := b.request(claudeName, folder, "run echo first > a.txt\nfolder"), b.request(codexName, folder, "run echo second > a.txt")
	places := []nodelink.AgentWorktree{b.apart(first), b.apart(second)}
	for index, id := range []string{first.SessionID, second.SessionID} {
		b.waitForState(id, stateIdle)
		b.expectChanges(id, "change a.txt")
		place := places[index]
		name := "fix-the-login-" + id[len(id)-uniqueLetters:]
		if place.Directory != filepath.Join(b.computer.Root, ".worktrees", name) || place.Branch != "agent-"+name {
			t.Errorf("the worktree is %+v", place)
		}
	}
	if status := b.computer.Git(folder, "status", "--porcelain", "--branch"); status != "## main\n?? mine.txt\n" {
		t.Fatalf("the owner sees %q", status)
	}
	if exists(t, filepath.Join(places[0].Directory, "mine.txt")) {
		t.Fatal("a file that is not committed came along")
	}
}

func TestALaterRunGoesOnInItsWorktree(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Repository("app", map[string]string{"a.txt": "one\n"})
	request := b.request(claudeName, folder, "say hello")
	place := b.apart(request)
	if again := b.apart(request); again != place {
		t.Fatalf("a repeated start made %+v", again)
	}
	b.waitForState(request.SessionID, stateIdle)
	b.end(request.SessionID)
	request.Run, request.Prompt, request.LastEvent = 2, "run echo two > b.txt", 100
	b.start(request)
	until.True(t, "the second run writes into the worktree", func() bool { return exists(t, filepath.Join(place.Directory, "b.txt")) })
	if exists(t, filepath.Join(folder, "b.txt")) {
		t.Fatal("the second run worked in the folder of the owner")
	}
	b.end(request.SessionID)
	if left := b.removeWorktree(request.SessionID, true); !left.Removed {
		t.Fatalf("the worktree stays: %+v", left)
	}
	request.Run = 3
	if err := b.call(nodelink.MethodAgentStart, request, nil); !nodelink.HasCode(err, nodelink.CodeNotFound) {
		t.Fatalf("a session without its worktree started: %v", err)
	}
}

func TestAWorktreeWithChangesNeedsAYes(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Repository("app", map[string]string{"a.txt": "one\n"})
	request := b.request(claudeName, folder, "run echo two > b.txt")
	place := b.apart(request)
	id := request.SessionID
	b.waitForState(id, stateIdle)
	if err := b.call(nodelink.MethodAgentRemoveWorktree, nodelink.AgentWorktreeRemoval{SessionID: id, Force: true}, nil); !nodelink.HasCode(err, nodelink.CodeUnavailable) {
		t.Fatalf("the worktree of a running agent was removed: %v", err)
	}
	var seen nodelink.AgentWorktreeLeft
	if err := b.call(nodelink.MethodAgentRemoveWorktree, nodelink.AgentWorktreeRemoval{SessionID: id, Force: true, Look: true}, &seen); err != nil || !reflect.DeepEqual(seen, nodelink.AgentWorktreeLeft{Files: 1}) {
		t.Fatalf("a look while the agent runs gives %+v, %v", seen, err)
	}
	b.end(id)
	if left := b.removeWorktree(id, false); !reflect.DeepEqual(left, nodelink.AgentWorktreeLeft{Files: 1}) || !exists(t, place.Directory) {
		t.Fatalf("without a yes the answer is %+v", left)
	}
	if left := b.removeWorktree(id, true); !left.Removed || exists(t, place.Directory) {
		t.Fatalf("after a yes the answer is %+v", left)
	}
	if left := b.removeWorktree(id, false); !left.Removed {
		t.Fatalf("a second time the answer is %+v", left)
	}
}

func TestAnIgnoredFileNeedsAYesToo(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Repository("app", map[string]string{".gitignore": "*.key\n"})
	request := b.request(claudeName, folder, "run for n in $(seq 10 40); do echo x > $n.key; done")
	place := b.apart(request)
	b.waitForState(request.SessionID, stateIdle)
	b.end(request.SessionID)
	left := b.removeWorktree(request.SessionID, false)
	if left.Removed || left.IgnoredCount != 31 || len(left.Ignored) != 20 || left.Ignored[0] != "10.key" || !exists(t, place.Directory) {
		t.Fatalf("without a yes the answer is %+v", left)
	}
	if left := b.removeWorktree(request.SessionID, true); !left.Removed || exists(t, place.Directory) {
		t.Fatalf("after a yes the answer is %+v", left)
	}
}

func TestADeletedSessionTakesOnlyACleanWorktreeAlong(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Repository("app", map[string]string{"a.txt": "one\n", ".gitignore": ".env\n*.pyc\n"})
	clean, dirty := b.request(claudeName, folder, "run echo two > b.pyc"), b.request(claudeName, folder, "run echo two > b.txt")
	secret := b.request(claudeName, folder, "run echo two > .env")
	places := map[string]nodelink.AgentWorktree{clean.SessionID: b.apart(clean), dirty.SessionID: b.apart(dirty), secret.SessionID: b.apart(secret)}
	for id := range places {
		b.waitForState(id, stateIdle)
		b.end(id)
		if err := b.call(nodelink.MethodAgentGone, nodelink.AgentGone{SessionID: id}, nil); err != nil {
			t.Fatal(err)
		}
	}
	if exists(t, places[clean.SessionID].Directory) || !exists(t, filepath.Join(places[dirty.SessionID].Directory, "b.txt")) || !exists(t, filepath.Join(places[secret.SessionID].Directory, ".env")) {
		t.Fatal("the wrong worktree is gone")
	}
	if left := b.executor.followed(); len(left) != 0 {
		t.Fatalf("the node still follows %v", left)
	}
	if branches := b.computer.Git(folder, "branch", "--list", "agent-*"); strings.Count(branches, "\n") != 2 {
		t.Fatalf("the branches are %q", branches)
	}
}

func TestAWorktreeStaysWhileAnotherAgentWorksInIt(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Repository("app", map[string]string{"src/a.txt": "one\n"})
	first := b.request(claudeName, folder, "say hello")
	place := b.apart(first)
	b.waitForState(first.SessionID, stateIdle)
	b.end(first.SessionID)
	next := b.request(claudeName, filepath.Join(place.Directory, "src"), "say hello")
	b.start(next)
	b.waitForState(next.SessionID, stateIdle)
	forget := func() {
		t.Helper()
		if err := b.call(nodelink.MethodAgentGone, nodelink.AgentGone{SessionID: first.SessionID}, nil); err != nil {
			t.Fatal(err)
		}
	}
	forget()
	if !exists(t, place.Directory) || !slices.Contains(b.executor.followed(), first.SessionID) {
		t.Fatal("the worktree went while another agent works in it, or the node forgot it")
	}
	b.end(next.SessionID)
	forget()
	if exists(t, place.Directory) || slices.Contains(b.executor.followed(), first.SessionID) {
		t.Fatal("the worktree stays after the last agent in it")
	}
}

func TestAWorktreeThatCannotBeMadeSaysWhy(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Repository("app", map[string]string{"in/a.txt": "one\n"})
	plain := b.computer.Folder("plain")
	for name, one := range map[string]struct {
		folder, from, says string
		roots              []string
	}{
		"no repository":      {folder: plain, from: "main", says: "no Git repository"},
		"no branch":          {folder: folder, from: "--detach", says: "branch does not exist"},
		"a repository above": {folder: filepath.Join(folder, "in"), from: "main", says: "outside", roots: []string{filepath.Join(folder, "in")}},
	} {
		request := b.request(claudeName, one.folder, "say hello")
		roots := one.roots
		if roots == nil {
			roots = []string{b.computer.Root}
		}
		b.executor.mutex.Lock()
		b.executor.wanted, b.executor.roots = roots, roots
		b.executor.mutex.Unlock()
		if _, err := b.startApart(request, one.from); err == nil || !strings.Contains(err.Error(), one.says) {
			t.Errorf("%s gives %v", name, err)
		}
		if b.executor.find(request.SessionID) != nil {
			t.Errorf("%s started an agent", name)
		}
	}
	if left := b.executor.worktrees.sessions(); len(left) != 0 {
		t.Fatalf("the node remembers %v", left)
	}
}

func TestAHalfMadeWorktreeIsMadeAgain(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Repository("app", map[string]string{"a.txt": "one\n"})
	request := b.request(claudeName, folder, "say hello")
	place := b.apart(request)
	b.waitForState(request.SessionID, stateIdle)
	b.end(request.SessionID)
	known, _, err := b.executor.worktrees.load(request.SessionID)
	if err != nil {
		t.Fatal(err)
	}
	known.Ready = false
	if err := b.executor.worktrees.save(request.SessionID, known); err != nil {
		t.Fatal(err)
	}
	request.Run, request.LastEvent = 2, 100
	if again := b.apart(request); again != place || !exists(t, filepath.Join(place.Directory, "a.txt")) {
		t.Fatalf("the second time it is %+v", again)
	}
}

func TestTheBranchesOfAFolderAreListed(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Repository("app", map[string]string{"a.txt": "one\n"})
	b.computer.Git(folder, "branch", "side")
	empty := b.computer.Folder("empty")
	b.computer.Git(empty, "init", "-q")
	ask := func(directory string) ([]string, error) {
		var found nodelink.AgentBranches
		err := b.call(nodelink.MethodAgentBranches, nodelink.AgentBranchesAsk{Directory: directory}, &found)
		var names []string
		for _, branch := range found.Branches {
			names = append(names, branch.Name)
		}
		slices.Sort(names)
		if found.Obstacle != "" {
			names = append(names, "obstacle "+found.Obstacle)
		}
		return names, err
	}
	if names, err := ask(folder); err != nil || !slices.Equal(names, []string{"main", "side"}) {
		t.Fatalf("the branches are %v, %v", names, err)
	}
	for folder, obstacle := range map[string]string{b.computer.Folder("plain"): "no_repository", empty: "no_commit"} {
		if names, err := ask(folder); err != nil || !slices.Equal(names, []string{"obstacle " + obstacle}) {
			t.Fatalf("a folder that has %s gives %v, %v", obstacle, names, err)
		}
	}
	if _, err := ask(b.computer.Home); !nodelink.HasCode(err, nodelink.CodeForbidden) {
		t.Fatalf("another folder gives %v", err)
	}
}
