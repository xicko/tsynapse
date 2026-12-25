package repositories

import (
	"os/exec"
	"path/filepath"
	"testing"
)

func TestAWorktreeBelongsToItsRepository(t *testing.T) {
	t.Parallel()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	shop, tree := filepath.Join(root, "shop"), filepath.Join(root, "elsewhere", "tree")
	for _, arguments := range [][]string{
		{"init", "-q", shop},
		{"-C", shop, "-c", "user.name=Ada", "-c", "user.email=ada@example.com", "commit", "-q", "--allow-empty", "-m", "begin"},
		{"-C", shop, "worktree", "add", "-q", tree},
	} {
		if output, err := exec.CommandContext(t.Context(), "git", arguments...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v, %s", arguments, err, output)
		}
	}
	for folder, want := range map[string]string{
		shop:                             shop,
		filepath.Join(shop, "src", "ui"): shop,
		tree:                             shop,
		filepath.Join(tree, "src"):       shop,
		filepath.Join(root, "notes"):     filepath.Join(root, "notes"),
	} {
		if got := Around(folder); got != want {
			t.Errorf("Around(%q) = %q, want %q", folder, got, want)
		}
	}
}
