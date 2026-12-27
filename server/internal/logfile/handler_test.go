package logfile

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestALogNamesNoFileOrFolder(t *testing.T) {
	t.Parallel()
	private := filepath.Join(t.TempDir(), "letters", "to a friend.txt")
	_, missing := os.ReadFile(private)
	renamed := os.Rename(private, private+" 2")
	for what, err := range map[string]error{
		"alone":   missing,
		"wrapped": fmt.Errorf("look at a file: %w", missing),
		"joined":  errors.Join(errors.New("the disk is away"), fmt.Errorf("move a file: %w", renamed), missing),
		"nested":  &fs.PathError{Op: "read", Path: private, Err: missing},
	} {
		var output strings.Builder
		slog.New(NewHandler(&output, slog.LevelInfo)).WithGroup("more").Warn("a file did not arrive", "error", err, "bytes", 7)
		written := output.String()
		if strings.Contains(written, "letters") || strings.Contains(written, "friend") {
			t.Errorf("%s: the log names a file: %s", what, written)
		}
		if !errors.Is(err, fs.ErrNotExist) || !strings.Contains(written, "no such file") && !strings.Contains(written, "cannot find") {
			t.Errorf("%s: the log does not say what is wrong: %s", what, written)
		}
		if !strings.Contains(written, `"bytes":7`) {
			t.Errorf("%s: the log lost a number: %s", what, written)
		}
	}
}

func TestALogKeepsWhatAnErrorWasAbout(t *testing.T) {
	t.Parallel()
	_, missing := os.ReadFile(filepath.Join(t.TempDir(), "gone"))
	if said, want := Say(fmt.Errorf("TSYN_RECEIVE_DIR: %w", missing)), "TSYN_RECEIVE_DIR: open: "; !strings.HasPrefix(said, want) {
		t.Fatalf("said %q, want it to begin with %q", said, want)
	}
}
