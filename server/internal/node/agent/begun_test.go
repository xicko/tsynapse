//go:build darwin || linux

package agent

import (
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func countPrompts(events []nodelink.AgentEvent) int {
	count := 0
	for _, event := range events {
		if event.Kind == "prompt" {
			count++
		}
	}
	return count
}

func TestAStartThatComesTwiceBeginsOnce(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	request := b.request(claudeName, b.computer.Folder("app"), "say hello")
	id := b.start(request)
	b.waitForState(id, stateIdle)
	b.start(request)
	if err := b.call(nodelink.MethodAgentStop, nodelink.AgentStop{SessionID: id, Run: 1}, nil); err != nil {
		t.Fatal(err)
	}
	b.waitForState(id, stateStopped)
	agenttest.Eventually(t, "the process ends", func() bool { return b.executor.find(id) == nil })
	if err := b.call(nodelink.MethodAgentStart, request, nil); !nodelink.HasCode(err, nodelink.CodeUnavailable) {
		t.Fatalf("a start that ran already is answered with %v", err)
	}
	if prompts := countPrompts(b.hub.received(id)); prompts != 1 {
		t.Fatalf("the agent got its prompt %d times", prompts)
	}
}

func TestAStartIsRefusedWhileTheHubDoesNotKnowWhatItDid(t *testing.T) {
	t.Parallel()
	folder := t.TempDir()
	box := newTestBox(t, folder, "00000000-0000-7000-8000-000000000001")
	fill(t, box, 2)
	executor := &Executor{boxes: map[string]*outbox{box.sessionID: box}}
	first := nodelink.AgentStart{SessionID: box.sessionID, Run: 1}
	if !executor.hasBegun(first) {
		t.Fatal("a session with events that the hub does not have can start again")
	}
	if err := box.confirm(2); err != nil {
		t.Fatal(err)
	}
	if executor.hasBegun(first) {
		t.Fatal("a session without events cannot start")
	}
	for range begunLimit + 5 {
		executor.rememberBegun(first)
	}
	if len(executor.begun) != begunLimit || !executor.hasBegun(first) {
		t.Fatalf("%d starts are remembered", len(executor.begun))
	}
	later := first
	later.Run = 2
	if executor.hasBegun(later) || slices.ContainsFunc(executor.begun, func(run nodelink.AgentRun) bool { return run.Run == 2 }) {
		t.Fatal("the next run cannot start")
	}
}
