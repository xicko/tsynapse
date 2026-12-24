//go:build darwin || linux

package agent

import (
	"errors"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestAPlanIsCarriedOutWithThePolicyThatWasChosenMeanwhile(t *testing.T) {
	t.Parallel()
	settled := map[string]map[string]string{
		claudeName: {policyAsk: "  default", policyEdit: "  acceptEdits"},
		codexName:  {policyAsk: "gpt-fake medium on-request read-only", policyEdit: "gpt-fake medium on-request workspace-write"},
	}
	for _, name := range names {
		for before, after := range map[string]string{policyAsk: policyEdit, policyEdit: policyAsk} {
			t.Run(name+" to "+after, func(t *testing.T) {
				t.Parallel()
				b := startBench(t, nil)
				folder := b.computer.Folder("app")
				answers := b.answersLater()
				request := b.requestThatAsks(name, folder, "plan the draft\nsettings\nuse Edit {\"file_path\":\"a.txt\",\"diff\":\"x\"}\nsay done")
				request.Plans, request.ApprovalPolicy = true, before
				id := b.start(request)
				b.waitForRequests(1)
				if err := b.adjust(id, choices{policy: after}); err != nil {
					t.Fatal(err)
				}
				answers <- nodelink.AgentDecision{Reason: "think again"}
				b.waitForRequests(2)
				if agenttest.Used(t, folder, "Edit") {
					t.Fatal("the change ended the planning")
				}
				answers <- nodelink.AgentDecision{Allowed: true}
				b.waitForMessage(id, settled[name][after])
				if after == policyAsk {
					if asked := b.waitForRequests(3); asked[2].Kind == nodelink.AgentAsksPlan {
						t.Fatalf("the hub was asked %+v", asked[2])
					}
					answers <- nodelink.AgentDecision{Allowed: true}
				}
				b.waitForMessage(id, "done")
				if asked := len(b.hub.requests()); (asked == 3) != (after == policyAsk) || !agenttest.Used(t, folder, "Edit") {
					t.Fatalf("the hub was asked %d times", asked)
				}
			})
		}
	}
}

func TestAChangeOfThePolicyDoesNotEndThePlanning(t *testing.T) {
	t.Parallel()
	planning := &atomic.Bool{}
	planning.Store(true)
	var sent []any
	talk := claude{}.converse(run{policy: policyEdit, planning: planning, report: &notedReport{}}, func(message any) error {
		sent = append(sent, message)
		return nil
	})
	if err := talk.adjust(t.Context(), choices{policy: policyAsk}); err != nil {
		t.Fatal(err)
	}
	if len(sent) != 0 || talk.choices().policy != policyAsk {
		t.Fatalf("sent %+v with %+v", sent, talk.choices())
	}
}

func TestAStricterPolicyEndsAYesForTheSession(t *testing.T) {
	t.Parallel()
	const command = "use Bash {\"command\":\"make test\"}"
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, nil)
			b.answerWith(func(nodelink.AgentApproval) nodelink.AgentDecision {
				return nodelink.AgentDecision{Allowed: true, ForSession: true}
			})
			request := b.requestThatAsks(name, b.computer.Folder("app"), command)
			id := b.start(request)
			b.waitForRests(id, 1)
			for index, step := range []struct {
				policy   string
				requests int
			}{{policyAsk, 1}, {policyEdit, 1}, {policyAsk, 2}} {
				if err := b.adjust(id, choices{policy: step.policy}); err != nil {
					t.Fatal(err)
				}
				b.say(id, command)
				b.waitForRests(id, index+2)
				if asked := len(b.hub.requests()); asked != step.requests {
					t.Fatalf("after the change to %q the hub was asked %d times, want %d", step.policy, asked, step.requests)
				}
			}
		})
	}
}

func TestAQuestionStaysOpenWhileTheSettingsChange(t *testing.T) {
	t.Parallel()
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, nil)
			answers := b.answersLater()
			id := b.start(b.requestThatAsks(name, b.computer.Folder("app"), "ask ["+storeQuestion+"]\nsay after"))
			b.waitForRequests(1)
			if err := b.adjust(id, choices{policy: policyReadOnly}); !errors.Is(err, errOnlyAtRest) {
				t.Fatalf("a question did not hold the agent: %v", err)
			}
			if err := b.adjust(id, choices{model: "opus", effort: "low", policy: policyEdit}); err != nil {
				t.Fatal(err)
			}
			answers <- nodelink.AgentDecision{Allowed: true, Answers: []nodelink.AgentAnswer{{Choices: []int64{1}}}}
			b.waitForRests(id, 1)
			b.say(id, "settings")
			b.waitForRests(id, 2)
			said := messagesOf(b.hub.received(id))
			if !slices.Equal(said[:2], []string{`answers {"Which store?":"SQLite"}`, "after"}) || !strings.HasPrefix(said[2], "opus low ") {
				t.Fatalf("the agent said %q", said)
			}
			if len(b.hub.requests()) != 1 {
				t.Fatalf("the hub was asked %+v", b.hub.requests())
			}
		})
	}
}
