package agents

import (
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

var _ core.NodeWatcher = (*Service)(nil)

func (b *bench) linksWith(used ...nodelink.Capability) {
	b.t.Helper()
	if slices.Contains(used, nodelink.CapabilityAgent) {
		b.linked(workshop)
	} else {
		b.linked()
	}
	b.service.NodeChanged(b.t.Context(), workshop, used)
}

func (b *bench) endAbandoned() {
	b.t.Helper()
	if err := b.service.endAbandoned(b.t.Context()); err != nil {
		b.t.Fatal(err)
	}
}

func TestAComputerThatComesBackWithoutAgentsEndsItsSessions(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	working, starting, asking, idle := b.startOne().ID, b.startOne().ID, b.startOne().ID, b.finishOne()
	elsewhere := b.start(target(attic))[0].ID
	b.deliver(working, state(1, 1, stateWorking))
	b.deliver(asking, state(1, 1, stateWorking))
	asked := b.ask(asking)
	b.linksWith(nodelink.CapabilityTerminal)

	b.clock.advance(absenceGrace - time.Second)
	b.endAbandoned()
	b.wantState(working, stateWorking)
	b.clock.advance(2 * time.Second)
	b.endAbandoned()
	for _, id := range []string{working, starting, asking} {
		if ended := b.wantState(id, stateFailed); ended.Failure != withoutAgents || ended.EndedAt == nil {
			t.Fatalf("the session ended as %+v", ended)
		}
	}
	if approval := b.approval(asked.id); approval.Status != statusDenied {
		t.Fatalf("the request of an agent that is gone is %s", approval.Status)
	}
	b.wantState(idle, stateIdle)
	b.wantState(elsewhere, stateStarting)

	pushed := len(b.fixture.Push.Sent())
	b.clock.advance(time.Hour)
	b.endAbandoned()
	if len(b.fixture.Push.Sent()) != pushed {
		t.Fatal("the same end was pushed twice")
	}
}

func TestAgentsThatAreCheckedLateEndNothing(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	b.deliver(id, state(1, 1, stateWorking))
	b.linksWith()
	b.clock.advance(absenceGrace / 2)
	b.linksWith(nodelink.CapabilityAgent)
	b.clock.advance(time.Hour)
	b.endAbandoned()
	b.wantState(id, stateWorking)
}

func TestASecondLinkWithoutAgentsDoesNotStartTheTimeAgain(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	b.linksWith()
	b.clock.advance(absenceGrace - time.Second)
	b.linksWith()
	b.clock.advance(2 * time.Second)
	b.endAbandoned()
	b.wantState(id, stateFailed)
}
