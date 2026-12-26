//go:build darwin || linux

package agent

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/node/git"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) changesOf(sessionID string) nodelink.AgentChanges {
	b.t.Helper()
	var found nodelink.AgentChanges
	if err := b.call(nodelink.MethodAgentChanges, nodelink.AgentChangesAsk{SessionID: sessionID}, &found); err != nil {
		b.t.Fatal(err)
	}
	return found
}

func namesOf(found nodelink.AgentChanges) []string {
	var names []string
	for _, file := range found.Files {
		name := file.Kind + " " + file.Path
		if file.From != "" {
			name += " from " + file.From
		}
		names = append(names, name)
	}
	return names
}

func (b *bench) expectChanges(sessionID string, wanted ...string) {
	b.t.Helper()
	if names := namesOf(b.changesOf(sessionID)); !slices.Equal(names, wanted) {
		b.t.Fatalf("the changes are %q instead of %q", names, wanted)
	}
}

func TestWhatACommandOfTheAgentChangedIsShown(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Repository("app", map[string]string{
		"kept.txt": "one\n", "changed.txt": "one\ntwo\n", "gone.txt": "one\n", ".gitignore": "secret.txt\n",
		"old.txt": "enough text\nto know\nthe file again\n",
	})
	agenttest.Write(t, filepath.Join(folder, "before.txt"), "the owner was here\n")
	id := b.start(b.request(claudeName, folder, strings.Join([]string{
		"run echo three >> changed.txt", "run rm gone.txt", "run mv old.txt new.txt", "run echo key > secret.txt", "run mkdir made && echo 1 > made/file.txt",
	}, "\n")))
	b.waitForState(id, stateIdle)
	b.expectChanges(id, "change changed.txt", "delete gone.txt", "create made/file.txt", "move new.txt from old.txt")

	found := b.changesOf(id)
	if found.Obstacle != "" || time.Since(found.Since) > time.Minute || found.Added != 2 || found.Removed != 1 {
		t.Fatalf("the answer is %+v", found)
	}
	var change nodelink.AgentChange
	if err := b.call(nodelink.MethodAgentDiff, nodelink.AgentDiff{SessionID: id, Path: "changed.txt"}, &change); err != nil {
		t.Fatal(err)
	}
	if change.Diff != "@@ -1,2 +1,3 @@\n one\n two\n+three" || change.Kind != kindChange || change.Added != 1 || change.Removed != 0 {
		t.Fatalf("the diff is %+v", change)
	}
	if written := b.log.String(); strings.Contains(written, "changed.txt") || strings.Contains(written, folder) {
		t.Fatalf("the log names files: %s", written)
	}
}

func TestTheBeginningOutlivesTheNode(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Repository("app", map[string]string{"a.txt": "one\n"})
	request := b.request(claudeName, folder, "run echo two >> a.txt")
	id := b.start(request)
	b.waitForState(id, stateIdle)
	b.unlink()
	b.unlink = func() {}
	b.executor.Close()

	next := newBench(t, b.computer, nil)
	next.link()
	next.expectChanges(id, "change a.txt")
	request.Run, request.Prompt, request.LastEvent = 2, "run echo new > b.txt", 100
	request.ResumeToken = ""
	next.start(request)
	until.True(t, "the second run changes a file", func() bool {
		return len(next.changesOf(id).Files) == 2
	})
	next.expectChanges(id, "change a.txt", "create b.txt")
}

func TestAnObstacleIsNamed(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	if found := b.changesOf(uuid.NewString()); found.Obstacle != nodelink.ObstacleNotBegun {
		t.Fatalf("an unknown session gives %+v", found)
	}
	folder := b.computer.Folder("plain")
	request := b.request(claudeName, folder, "say hello")
	id := b.start(request)
	b.waitForState(id, stateIdle)
	if found := b.changesOf(id); found.Obstacle != nodelink.ObstacleNoRepository {
		t.Fatalf("a plain folder gives %+v", found)
	}
	b.computer.Git(folder, "init", "-q")
	request.Run, request.Prompt = 2, "run echo one > a.txt"
	b.start(request)
	until.True(t, "a repository that came later is followed", func() bool {
		return slices.Equal(namesOf(b.changesOf(id)), []string{"create a.txt"})
	})
	if err := os.Rename(folder, folder+".moved"); err != nil {
		t.Fatal(err)
	}
	if found := b.changesOf(id); found.Obstacle != nodelink.ObstacleNoFolder {
		t.Fatalf("a folder that is gone gives %+v", found)
	}
}

func TestAnAgentStartsWithoutGitAndWithASlowRepository(t *testing.T) {
	t.Parallel()
	for name, one := range map[string]struct {
		change   func(*Executor)
		obstacle string
	}{
		"without Git": {
			change:   func(e *Executor) { e.locateGit = func(context.Context) (string, error) { return "", errNotInstalled } },
			obstacle: nodelink.ObstacleNoGit,
		},
		"slow": {
			change:   func(e *Executor) { e.beginPatience = time.Nanosecond },
			obstacle: nodelink.ObstacleSlow,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, one.change)
			folder := b.computer.Repository("app", map[string]string{"a.txt": "one\n"})
			id := b.start(b.request(claudeName, folder, "say hello"))
			b.waitForState(id, stateIdle)
			if found := b.changesOf(id); found.Obstacle != one.obstacle {
				t.Fatalf("the answer is %+v", found)
			}
			if err := b.call(nodelink.MethodAgentDiff, nodelink.AgentDiff{SessionID: id, Path: "a.txt"}, nil); !nodelink.HasCode(err, nodelink.CodeNotFound) {
				t.Fatalf("a diff gives %v", err)
			}
		})
	}
}

func TestChangesStayInsideTheAllowedFolders(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Repository("app", map[string]string{"a.txt": "one\n"})
	id := b.start(b.request(claudeName, folder, "run echo two >> a.txt"))
	b.waitForState(id, stateIdle)
	for _, path := range []string{"../other", "/etc/hosts", "", "."} {
		if err := b.call(nodelink.MethodAgentDiff, nodelink.AgentDiff{SessionID: id, Path: path}, nil); !nodelink.HasCode(err, nodelink.CodeInvalid) {
			t.Errorf("%q gives %v", path, err)
		}
	}
	b.executor.mutex.Lock()
	b.executor.wanted, b.executor.roots = []string{b.computer.Home}, []string{b.computer.Home}
	b.executor.mutex.Unlock()
	for method, parameters := range map[string]any{
		nodelink.MethodAgentChanges: nodelink.AgentChangesAsk{SessionID: id},
		nodelink.MethodAgentDiff:    nodelink.AgentDiff{SessionID: id, Path: "a.txt"},
	} {
		if err := b.call(method, parameters, nil); !nodelink.HasCode(err, nodelink.CodeForbidden) {
			t.Errorf("%s gives %v", method, err)
		}
	}
}

func TestTheBeginningGoesWithTheSession(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Repository("app", map[string]string{"a.txt": "one\n"})
	first, second := b.start(b.request(claudeName, folder, "say hello")), b.start(b.request(claudeName, folder, "say hello"))
	for _, id := range []string{first, second} {
		b.waitForState(id, stateIdle)
		if err := b.call(nodelink.MethodAgentGone, nodelink.AgentGone{SessionID: id}, nil); !nodelink.HasCode(err, nodelink.CodeUnavailable) {
			t.Fatalf("a running session was forgotten: %v", err)
		}
		if err := b.call(nodelink.MethodAgentStop, nodelink.AgentStop{SessionID: id, Run: 1}, nil); err != nil {
			t.Fatal(err)
		}
	}
	if err := b.call(nodelink.MethodAgentGone, nodelink.AgentGone{SessionID: first}, nil); err != nil {
		t.Fatal(err)
	}
	if left := b.executor.tracker.tracked(); !slices.Equal(left, []string{second}) {
		t.Fatalf("the node keeps %v", left)
	}
	b.unlink()
	b.hub.set(func() { b.hub.deleted = []string{second, "../../outside"} })
	b.link()
	until.True(t, "the hub names the deleted session", func() bool { return len(b.executor.tracker.tracked()) == 0 })
	report, _ := b.hub.lastReport()
	if !slices.Equal(report.Tracked, []string{second}) {
		t.Fatalf("the node reported %v", report.Tracked)
	}
}

func TestASessionIsForgottenRightAfterItsStop(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Repository("app", map[string]string{"a.txt": "one\n"})
	for range 10 {
		id := b.start(b.request(claudeName, folder, "say hello"))
		b.waitForState(id, stateIdle)
		for _, step := range []struct {
			method  string
			request any
		}{
			{nodelink.MethodAgentStop, nodelink.AgentStop{SessionID: id, Run: 1}},
			{nodelink.MethodAgentForget, nodelink.AgentForget{SessionID: id}},
			{nodelink.MethodAgentGone, nodelink.AgentGone{SessionID: id}},
		} {
			if err := b.call(step.method, step.request, nil); err != nil {
				t.Fatalf("%s: %v", step.method, err)
			}
		}
	}
	if left := b.executor.tracker.tracked(); len(left) > 0 {
		t.Fatalf("the node keeps %v", left)
	}
}

func TestOldBeginningsMakeRoom(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	for number := range trackedAtMost + 5 {
		id := uuid.NewString()
		if err := b.executor.tracker.save(id, record{Obstacle: nodelink.ObstacleNoRepository}); err != nil {
			t.Fatal(err)
		}
		at := time.Now().Add(time.Duration(number-1000) * time.Hour)
		if err := os.Chtimes(filepath.Join(b.executor.tracker.folderOf(id), recordName), at, at); err != nil {
			t.Fatal(err)
		}
	}
	current := uuid.NewString()
	b.executor.tracker.begin(t.Context(), current, b.computer.Folder("app"))
	left := b.executor.tracker.tracked()
	if len(left) != trackedAtMost || !slices.Contains(left, current) {
		t.Fatalf("%d beginnings are kept", len(left))
	}
}

func TestALongListIsCutAndSaysSo(t *testing.T) {
	t.Parallel()
	var found git.Changes
	for number := range filesListed + 7 {
		found.Files = append(found.Files, git.File{Path: fmt.Sprintf("%05d", number), Added: 2, Removed: 1})
	}
	answer := listed(found, time.Now())
	if len(answer.Files) != filesListed || answer.Unlisted != 7 || answer.Added != 2*(filesListed+7) || answer.Removed != filesListed+7 {
		t.Fatalf("%d files are listed and %d are not", len(answer.Files), answer.Unlisted)
	}
	lines := append([]string{"@@ -0,0 +1,50000 @@"}, slices.Repeat([]string{"+" + strings.Repeat("x", 98)}, 50_000)...)
	change := fileChange(nodelink.AgentDiff{Path: "a.txt"}, lines)
	shown := int64(strings.Count(change.Diff, "\n") + 1)
	if len(change.Diff) > fileDiff || change.Added != 50_000 || change.Omitted+shown != 50_001 || change.Kind != kindCreate {
		t.Fatalf("the diff has %d bytes, %d lines are left out", len(change.Diff), change.Omitted)
	}
}

func TestFindingGitDoesNotFailWithoutIt(t *testing.T) {
	t.Parallel()
	b := newBench(t, agenttest.Install(t), nil)
	if path, err := b.executor.findGit(t.Context()); err != nil && !errors.Is(err, errNotInstalled) {
		t.Fatalf("the search gave %q and %v", path, err)
	}
	if folders := gitFolders("windows", func(string) string { return "/base" }); len(folders) != 2 {
		t.Fatalf("Windows has the folders %v", folders)
	}
}
