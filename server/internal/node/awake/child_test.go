//go:build !windows

package awake

import (
	"os/exec"
	"testing"
)

func TestAReleasedChildIsGone(t *testing.T) {
	t.Parallel()
	let := 0
	sleeper := exec.CommandContext(t.Context(), "/bin/sleep", "600")
	hold, err := startChild(sleeper, func() { let++ })
	if err != nil {
		t.Fatal(err)
	}
	if hold.Ended() {
		t.Fatal("the child ended at once")
	}
	hold.Release()
	if !hold.Ended() || sleeper.ProcessState == nil || let != 1 {
		t.Fatalf("after the release: ended %t, state %v, let go %d times", hold.Ended(), sleeper.ProcessState, let)
	}
}

func TestAChildThatIsNotThereIsARefusal(t *testing.T) {
	t.Parallel()
	let := 0
	if _, err := startChild(exec.CommandContext(t.Context(), "/does/not/exist"), func() { let++ }); err == nil || let != 1 {
		t.Fatalf("startChild() = %v, let go %d times", err, let)
	}
}
