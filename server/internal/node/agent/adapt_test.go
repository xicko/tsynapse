//go:build darwin || linux

package agent

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) lastDetail(sessionID string) string {
	events := b.hub.received(sessionID)
	return events[len(events)-1].Detail
}

func TestAnAgentSurvivesAnotherFolder(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	app, library := b.computer.Folder("app"), b.computer.Folder("library")
	staying := b.start(b.request(claudeName, app, "children\nhang"))
	leaving := b.start(b.request(claudeName, library, "hang"))
	children := agenttest.Children(t, app)

	b.executor.Adapt(config.Node{AgentRoots: []string{b.computer.Root, t.TempDir()}})
	if running := b.executor.running(); len(running) != 2 {
		t.Fatalf("%d agents run after a folder was added, want 2", len(running))
	}

	missing := filepath.Join(b.computer.Root, "missing")
	b.executor.Adapt(config.Node{AgentRoots: []string{missing, app}})
	b.waitForState(leaving, stateFailed)
	if detail := b.lastDetail(leaving); detail != folderReason {
		t.Fatalf("the agent ended with %q", detail)
	}
	if !slices.ContainsFunc(children, agenttest.IsRunning) {
		t.Fatal("the agent in a folder that stayed was stopped")
	}
	err := b.call(nodelink.MethodAgentStart, b.request(claudeName, library, "say hi"), nil)
	if !nodelink.HasCode(err, nodelink.CodeForbidden) {
		t.Fatalf("an agent starts in a folder that was taken away: %v", err)
	}
	if err := b.call(nodelink.MethodAgentStop, nodelink.AgentStop{SessionID: staying, Run: 1}, nil); err != nil {
		t.Fatal(err)
	}
}

func TestAgentsThatAreTurnedOffSayWhy(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	id := b.start(b.request(claudeName, b.computer.Folder("app"), "hang"))
	b.executor.TurnOff()
	if detail := b.lastDetail(id); detail != turnedOffReason {
		t.Fatalf("the hub heard %q before the end", detail)
	}
	if err := b.call(nodelink.MethodAgentStart, b.request(claudeName, b.computer.Folder("app"), "say late"), nil); err == nil {
		t.Fatal("an agent starts after agents were turned off")
	}
}
