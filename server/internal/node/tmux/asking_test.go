//go:build darwin || linux

package tmux

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestAnAnswerIsReadToItsEndOnABusyComputer(t *testing.T) {
	program := filepath.Join(t.TempDir(), "tmux")
	if err := os.WriteFile(program, []byte("#!/bin/sh\nsleep 1 &\necho answered\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	server := Server{
		find:  func(context.Context) (string, error) { return program, nil },
		where: func() []string { return []string{"-L", "none"} },
	}
	if answer, err := server.run(t.Context(), "list-sessions"); err != nil || answer != "answered\n" {
		t.Fatalf("the answer is %q, %v", answer, err)
	}
}
