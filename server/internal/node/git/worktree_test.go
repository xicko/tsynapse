//go:build darwin || linux

package git

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/executabletest"
)

func (b *bench) worktree(base string) (Worktree, error) {
	b.t.Helper()
	return b.program.AddWorktree(b.t.Context(), filepath.Join(b.directory, "making"), base, Worktree{
		Folder: b.folder, Path: filepath.Join(filepath.Dir(b.folder), "tree"), Branch: "agent-shop-1",
	})
}

func (b *bench) made(base string) Worktree {
	b.t.Helper()
	made, err := b.worktree(base)
	if err != nil {
		b.t.Fatalf("make a worktree: %v", explained(err))
	}
	return made
}

func (b *bench) left(worktree Worktree) Left {
	b.t.Helper()
	left, err := b.program.LookAtWorktree(b.t.Context(), filepath.Join(b.directory, "looking"), worktree)
	if err != nil {
		b.t.Fatalf("look at a worktree: %v", explained(err))
	}
	return left
}

func (b *bench) in(worktree Worktree) *bench {
	other := *b
	other.folder = worktree.Path
	return &other
}

func numbered(pattern string, count int) []string {
	names := make([]string, 0, count)
	for number := range count {
		names = append(names, fmt.Sprintf(pattern, number))
	}
	return names
}

func TestBranchesComeNewestFirst(t *testing.T) {
	b := newBench(t)
	b.git(b.folder, "init", "-q", "-b", "main")
	if branches, err := b.program.Branches(t.Context(), b.folder); err != nil || len(branches) != 0 {
		t.Fatalf("a repository without a commit has %v, %v", branches, err)
	}
	b.repository(map[string]string{"a.txt": "one\n"})
	b.git(b.folder, "branch", "side/way")
	b.git(b.folder, "update-ref", "refs/remotes/origin/next", "HEAD")
	b.git(b.folder, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/next")
	branches, err := b.program.Branches(t.Context(), b.folder)
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]bool{}
	for _, branch := range branches {
		found[branch.Name] = branch.Current
	}
	if !maps.Equal(found, map[string]bool{"main": true, "side/way": false, "origin/next": false}) {
		t.Fatalf("the branches are %v", found)
	}
}

func TestAWorktreeHasTheFilesOfItsBranch(t *testing.T) {
	b := newBench(t)
	b.repository(map[string]string{"a.txt": "main\n", "in/b.txt": "main\n", ".gitignore": ".env\n"})
	b.git(b.folder, "checkout", "-q", "-b", "side")
	b.write("a.txt", "side\n")
	b.git(b.folder, "commit", "-qam", "side")
	b.git(b.folder, "checkout", "-q", "main")
	b.write("a.txt", "not committed\n")
	b.write(".env", "secret\n")
	before := fingerprint(t, filepath.Join(b.folder, "in"))
	index := fingerprint(t, filepath.Join(b.folder, ".git", "index"))

	made := b.made("side")
	content, err := os.ReadFile(filepath.Join(made.Path, "a.txt"))
	if err != nil || string(content) != "side\n" {
		t.Fatalf("the worktree has %q, %v", content, err)
	}
	if _, err := os.Stat(filepath.Join(made.Path, ".env")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("an ignored file came along: %v", err)
	}
	if !maps.Equal(before, fingerprint(t, filepath.Join(b.folder, "in"))) || !maps.Equal(index, fingerprint(t, filepath.Join(b.folder, ".git", "index"))) {
		t.Fatal("the folder of the owner was changed")
	}
	if status := b.git(made.Path, "status", "--porcelain", "--branch"); status != "## agent-shop-1\n" {
		t.Fatalf("git sees %q", status)
	}
	if status := b.git(b.folder, "status", "--porcelain", "--branch"); status != "## main\n M a.txt\n" {
		t.Fatalf("the owner sees %q", status)
	}
	if left := b.left(made); !left.IsClean() || left.Commits != 0 {
		t.Fatalf("a new worktree has %+v", left)
	}
	if err := b.program.RemoveWorktree(t.Context(), made, true); err != nil {
		t.Fatal(explained(err))
	}
	if list := b.git(b.folder, "worktree", "list"); strings.Contains(list, made.Path) {
		t.Fatalf("the worktree is still listed: %s", list)
	}
	if branches := b.git(b.folder, "branch", "--list", "agent*"); branches != "" {
		t.Fatalf("the branch stays: %s", branches)
	}
}

func TestAWorktreeOfAFolderInside(t *testing.T) {
	b := newBench(t)
	b.repository(map[string]string{"in/b.txt": "one\n"})
	b.git(b.folder, "checkout", "-q", "--orphan", "empty")
	b.git(b.folder, "rm", "-rqf", ".")
	b.git(b.folder, "commit", "-q", "--allow-empty", "-m", "empty")
	b.git(b.folder, "checkout", "-q", "main")
	top := b.folder
	b.folder = filepath.Join(top, "in")
	made := b.made("main")
	if made.Folder != filepath.Join(made.Path, "in") || made.Repository != top {
		t.Fatalf("the worktree is %+v", made)
	}
	if err := b.program.RemoveWorktree(t.Context(), made, true); err != nil {
		t.Fatal(explained(err))
	}
	if _, err := b.worktree("empty"); !errors.Is(err, ErrNoSuchFolder) {
		t.Fatalf("a branch without the folder gave %v", err)
	}
	if _, err := os.Stat(made.Path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("something stays behind: %v", err)
	}
	for _, name := range []string{"missing", "--detach", "HEAD", "main~0", "refs/heads/main", ""} {
		if _, err := b.worktree(name); !errors.Is(err, ErrNoBranch) {
			t.Errorf("the branch %q gave %v", name, err)
		}
	}
}

func TestWhatAWorktreeHoldsIsCounted(t *testing.T) {
	for name, one := range map[string]struct {
		change func(b *bench)
		left   Left
	}{
		"a changed file": {func(b *bench) { b.write("a.txt", "two\n") }, Left{Files: 1}},
		"a staged file":  {func(b *bench) { b.write("a.txt", "two\n"); b.git(b.folder, "add", "-A") }, Left{Files: 1}},
		"a new file":     {func(b *bench) { b.write("new.txt", "two\n") }, Left{Files: 1}},
		"a deleted file": {func(b *bench) { b.remove("a.txt") }, Left{Files: 1}},
		"ignored files": {func(b *bench) {
			for _, name := range []string{".env", "in/.env.test", "in/x.log", "secrets/deep/shop.key", "secrets/notes.txt", "secrets/old/.git/config", "secrets/old/.git/HEAD", "data/local.db"} {
				b.write(name, "two\n")
			}
		}, Left{Ignored: []string{".env", "data/local.db", "in/.env.test", "in/x.log", "secrets/notes.txt", "secrets/deep/shop.key", "secrets/old/.git"}, IgnoredCount: 7}},
		"what a tool makes again": {func(b *bench) {
			for _, name := range []string{"node_modules/a/.env", "secrets/Node_Modules/a.js", "secrets/.DS_Store", "secrets/a.pyc", "secrets/python/pyvenv.cfg", "secrets/python/a.py", "secrets/made/a.bin"} {
				b.write(name, "two\n")
			}
			b.write("secrets/made/CACHEDIR.TAG", "Signature: 8a477f597d28d172789f06886806bc55\n")
			if err := os.Symlink(b.home, filepath.Join(b.folder, "secrets", "build")); err != nil {
				b.t.Fatal(err)
			}
		}, Left{Builds: []string{"node_modules", "secrets/Node_Modules", "secrets/made", "secrets/python"}}},
		"a build with a file of the repository": {func(b *bench) {
			b.write("node_modules/ours.js", "two\n")
			b.write("node_modules/deep/made.js", "two\n")
			b.git(b.folder, "add", "-f", "node_modules/ours.js")
		}, Left{Files: 1, Ignored: []string{"node_modules/deep/made.js"}, IgnoredCount: 1}},
		"a file with the name of such a folder": {func(b *bench) {
			b.write("secrets/build", "two\n")
			b.write("secrets/notes/CACHEDIR.TAG", "mine\n")
		}, Left{Ignored: []string{"secrets/build", "secrets/notes/CACHEDIR.TAG"}, IgnoredCount: 2}},
		"many ignored files": {func(b *bench) {
			for number := range 30 {
				b.write(fmt.Sprintf("data/%02d/a.sql", number), "two\n")
			}
			b.write("secrets/notes.txt", "two\n")
		}, Left{Ignored: append([]string{"secrets/notes.txt"}, numbered("data/%02d/a.sql", 19)...), IgnoredCount: 31}},
		"a clone inside": {func(b *bench) { b.git(b.folder, "init", "-q", "clone") }, Left{Files: 1}},
		"a commit":       {func(b *bench) { b.git(b.folder, "commit", "-q", "--allow-empty", "-m", "x") }, Left{Commits: 1}},
		"a commit elsewhere": {func(b *bench) {
			b.git(b.folder, "commit", "-q", "--allow-empty", "-m", "x")
			b.git(b.folder, "branch", "saved")
		}, Left{}},
		"a commit without a branch": {func(b *bench) {
			b.git(b.folder, "checkout", "-q", "--detach")
			b.git(b.folder, "commit", "-q", "--allow-empty", "-m", "x")
		}, Left{Loose: 1}},
		"no folder": {func(b *bench) { b.remove(".") }, Left{}},
	} {
		t.Run(name, func(t *testing.T) {
			b := newBench(t)
			b.repository(map[string]string{"a.txt": "one\n", ".gitignore": "*.log\n.env*\n*.db\nnode_modules/\nsecrets/\ndata/\n"})
			made := b.made("main")
			one.change(b.in(made))
			if left := b.left(made); !reflect.DeepEqual(left, one.left) {
				t.Fatalf("the worktree has %+v", left)
			}
			if err := b.program.RemoveWorktree(t.Context(), made, one.left.Commits == 0); err != nil {
				t.Fatal(explained(err))
			}
			if kept := b.git(b.folder, "branch", "--list", "agent-shop-1") != ""; kept != (one.left.Commits > 0) {
				t.Fatalf("the branch is kept = %v", kept)
			}
		})
	}
}

func TestAWorktreeRunsNothingOfTheRepository(t *testing.T) {
	b := newBench(t)
	b.repository(map[string]string{"a.txt": "one\n", ".gitattributes": "* filter=trap\n"})
	sprung := filepath.Join(b.home, "sprung")
	script := "#!/bin/sh\necho \"$0 $*\" >> '" + sprung + "'\ncat\n"
	trap := filepath.Join(b.home, "trap")
	hooks := filepath.Join(b.folder, ".git", "hooks")
	if err := os.MkdirAll(hooks, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{trap, filepath.Join(hooks, "post-checkout"), filepath.Join(hooks, "reference-transaction"), filepath.Join(hooks, "post-index-change")} {
		if err := executabletest.WriteFile(name, []byte(script), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for name, value := range map[string]string{
		"filter.trap.smudge": trap, "filter.trap.clean": trap, "filter.trap.required": "true", "core.fsmonitor": trap,
		"hook.my=trap.command": trap, "hook.my=trap.event": "reference-transaction",
	} {
		b.git(b.folder, "config", name, value)
	}
	made := b.made("main")
	if left := b.left(made); !left.IsClean() {
		t.Fatalf("the worktree has %+v", left)
	}
	if err := b.program.RemoveWorktree(t.Context(), made, true); err != nil {
		t.Fatal(explained(err))
	}
	if ran, err := os.ReadFile(sprung); err == nil {
		t.Fatalf("something of the repository ran:\n%s", ran)
	}
}
