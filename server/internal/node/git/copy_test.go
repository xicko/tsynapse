//go:build darwin || linux

package git

import (
	"os"
	"path/filepath"
	"testing"
)

func TestACopiedWorktreeHasTheFilesOfNow(t *testing.T) {
	b := newBench(t)
	b.repository(map[string]string{
		"kept.txt": "one\n", "changed.txt": "one\n", "gone/file.txt": "one\n", "folder/file.txt": "one\n", "file": "one\n", "run.sh": "one\n", ".gitignore": "secret\n",
	})
	source := b.in(b.made("main"))
	source.write("committed.txt", "two\n")
	source.git(source.folder, "add", "-A")
	source.git(source.folder, "commit", "-q", "-m", "second")
	source.write("changed.txt", "two\n")
	source.write("staged.txt", "two\n")
	source.git(source.folder, "add", "staged.txt")
	source.write("secret", "key\n")
	source.write("new/deep/file.txt", "two\n")
	source.remove("gone")
	source.remove("folder")
	source.write("folder", "a file now\n")
	source.remove("file")
	source.write("file/inside.txt", "a folder now\n")
	outside := filepath.Join(b.home, "outside.txt")
	if err := os.WriteFile(outside, []byte("not ours\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Join(source.folder, "run.sh"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(source.folder, "link")); err != nil {
		t.Fatal(err)
	}
	source.git(source.folder, "init", "-q", "nested")
	source.write("nested/file.txt", "of another repository\n")

	made, err := b.program.CopyWorktree(t.Context(), filepath.Join(b.directory, "making"), source.folder, Worktree{
		Folder: b.folder, Path: filepath.Join(filepath.Dir(b.folder), "copy"), Branch: "agent-shop-2",
	})
	if err != nil {
		t.Fatalf("copy a worktree: %v", explained(err))
	}
	copied := b.in(made)
	want := " M changed.txt\n D file\n D folder/file.txt\n D gone/file.txt\n M run.sh\n?? folder\n?? link\n?? new/\n?? staged.txt\n"
	if status := copied.git(copied.folder, "status", "--porcelain"); status != want {
		t.Errorf("the status is\n%swant\n%s", status, want)
	}
	if subject := copied.git(copied.folder, "log", "-1", "--format=%s %D"); subject != "second HEAD -> agent-shop-2, agent-shop-1\n" {
		t.Errorf("the copy begins at %q", subject)
	}
	for name, content := range map[string]string{"changed.txt": "two\n", "folder": "a file now\n", "file/inside.txt": "a folder now\n", "new/deep/file.txt": "two\n", "staged.txt": "two\n"} {
		if found, err := os.ReadFile(filepath.Join(copied.folder, filepath.FromSlash(name))); err != nil || string(found) != content {
			t.Errorf("%s has %q, %v", name, found, err)
		}
	}
	if target, err := os.Readlink(filepath.Join(copied.folder, "link")); err != nil || target != outside {
		t.Errorf("the link leads to %q, %v", target, err)
	}
	for _, name := range []string{"secret", "nested"} {
		if _, err := os.Lstat(filepath.Join(copied.folder, name)); !os.IsNotExist(err) {
			t.Errorf("%s came along: %v", name, err)
		}
	}
}
