//go:build darwin || linux

package agent

import (
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestANodeIsBusyWhileAnAgentWorksOrAsks(t *testing.T) {
	t.Parallel()
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, nil)
			folder := b.computer.Folder("app")
			wantBusy := func(what string, want bool) {
				t.Helper()
				agenttest.Eventually(t, what, func() bool { return (b.executor.Busy() != "") == want })
			}
			wantHeld := func(what string, want bool) {
				t.Helper()
				agenttest.Eventually(t, what, func() bool { return (b.executor.Holds() != "") == want })
			}
			wantBusy("no agent runs", false)
			wantHeld("nothing holds an update", false)

			working := b.start(b.request(name, folder, "hang"))
			wantBusy("the agent works", true)
			wantHeld("an agent that works holds an update", true)
			if err := b.call(nodelink.MethodAgentStop, nodelink.AgentStop{SessionID: working, Run: 1}, nil); err != nil {
				t.Fatal(err)
			}
			wantBusy("the agent was stopped", false)

			answer := make(chan struct{})
			b.hub.set(func() {
				b.hub.answer = func(nodelink.AgentApproval) (nodelink.AgentDecision, error) {
					<-answer
					return nodelink.AgentDecision{Allowed: true}, nil
				}
			})
			asking := b.start(b.request(name, folder, "use Bash {\"command\":\"make\"}"))
			agenttest.Eventually(t, "the agent asks", func() bool { return len(b.hub.requests()) > 0 })
			wantBusy("the agent waits for an answer", true)
			wantHeld("an agent that waits for an answer holds an update", true)
			close(answer)
			b.waitForState(asking, stateIdle)
			wantBusy("the agent is idle", false)
			wantHeld("an agent that can go on holds an update", true)
			if err := b.call(nodelink.MethodAgentStop, nodelink.AgentStop{SessionID: asking, Run: 1}, nil); err != nil {
				t.Fatal(err)
			}
			wantHeld("the last agent is gone", false)

			crashed := b.start(b.request(name, folder, "crash"))
			b.waitForState(crashed, stateFailed)
			wantBusy("the agent crashed", false)
		})
	}
}
