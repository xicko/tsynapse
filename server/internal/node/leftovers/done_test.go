//go:build darwin || linux

package leftovers

import (
	"errors"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func tomorrow() time.Time { return time.Now().Add(quietFor + time.Hour) }

func (b *bench) isAllowed(path string) bool { return strings.HasPrefix(path, b.at("work")+"/") }

func (b *bench) reason(now time.Time) Reason {
	b.t.Helper()
	worktree, isThere := b.look()["tree"]
	if !isThere {
		b.t.Fatal("the worktree is not found")
	}
	reason, err := worktree.WhyItStays(b.t.Context(), b.program, now)
	if err != nil {
		b.t.Fatal(err)
	}
	return reason
}

func (b *bench) tryGit(arguments ...string) {
	b.t.Helper()
	command := exec.CommandContext(b.t.Context(), b.path, arguments...)
	command.Dir, command.Env = b.base, []string{"HOME=" + b.base, "PATH=" + os.Getenv("PATH"), "GIT_CONFIG_NOSYSTEM=1", "GIT_EDITOR=true"}
	_ = command.Run()
}

func TestOnlyWhatIsSurelyDoneMayGo(t *testing.T) {
	t.Parallel()
	for name, one := range map[string]struct {
		change func(b *bench, folder string)
		want   Reason
	}{
		"nothing in it":       {func(*bench, string) {}, SurelyDone},
		"what a tool makes":   {func(b *bench, _ string) { b.write("work/tree/node_modules/a.js", "again") }, SurelyDone},
		"detached and merged": {func(b *bench, folder string) { b.git("-C", folder, "checkout", "-q", "--detach") }, SurelyDone},
		"a new file":          {func(b *bench, _ string) { b.write("work/tree/new.txt", "new") }, NotCommitted},
		"a changed file":      {func(b *bench, _ string) { b.write("work/tree/.gitignore", "node_modules/\n.env\n*.log\n") }, NotCommitted},
		"a file in the index": {func(b *bench, folder string) { b.write("work/tree/new.txt", "new"); b.git("-C", folder, "add", "-A") }, NotCommitted},
		"a deleted file":      {func(b *bench, _ string) { b.remove("work/tree/.gitignore") }, NotCommitted},
		"a repository in it":  {func(b *bench, folder string) { b.git("init", "-q", filepath.Join(folder, "other")) }, NotCommitted},
		"a key":               {func(b *bench, _ string) { b.write("work/tree/.env", "KEY=1") }, IgnoredFiles},
		"a commit":            {func(b *bench, folder string) { b.commitIn(folder) }, NotMerged},
		"a pushed commit":     {func(b *bench, folder string) { b.commitIn(folder); b.git("-C", folder, "push", "-q", "origin", "tree") }, NotMerged},
		"a commit on nothing": {func(b *bench, folder string) { b.git("-C", folder, "checkout", "-q", "--detach"); b.commitIn(folder) }, NotMerged},
		"no remote":           {func(b *bench, _ string) { b.git("-C", b.at("work/shop"), "remote", "remove", "origin") }, NoMainBranch},
		"a lock":              {func(b *bench, folder string) { b.git("-C", folder, "worktree", "lock", folder) }, Locked},
		"another repository": {func(b *bench, _ string) {
			b.git("init", "-q", b.at("work/other"))
			b.write("work/tree/.git", "gitdir: "+b.at("work/other/.git")+"\n")
		}, Unreadable},
		"a hidden change": {func(b *bench, folder string) {
			b.git("-C", folder, "update-index", "--assume-unchanged", ".gitignore")
			b.write("work/tree/.gitignore", "changed")
		}, HiddenFiles},
		"a file left out": {func(b *bench, folder string) {
			b.git("-C", folder, "update-index", "--skip-worktree", ".gitignore")
			b.write("work/tree/.gitignore", "changed")
		}, HiddenFiles},
		"a rebase that waits":  {func(b *bench, folder string) { b.stopInRebase(folder) }, Unfinished},
		"a search for a fault": {func(b *bench, folder string) { b.git("-C", folder, "bisect", "start") }, Unfinished},
		"a folder to read": {func(b *bench, _ string) {
			b.write("work/tree/node_modules/a/b.js", "again")
			b.protect("work/tree/node_modules/a")
		}, CannotBeRemoved},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			one.change(b, b.worktree("work/tree"))
			if got := b.reason(tomorrow()); got != one.want {
				t.Fatalf("the reason to stay is %q, not %q", got, one.want)
			}
			done := Done(t.Context(), b.program, b.found(), b.isAllowed, tomorrow())
			if want := one.want == SurelyDone; len(done) == 1 != want {
				t.Fatalf("%d worktrees are done", len(done))
			}
		})
	}
}

func TestWhatChangedTodayStays(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.worktree("work/tree")
	if got := b.reason(time.Now().Add(quietFor - time.Hour)); got != ChangedLately {
		t.Fatalf("a worktree of today stays because of %q", got)
	}
	later := tomorrow().Add(-time.Hour)
	b.write("work/tree/node_modules/deep/down/a.js", "again")
	if err := os.Chtimes(b.at("work/tree/node_modules/deep/down/a.js"), later, later); err != nil {
		t.Fatal(err)
	}
	if got := b.reason(tomorrow()); got != ChangedLately {
		t.Fatalf("a build of the last hour does not count, the reason is %q", got)
	}
}

func TestTheMainBranchAndTheRepositoryItselfStay(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.git("-C", b.at("work/shop"), "checkout", "-q", "--detach")
	b.git("-C", b.at("work/shop"), "worktree", "add", "-q", b.at("work/tree"), "main")
	if got := b.reason(tomorrow()); got != MainBranch {
		t.Fatalf("the worktree with the main branch stays because of %q", got)
	}
	for _, done := range Done(t.Context(), b.program, b.found(), b.isAllowed, tomorrow()) {
		t.Errorf("%s would go", done.Path)
	}
}

func TestAFolderOutsideOfTheFoldersForAgentsStays(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.worktree("outside")
	if done := Done(t.Context(), b.program, b.found(), b.isAllowed, tomorrow()); len(done) != 0 {
		t.Fatalf("%s would go", done[0].Path)
	}
}

func TestAWorktreeWithAProgramInItStays(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	folder := b.worktree("work/tree")
	b.write("work/tree/node_modules/deep/a.js", "again")
	command := exec.CommandContext(t.Context(), "cat")
	command.Dir = filepath.Join(folder, "node_modules", "deep")
	input, err := command.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	if got := b.reason(tomorrow()); got != InUse {
		t.Errorf("a worktree with a running program stays because of %q", got)
	}
	if err := input.Close(); err != nil {
		t.Error(err)
	}
	if err := command.Wait(); err != nil {
		t.Error(err)
	}
	if got := b.reason(tomorrow()); got != SurelyDone {
		t.Errorf("after the program it stays because of %q", got)
	}
}

func TestRemovingTakesTheFolderAndItsBranchAndNothingElse(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.worktree("work/other")
	b.worktree("work/tree")
	tree := b.look()["tree"]
	if err := Remove(t.Context(), b.program, tree); err != nil {
		t.Fatal(err)
	}
	if names := slices.Sorted(maps.Keys(b.look())); !slices.Equal(names, []string{"other"}) {
		t.Fatalf("the worktrees are %q", names)
	}
	if _, err := os.Lstat(tree.Path); !os.IsNotExist(err) {
		t.Errorf("the folder is still there: %v", err)
	}
	if branches := b.branches(); !slices.Equal(branches, []string{"main", "other"}) {
		t.Errorf("the branches are %q", branches)
	}
}

func TestABranchThatWentOnStaysWithItsCommit(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	folder := b.worktree("work/tree")
	tree := b.look()["tree"]
	b.git("-C", folder, "checkout", "-q", "--detach")
	b.commitIn(folder)
	b.git("-C", folder, "branch", "-f", "tree", "HEAD")
	b.git("-C", folder, "branch", "other", "HEAD")
	b.git("-C", folder, "checkout", "-q", "--detach", "main")
	if err := Remove(t.Context(), b.program, tree); err != nil {
		t.Fatal(err)
	}
	if branches := b.branches(); !slices.Equal(branches, []string{"main", "other", "tree"}) {
		t.Fatalf("the branches are %q", branches)
	}
}

func TestWhatCameAfterTheLookStays(t *testing.T) {
	t.Parallel()
	for name, work := range map[string]func(b *bench, folder string){
		"a file":   func(b *bench, _ string) { b.write("work/tree/new.txt", "new") },
		"a commit": func(b *bench, folder string) { b.commitIn(folder) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			folder := b.worktree("work/tree")
			before := b.look()["tree"]
			work(b, folder)
			if err := Remove(t.Context(), b.program, before); !errors.Is(err, ErrChanged) {
				t.Errorf("the answer is %v", err)
			}
			if _, isThere := b.look()["tree"]; !isThere {
				t.Fatal("the worktree is gone")
			}
		})
	}
}

func TestWhatWasRemovedComesBackAsItWas(t *testing.T) {
	t.Parallel()
	for name, prepare := range map[string]func(b *bench, folder string){
		"on its branch":  func(*bench, string) {},
		"on no branch":   func(b *bench, folder string) { b.git("-C", folder, "checkout", "-q", "--detach") },
		"branch is back": func(b *bench, _ string) {},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			prepare(b, b.worktree("work/tree"))
			before := b.look()["tree"]
			if err := Remove(t.Context(), b.program, before); err != nil {
				t.Fatal(err)
			}
			if name == "branch is back" {
				b.git("-C", b.at("work/shop"), "branch", "tree")
			}
			if err := BringBack(t.Context(), b.program, t.TempDir(), RemovedFrom(before, time.Now())); err != nil {
				t.Fatal(err)
			}
			after := b.look()["tree"]
			if after.Path != before.Path || after.Branch != before.Branch || after.Commit != before.Commit || after.Files != 0 || after.Unread {
				t.Fatalf("it came back as %+v, it was %+v", after, before)
			}
		})
	}
}

func TestNothingIsWrittenOverWhenAWorktreeComesBack(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.worktree("work/tree")
	before := b.look()["tree"]
	if err := Remove(t.Context(), b.program, before); err != nil {
		t.Fatal(err)
	}
	b.write("work/tree/mine.txt", "mine")
	if err := BringBack(t.Context(), b.program, t.TempDir(), RemovedFrom(before, time.Now())); err == nil {
		t.Fatal("a folder that is there again was used")
	}
	if content, err := os.ReadFile(b.at("work/tree/mine.txt")); err != nil || string(content) != "mine" {
		t.Fatalf("the file there is %q, %v", content, err)
	}
	b.remove("work/tree")
	b.git("-C", b.at("work/shop"), "checkout", "-q", "-b", "tree")
	b.commitIn(b.at("work/shop"))
	if err := BringBack(t.Context(), b.program, t.TempDir(), RemovedFrom(before, time.Now())); err == nil {
		t.Fatal("a branch that went on was taken")
	}
}
