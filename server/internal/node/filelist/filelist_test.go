package filelist

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/git"
)

func place(t *testing.T, folder string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		file := filepath.Join(folder, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func tracked(t *testing.T) Tracked {
	t.Helper()
	program, err := exec.LookPath("git")
	if err != nil {
		t.Skip("this computer has no git")
	}
	return git.New(program, os.Environ()).Files
}

func run(t *testing.T, folder string, arguments ...string) {
	t.Helper()
	command := exec.CommandContext(t.Context(), "git", arguments...)
	command.Dir = folder
	command.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_SYSTEM="+os.DevNull)
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", arguments, err, output)
	}
}

func wantFiles(t *testing.T, folder string, want ...string) {
	t.Helper()
	found := Of(t.Context(), tracked(t), folder)
	slices.Sort(found.Paths)
	if !found.Complete || !slices.Equal(found.Paths, want) {
		t.Fatalf("found %q, complete %v, want %q", found.Paths, found.Complete, want)
	}
}

func TestWhatGitIgnoresIsLeftOut(t *testing.T) {
	folder := t.TempDir()
	run(t, folder, "init", "--quiet")
	place(t, folder, map[string]string{
		".gitignore": "build/\n*.log\n", "main.go": "", "build/out.js": "", "notes.log": "", "src/ünusual name.ts": "", "src/new.ts": "",
	})
	run(t, folder, "add", "main.go")
	wantFiles(t, folder, ".gitignore", "main.go", "src/new.ts", "src/ünusual name.ts")
	wantFiles(t, filepath.Join(folder, "src"), "new.ts", "ünusual name.ts")
	wantFiles(t, filepath.Join(folder, "build"), "out.js")
}

func TestAFolderWithRepositories(t *testing.T) {
	folder := t.TempDir()
	place(t, folder, map[string]string{"notes.md": "", "node_modules/x/index.js": "", ".worktrees/app-1/a.ts": "", "app/.gitignore": "dist\n", "app/dist/a.js": "", "app/a.ts": ""})
	run(t, filepath.Join(folder, "app"), "init", "--quiet")
	wantFiles(t, folder, "app/.gitignore", "app/a.ts", "notes.md")
	if found := Of(t.Context(), nil, folder); !found.Complete || !slices.Contains(found.Paths, "app/dist/a.js") {
		t.Fatalf("without git found %+v", found)
	}
}

func TestARepositoryRunsNothing(t *testing.T) {
	folder := t.TempDir()
	run(t, folder, "init", "--quiet")
	place(t, folder, map[string]string{"a.txt": "", "watch.sh": "#!/bin/sh\ntouch \"$(dirname \"$0\")/ran\"\n"})
	if err := os.Chmod(filepath.Join(folder, "watch.sh"), 0o700); err != nil {
		t.Fatal(err)
	}
	run(t, folder, "config", "core.fsmonitor", filepath.Join(folder, "watch.sh"))
	wantFiles(t, folder, "a.txt", "watch.sh")
}

func TestLinksAreNotFollowed(t *testing.T) {
	outside, folder := t.TempDir(), t.TempDir()
	place(t, outside, map[string]string{"secret.txt": ""})
	place(t, folder, map[string]string{"a.txt": ""})
	if err := os.Symlink(outside, filepath.Join(folder, "away")); err != nil {
		t.Skip("this computer makes no links")
	}
	wantFiles(t, folder, "a.txt", "away")
}

func TestAFolderThatIsGoneIsNotComplete(t *testing.T) {
	if found := Of(t.Context(), nil, filepath.Join(t.TempDir(), "gone")); found.Complete || len(found.Paths) > 0 {
		t.Fatalf("found %+v", found)
	}
}
