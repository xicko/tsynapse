package agents

import (
	"context"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const day = 24 * time.Hour

func (b *bench) finishOne() string {
	b.t.Helper()
	id := b.startOne().ID
	b.deliver(id, state(1, 1, stateWorking), said(2, "one"), said(3, "two"), state(4, 1, stateIdle))
	return id
}

func (b *bench) forget() {
	b.t.Helper()
	if err := b.service.forget(b.t.Context()); err != nil {
		b.t.Fatal(err)
	}
}

func (b *bench) keptEvents(id string) []int64 {
	b.t.Helper()
	response := b.phone.Get("/agent-sessions/" + id + "/events")
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	var sequences []int64
	for _, event := range coretest.Decode[AgentEventList](b.t, response.Body.Bytes()).Items {
		sequences = append(sequences, event.Sequence)
	}
	return sequences
}

func TestAnAgentThatWorksCannotBeDeleted(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	path := "/agent-sessions/" + id
	coretest.WantStatus(t, b.phone.Delete(path).Code, http.StatusConflict)
	b.deliver(id, state(1, 1, stateWorking))
	coretest.WantStatus(t, b.phone.Delete(path).Code, http.StatusConflict)
	b.ask(id)
	coretest.WantStatus(t, b.phone.Delete(path).Code, http.StatusConflict)
	b.wantState(id, stateWaiting)
}

func TestADeletedSessionLeavesNothingBehind(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.fixture.Nodes.Capable = map[nodelink.Capability][]string{nodelink.CapabilityAgent: {workshop}}
	id := b.startOne().ID
	b.deliver(id, state(1, 1, stateWorking))
	asked := b.ask(id)
	coretest.WantStatus(t, b.decide(b.phone, asked.id, "allow", ""), http.StatusOK)
	b.deliver(id, state(2, 1, stateIdle))
	other := b.finishOne()

	coretest.WantStatus(t, b.phone.Delete("/agent-sessions/"+id).Code, http.StatusNoContent)
	for _, path := range []string{"/agent-sessions/" + id, "/agent-sessions/" + id + "/events", "/agent-approvals/" + asked.id} {
		coretest.WantStatus(t, b.phone.Get(path).Code, http.StatusNotFound)
	}
	coretest.WantStatus(t, b.phone.Delete("/agent-sessions/"+id).Code, http.StatusNotFound)
	b.wantState(other, stateIdle)
	if stops := b.node.stops(); !slices.Equal(stops, []nodelink.AgentStop{{SessionID: id, Run: 1}}) {
		t.Fatalf("the computer was told %+v", stops)
	}
	if !slices.Contains(b.fixture.Events.Published(), events.AgentSessionDeleted) {
		t.Fatal("the deletion was not published")
	}
	if taken := b.fixture.Push.Withdrawn(); !slices.Contains(taken, "session:"+id) {
		t.Fatalf("taken back from the phones: %q", taken)
	}
	if !slices.Contains(b.fixture.Audit.Entries(), coretest.AuditEntry{Action: deleteAction, Target: id, Outcome: core.Succeeded}) {
		t.Fatal("the audit log does not name the deletion")
	}
	batch := nodelink.AgentEvents{SessionID: id, Events: []nodelink.AgentEvent{said(3, "late")}}
	if err := b.link(t.Context(), workshop, nodelink.MethodAgentEvents, batch, nil); !refusedWith(err, nodelink.CodeNotFound) {
		t.Fatalf("late events = %v", err)
	}
}

func TestOldOutputGoesAndTheSummaryStaysForAYear(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	old := b.finishOne()
	kept := b.finishOne()
	working := b.startOne().ID
	b.deliver(working, state(1, 1, stateWorking), said(2, "still at it"))
	response := b.phone.Patch("/agent-sessions/"+kept, map[string]any{"kept": true})
	coretest.WantStatus(t, response.Code, http.StatusOK)
	if session := coretest.Decode[AgentSession](t, response.Body.Bytes()); !session.Kept || !session.Pinned {
		t.Fatal("an app that knows only the older word did not pin the session")
	}
	before := b.session(old)

	b.clock.advance(90*day - time.Minute)
	b.forget()
	if left := b.keptEvents(old); len(left) != 4 {
		t.Fatalf("the output went too early, left %v", left)
	}
	b.clock.advance(2 * time.Minute)
	b.forget()
	b.forget()
	if left := b.keptEvents(old); len(left) != 0 {
		t.Fatalf("old output stays: %v", left)
	}
	after := b.session(old)
	if after.RemovedThrough != 4 || after.LastSequence != 4 || !after.UpdatedAt.Equal(before.UpdatedAt) || after.State != stateIdle || after.Prompt != before.Prompt {
		t.Fatalf("the summary is %+v", after)
	}
	if len(b.keptEvents(kept)) != 4 || len(b.keptEvents(working)) != 2 {
		t.Fatal("a kept or a working session lost its output")
	}

	b.clock.advance(summaryKeptFor)
	b.forget()
	coretest.WantStatus(t, b.phone.Get("/agent-sessions/"+old).Code, http.StatusNotFound)
	b.wantState(kept, stateIdle)
	b.wantState(working, stateWorking)

	coretest.WantStatus(t, b.phone.Patch("/agent-sessions/"+kept, map[string]any{"kept": false}).Code, http.StatusOK)
	b.forget()
	coretest.WantStatus(t, b.phone.Get("/agent-sessions/"+kept).Code, http.StatusNotFound)
	coretest.WantStatus(t, b.phone.Patch("/agent-sessions/"+kept, map[string]any{"kept": true}).Code, http.StatusNotFound)
}

func TestTheOwnerChoosesHowLongOutputIsKept(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.finishOne()
	b.fixture.Settings.Values.AgentHistory = 0
	b.clock.advance(10 * summaryKeptFor)
	b.forget()
	if len(b.keptEvents(id)) != 4 {
		t.Fatal("the output went although it is kept for ever")
	}
	b.fixture.Settings.Values.AgentHistory = 20 * summaryKeptFor
	b.forget()
	b.wantState(id, stateIdle)
	b.fixture.Settings.Values.AgentHistory = 30 * day
	b.forget()
	coretest.WantStatus(t, b.phone.Get("/agent-sessions/"+id).Code, http.StatusNotFound)
}

func TestASessionGoesOnAfterItsOutputWasRemoved(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.finishOne()
	b.clock.advance(91 * day)
	b.forget()
	b.node.sendErr = nodelink.Errorf(nodelink.CodeNotFound, "the agent is not running")
	coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+id+"/messages", map[string]any{"text": "go on"}).Code, http.StatusAccepted)
	b.deliver(id, state(5, 2, stateWorking), nodelink.AgentEvent{Number: 6, Run: 2, Kind: "message", Text: "three"}, state(7, 2, stateIdle))
	b.forget()
	if left := b.keptEvents(id); !slices.Equal(left, []int64{5, 6, 7}) {
		t.Fatalf("the new output is %v", left)
	}
	b.clock.advance(91 * day)
	b.forget()
	if session := b.session(id); session.RemovedThrough != 7 || len(b.keptEvents(id)) != 0 {
		t.Fatalf("the session is %+v", session)
	}
}

func TestASessionThatChangesMeanwhileKeepsItsOutput(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.finishOne()
	b.clock.advance(91 * day)
	b.deliver(id, state(5, 1, stateWorking))
	err := b.service.removeOutput(t.Context(), uuid.MustParse(id), b.clock.read().Add(-90*day))
	if !isOvertaken(err) || len(b.keptEvents(id)) != 5 {
		t.Fatalf("removing the output of a working agent = %v", err)
	}
}

func TestAReconnectDoesNotTouchIdleSessions(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	var idle []uuid.UUID
	for range 20 {
		idle = append(idle, uuid.MustParse(b.finishOne()))
	}
	lost := b.startOne().ID
	b.deliver(lost, state(1, 1, stateWorking))
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	err := b.service.locked(t.Context(), idle[7], func(_ context.Context, _ *store.Queries, _ store.AgentSession) error {
		return b.link(ctx, workshop, nodelink.MethodAgentSync, nodelink.AgentSync{Instance: "second"}, nil)
	})
	if err != nil {
		t.Fatal(err)
	}
	b.wantState(lost, stateFailed)
	b.wantState(idle[7].String(), stateIdle)
	candidates, err := b.service.queries.ListRunningAgentSessions(t.Context(), store.ListRunningAgentSessionsParams{NodeID: workshop, NodeInstance: "third"})
	if err != nil || len(candidates) != 0 {
		t.Fatalf("a reconnect would look at %v, %v", candidates, err)
	}
}
