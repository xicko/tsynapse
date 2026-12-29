//go:build darwin || linux

package git

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"
)

type bench struct {
	t         *testing.T
	home      string
	folder    string
	directory string
	path      string
	program   Program
}

func newBench(t *testing.T) *bench {
	t.Helper()
	path, err := exec.LookPath("git")
	if err != nil {
		t.Skip("Git is not installed")
	}
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	b := &bench{t: t, path: path, home: filepath.Join(base, "home"), folder: filepath.Join(base, "work"), directory: filepath.Join(base, "state")}
	for _, folder := range []string{b.home, b.folder, b.directory} {
		if err := os.MkdirAll(folder, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	b.program = New(path, b.environment())
	b.program.signInPatience = until.Patience()
	b.write(filepath.Join("..", "home", ".gitconfig"), "[credential]\n\thelper =\n")
	return b
}

func (b *bench) environment() []string {
	return []string{"HOME=" + b.home, "PATH=" + os.Getenv("PATH"), "GIT_CONFIG_NOSYSTEM=1"}
}

func (b *bench) git(folder string, arguments ...string) string {
	b.t.Helper()
	return b.gitAt("", folder, arguments...)
}

func (b *bench) gitAt(date, folder string, arguments ...string) string {
	b.t.Helper()
	command := exec.CommandContext(b.t.Context(), b.path, arguments...)
	command.Dir = folder
	command.Env = append(b.environment(),
		"GIT_AUTHOR_NAME=Someone", "GIT_AUTHOR_EMAIL=someone@example.com",
		"GIT_COMMITTER_NAME=Someone", "GIT_COMMITTER_EMAIL=someone@example.com",
		"GIT_COMMITTER_DATE="+date, "GIT_ALLOW_PROTOCOL=file")
	output, err := command.CombinedOutput()
	if err != nil {
		b.t.Fatalf("git %v: %v\n%s", arguments, err, output)
	}
	return string(output)
}

func (b *bench) repository(files map[string]string) {
	b.t.Helper()
	b.git(b.folder, "init", "-q", "-b", "main")
	for path, content := range files {
		b.write(path, content)
	}
	b.git(b.folder, "add", "-A")
	b.git(b.folder, "commit", "-q", "--allow-empty", "-m", "first")
}

func (b *bench) write(path, content string) {
	b.t.Helper()
	full := filepath.Join(b.folder, filepath.FromSlash(path))
	if err := os.MkdirAll(filepath.Dir(full), 0o700); err != nil {
		b.t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
		b.t.Fatal(err)
	}
}

func (b *bench) remove(path string) {
	b.t.Helper()
	if err := os.RemoveAll(filepath.Join(b.folder, filepath.FromSlash(path))); err != nil {
		b.t.Fatal(err)
	}
}

func (b *bench) move(from, to string) {
	b.t.Helper()
	target := filepath.Join(b.folder, filepath.FromSlash(to))
	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		b.t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(b.folder, filepath.FromSlash(from)), target); err != nil {
		b.t.Fatal(err)
	}
}

func (b *bench) begin() Baseline {
	b.t.Helper()
	return b.beginIn(b.folder)
}

func (b *bench) beginIn(folder string) Baseline {
	b.t.Helper()
	baseline, err := b.program.Begin(b.t.Context(), b.directory, folder)
	if err != nil {
		b.t.Fatalf("begin: %v", explained(err))
	}
	return baseline
}

func explained(err error) string {
	if failed, ok := errors.AsType[*failure](err); ok {
		return err.Error() + ": " + failed.reason
	}
	return err.Error()
}

func (b *bench) changes(baseline Baseline) Changes {
	b.t.Helper()
	changes, err := b.program.Changes(b.t.Context(), b.directory, baseline)
	if err != nil {
		b.t.Fatalf("changes: %v", explained(err))
	}
	return changes
}

func (b *bench) diff(baseline Baseline, path, from string) string {
	b.t.Helper()
	lines, err := b.program.Diff(b.t.Context(), b.directory, baseline, path, from)
	if err != nil {
		b.t.Fatalf("diff: %v", explained(err))
	}
	return strings.Join(lines, "\n")
}

func (b *bench) expect(baseline Baseline, wanted ...string) {
	b.t.Helper()
	var found []string
	for _, file := range b.changes(baseline).Files {
		found = append(found, told(file))
	}
	if !slices.Equal(found, wanted) {
		b.t.Fatalf("found\n%s\nwanted\n%s", strings.Join(found, "\n"), strings.Join(wanted, "\n"))
	}
}

func told(file File) string {
	kinds := map[Kind]string{Changed: "changed", Created: "created", Deleted: "deleted", Moved: "moved"}
	text := fmt.Sprintf("%s %s +%d -%d", kinds[file.Kind], file.Path, file.Added, file.Removed)
	if file.From != "" {
		text += " from " + file.From
	}
	if file.Binary {
		text += " binary"
	}
	if file.Large {
		text += " large"
	}
	return text
}

func fingerprint(t *testing.T, folder string) map[string]string {
	t.Helper()
	found := map[string]string{}
	err := filepath.WalkDir(folder, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		details, err := entry.Info()
		if err != nil {
			return err
		}
		text := details.Mode().String() + " " + details.ModTime().Format(time.RFC3339Nano)
		if details.Mode().IsRegular() {
			content, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			sum := sha256.Sum256(content)
			text += " " + hex.EncodeToString(sum[:])
		}
		found[path] = text
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return found
}
