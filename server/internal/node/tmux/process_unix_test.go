//go:build darwin || linux

package tmux

import (
	"os"
	"os/exec"
	"testing"
	"time"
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
	deadline := time.Now().Add(waiting)
	for !hasEnded(program.Process.Pid) {
		if time.Now().After(deadline) {
			t.Fatal("the end of the program was not noticed")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := program.Wait(); err == nil || program.ProcessState.ExitCode() != 3 {
		t.Fatalf("the program was collected before: %v", err)
	}
	if !hasEnded(program.Process.Pid) {
		t.Fatal("a collected program is said to run")
	}
}
