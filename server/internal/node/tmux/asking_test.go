//go:build darwin || linux

package tmux

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/executabletest"
)

func answeringWith(t *testing.T, script string) Server {
	t.Helper()
	program := filepath.Join(t.TempDir(), "tmux")
	if err := executabletest.WriteFile(program, []byte("#!/bin/sh\n"+script+"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	return Server{
		find:  func(context.Context) (string, error) { return program, nil },
		where: func() []string { return []string{"-L", "none"} },
	}
}

func TestOnlyATmuxThatSaysSoHasNoServer(t *testing.T) {
	for script, isMissing := range map[string]bool{"exit 1": true, "kill -9 $$": false, "exec yes": false} {
		if _, err := answeringWith(t, script).List(t.Context()); err == nil || errors.Is(err, ErrNotRunning) != isMissing {
			t.Errorf("%s: %v", script, err)
		}
	}
}

func TestAnAnswerCountsAlsoWhenItsOutputClosesTooLate(t *testing.T) {
	t.Parallel()
	answer, err := answeringWith(t, "sleep 6 &\necho answered").run(t.Context(), "list-sessions")
	if err != nil || answer != "answered\n" {
		t.Fatalf("the answer is %q, %v", answer, err)
	}
}
