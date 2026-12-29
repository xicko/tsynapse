package agents

import (
	"net/http"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func toldGoal(number int64, goal nodelink.AgentGoal) nodelink.AgentEvent {
	return nodelink.AgentEvent{Number: number, Run: 1, Kind: kindState, Goal: &goal}
}

func (b *bench) wantGoal(id string, want AgentGoal) {
	b.t.Helper()
	var got AgentGoal
	if goal := b.session(id).Goal; goal != nil {
		got = *goal
	}
	if got != want {
		b.t.Fatalf("the goal is %+v, want %+v", got, want)
	}
}

func (b *bench) removeGoal(id string) {
	b.t.Helper()
	coretest.WantStatus(b.t, b.phone.Delete("/agent-sessions/"+id+"/goal").Code, http.StatusNoContent)
}

func (b *bench) clearings() int {
	b.node.mutex.Lock()
	defer b.node.mutex.Unlock()
	count := 0
	for _, sent := range b.node.sent {
		if sent.Text == clearsGoal {
			count++
		}
	}
	return count
}

func TestASessionShowsItsGoalUntilTheTurnAfterItEnded(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.work()
	before := len(b.events(id))
	b.deliver(id, toldGoal(4, nodelink.AgentGoal{Text: "all tests pass", State: nodelink.GoalActive}))
	b.wantGoal(id, AgentGoal{Text: "all tests pass", State: nodelink.GoalActive})
	b.deliver(id,
		toldGoal(5, nodelink.AgentGoal{Text: "all tests pass", State: nodelink.GoalActive, Reason: strings.Repeat("a", goalReasonLimit+1)}),
		toldGoal(6, nodelink.AgentGoal{Text: "words of a newer computer", State: "dreaming"}),
	)
	if goal := b.session(id).Goal; goal == nil || goal.Text != "all tests pass" || len([]rune(goal.Reason)) > goalReasonLimit+1 {
		t.Fatalf("the goal is %+v", goal)
	}
	reached := nodelink.AgentGoal{Text: "all tests pass", State: nodelink.GoalReached, Reason: "they pass"}
	b.deliver(id, toldGoal(7, reached), state(8, 1, stateIdle))
	b.wantGoal(id, AgentGoal{Text: "all tests pass", State: nodelink.GoalReached, Reason: "they pass"})
	if added := b.events(id)[before:]; len(added) != 1 {
		t.Fatalf("the timeline got %q", outline(added))
	}
	b.deliver(id, state(9, 1, stateWorking))
	b.wantGoal(id, AgentGoal{})
}

func TestTheOwnerRemovesAGoal(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.work()
	b.removeGoal(id)
	b.deliver(id, toldGoal(4, nodelink.AgentGoal{Text: "ship it", State: nodelink.GoalReached}))
	b.removeGoal(id)
	b.wantGoal(id, AgentGoal{})
	if count := b.clearings(); count != 0 {
		t.Fatalf("the agent got %d messages although no goal was active", count)
	}
	b.deliver(id, toldGoal(5, nodelink.AgentGoal{Text: "ship it", State: nodelink.GoalActive}))
	b.removeGoal(id)
	if count := b.clearings(); count != 1 {
		t.Fatalf("the agent got %d messages that clear the goal, want 1", count)
	}
	b.wantGoal(id, AgentGoal{Text: "ship it", State: nodelink.GoalActive})
	b.deliver(id, toldGoal(6, nodelink.AgentGoal{State: nodelink.GoalRemoved}))
	b.wantGoal(id, AgentGoal{})
}

func TestGoingBackRemovesOnlyTheGoalThatTheAgentForgot(t *testing.T) {
	t.Parallel()
	for hasForgotten, want := range map[bool]AgentGoal{false: {Text: "ship it", State: nodelink.GoalActive}, true: {}} {
		b := newBench(t)
		id := b.threeMessages()
		b.deliver(id, toldGoal(14, nodelink.AgentGoal{Text: "ship it", State: nodelink.GoalActive}))
		b.rewinds(nodelink.AgentRewound{Done: true, Removed: 1, ForgotGoal: hasForgotten})
		b.rewind(id, b.sequenceOf(id, "third"))
		b.wantGoal(id, want)
	}
}

func TestTheOwnerHearsOnceThatAGoalWithoutProgressStoppedTheAgent(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.work()
	b.deliver(id, toldGoal(4, nodelink.AgentGoal{Text: "ship it", State: nodelink.GoalActive}))
	before := len(b.pushed())
	b.deliver(id, toldGoal(5, nodelink.AgentGoal{Text: "ship it", State: nodelink.GoalHalted}), state(6, 1, stateIdle), state(7, 1, stateIdle))
	if told := b.pushed()[before:]; len(told) != 1 || told[0] != "Stopped on workshop, before it reached its goal" {
		t.Fatalf("the owner got %q", told)
	}
	b.wantGoal(id, AgentGoal{Text: "ship it", State: nodelink.GoalHalted})
	b.deliver(id, state(8, 1, stateWorking))
	b.wantGoal(id, AgentGoal{Text: "ship it", State: nodelink.GoalActive})
	b.deliver(id, state(9, 1, stateIdle))
	if told := b.pushed()[before:]; len(told) != 2 || told[1] != "Finished on workshop" {
		t.Fatalf("the owner got %q", told)
	}
}
