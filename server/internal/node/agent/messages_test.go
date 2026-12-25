//go:build darwin || linux

package agent

import (
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestAMessageThatIsSentAgainArrivesOnce(t *testing.T) {
	t.Parallel()
	for _, name := range []string{claudeName, codexName} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, nil)
			request := b.request(name, b.computer.Folder("app"), "say ready\nawait")
			request.MessageID = "first"
			id := b.start(request)
			b.waitFor(id, "the agent waits", func(event nodelink.AgentEvent) bool { return event.Text == "ready" })
			for _, message := range []nodelink.AgentSend{
				{MessageID: "first", Text: "say ready"},
				{MessageID: "second", Text: "say steered"},
				{MessageID: "second", Text: "say steered"},
				{MessageID: "third", Text: "say done"},
			} {
				message.SessionID, message.Run = id, 1
				if err := b.call(nodelink.MethodAgentSend, message, nil); err != nil {
					t.Fatal(err)
				}
			}
			b.waitFor(id, "the last message", func(event nodelink.AgentEvent) bool { return event.Text == "done" })
			agenttest.Eventually(t, "the end of the turn", func() bool {
				events := b.hub.received(id)
				return latest(events).State == stateIdle
			})
			prompts := slices.DeleteFunc(outline(b.hub.received(id)), func(line string) bool { return line[:min(6, len(line))] != "prompt" })
			if !slices.Equal(prompts, []string{"prompt say ready\nawait", "prompt say steered", "prompt say done"}) {
				t.Fatalf("the agent got %q", prompts)
			}
		})
	}
}

func TestAMessageForAfterTheTurnGoesIntoNoRunningTurn(t *testing.T) {
	t.Parallel()
	for _, name := range []string{claudeName, codexName} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, nil)
			request := b.request(name, b.computer.Folder("app"), "say ready\nawait")
			request.MessageID = "first"
			id := b.start(request)
			b.waitFor(id, "the agent waits", func(event nodelink.AgentEvent) bool { return event.Text == "ready" })
			next := nodelink.AgentSend{SessionID: id, Run: 1, MessageID: "second", Text: "say next"}
			if err := b.call(nodelink.MethodAgentSendNext, next, nil); !isUnavailable(err) {
				t.Fatalf("a message went into a running turn: %v", err)
			}
			if err := b.call(nodelink.MethodAgentSend, nodelink.AgentSend{SessionID: id, Run: 1, Text: "say steered"}, nil); err != nil {
				t.Fatal(err)
			}
			b.waitForState(id, stateIdle)
			for range 2 {
				if err := b.call(nodelink.MethodAgentSendNext, next, nil); err != nil {
					t.Fatal(err)
				}
			}
			b.waitFor(id, "the answer", func(event nodelink.AgentEvent) bool { return event.Text == "next" })
			var told []string
			for _, event := range b.hub.received(id) {
				if event.Kind == "prompt" {
					told = append(told, event.Text+" "+event.MessageID)
				}
			}
			if !slices.Equal(told, []string{"say ready\nawait first", "say steered ", "say next second"}) {
				t.Fatalf("the hub was told of %q", told)
			}
		})
	}
}

func TestAMessageWaitsUntilTheHubKnowsHowTheLastRunEnded(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	id := b.start(b.request(claudeName, b.computer.Folder("app"), "say ready\nawait"))
	b.waitFor(id, "the agent waits", func(event nodelink.AgentEvent) bool { return event.Text == "ready" })
	b.unlink()
	if err := b.call(nodelink.MethodAgentStop, nodelink.AgentStop{SessionID: id, Run: 1}, nil); err != nil {
		t.Fatal(err)
	}
	next := nodelink.AgentSend{SessionID: id, Run: 1, MessageID: "second", Text: "say next"}
	agenttest.Eventually(t, "the run is over", func() bool { return b.executor.find(id) == nil })
	if err := b.call(nodelink.MethodAgentSendNext, next, nil); !isUnavailable(err) {
		t.Fatalf("the computer answered although the hub does not know the last events: %v", err)
	}
	b.link()
	b.waitForState(id, stateStopped)
	agenttest.Eventually(t, "the hub has to start the agent again", func() bool {
		return nodelink.HasCode(b.call(nodelink.MethodAgentSendNext, next, nil), nodelink.CodeNotFound)
	})
}
