package agent

import (
	"bufio"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestStoppingFindsAProcessThatLeftNoTrace(t *testing.T) {
	t.Parallel()
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, nil)
			folder := b.computer.Folder("app")
			id := b.start(b.request(name, folder, "escape\nhang"))
			escaped := agenttest.Children(t, folder)
			if len(escaped) != 1 {
				t.Fatalf("escaped = %v", escaped)
			}
			b.waitForRecord(id, escaped[0])
			agenttest.Abandon(t, folder)
			if !agenttest.IsRunning(escaped[0]) {
				t.Fatal("the escaped process ended with its parent")
			}
			if err := b.call(nodelink.MethodAgentStop, nodelink.AgentStop{SessionID: id, Run: 1}, nil); err != nil {
				t.Fatal(err)
			}
			if agenttest.IsRunning(escaped[0]) {
				t.Fatal("a process outlived the stop")
			}
			if _, err := os.Stat(filepath.Join(b.executor.stateDirectory, id+rosterSuffix)); err == nil {
				t.Fatal("the list of processes outlived the session")
			}
		})
	}
}

func TestANewNodeFindsAProcessThatLeftNoTrace(t *testing.T) {
	t.Parallel()
	crashed := startBench(t, nil)
	folder := crashed.computer.Folder("app")
	id := crashed.start(crashed.request(claudeName, folder, "escape\nhang"))
	escaped := agenttest.Children(t, folder)
	crashed.waitForRecord(id, escaped[0])
	agenttest.Abandon(t, folder)
	crashed.unlink()

	newBench(t, crashed.computer, nil)
	if slices.ContainsFunc(escaped, agenttest.IsRunning) {
		t.Fatal("a process of the crashed node still runs")
	}
}

func (b *bench) waitForRecord(sessionID string, process int) {
	b.t.Helper()
	processes := roster{folder: b.executor.state, sessionID: sessionID}
	agenttest.Eventually(b.t, "the process is written down", func() bool { return processes.load()[process] != 0 })
}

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
				agenttest.Eventually(t, "the watch notices the process", func() bool {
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

func watchShell(t *testing.T, script string) (*tree, io.Writer, *bufio.Reader) {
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
	prepareTree(shell)
	if err := shell.Start(); err != nil {
		t.Fatal(err)
	}
	watched, err := openTree(shell, "", func(map[int]int64) {})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		watched.kill()
		_ = shell.Wait()
		watched.close()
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
