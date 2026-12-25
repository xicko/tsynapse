package agents

import (
	"net/http"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
)

func (b *bench) wantShown(id, state string) {
	b.t.Helper()
	b.wantState(id, state)
	listed := coretest.Decode[core.Page[AgentSession]](b.t, b.phone.Get("/agent-sessions").Body.Bytes()).Items
	if len(listed) != 1 || listed[0].State != state {
		b.t.Fatalf("the list has %+v, want one session that is %s", listed, state)
	}
	if hits := b.search("private bug"); len(hits) != 1 || hits[0].Session.State != state {
		b.t.Fatalf("the search has %+v, want one session that is %s", hits, state)
	}
}

func (b *bench) refuseArchive(id, because string) {
	b.t.Helper()
	response := b.phone.Patch("/agent-sessions/"+id, map[string]any{"archived": true})
	coretest.WantStatus(b.t, response.Code, http.StatusConflict)
	if !strings.Contains(response.Body.String(), because) {
		b.t.Fatalf("the archive is refused with %s, want %q", response.Body.String(), because)
	}
}

func TestASessionWhoseQueueGoesOnStillWorks(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.inTurn()
	last := b.session(id).LastSequence
	first := b.queue(b.phone, id, "first")
	if now := b.session(id).LastSequence; now != last {
		t.Fatalf("a message that waits is news: the last event went from %d to %d", last, now)
	}
	b.deliver(id, state(2, 1, stateIdle))
	b.wantShown(id, stateWorking)
	b.linked()
	b.wantShown(id, stateIdle)
	b.linked(workshop)
	b.edit(id, first, map[string]any{"editing": true}, http.StatusOK)
	b.wantShown(id, stateIdle)
	b.edit(id, first, map[string]any{"editing": false}, http.StatusOK)
	b.wantShown(id, stateWorking)
	b.deliverAll()
	b.wantSent("first")
	b.deliver(id, state(3, 1, stateWorking), state(4, 1, stateIdle))
	b.wantShown(id, stateIdle)
}

func TestAStopBetweenTwoTurnsStopsTheQueue(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.inTurn()
	first := b.queue(b.phone, id, "first")
	b.deliver(id, state(2, 1, stateIdle))
	interrupt := func() {
		t.Helper()
		coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+id+"/interrupt").Code, http.StatusAccepted)
	}
	interrupt()
	b.wantHeld(id, heldStopped)
	b.wantShown(id, stateIdle)
	b.deliverAll()
	b.wantSent()
	b.sendNow(id, first, http.StatusAccepted)
	b.wantSent("first")
	b.deliver(id, state(3, 1, stateWorking), state(4, 1, stateIdle))
	interrupt()
	response := b.phone.Post("/agent-sessions/"+id+"/messages", keyed("message-second"), map[string]any{"text": "second", "when": "after_turn"})
	coretest.WantStatus(t, response.Code, http.StatusAccepted)
	b.wantSent("first", "second")
}

func TestASessionInWhichMessagesWaitIsNotArchived(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.inTurn()
	first := b.queue(b.phone, id, "first")
	b.refuseArchive(id, errWorksOn.Error())
	b.deliver(id, state(2, 1, stateIdle))
	b.refuseArchive(id, errStillWaits.Error())
	coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+id+"/stop").Code, http.StatusAccepted)
	b.wantHeld(id, heldStopped)
	b.refuseArchive(id, errStillWaits.Error())
	coretest.WantStatus(t, b.phone.Delete("/agent-sessions/"+id+"/messages/"+first.ID).Code, http.StatusNoContent)
	if !b.organize(id, map[string]any{"archived": true}).Archived {
		t.Fatal("without messages the session is not archived")
	}
}

func TestAMessageTakesItsSessionFromTheArchiveBeforeItArrives(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.idle()
	b.linked()
	b.organize(id, map[string]any{"archived": true})
	if !b.say(b.phone, id, "message-1", "go on", http.StatusAccepted) {
		t.Fatal("the message does not wait for the computer")
	}
	if b.session(id).Archived {
		t.Fatal("a session with a message that waits is hidden in the archive")
	}
	b.refuseArchive(id, errStillWaits.Error())
}
