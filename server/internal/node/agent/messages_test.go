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
				return events[len(events)-1].State == stateIdle
			})
			prompts := slices.DeleteFunc(outline(b.hub.received(id)), func(line string) bool { return line[:min(6, len(line))] != "prompt" })
			if !slices.Equal(prompts, []string{"prompt say ready\nawait", "prompt say steered", "prompt say done"}) {
				t.Fatalf("the agent got %q", prompts)
			}
		})
	}
}
