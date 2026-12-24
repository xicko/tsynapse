//go:build darwin || linux

package agent

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const planScript = "use Edit {\"file_path\":\"a.txt\",\"diff\":\"x\"}\nuse Bash {\"command\":\"make early\"}\nplan first draft\nuse Write {\"file_path\":\"a.txt\",\"diff\":\"x\"}\nsay done"

func (b *bench) requestToPlan(provider, folder, policy string) nodelink.AgentStart {
	request := b.requestThatAsks(provider, folder, planScript)
	request.Plans, request.ApprovalPolicy = true, policy
	return request
}

func planOf(asked []nodelink.AgentApproval) []string {
	var plans []string
	for _, request := range asked {
		if request.Kind == nodelink.AgentAsksPlan {
			plans = append(plans, request.Summary)
		}
	}
	return plans
}

func TestNothingChangesBeforeThePlanIsApproved(t *testing.T) {
	t.Parallel()
	for _, name := range names {
		for _, policy := range []string{policyAsk, policyEdit} {
			t.Run(name+" "+policy, func(t *testing.T) {
				t.Parallel()
				b := startBench(t, nil)
				folder := b.computer.Folder("app")
				b.answerWith(func(asked nodelink.AgentApproval) nodelink.AgentDecision {
					if asked.Kind != nodelink.AgentAsksPlan {
						return nodelink.AgentDecision{Allowed: true}
					}
					for _, tool := range []string{"Edit", "Bash", "Write"} {
						if agenttest.Used(t, folder, tool) {
							t.Errorf("%s ran before the plan was approved", tool)
						}
					}
					if asked.Summary == "first draft" {
						return nodelink.AgentDecision{Reason: "add tests"}
					}
					return nodelink.AgentDecision{Allowed: true}
				})
				events := b.waitForState(b.start(b.requestToPlan(name, folder, policy)), stateIdle)
				asked := b.hub.requests()
				if plans := planOf(asked); !slices.Equal(plans, []string{"first draft", "first draft again"}) {
					t.Fatalf("the hub was asked about the plans %q", plans)
				}
				if hasAsked := len(asked) == 3; hasAsked != (policy == policyAsk) {
					t.Fatalf("the hub was asked %+v", asked)
				}
				said := messagesOf(events)
				if said[0] != "first draft" || !strings.Contains(said[1], "wants it changed: add tests") || said[2] != "first draft again" || said[len(said)-1] != "done" {
					t.Fatalf("the agent said %q", said)
				}
				if !agenttest.Used(t, folder, "Write") || agenttest.Used(t, folder, "Edit") || agenttest.Used(t, folder, "Bash") {
					t.Fatal("the agent did something else than its plan")
				}
			})
		}
	}
}

func TestAPlanThatNobodyApprovesKeepsTheAgentPlanning(t *testing.T) {
	t.Parallel()
	for _, name := range names {
		for _, manner := range []string{"refused", "unanswered"} {
			t.Run(name+" "+manner, func(t *testing.T) {
				t.Parallel()
				change := soon(200 * time.Millisecond)
				if manner == "refused" {
					change = nil
				}
				b := startBench(t, change)
				folder := b.computer.Folder("app")
				if manner == "refused" {
					b.answerWith(func(nodelink.AgentApproval) nodelink.AgentDecision { return nodelink.AgentDecision{} })
				}
				id := b.start(b.requestToPlan(name, folder, policyEdit))
				events := b.waitForState(id, stateIdle)
				if last := events[len(events)-1]; (last.Detail == unansweredDetail) != (manner == "unanswered") {
					t.Fatalf("the turn ended with %+v", last)
				}
				before := len(b.hub.requests())
				if err := b.call(nodelink.MethodAgentSend, nodelink.AgentSend{SessionID: id, Run: 1, Text: planScript}, nil); err != nil {
					t.Fatal(err)
				}
				b.waitForRequests(before + 1)
				for _, tool := range []string{"Edit", "Bash", "Write"} {
					if agenttest.Used(t, folder, tool) {
						t.Errorf("%s ran without an approved plan", tool)
					}
				}
			})
		}
	}
}

func TestAMessageTakesThePlaceOfAnAnswerToThePlan(t *testing.T) {
	t.Parallel()
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, nil)
			id := b.start(b.requestToPlan(name, b.computer.Folder("app"), policyEdit))
			first := b.waitForRequests(1)[0]
			b.answerWith(func(nodelink.AgentApproval) nodelink.AgentDecision { return nodelink.AgentDecision{Allowed: true} })
			if err := b.call(nodelink.MethodAgentSend, nodelink.AgentSend{SessionID: id, Run: 1, Text: "rather another way"}, nil); err != nil {
				t.Fatal(err)
			}
			events := b.waitForState(id, stateIdle)
			if !slices.ContainsFunc(events, func(event nodelink.AgentEvent) bool { return event.ApprovalID == first.ID }) {
				t.Fatal("the first plan still waits")
			}
			if plans := planOf(b.hub.requests()); len(plans) != 2 || !slices.Contains(messagesOf(events), "done") {
				t.Fatalf("the hub was asked about the plans %q and the agent said %q", plans, messagesOf(events))
			}
		})
	}
}

func TestAStoppedTurnTakesItsPlanBack(t *testing.T) {
	t.Parallel()
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, nil)
			id := b.start(b.requestToPlan(name, b.computer.Folder("app"), policyAsk))
			asked := b.waitForRequests(1)
			if err := b.call(nodelink.MethodAgentInterrupt, nodelink.AgentInterrupt{SessionID: id, Run: 1}, nil); err != nil {
				t.Fatal(err)
			}
			if said := messagesOf(b.waitForStop(id, asked[0])); slices.Contains(said, "done") {
				t.Fatalf("the agent went on and said %q", said)
			}
		})
	}
}

func TestReadingOnlyNeedsNoPlan(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	request := b.requestToPlan(claudeName, b.computer.Folder("app"), policyReadOnly)
	if err := b.call(nodelink.MethodAgentStartPlanned, request, nil); !nodelink.HasCode(err, nodelink.CodeInvalid) {
		t.Fatalf("the start failed with %v", err)
	}
}

func TestMakingRoomDoesNotShowAnOldPlanAgain(t *testing.T) {
	t.Parallel()
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, nil)
			b.answerWith(func(nodelink.AgentApproval) nodelink.AgentDecision { return nodelink.AgentDecision{} })
			id := b.start(b.requestToPlan(name, b.computer.Folder("app"), policyEdit))
			b.waitForRests(id, 1)
			b.say(id, compactMessage)
			b.waitForRests(id, 2)
			if plans := planOf(b.hub.requests()); len(plans) != 1 {
				t.Fatalf("the hub was asked about the plans %q", plans)
			}
		})
	}
}
