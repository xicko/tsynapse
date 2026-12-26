//go:build darwin || linux

package tmux

import (
	"os"
	"os/exec"
	"testing"

	"github.com/xicko/tsynapse/server/internal/until"
)

func TestAnEndedProgramIsNoticedBeforeItIsCollected(t *testing.T) {
	t.Parallel()
	if hasEnded(os.Getpid()) {
		t.Fatal("this program is said to have ended")
	}
	program := exec.CommandContext(t.Context(), "/bin/sh", "-c", "exit 3")
	if err := program.Start(); err != nil {
		t.Fatal(err)
	}
	until.True(t, "the end of the program is noticed", func() bool { return hasEnded(program.Process.Pid) })
	if err := program.Wait(); err == nil || program.ProcessState.ExitCode() != 3 {
		t.Fatalf("the program was collected before: %v", err)
	}
	if !hasEnded(program.Process.Pid) {
		t.Fatal("a collected program is said to run")
	}
}
