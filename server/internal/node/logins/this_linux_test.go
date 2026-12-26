package logins

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestAJournalctlThatHangsIsLeft(t *testing.T) {
	folder := t.TempDir()
	program := "#!/bin/sh\necho first\nsleep 20 &\nwait\n"
	if err := os.WriteFile(filepath.Join(folder, "journalctl"), []byte(program), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", folder+string(os.PathListSeparator)+os.Getenv("PATH"))
	ctx, end := context.WithCancel(t.Context())
	defer end()
	began := time.Now()
	var lines []string
	err := readJournal(ctx, nil, func(line []byte) {
		lines = append(lines, string(line))
		end()
	})
	if !errors.Is(err, context.Canceled) || len(lines) != 1 {
		t.Errorf("read %q, %v", lines, err)
	}
	if took := time.Since(began); took > 10*time.Second {
		t.Errorf("it waited %v for a journal that hangs", took)
	}
}
