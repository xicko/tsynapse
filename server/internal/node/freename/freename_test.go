package freename_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/freename"
)

func TestAMoveNeverReplaces(t *testing.T) {
	t.Parallel()
	here, there := t.TempDir(), t.TempDir()
	write := func(path, content string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(here, "a"), "new")
	write(filepath.Join(there, "a"), "old")
	from, err := freename.Open(here)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = from.Close() }()
	to, err := freename.Open(there)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = to.Close() }()
	if err := freename.Move(from, "a", to, "a"); !errors.Is(err, fs.ErrExist) {
		t.Errorf("a taken name gives %v", err)
	}
	if err := freename.Move(from, "a", to, "b"); err != nil {
		t.Fatal(err)
	}
	if err := freename.Move(from, "a", to, "c"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("nothing to move gives %v", err)
	}
	old, first := os.ReadFile(filepath.Join(there, "a"))
	moved, second := os.ReadFile(filepath.Join(there, "b"))
	if string(old) != "old" || string(moved) != "new" || errors.Join(first, second) != nil {
		t.Errorf("the files are %q and %q", old, moved)
	}
}
