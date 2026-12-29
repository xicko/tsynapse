package logins

import (
	"context"
	"errors"
	"os"
	"testing"
)

func TestTheTerminalsOfThisMacCanBeRead(t *testing.T) {
	t.Parallel()
	file, err := os.Open(openTerminals)
	if err != nil {
		t.Skipf("this Mac has no list of open terminals: %v", err)
	}
	defer func() { _ = file.Close() }()
	if _, err := remoteTerminals(file); err != nil {
		t.Error(err)
	}
}

func TestTheLogOfThisMacTakesTheQuestion(t *testing.T) {
	t.Parallel()
	ctx, end := context.WithCancel(t.Context())
	defer end()
	if err := followLog(ctx, func([]byte) { end() }); !errors.Is(err, context.Canceled) {
		t.Skipf("this account may not read the system log: %v", err)
	}
}
