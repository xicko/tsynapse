//go:build darwin || linux

package git

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestGitItselfKeepsAWorktreeThatIsNotClean(t *testing.T) {
	t.Parallel()
	for name, one := range map[string]struct {
		prepare func(b *bench, made Worktree)
		isKept  bool
	}{
		"nothing changed":  {prepare: func(*bench, Worktree) {}},
		"a file of a tool": {prepare: func(b *bench, _ Worktree) { b.write("node_modules/tool.js", "made") }},
		"a new file":       {prepare: func(b *bench, _ Worktree) { b.write("new.txt", "new") }, isKept: true},
		"a changed file":   {prepare: func(b *bench, _ Worktree) { b.write("a.txt", "two\n") }, isKept: true},
		"a new file in a repository that does not show it": {prepare: func(b *bench, made Worktree) {
			b.git(made.Path, "config", "status.showUntrackedFiles", "no")
			b.write("new.txt", "new")
		}, isKept: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			b.repository(map[string]string{"a.txt": "one\n", ".gitignore": "node_modules/\n"})
			made := b.made("main")
			one.prepare(b.in(made), made)
			err := b.program.RemoveCleanWorktree(t.Context(), made)
			if errors.Is(err, ErrNotClean) != one.isKept || err != nil && !one.isKept {
				t.Fatalf("the answer is %v", err)
			}
			if _, err := os.Lstat(made.Path); os.IsNotExist(err) == one.isKept {
				t.Fatalf("the folder is there: %v", err)
			}
		})
	}
}

func TestRemovingACleanWorktreeRunsNoFilter(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.repository(map[string]string{"a.txt": "one\n", ".gitattributes": "*.txt filter=spy\n"})
	made := b.made("main")
	told := filepath.Join(t.TempDir(), "ran")
	b.git(made.Path, "config", "filter.spy.clean", "touch '"+told+"'; cat")
	b.git(made.Path, "config", "filter.spy.required", "true")
	later := time.Now().Add(time.Hour)
	if err := os.Chtimes(filepath.Join(made.Path, "a.txt"), later, later); err != nil {
		t.Fatal(err)
	}
	if err := b.program.RemoveCleanWorktree(t.Context(), made); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(told); !os.IsNotExist(err) {
		t.Fatalf("a filter of the repository ran: %v", err)
	}
}
