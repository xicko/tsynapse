package agents

import (
	"net/http"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
)

func (b *bench) see(id string, sequence int64) bool {
	b.t.Helper()
	announced := len(b.fixture.Events.Published())
	coretest.WantStatus(b.t, b.phone.Put("/agent-sessions/"+id+"/seen", map[string]any{"sequence": sequence}).Code, http.StatusNoContent)
	return slices.Contains(b.fixture.Events.Published()[announced:], events.AgentSessionUpdated)
}

func TestWhatOneDeviceShowedIsNotNewOnAnother(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.work()
	seen := func() int64 {
		return coretest.Decode[AgentSession](t, b.laptop.Get("/agent-sessions/"+id).Body.Bytes()).SeenThrough
	}
	last := b.session(id).LastSequence
	if seen() != 0 {
		t.Fatal("a session that nobody opened was seen")
	}
	for _, step := range []struct {
		tells, holds int64
		isNews       bool
	}{{1, 1, true}, {1, 1, false}, {last + 50, last, true}, {1, last, false}} {
		if isNews := b.see(id, step.tells); isNews != step.isNews || seen() != step.holds {
			t.Fatalf("after event %d the session is seen through %d, told to the others: %t", step.tells, seen(), isNews)
		}
	}
	b.deliver(id, said(4, "one more"))
	if session := b.session(id); session.SeenThrough != last || session.LastSequence != last+1 {
		t.Fatalf("after a new message the session is seen through %d of %d", session.SeenThrough, session.LastSequence)
	}
	coretest.WantStatus(t, b.phone.Put("/agent-sessions/"+id+"/seen", map[string]any{"sequence": 0}).Code, http.StatusUnprocessableEntity)
	coretest.WantStatus(t, b.phone.Put("/agent-sessions/0190a1b2-0000-7000-8000-000000000000/seen", map[string]any{"sequence": 1}).Code, http.StatusNotFound)
}

func TestAnOutcomeThatWasReadLeavesTheOtherDevices(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.work()
	b.see(id, b.session(id).LastSequence)
	b.deliver(id, said(4, "done"), state(5, 1, "idle"))
	ended := b.wantState(id, stateIdle)
	b.see(id, ended.LastSequence-1)
	if taken := b.fixture.Push.Withdrawn(); len(taken) != 0 {
		t.Fatalf("took back %v before the end was read", taken)
	}
	b.see(id, ended.LastSequence)
	b.see(id, ended.LastSequence)
	if taken := b.fixture.Push.Withdrawn(); !slices.Equal(taken, []string{"session:" + id}) {
		t.Fatalf("took back %v", taken)
	}
}
