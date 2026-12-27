//go:build darwin || linux

package agent

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestStoppingEndsEveryChildProcess(t *testing.T) {
	t.Parallel()
	for _, name := range names {
		for _, manner := range []string{"polite", "stubborn"} {
			t.Run(name+" "+manner, func(t *testing.T) {
				t.Parallel()
				b := startBench(t, nil)
				folder := b.computer.Folder("app")
				id := b.start(b.request(name, folder, manner+"\nchildren\nhang"))
				children := agenttest.Children(t, folder)
				if len(children) != 3 {
					t.Fatalf("children = %v", children)
				}
				if err := b.call(nodelink.MethodAgentStop, nodelink.AgentStop{SessionID: id, Run: 1}, nil); err != nil {
					t.Fatal(err)
				}
				wantGone(t, children)
				b.waitForState(id, stateStopped)
			})
		}
	}
}

func wantGone(t *testing.T, processes []int) {
	t.Helper()
	until.True(t, "every child process ends", func() bool { return !slices.ContainsFunc(processes, agenttest.IsRunning) })
}

func TestClosingTheNodeStopsItsAgents(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Folder("app")
	id := b.start(b.request(claudeName, folder, "children\nhang"))
	children := agenttest.Children(t, folder)
	b.unlink()
	b.executor.Close()
	if slices.ContainsFunc(children, agenttest.IsRunning) {
		t.Fatal("a child process outlived the node")
	}
	if err := b.call(nodelink.MethodAgentStart, b.request(claudeName, folder, "say late"), nil); err == nil {
		t.Fatal("a closed node started an agent")
	}

	again := newBench(t, b.computer, nil)
	again.hub = b.hub
	again.link()
	events := again.waitForState(id, stateFailed)
	wantInOrder(t, events)
	if last := latest(events); last.Detail != shutdownReason || !last.Interrupted {
		t.Fatalf("the last event is %+v", last)
	}
}

func TestANewNodeStopsWhatACrashedNodeLeft(t *testing.T) {
	t.Parallel()
	crashed := startBench(t, nil)
	folder := crashed.computer.Folder("app")
	id := crashed.start(crashed.request(claudeName, folder, "children\nhang"))
	children := agenttest.Children(t, folder)
	crashed.waitForState(id, stateWorking)
	crashed.unlink()

	again := newBench(t, crashed.computer, nil)
	if slices.ContainsFunc(children, agenttest.IsRunning) {
		t.Fatal("a child process of the crashed node still runs")
	}
	again.link()
	var report nodelink.AgentSync
	until.True(t, "the node tells the hub what runs", func() bool {
		sent, found := again.hub.lastReport()
		report = sent
		return found
	})
	if len(report.Running) != 0 || report.Instance == crashed.executor.instance {
		t.Fatalf("unexpected report %+v", report)
	}
}

func TestTheHubCanDropARun(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Folder("app")
	id := b.start(b.request(claudeName, folder, "children\nhang"))
	children := agenttest.Children(t, folder)
	b.unlink()
	b.hub.set(func() { b.hub.unwanted = []nodelink.AgentRun{{SessionID: id, Run: 1}} })
	b.link()
	wantGone(t, children)
	report, _ := b.hub.lastReport()
	if running := report.Running; len(running) != 1 || running[0].SessionID != id {
		t.Fatalf("the node reported %+v", running)
	}
}

func TestAnUnknownSessionStopsInsteadOfCollectingEvents(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Folder("app")
	id := b.start(b.request(claudeName, folder, "children\nhang"))
	children := agenttest.Children(t, folder)
	b.waitFor(id, "the last event of the start", func(event nodelink.AgentEvent) bool { return event.ResumeToken != "" })
	b.hub.set(func() { b.hub.failing = nodelink.Errorf(nodelink.CodeNotFound, "gone") })
	err := b.call(nodelink.MethodAgentSend, nodelink.AgentSend{SessionID: id, Run: 1, Text: "say more"}, nil)
	var refused *nodelink.Error
	if err != nil && (!errors.As(err, &refused) || refused.Code != nodelink.CodeNotFound) {
		t.Fatalf("send to an unknown session = %v", err)
	}
	wantGone(t, children)
	until.True(t, "the events are dropped", func() bool {
		_, err := os.Stat(filepath.Join(b.executor.stateDirectory, id+spoolSuffix))
		return errors.Is(err, os.ErrNotExist)
	})
}

func TestAHubThatStopsTrustingTheComputerLosesNothing(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Folder("app")
	working := b.start(b.request(claudeName, folder, "say before\nchildren\nhang"))
	children := agenttest.Children(t, folder)
	b.waitForState(working, stateWorking)
	resting := b.start(b.request(codexName, folder, "say ready"))
	b.waitForState(resting, stateIdle)
	b.unlink()
	finished := b.start(b.request(claudeName, folder, "say unheard\ncrash boom"))
	until.Received(t, b.executor.find(finished).done)

	b.hub.set(func() { b.hub.untrusted = true })
	b.link()
	until.True(t, "every agent stops", func() bool { return len(b.executor.running()) == 0 })
	if slices.ContainsFunc(children, agenttest.IsRunning) {
		t.Fatal("a child process runs where nobody can stop it")
	}
	b.unlink()
	b.hub.set(func() { b.hub.untrusted = false })
	b.link()

	lines := outline(b.waitForState(working, stateFailed))
	if !slices.Contains(lines, "message before") {
		t.Fatalf("events = %q", lines)
	}
	if lines = outline(b.waitForState(finished, stateFailed)); !slices.Contains(lines, "message unheard") {
		t.Fatalf("events = %q", lines)
	}
	for _, id := range []string{working, finished, resting} {
		wantInOrder(t, b.hub.received(id))
	}
	if last := outline(b.hub.received(resting)); last[len(last)-1] != "state "+stateIdle {
		t.Fatalf("an idle session became %q", last)
	}
}

func TestAnAgentWithoutNewsStopsWhenTheHubStopsTrusting(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	id := b.start(b.request(claudeName, b.computer.Folder("app"), "hang"))
	b.waitFor(id, "the last event of the start", func(event nodelink.AgentEvent) bool { return event.ResumeToken != "" })
	until.True(t, "the hub has every event", func() bool { return b.executor.find(id).box.isEmpty() })
	b.unlink()
	b.hub.set(func() { b.hub.untrusted = true })
	b.link()
	until.True(t, "the agent stops", func() bool { return len(b.executor.running()) == 0 })
}
