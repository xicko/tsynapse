//go:build darwin || linux

package agent

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func isOverload(event nodelink.AgentEvent) bool { return event.Overloaded }

func overloads(events []nodelink.AgentEvent) (states []string) {
	for _, event := range events {
		if event.Overloaded {
			states = append(states, event.State)
		}
	}
	return states
}

func TestATurnThatEndsOnAnOverloadedModelSaysSo(t *testing.T) {
	t.Parallel()
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, nil)
			events := b.waitForState(b.start(b.request(name, b.computer.Folder("app"), "overload")), stateFailed)
			if last := events[len(events)-1]; !last.Overloaded || last.Detail == "" {
				t.Fatalf("the turn ended with %+v", last)
			}
			events = b.waitForState(b.start(b.request(name, b.computer.Folder("other"), "fail no credit")), stateFailed)
			if told := overloads(events); told != nil {
				t.Fatalf("another failure passes for an overload: %q", told)
			}
		})
	}
}

func TestClaudeSaysThatItsModelIsOverloadedWhileItTries(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Folder("app")
	id := b.start(b.patient(claudeName, folder, "overload\nsay done"))
	b.waitFor(id, "an overload", isOverload)
	agenttest.Lift(t, folder)
	events := b.waitForState(id, stateIdle)
	if told := overloads(events); !slices.Equal(told, []string{stateWorking}) {
		t.Fatalf("the overload was told as %q", told)
	}
	after := events[slices.IndexFunc(events, isOverload)+1:]
	if !slices.ContainsFunc(after, func(event nodelink.AgentEvent) bool { return event.State == stateWorking && !event.Overloaded }) {
		t.Fatalf("nothing says that the model answers again: %+v", after)
	}
}

func TestAnAnswerThatComesTooLateChangesNoModel(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Folder("app")
	id := b.start(b.patient(claudeName, folder, "overload\nsay done"))
	b.waitFor(id, "an overload", isOverload)
	agenttest.Lift(t, folder)
	b.waitForState(id, stateIdle)
	wanted := nodelink.AgentAdjust{SessionID: id, Run: 1, Model: "sonnet", ApprovalPolicy: policyAsk, Again: "settings"}
	if err := b.call(nodelink.MethodAgentAdjust, wanted, nil); !errors.Is(err, errNotOverloaded) {
		t.Fatalf("the answer came too late, and the node said %v", err)
	}
	b.say(id, "settings")
	b.waitForMessage(id, "  default")
	for _, event := range b.hub.received(id) {
		if event.Settings != nil {
			t.Fatalf("the model changed all the same: %+v", *event.Settings)
		}
	}
}

func TestAnOverloadedTurnBeginsAgainWithAnotherModel(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	id := b.start(b.patient(claudeName, b.computer.Folder("app"), "overload\nsay never"))
	b.waitFor(id, "an overload", isOverload)
	b.say(id, "say it waited")
	wanted := nodelink.AgentAdjust{SessionID: id, Run: 1, Model: "sonnet", ApprovalPolicy: policyAsk, Again: "settings"}
	if err := b.call(nodelink.MethodAgentAdjust, wanted, nil); err != nil {
		t.Fatal(err)
	}
	b.waitForMessage(id, "sonnet  default")
	b.waitForMessage(id, "it waited")
	b.waitForRests(id, 1)
	for _, event := range b.hub.received(id) {
		if event.Text == "never" || event.Interrupted || strings.Contains(event.Text, "left out") {
			t.Fatalf("the turn did not begin again: %+v", event)
		}
	}
	if err := b.call(nodelink.MethodAgentAdjust, wanted, nil); !errors.Is(err, errNotOverloaded) {
		t.Fatalf("a turn that is over began again: %v", err)
	}
}

func TestAShortOverloadIsNotTold(t *testing.T) {
	t.Parallel()
	report, talk, _ := converseWithClaude(t)
	retry := `{"type":"system","subtype":"api_retry","error":"overloaded","error_status":529}`
	stream := `{"type":"stream_event","parent_tool_use_id":null,"event":{"type":"message_start","message":{"id":"m1"}}}`
	for range 3 {
		for range overloadedTries - 1 {
			talk.receive([]byte(retry))
		}
		talk.receive([]byte(stream))
	}
	if slices.Contains(report.noted, "overloaded true") {
		t.Fatalf("noted %q", report.noted)
	}
}
