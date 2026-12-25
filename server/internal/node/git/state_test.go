//go:build darwin || linux

package git

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func (b *bench) state() (State, int64) {
	b.t.Helper()
	place, err := b.program.Locate(b.t.Context(), b.folder)
	if err != nil {
		b.t.Fatal(err)
	}
	state, err := b.program.State(b.t.Context(), place)
	if err != nil {
		b.t.Fatalf("the state of a branch: %v", explained(err))
	}
	count, err := b.program.CountUncommitted(b.t.Context(), filepath.Join(b.directory, "counting"), place, state)
	if err != nil {
		b.t.Fatalf("count files: %v", explained(err))
	}
	state.commit = ""
	return state, count
}

func (b *bench) wantState(wanted State, files int64) {
	b.t.Helper()
	if state, count := b.state(); state != wanted || count != files {
		b.t.Fatalf("the branch is %+v with %d files, not %+v with %d", state, count, wanted, files)
	}
}

func TestWhatIsNotCommittedAndNotPushed(t *testing.T) {
	b := newBench(t)
	b.git(b.folder, "init", "-q", "-b", "main")
	place, err := b.program.Locate(t.Context(), b.folder)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.program.State(t.Context(), place); !errors.Is(err, ErrNoCommit) {
		t.Fatalf("a repository without a commit gives %v", err)
	}
	b.repository(map[string]string{"a.txt": "one\n", ".gitignore": ".env\n"})
	b.write(".env", "secret\n")
	b.wantState(State{Branch: "main"}, 0)

	b.git(b.folder, "remote", "add", "origin", "https://someone:token@github.com/someone/shop.git?key=1")
	b.git(b.folder, "update-ref", "refs/remotes/origin/main", "HEAD")
	b.git(b.folder, "checkout", "-q", "-b", "agent/fix")
	b.write("a.txt", "two\n")
	b.write("in/new.txt", "new\n")
	pushed := State{Branch: "agent/fix", HasRemote: true, Remote: "github.com/someone/shop"}
	b.wantState(pushed, 2)

	b.git(b.folder, "add", "-A")
	b.git(b.folder, "commit", "-q", "-m", "fix")
	waiting := pushed
	waiting.Unpushed = 1
	b.wantState(waiting, 0)
	b.git(b.folder, "update-ref", "refs/remotes/origin/agent/fix", "HEAD")
	b.wantState(pushed, 0)

	b.git(b.folder, "checkout", "-q", "--detach")
	nowhere := pushed
	nowhere.Branch = ""
	b.wantState(nowhere, 0)
}

func TestABranchBelongsToWhereItIsPushed(t *testing.T) {
	b := newBench(t)
	b.repository(map[string]string{"a.txt": "one\n"})
	b.git(b.folder, "remote", "add", "origin", "git@github.com:shop/shop.git")
	b.git(b.folder, "remote", "add", "mine", "git@github.com:someone/shop.git")
	for _, one := range []struct{ setting, value, wanted string }{
		{"branch.main.remote", "origin", "github.com/shop/shop"},
		{"branch.main.pushRemote", "mine", "github.com/someone/shop"},
		{"branch.main.pushRemote", "https://token@github.com/other/shop.git", "github.com/other/shop"},
		{"branch.main.pushRemote", "/somewhere/else", ""},
	} {
		b.git(b.folder, "config", one.setting, one.value)
		if state, _ := b.state(); state.Remote != one.wanted || !state.HasRemote {
			t.Errorf("with %s = %s the branch goes to %q", one.setting, one.value, state.Remote)
		}
	}
}

func TestCountingFilesRunsNothingOfTheRepository(t *testing.T) {
	b := newBench(t)
	b.repository(map[string]string{"a.txt": "one\n", ".gitattributes": "*.txt filter=evil\n"})
	mark := filepath.Join(b.home, "ran")
	b.git(b.folder, "config", "filter.evil.clean", "touch "+mark+"; cat")
	b.git(b.folder, "config", "core.fsmonitor", "touch "+mark)
	b.write("a.txt", "changed\n")
	b.wantState(State{Branch: "main"}, 1)
	if _, err := os.Stat(mark); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a program of the repository ran: %v", err)
	}
}
