//go:build darwin || linux

package packages

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/printed"
)

func TestAPackageManagerCannotAskAnybody(t *testing.T) {
	t.Setenv("TSYN_HUB_URL", "https://hub.example.com")
	said, err := ask(t.Context(), "/bin/sh", "-c", `read answer && echo "read"; (exec </dev/tty) 2>/dev/null && echo "asked"; echo "$TSYN_HUB_URL"; echo done`)
	if err != nil || strings.TrimSpace(said) != "done" {
		t.Errorf("it said %q (%v)", said, err)
	}
}

func TestAPackageManagerThatHangsIsStopped(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer cancel()
	begun := time.Now()
	if _, err := ask(ctx, "/bin/sh", "-c", "sleep 60 & wait"); err == nil || errors.Is(err, printed.ErrTooMuch) {
		t.Errorf("it ended with %v", err)
	}
	if took := time.Since(begun); took > 20*time.Second {
		t.Errorf("it was stopped after %s", took)
	}
}
