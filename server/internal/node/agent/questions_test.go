//go:build darwin || linux

package agent

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	storeQuestion = `{"question":"Which store?","header":"Store","options":[{"label":"Postgres","description":"A server"},{"label":"SQLite","description":"A file"}],"multiSelect":false}`
	menuQuestion  = `{"question":"Which browsers?","header":"Browsers","options":[{"label":"Firefox","description":""},{"label":"Safari","description":""}],"multiSelect":true}`
	nameQuestion  = `{"question":"Which name?","header":"Name","options":[{"label":"One","description":""},{"label":"Two","description":""}],"multiSelect":false}`
	secretAsked   = `{"question":"Which token?","header":"Token","options":null,"isSecret":true}`
)

func (b *bench) answerWith(answer func(asked nodelink.AgentApproval) nodelink.AgentDecision) {
	b.hub.set(func() {
		b.hub.answer = func(asked nodelink.AgentApproval) (nodelink.AgentDecision, error) { return answer(asked), nil }
	})
}

func (b *bench) requestThatAsks(provider, folder, prompt string) nodelink.AgentStart {
	request := b.request(provider, folder, prompt)
	request.Asks = true
	return request
}

func (b *bench) waitForRequests(count int) []nodelink.AgentApproval {
	b.t.Helper()
	agenttest.Eventually(b.t, "the agent asks", func() bool { return len(b.hub.requests()) >= count })
	return b.hub.requests()
}

func messagesOf(events []nodelink.AgentEvent) []string {
	var texts []string
	for _, event := range events {
		if event.Kind == "message" {
			texts = append(texts, event.Text)
		}
	}
	return texts
}

func TestQuestionsAreAnsweredTogether(t *testing.T) {
	t.Parallel()
	for _, name := range names {
		for _, policy := range []string{policyAsk, policyEdit, policyReadOnly} {
			t.Run(name+" "+policy, func(t *testing.T) {
				t.Parallel()
				b := startBench(t, nil)
				b.answerWith(func(nodelink.AgentApproval) nodelink.AgentDecision {
					return nodelink.AgentDecision{Allowed: true, Answers: []nodelink.AgentAnswer{
						{Choices: []int64{1}}, {Choices: []int64{0, 1}, Text: "and Chrome"}, {Text: " my own words "},
					}}
				})
				request := b.requestThatAsks(name, b.computer.Folder("app"), "ask ["+storeQuestion+","+menuQuestion+","+nameQuestion+"]\nsay after")
				request.ApprovalPolicy = policy
				events := b.waitForState(b.start(request), stateIdle)
				want := []string{`answers {"Which browsers?":"Firefox, Safari, and Chrome","Which name?":"my own words","Which store?":"SQLite"}`, "after"}
				if said := messagesOf(events); !slices.Equal(said, want) {
					t.Fatalf("the agent said %q, want %q", said, want)
				}
				if lines := outline(events); slices.ContainsFunc(lines, func(line string) bool { return strings.HasPrefix(line, "tool ") || strings.HasPrefix(line, "result ") }) {
					t.Fatalf("the question is a step, too: %q", lines)
				}
				asked := b.hub.requests()
				if len(asked) != 1 || asked[0].Kind != nodelink.AgentAsksQuestion || asked[0].Tool != "question" || len(asked[0].Questions) != 3 {
					t.Fatalf("the hub was asked %+v", asked)
				}
				first, second := asked[0].Questions[0], asked[0].Questions[1]
				if first.Title != "Store" || first.Text != "Which store?" || first.Multiple || first.Choices[1] != (nodelink.AgentChoice{Label: "SQLite", Description: "A file"}) {
					t.Fatalf("the first question is %+v", first)
				}
				if second.Multiple != (name == claudeName) {
					t.Fatalf("several answers are possible = %t", second.Multiple)
				}
				if !strings.HasPrefix(asked[0].Summary, "Which store?\n- Postgres: A server\n- SQLite: A file\n\nWhich browsers?\n- Firefox") {
					t.Fatalf("the summary is %q", asked[0].Summary)
				}
			})
		}
	}
}

func TestThePicturesOfAnAnswerReachTheAgentOrItHearsThatTheyAreMissing(t *testing.T) {
	t.Parallel()
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, nil)
			shot := b.hub.contents.add("shot.png", "image/png", []byte("picture"))
			gone := b.hub.contents.add("gone.png", "image/png", []byte("another"))
			gone.ID = uuid.NewString()
			b.answerWith(func(nodelink.AgentApproval) nodelink.AgentDecision {
				return nodelink.AgentDecision{Allowed: true, Answers: []nodelink.AgentAnswer{
					{Choices: []int64{1}, Attachments: []nodelink.AgentAttachment{shot}}, {Attachments: []nodelink.AgentAttachment{gone}},
				}}
			})
			request := b.requestThatAsks(name, b.computer.Folder("app"), "ask ["+storeQuestion+","+nameQuestion+"]\nsay after")
			said := messagesOf(b.waitForState(b.start(request), stateIdle))
			if len(said) != 2 || !strings.Contains(said[0], answerFilesHeading) || !strings.Contains(said[0], filesMissing) || said[1] != "after" {
				t.Fatalf("the agent said %q", said)
			}
			stored := b.storedAttachments()
			if len(stored) != 1 || !strings.Contains(said[0], filepath.Base(stored[0])) {
				t.Fatalf("the agent said %q, and the computer keeps %q", said, stored)
			}
			if asked := b.hub.requests(); !asked[0].Questions[0].TakesAttachments {
				t.Fatalf("the hub was asked %+v", asked)
			}
		})
	}
}

func TestAnAgentGoesOnWithoutAnAnswerThatIsRefused(t *testing.T) {
	t.Parallel()
	for reason, decision := range map[string]nodelink.AgentDecision{
		"This question was not answered. Decide yourself": {},
		"This question was not answered: take any store":  {Reason: "take any store"},
		"This question was not answered. Decide":          {Allowed: true},
		"This question was not answered. ":                {Allowed: true, Answers: []nodelink.AgentAnswer{{Choices: []int64{2}}}},
	} {
		for _, name := range names {
			t.Run(name+" "+reason, func(t *testing.T) {
				t.Parallel()
				b := startBench(t, nil)
				b.answerWith(func(nodelink.AgentApproval) nodelink.AgentDecision { return decision })
				events := b.waitForState(b.start(b.requestThatAsks(name, b.computer.Folder("app"), "ask ["+storeQuestion+"]\nsay after")), stateIdle)
				if said := messagesOf(events); len(said) != 2 || !strings.Contains(said[0], reason) || said[1] != "after" {
					t.Fatalf("the agent said %q", said)
				}
			})
		}
	}
}

func TestAQuestionWithoutAnAnswerStopsTheTurn(t *testing.T) {
	t.Parallel()
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, soon(200*time.Millisecond))
			id := b.start(b.requestThatAsks(name, b.computer.Folder("app"), "ask ["+storeQuestion+"]\nsay after"))
			events := b.waitForState(id, stateIdle)
			if last := latest(events); last.Tool != "question" || last.Detail != unansweredDetail {
				t.Fatalf("the turn ended with %+v", last)
			}
			if said := messagesOf(events); len(said) != 0 {
				t.Fatalf("the agent went on and said %q", said)
			}
			if err := b.call(nodelink.MethodAgentSend, nodelink.AgentSend{SessionID: id, Run: 1, Text: "say again"}, nil); err != nil {
				t.Fatal(err)
			}
			b.waitFor(id, "the agent goes on", func(event nodelink.AgentEvent) bool { return event.Text == "again" })
		})
	}
}

func (b *bench) waitForStop(id string, asked nodelink.AgentApproval) []nodelink.AgentEvent {
	b.t.Helper()
	b.waitFor(id, "the turn is stopped", func(event nodelink.AgentEvent) bool { return event.Interrupted && event.State == stateIdle })
	return b.waitFor(id, "the request is taken back", func(event nodelink.AgentEvent) bool { return event.ApprovalID == asked.ID })
}

func TestAStoppedTurnTakesItsQuestionBack(t *testing.T) {
	t.Parallel()
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, nil)
			id := b.start(b.requestThatAsks(name, b.computer.Folder("app"), "ask ["+storeQuestion+"]\nsay after"))
			asked := b.waitForRequests(1)
			if err := b.call(nodelink.MethodAgentInterrupt, nodelink.AgentInterrupt{SessionID: id, Run: 1}, nil); err != nil {
				t.Fatal(err)
			}
			if said := messagesOf(b.waitForStop(id, asked[0])); len(said) != 0 {
				t.Fatalf("the agent went on and said %q", said)
			}
		})
	}
}

func TestAnOlderHubIsNotAsked(t *testing.T) {
	t.Parallel()
	for name, refusal := range map[string]string{claudeName: "AskUserQuestion does not exist", codexName: "request_user_input is unavailable"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, nil)
			events := b.waitForState(b.start(b.request(name, b.computer.Folder("app"), "ask ["+storeQuestion+"]\narguments")), stateIdle)
			said := messagesOf(events)
			if said[0] != refusal || strings.Contains(said[1], "permission-prompt-tool") || len(b.hub.requests()) != 0 {
				t.Fatalf("the agent said %q", said)
			}
		})
	}
}

func TestASecretIsNeverAskedFor(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	events := b.waitForState(b.start(b.requestThatAsks(codexName, b.computer.Folder("app"), "ask ["+storeQuestion+","+secretAsked+"]")), stateIdle)
	if said := messagesOf(events); len(said) != 1 || !strings.Contains(said[0], secretReason) || len(b.hub.requests()) != 0 {
		t.Fatalf("the agent said %q", said)
	}
	if !slices.ContainsFunc(events, func(event nodelink.AgentEvent) bool { return event.Kind == "error" }) {
		t.Fatal("nobody finds out that codex asked")
	}
}
