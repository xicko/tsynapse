package processes

import (
	"bufio"
	"io"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"
)

func TestTheKernelReportsEveryFork(t *testing.T) {
	t.Parallel()
	const (
		forks  = 10
		forker = "while read -r line; do /bin/sleep 604 >/dev/null 2>&1 & echo $!; done"
	)
	for name, script := range map[string]string{
		"of the agent":        forker,
		"of one of its tools": "/bin/sh -c '" + forker + "'; exit",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			watched, input, output := watchShell(t, script)
			began := time.Now()
			for range forks {
				if _, err := input.Write([]byte("\n")); err != nil {
					t.Fatal(err)
				}
				line, err := output.ReadString('\n')
				if err != nil {
					t.Fatal(err)
				}
				process, err := strconv.Atoi(strings.TrimSpace(line))
				if err != nil {
					t.Fatal(err)
				}
				until.True(t, "the watch notices the process", func() bool {
					watched.mutex.Lock()
					defer watched.mutex.Unlock()
					return watched.known.processes[process] != 0
				})
			}
			if waited := time.Since(began); waited > forks*watchInterval/2 {
				t.Fatalf("%d forks took %s to notice, as long as without the kernel", forks, waited)
			}
		})
	}
}

func watchShell(t *testing.T, script string) (*Tree, io.Writer, *bufio.Reader) {
	t.Helper()
	shell := exec.CommandContext(t.Context(), "/bin/sh", "-c", script)
	input, err := shell.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	output, err := shell.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	Prepare(shell)
	if err := shell.Start(); err != nil {
		t.Fatal(err)
	}
	watched, err := Follow(shell, "", func(map[int]int64) {})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		watched.Kill()
		_ = shell.Wait()
		watched.Close()
	})
	return watched, input, bufio.NewReader(output)
}

func TestWatchingPausesOnlyUnderConstantWork(t *testing.T) {
	t.Parallel()
	now := time.Now()
	pauses := func(scan, between time.Duration) int {
		used, count := effort{counted: now}, 0
		for number := range 1000 {
			began := now.Add(time.Duration(number) * (scan + between))
			if used.isTooMuch(began, began.Add(scan)) {
				count++
			}
		}
		return count
	}
	if count := pauses(time.Millisecond, 20*time.Millisecond); count != 0 {
		t.Errorf("%d pauses at a normal pace", count)
	}
	if count := pauses(time.Millisecond, 0); count < 800 {
		t.Errorf("only %d pauses under constant work", count)
	}
}

func TestTheWatchLooksRarelyWhileNothingStarts(t *testing.T) {
	t.Parallel()
	patience := watchInterval
	for range 4 {
		patience = patienceAfter(patience, true)
	}
	if patience != calmInterval {
		t.Errorf("after four calm looks the watch waits %s", patience)
	}
	if patience = patienceAfter(patience, false); patience != watchInterval {
		t.Errorf("after a new process the watch waits %s", patience)
	}
}
