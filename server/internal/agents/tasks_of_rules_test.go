package agents

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) asRule() context.Context {
	return identity.WithCaller(b.t.Context(), identity.Caller{Login: phone.Login})
}

func (b *bench) offersAgents(nodeIDs ...string) *answeringNode {
	b.t.Helper()
	node := b.answersQuestions()
	b.connected(nodeIDs...)
	b.fixture.Nodes.Handlers[nodelink.MethodAgentList] = func(string, any) (any, error) {
		return nodelink.AgentProviders{Providers: []nodelink.AgentProvider{{Name: "claude", Efforts: []string{"low", "high"}, Offers: []string{nodelink.AgentOffersQuestion}}}}, nil
	}
	for _, nodeID := range nodeIDs {
		if nodeID != workshop {
			b.fixture.Devices.Items = append(b.fixture.Devices.Items, core.Device{ID: nodeID, Name: nodeID + ".example.ts.net"})
		}
		report := nodelink.AgentSync{Instance: instance, KnowsMessages: true, KnowsQueue: true}
		if err := b.link(b.t.Context(), nodeID, nodelink.MethodAgentSync, report, nil); err != nil {
			b.t.Fatal(err)
		}
	}
	return node
}

func wantConflict(t *testing.T, err error, words string) {
	t.Helper()
	var status huma.StatusError
	if !errors.As(err, &status) || status.GetStatus() != http.StatusConflict || !strings.Contains(err.Error(), words) {
		t.Fatalf("refused with %v, want %q", err, words)
	}
}

func TestARuleStartsAnAgentThatAsksFirst(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	node := b.offersAgents(workshop)
	b.fixture.Settings.Values.AgentPolicies = map[string]string{"claude": "auto"}
	told := b.hearsMoments()
	place, err := b.service.StartAgent(b.asRule(), core.AgentTask{Text: "Look what fills it\n\nThe disk is full.", Title: "Look what fills it", NodeID: workshop})
	if err != nil || place.String() != "Claude Code on workshop" {
		t.Fatalf("asked %q, %v", place, err)
	}
	if len(node.started) != 1 {
		t.Fatalf("the computer was asked for %+v", node.started)
	}
	if start := node.started[0]; !start.Question || start.ApprovalPolicy != askPolicy || start.Effort != "low" || start.Prompt != "Look what fills it\n\nThe disk is full." {
		t.Errorf("the computer was asked for %+v", start)
	}
	id := node.started[0].SessionID
	session := b.session(id)
	if !session.Question || session.BegunBy != begunByRule || session.Title != "Look what fills it" {
		t.Errorf("the session is %+v", session)
	}
	b.turn(id, 1, "Look what fills it", stateIdle)
	if len(*told) != 0 {
		t.Fatalf("an agent of a rule starts the next one: %q", *told)
	}
	b.turn(id, 4, "and now delete it", stateIdle)
	if len(*told) != 1 {
		t.Fatalf("what the owner asked for later told %q", *told)
	}
}

func TestARuleStartsNoAgentWhereNoneCanWork(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	wantConflict(t, b.service.WhyNoAgent(b.asRule(), ""), "no computer with an agent is connected")
	node := b.offersAgents(workshop, "n8")
	if err := b.service.WhyNoAgent(b.asRule(), "n8"); err != nil {
		t.Fatal(err)
	}
	wantConflict(t, b.service.WhyNoAgent(b.asRule(), "n9"), "this computer is not connected, or has no agent")
	if _, err := b.service.StartAgent(b.asRule(), core.AgentTask{Text: "Look", NodeID: "n9", OnlyHere: true}); err == nil || len(node.started) != 0 {
		t.Fatalf("started on another computer: %v, %+v", err, node.started)
	}
	if place, err := b.service.StartAgent(b.asRule(), core.AgentTask{Text: "Look", NodeID: "n8"}); err != nil || place.String() != "Claude Code on n8" {
		t.Fatalf("where it happened: %q, %v", place, err)
	}
	if place, err := b.service.StartAgent(b.asRule(), core.AgentTask{Text: "Look", NodeID: "a phone"}); err != nil || place.IsEmpty() {
		t.Fatalf("what is about no computer: %q, %v", place, err)
	}
}

func TestAnAgentOfARuleThatDoesNotStartIsAFailure(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.offersAgents(workshop)
	b.fixture.Nodes.Handlers[nodelink.MethodAgentStartQuestion] = func(string, any) (any, error) {
		return nil, &nodelink.Error{Code: nodelink.CodeInvalid, Message: "no"}
	}
	_, err := b.service.StartAgent(b.asRule(), core.AgentTask{Text: "Look"})
	wantConflict(t, err, "did not start")
	coretest.WantStatus(t, b.phone.Get("/agent-sessions").Code, http.StatusOK)
}

func TestAnAgentOfARuleStartsWhenItsComputerIsBack(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	node := b.offersAgents(workshop)
	answers := b.fixture.Nodes.Handlers[nodelink.MethodAgentStartQuestion]
	b.fixture.Nodes.Handlers[nodelink.MethodAgentStartQuestion] = func(string, any) (any, error) {
		return nil, nodelink.ErrDisconnected
	}
	place, err := b.service.StartAgent(b.asRule(), core.AgentTask{Text: "Look"})
	if err != nil || place.String() != "Claude Code on workshop, which starts as soon as the computer answers" {
		t.Fatalf("asked %q, %v", place, err)
	}
	b.fixture.Nodes.Handlers[nodelink.MethodAgentStartQuestion] = answers
	if err := b.service.launchLate(t.Context()); err != nil {
		t.Fatal(err)
	}
	if len(node.started) != 1 || node.started[0].Prompt != "Look" {
		t.Fatalf("the computer that is back was asked for %+v", node.started)
	}
}
