package agent

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/until"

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
	until.True(b.t, "the process is written down", func() bool { return processes.load()[process] != 0 })
}
