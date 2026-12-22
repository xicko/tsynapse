package agent

import (
	"os"
	"path/filepath"
	"slices"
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
			if len(escaped) != 1 || !agenttest.IsRunning(escaped[0]) {
				t.Fatalf("escaped = %v", escaped)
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
	processes := roster{folder: crashed.executor.state, sessionID: id}
	agenttest.Eventually(t, "the process is written down", func() bool { return processes.load()[escaped[0]] != 0 })
	crashed.unlink()

	newBench(t, crashed.computer, nil)
	if slices.ContainsFunc(escaped, agenttest.IsRunning) {
		t.Fatal("a process of the crashed node still runs")
	}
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
