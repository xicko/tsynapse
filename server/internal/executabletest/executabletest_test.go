package executabletest

import (
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"
	"testing"
)

func TestAWrittenProgramStartsWhileOthersStart(t *testing.T) {
	t.Parallel()
	shell, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("there is no shell here")
	}
	folder := t.TempDir()
	done := make(chan struct{})
	var others sync.WaitGroup
	defer others.Wait()
	defer close(done)
	for range 8 {
		others.Go(func() {
			for {
				select {
				case <-done:
					return
				default:
					_ = exec.CommandContext(t.Context(), shell, "-c", "exit").Run()
				}
			}
		})
	}
	for number := range 200 {
		program := filepath.Join(folder, strconv.Itoa(number))
		if err := WriteFile(program, []byte("#!"+shell+"\nexit 0\n"), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := exec.CommandContext(t.Context(), program).Run(); err != nil {
			t.Fatalf("program %d: %v", number, err)
		}
	}
}
