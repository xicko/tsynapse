package heavy

import (
	"bufio"
	"os"
	"os/exec"
	"testing"
)

func TestAPlaceIsFreeWhenItsProgramWasKilled(t *testing.T) {
	t.Parallel()
	state := t.TempDir()
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	holder := exec.CommandContext(t.Context(), program, state)
	holder.Env = append(os.Environ(), actVariable+"=hold")
	output, err := holder.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := holder.Start(); err != nil {
		t.Fatal(err)
	}
	if line, err := bufio.NewReader(output).ReadString('\n'); err != nil || line != "holds\n" {
		t.Fatalf("the holder said %q, %v", line, err)
	}
	queue := In(state, 1)
	if works, err := queue.List(); err != nil || len(works) != 1 || works[0].Command != "hold" {
		t.Fatalf("the queue is %+v, %v", works, err)
	}
	_ = holder.Process.Kill()
	_ = holder.Wait()
	if works, err := queue.List(); err != nil || len(works) != 0 {
		t.Fatalf("after its program was killed the queue is %+v, %v", works, err)
	}
	turn, err := queue.Wait(t.Context(), Work{Command: "next"}, unheard)
	if err != nil {
		t.Fatal(err)
	}
	if err := turn.End(); err != nil {
		t.Error(err)
	}
}
