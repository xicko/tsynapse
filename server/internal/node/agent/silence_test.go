//go:build darwin || linux

package agent

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const askThenGoOn = "use Bash {\"command\":\"make all\"}\nsay I found another way\nuse Read {}"

var toolNames = map[string]string{claudeName: "Bash", codexName: codexCommand}

func nobodyAnswers(b *bench) {
	b.hub.set(func() {
		b.hub.answer = func(nodelink.AgentApproval) (nodelink.AgentDecision, error) {
			return nodelink.AgentDecision{Expired: true}, nil
		}
	})
}

func (b *bench) unanswered(sessionID string) nodelink.AgentEvent {
	b.t.Helper()
	events := b.waitForState(sessionID, stateIdle)
	at := slices.IndexFunc(events, func(event nodelink.AgentEvent) bool { return event.State == stateIdle })
	return events[at]
}

func TestAnAgentThatNobodyAnswersStops(t *testing.T) {
	t.Parallel()
	for _, name := range names {
		for kind, silence := range map[string]func(b *bench){"the hub says so": nobodyAnswers, "the hub says nothing": func(*bench) {}} {
			t.Run(name+" "+kind, func(t *testing.T) {
				t.Parallel()
				b := startBench(t, soon(300*time.Millisecond))
				silence(b)
				folder := b.computer.Folder("app")
				id := b.start(b.request(name, folder, askThenGoOn))
				event := b.unanswered(id)
				if event.Tool != toolNames[name] || event.Detail != unansweredDetail {
					t.Fatalf("the turn ended with %+v", event)
				}
				for _, line := range outline(b.hub.received(id)) {
					if strings.HasPrefix(line, "message") || strings.HasPrefix(line, "error") || line == "state failed" {
						t.Fatalf("the agent went on or failed: %q", outline(b.hub.received(id)))
					}
				}
				if agenttest.Used(t, folder, "Read") {
					t.Fatal("the agent worked around the missing answer")
				}
				b.hub.set(func() {
					b.hub.answer = func(nodelink.AgentApproval) (nodelink.AgentDecision, error) {
						return nodelink.AgentDecision{Allowed: true}, nil
					}
				})
				if err := b.call(nodelink.MethodAgentSend, nodelink.AgentSend{SessionID: id, Run: 1, Text: "use Bash {\"command\":\"make all\"}\nsay asked again"}, nil); err != nil {
					t.Fatal(err)
				}
				b.waitFor(id, "the next turn", func(event nodelink.AgentEvent) bool { return event.Text == "asked again" })
				until.True(t, "a normal end of the next turn", func() bool {
					events := b.hub.received(id)
					last := latest(events)
					return last.State == stateIdle && last.Tool == ""
				})
				if !agenttest.Used(t, folder, "Bash") {
					t.Fatal("the second request was not asked")
				}
			})
		}
	}
}

func TestAnAgentThatGoesOnWithoutAnAnswerIsEnded(t *testing.T) {
	t.Parallel()
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, func(executor *Executor) { executor.timing.halt = 200 * time.Millisecond })
			nobodyAnswers(b)
			id := b.start(b.request(name, b.computer.Folder("app"), "defy\nuse Bash {\"command\":\"make all\"}\nhang"))
			if event := b.unanswered(id); event.Tool != toolNames[name] {
				t.Fatalf("the turn ended with %+v", event)
			}
			until.True(t, "the program ends", func() bool { return b.executor.find(id) == nil })
			for _, event := range b.hub.received(id) {
				if event.State == stateFailed || event.State == stateStopped {
					t.Fatalf("the session ended as %+v", event)
				}
			}
			next := b.request(name, b.computer.Folder("app"), "say back")
			next.SessionID, next.Run = id, 2
			for _, event := range b.hub.received(id) {
				if event.ResumeToken != "" {
					next.ResumeToken = event.ResumeToken
				}
				next.LastEvent = event.Number
			}
			b.start(next)
			b.waitFor(id, "the conversation goes on", func(event nodelink.AgentEvent) bool { return event.Text == "back" })
		})
	}
}

func TestTheHubSaysHowLongAnAgentWaits(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	request := b.request(claudeName, b.computer.Folder("app"), `use Bash {"command":"make all"}`)
	request.AnswerSeconds = 8 * 60 * 60
	id := b.start(request)
	until.True(t, "the request", func() bool { return len(b.hub.requests()) == 1 })
	if asked := b.hub.requests()[0]; asked.AnswerSeconds != request.AnswerSeconds {
		t.Fatalf("the node says it waits %d seconds", asked.AnswerSeconds)
	}
	if got := b.executor.find(id).timing.answer; got != 8*time.Hour+answerMargin {
		t.Fatalf("the node waits %s", got)
	}
	defaults := timing{answer: defaultAnswerTimeout}
	for seconds, want := range map[int64]time.Duration{
		0:       defaultAnswerTimeout,
		-5:      defaultAnswerTimeout,
		600:     10*time.Minute + answerMargin,
		1 << 62: nodelink.LongestAnswer + answerMargin,
	} {
		if got := defaults.with(seconds).answer; got != want {
			t.Errorf("%d seconds became %s, want %s", seconds, got, want)
		}
	}
}
