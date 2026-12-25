//go:build darwin || linux

package tmux

import (
	"strings"
	"testing"
	"time"
)

func TestALotOfOutputArrivesFromAShellThatEndsAtOnce(t *testing.T) {
	t.Parallel()
	const shells, atLeast = 20, 15
	keeper := newKeeper(t, time.Hour)
	for name, script := range map[string]string{
		"nothing stays":             "seq 1 2500; echo last words",
		"a program stays behind it": "seq 1 2500; echo last words; sleep 5 & exit",
	} {
		whole := 0
		for range shells {
			if strings.Contains(keeper.everythingFrom(t, "/bin/sh", []string{"-sh", "-c", script}, ""), "last words") {
				whole++
			}
		}
		if whole < atLeast {
			t.Errorf("%s: the end arrived from %d of %d shells, want at least %d", name, whole, shells, atLeast)
		}
	}
}
