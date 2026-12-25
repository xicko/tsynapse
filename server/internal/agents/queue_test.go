package agents

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) inTurn() string {
	b.t.Helper()
	b.fixture.Dependencies.Config.AllowedLogins = []string{phone.Login, coretest.Caller.Login}
	b.serve()
	b.linked(workshop)
	id := b.startOne().ID
	b.deliver(id, state(1, 1, stateWorking))
	return id
}

func (b *bench) queue(api humatest.TestAPI, id, text string) WaitingMessage {
	b.t.Helper()
	response := api.Post("/agent-sessions/"+id+"/messages", keyed("message-"+text), map[string]any{"text": text, "when": "after_turn"})
	coretest.WantStatus(b.t, response.Code, http.StatusAccepted)
	if !coretest.Decode[SentMessage](b.t, response.Body.Bytes()).Queued {
		b.t.Fatalf("%q does not wait", text)
	}
	waiting := b.waiting(id)
	last := waiting[len(waiting)-1]
	if last.Text != text || !last.AfterTurn || last.Revision != 1 {
		b.t.Fatalf("the last message that waits is %+v", last)
	}
	return last
}

func (b *bench) wantHeld(id, reason string) {
	b.t.Helper()
	response := b.phone.Get("/agent-sessions/" + id + "/messages")
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	if held := coretest.Decode[WaitingMessageList](b.t, response.Body.Bytes()).Held; held != reason {
		b.t.Fatalf("the queue is held because of %q, want %q", held, reason)
	}
}

func (b *bench) refuseNext(err error) {
	b.node.mutex.Lock()
	defer b.node.mutex.Unlock()
	b.node.sendErr = err
}

func (b *bench) sendNow(id string, message WaitingMessage, status int) {
	b.t.Helper()
	response := b.phone.Post("/agent-sessions/" + id + "/messages/" + message.ID + "/send")
	coretest.WantStatus(b.t, response.Code, status)
}

func (b *bench) edit(id string, message WaitingMessage, change map[string]any, status int) WaitingMessage {
	b.t.Helper()
	change["revision"] = message.Revision
	response := b.phone.Patch("/agent-sessions/"+id+"/messages/"+message.ID, change)
	coretest.WantStatus(b.t, response.Code, status)
	if status != http.StatusOK {
		return message
	}
	return coretest.Decode[WaitingMessage](b.t, response.Body.Bytes())
}

func TestQueuedMessagesGoOutOneTurnAtATime(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.inTurn()
	b.queue(b.phone, id, "first")
	b.queue(b.laptop, id, "second")
	b.say(b.phone, id, "message-now", "now", http.StatusAccepted)
	b.deliverAll()
	b.wantSent("now")
	b.wantWaiting(id, "first", "second")
	b.wantHeld(id, "")

	b.deliver(id, state(2, 1, stateIdle))
	b.deliverAll()
	b.wantSent("now", "first")
	b.wantWaiting(id, "second")
	b.refuseNext(nodelink.Errorf(nodelink.CodeUnavailable, "the agent still works on its turn"))
	b.deliverAll()
	b.wantWaiting(id, "second")
	b.refuseNext(nil)
	b.deliver(id, state(3, 1, stateWorking))
	b.deliverAll()
	b.wantSent("now", "first", "second")
	b.wantWaiting(id, "second")

	b.deliver(id, state(4, 1, stateIdle))
	b.deliverAll()
	b.deliver(id, state(5, 1, stateWorking), state(6, 1, stateIdle))
	b.deliverAll()
	b.wantSent("now", "first", "second", "second")
	b.wantWaiting(id)
	b.wantPushed("Finished on workshop")
	if first, again := b.node.sent[2], b.node.sent[3]; first.MessageID == "" || first.MessageID != again.MessageID {
		t.Fatalf("the computer cannot tell %+v and %+v apart from two messages", first, again)
	}
}

func TestAMessageForAfterTheTurnGoesOutAtOnceWhenNoTurnRuns(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.idle()
	b.linked(workshop)
	response := b.phone.Post("/agent-sessions/"+id+"/messages", keyed("message-1"), map[string]any{"text": "go on", "when": "after_turn"})
	coretest.WantStatus(t, response.Code, http.StatusAccepted)
	if coretest.Decode[SentMessage](t, response.Body.Bytes()).Queued {
		t.Fatal("the message waits although no turn runs")
	}
	b.wantSent("go on")
	response = b.phone.Post("/agent-sessions/"+id+"/messages", map[string]any{"text": "go on", "when": "after_turn"})
	coretest.WantStatus(t, response.Code, http.StatusUnprocessableEntity)
}

func TestTheQueueIsHeldWhenATurnDidNotEndWell(t *testing.T) {
	t.Parallel()
	resets := time.Now().Add(time.Hour)
	for reason, end := range map[string]nodelink.AgentEvent{
		heldStopped:    {Number: 2, Run: 1, Kind: "state", State: stateIdle, Interrupted: true, Detail: "the turn was stopped"},
		heldUnanswered: {Number: 2, Run: 1, Kind: "state", State: stateIdle, Tool: "Bash"},
		heldFailed:     {Number: 2, Run: 1, Kind: "state", State: stateFailed, Detail: "the model is overloaded"},
		"":             {Number: 2, Run: 1, Kind: "state", State: stateIdle, WaitsUntil: &resets},
	} {
		t.Run("held because of "+reason, func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			id := b.inTurn()
			b.deliver(id)
			b.queue(b.phone, id, "first")
			b.queue(b.phone, id, "second")
			b.deliver(id, end)
			b.deliverAll()
			b.wantSent()
			b.wantWaiting(id, "first", "second")
			b.wantHeld(id, reason)
		})
	}
}

func TestAHeldQueueGoesOnAfterTheNextTurnThatEndsWell(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.inTurn()
	first := b.queue(b.phone, id, "first")
	b.queue(b.phone, id, "second")
	b.deliver(id, nodelink.AgentEvent{Number: 2, Run: 1, Kind: "state", State: stateIdle, Interrupted: true, ResumeToken: "token"})
	b.wantHeld(id, heldStopped)

	b.sendNow(id, first, http.StatusAccepted)
	b.sendNow(id, first, http.StatusNotFound)
	b.wantSent("first")
	b.wantWaiting(id, "second")
	b.deliver(id, state(3, 1, stateWorking))
	b.wantHeld(id, "")
	b.deliver(id, state(4, 1, stateIdle))
	b.deliverAll()
	b.wantSent("first", "second")
	b.wantWaiting(id)
}

func TestAStoppedSessionKeepsItsQueue(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.inTurn()
	first := b.queue(b.phone, id, "first")
	b.deliver(id, state(2, 1, stateWorking))
	coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+id+"/stop").Code, http.StatusAccepted)
	b.deliverAll()
	b.wantWaiting(id, "first")
	b.wantHeld(id, heldStopped)
	b.sendNow(id, first, http.StatusAccepted)
	b.wantState(id, stateStarting)
	if started := b.node.started[len(b.node.started)-1]; started.Prompt != "first" || started.MessageID != first.ID {
		t.Fatalf("the agent started with %+v", started)
	}
	b.wantWaiting(id)
}

func TestTheQueueWaitsWhileARequestWaitsForAnAnswer(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.inTurn()
	b.queue(b.phone, id, "first")
	asked := b.ask(id)
	b.wantState(id, stateWaiting)
	b.deliverAll()
	b.wantSent()
	b.wantHeld(id, "")
	coretest.WantStatus(t, b.phone.Post("/agent-approvals/"+asked.id+"/decision", map[string]any{"decision": "allow"}).Code, http.StatusOK)
	asked.wait(t)
	b.deliverAll()
	b.wantSent()
	b.deliver(id, state(2, 1, stateIdle))
	b.deliverAll()
	b.wantSent("first")
}

func TestThePromptOfAQueuedMessageProvesItsArrival(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.inTurn()
	first := b.queue(b.phone, id, "first")
	b.queue(b.phone, id, "second")
	b.refuseNext(context.DeadlineExceeded)
	b.deliver(id, state(2, 1, stateIdle))
	b.deliverAll()
	b.wantWaiting(id, "first", "second")

	b.serve()
	b.refuseNext(nil)
	b.deliver(id,
		nodelink.AgentEvent{Number: 3, Run: 1, Kind: "prompt", Text: "first", MessageID: first.ID}, state(4, 1, stateWorking), state(5, 1, stateIdle))
	b.wantWaiting(id, "second")
	b.deliverAll()
	b.wantSent("first", "second")
	b.wantWaiting(id)
}

func TestThePromptOfARunThatIsOverProvesNothing(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.inTurn()
	first := b.queue(b.phone, id, "first")
	b.deliver(id, nodelink.AgentEvent{Number: 2, Run: 7, Kind: "prompt", Text: "first", MessageID: first.ID})
	b.wantWaiting(id, "first")
}

func TestAQueuedMessageCanBeChanged(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.inTurn()
	first := b.queue(b.phone, id, "first")
	b.queue(b.phone, id, "second")
	b.edit(id, first, map[string]any{"text": " "}, http.StatusUnprocessableEntity)
	changed := b.edit(id, first, map[string]any{"text": "first, but better"}, http.StatusOK)
	if changed.Revision != 2 || changed.Text != "first, but better" {
		t.Fatalf("the message is %+v", changed)
	}
	b.edit(id, first, map[string]any{"text": "from an old view"}, http.StatusConflict)
	b.wantWaiting(id, "first, but better", "second")
	if queued := b.say(b.phone, id, "message-first", "first", http.StatusAccepted); !queued {
		t.Fatal("the same request sent again does not find its message")
	}
	b.wantWaiting(id, "first, but better", "second")

	b.deliver(id, state(2, 1, stateIdle))
	b.deliverAll()
	b.wantSent("first, but better")
	b.edit(id, changed, map[string]any{"text": "too late"}, http.StatusNotFound)
}

func TestAMessageDoesNotGoOutWhileSomebodyEditsIt(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.inTurn()
	first := b.queue(b.phone, id, "first")
	first = b.edit(id, first, map[string]any{"editing": true}, http.StatusOK)
	b.deliver(id, state(2, 1, stateIdle))
	b.deliverAll()
	b.wantSent()
	b.wantHeld(id, heldEditing)
	b.edit(id, first, map[string]any{"editing": false}, http.StatusOK)
	b.wantHeld(id, "")
	b.edit(id, first, map[string]any{"editing": true}, http.StatusOK)
	b.clock.advance(editingFor)
	b.deliverAll()
	b.wantSent("first")
}

func TestAQueuedMessageThatIsADayOldWaitsForItsOwner(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.inTurn()
	first := b.queue(b.phone, id, "first")
	b.clock.advance(messageKeptFor)
	b.deliver(id, state(2, 1, stateIdle))
	b.deliverAll()
	b.wantSent()
	b.wantWaiting(id, "first")
	b.wantHeld(id, heldOld)
	b.wantPushed("Finished on workshop")
	b.sendNow(id, first, http.StatusAccepted)
	b.wantSent("first")
	b.wantWaiting(id)
}

func TestARefusedMessageHoldsTheQueueAndIsNotLost(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.inTurn()
	first := b.queue(b.phone, id, "first")
	b.queue(b.phone, id, "second")
	b.refuseNext(nodelink.Errorf(nodelink.CodeForbidden, "agents may no longer work in this folder"))
	b.deliver(id, state(2, 1, stateIdle))
	b.deliverAll()
	b.deliverAll()
	b.wantSent("first")
	b.wantWaiting(id, "first", "second")
	b.wantHeld(id, heldRefused)
	b.wantPushed("Your message was not delivered to workshop")
	events := b.events(id)
	if last := events[len(events)-1]; last.Kind != kindError || last.Text != "The next message waits, because agents may no longer work in this folder" {
		t.Fatalf("the owner reads %+v", last)
	}
	b.sendNow(id, first, http.StatusForbidden)
	b.wantWaiting(id, "first", "second")
	if waiting := b.waiting(id); !waiting[0].AfterTurn {
		t.Fatal("a refused message left the queue")
	}
}

func TestAnOlderComputerGetsNoQueue(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.inTurn()
	b.queue(b.phone, id, "earlier")
	var result nodelink.AgentSyncResult
	report := nodelink.AgentSync{Instance: instance, KnowsMessages: true, Running: []nodelink.AgentRun{{SessionID: id, Run: 1}}}
	if err := b.link(t.Context(), workshop, nodelink.MethodAgentSync, report, &result); err != nil {
		t.Fatal(err)
	}
	response := b.phone.Post("/agent-sessions/"+id+"/messages", keyed("message-1"), map[string]any{"text": "go on", "when": "after_turn"})
	coretest.WantStatus(t, response.Code, http.StatusConflict)
	if problem := coretest.Decode[struct{ Type string }](t, response.Body.Bytes()); problem.Type != "urn:tsynapse:"+olderNode {
		t.Fatalf("the problem is %q", problem.Type)
	}
	b.wantHeld(id, heldOutdated)
	b.deliver(id, state(2, 1, stateIdle))
	b.deliverAll()
	b.wantSent()
	b.wantWaiting(id, "earlier")

	report.KnowsQueue = true
	if err := b.link(t.Context(), workshop, nodelink.MethodAgentSync, report, &result); err != nil {
		t.Fatal(err)
	}
	b.deliverAll()
	b.wantSent("earlier")
}

func TestAFinishedTurnIsToldWhenTheComputerLeavesBeforeTheNextMessage(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.inTurn()
	b.queue(b.phone, id, "next")
	b.deliver(id, state(2, 1, stateIdle))
	b.linksWith()
	b.deliverAll()
	b.clock.advance(absenceGrace - time.Second)
	b.endAbandoned()
	b.wantPushed()
	b.clock.advance(2 * time.Second)
	b.endAbandoned()
	b.linksWith()
	b.clock.advance(2 * absenceGrace)
	b.endAbandoned()
	b.wantPushed("Finished on workshop, the next message waits until it is back")
	b.wantSent()
	b.wantWaiting(id, "next")

	b.linksWith(nodelink.CapabilityAgent)
	b.deliverAll()
	b.wantSent("next")
	b.deliver(id, state(3, 1, stateWorking), state(4, 1, stateIdle))
	b.wantPushed("Finished on workshop, the next message waits until it is back", "Finished on workshop")
}

func TestAFinishedTurnStaysUntoldWhenTheNextOneBegan(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.inTurn()
	b.queue(b.phone, id, "next")
	b.queue(b.phone, id, "last")
	b.deliver(id, state(2, 1, stateIdle))
	b.deliverAll()
	b.deliver(id, state(3, 1, stateWorking))
	b.linksWith()
	b.clock.advance(2 * absenceGrace)
	b.endAbandoned()
	b.wantState(id, stateFailed)
	b.wantPushed("Failed on workshop")
	b.wantHeld(id, heldFailed)
}

func TestATakenBackMessageLeavesTheQueueInOrder(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.inTurn()
	b.queue(b.phone, id, "first")
	second := b.queue(b.phone, id, "second")
	b.queue(b.phone, id, "third")
	coretest.WantStatus(t, b.laptop.Delete("/agent-sessions/"+id+"/messages/"+second.ID).Code, http.StatusNoContent)
	b.wantWaiting(id, "first", "third")
}

func TestAQuietMinuteTellsNobodyAboutAQueue(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.inTurn()
	b.queue(b.phone, id, "first")
	before := len(b.fixture.Events.Published())
	b.deliverAll()
	if published := b.fixture.Events.Published(); len(published) != before {
		t.Fatalf("%+v was published although nothing changed", published[before:])
	}
	if sent := b.fixture.Push.Sent(); len(sent) > 0 {
		t.Fatalf("%+v was pushed", sent)
	}
}
