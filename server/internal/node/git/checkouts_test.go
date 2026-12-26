//go:build darwin || linux

package git

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func (b *bench) checkouts(folder string) []Checkout {
	b.t.Helper()
	found, err := b.program.Checkouts(b.t.Context(), folder)
	if err != nil {
		b.t.Fatalf("the checkouts: %v", explained(err))
	}
	return found
}

func TestEveryCheckoutOfARepositoryIsNamed(t *testing.T) {
	b := newBench(t)
	b.repository(map[string]string{"a.txt": "one\n"})
	commit := strings.TrimSpace(b.git(b.folder, "rev-parse", "HEAD"))
	beside := func(name string) string { return filepath.Join(filepath.Dir(b.folder), name) }
	b.git(b.folder, "worktree", "add", "-q", "-b", "fix/cart", beside("with a space"))
	b.git(b.folder, "worktree", "add", "-q", "--detach", beside("loose"))
	b.git(b.folder, "worktree", "add", "-q", "-b", "kept", beside("kept"))
	b.git(b.folder, "worktree", "lock", "--reason", "branch refs/heads/other", beside("kept"))
	b.git(b.folder, "worktree", "add", "-q", "-b", "gone", beside("gone"))
	if err := os.RemoveAll(beside("gone")); err != nil {
		t.Fatal(err)
	}
	wanted := []Checkout{
		{Path: b.folder, Branch: "main", Commit: commit, Main: true},
		{Path: beside("with a space"), Branch: "fix/cart", Commit: commit},
		{Path: beside("loose"), Commit: commit},
		{Path: beside("kept"), Branch: "kept", Commit: commit, Locked: true},
		{Path: beside("gone"), Branch: "gone", Commit: commit, Gone: true},
	}
	byPath := func(left, right Checkout) int { return strings.Compare(left.Path, right.Path) }
	slices.SortFunc(wanted, byPath)
	for _, folder := range []string{b.folder, beside("kept")} {
		found := b.checkouts(folder)
		slices.SortFunc(found, byPath)
		if !slices.Equal(found, wanted) {
			t.Errorf("from %s the checkouts are %+v, not %+v", filepath.Base(folder), found, wanted)
		}
	}
}

func TestABareRepositoryIsNoCheckout(t *testing.T) {
	b := newBench(t)
	b.repository(map[string]string{"a.txt": "one\n"})
	bare, tree := filepath.Join(filepath.Dir(b.folder), "shop.git"), filepath.Join(filepath.Dir(b.folder), "tree")
	b.git(b.folder, "clone", "-q", "--bare", b.folder, bare)
	b.git(bare, "worktree", "add", "-q", "-b", "fix", tree)
	if found := b.checkouts(tree); len(found) != 1 || found[0].Path != tree || found[0].Main {
		t.Fatalf("the checkouts are %+v", found)
	}
}

func TestARepositoryWithoutACommitHasACheckout(t *testing.T) {
	b := newBench(t)
	b.git(b.folder, "init", "-q", "-b", "main")
	if found := b.checkouts(b.folder); !slices.Equal(found, []Checkout{{Path: b.folder, Branch: "main", Main: true}}) {
		t.Fatalf("the checkouts are %+v", found)
	}
}
