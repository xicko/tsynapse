package agents

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func keyed(key string) string {
	return "Idempotency-Key: " + key
}

func (b *bench) say(api humatest.TestAPI, id, key, text string, status int) bool {
	b.t.Helper()
	response := api.Post("/agent-sessions/"+id+"/messages", keyed(key), map[string]any{"text": text})
	coretest.WantStatus(b.t, response.Code, status)
	return status == http.StatusAccepted && coretest.Decode[SentMessage](b.t, response.Body.Bytes()).Queued
}

func (b *bench) waiting(id string) []WaitingMessage {
	b.t.Helper()
	response := b.phone.Get("/agent-sessions/" + id + "/messages")
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[WaitingMessageList](b.t, response.Body.Bytes()).Items
}

func (b *bench) wantWaiting(id string, texts ...string) {
	b.t.Helper()
	var waiting []string
	for _, message := range b.waiting(id) {
		waiting = append(waiting, message.Text)
	}
	if !slices.Equal(waiting, texts) {
		b.t.Fatalf("%q wait, want %q", waiting, texts)
	}
}

func (b *bench) wantSent(texts ...string) {
	b.t.Helper()
	b.node.mutex.Lock()
	defer b.node.mutex.Unlock()
	var sent []string
	for _, message := range b.node.sent {
		sent = append(sent, message.Text)
	}
	if !slices.Equal(sent, texts) {
		b.t.Fatalf("the computer got %q, want %q", sent, texts)
	}
}

func (b *bench) deliverAll() {
	b.t.Helper()
	if err := b.service.deliverAll(b.t.Context()); err != nil {
		b.t.Fatal(err)
	}
}

func (b *bench) comeBack(id string) {
	b.t.Helper()
	b.linked(workshop)
	report := nodelink.AgentSync{Instance: instance, KnowsMessages: true, Running: []nodelink.AgentRun{{SessionID: id, Run: 1}}}
	var result nodelink.AgentSyncResult
	if err := b.link(b.t.Context(), workshop, nodelink.MethodAgentSync, report, &result); err != nil {
		b.t.Fatal(err)
	}
	b.deliverAll()
}

func (b *bench) idle() string {
	b.t.Helper()
	b.fixture.Dependencies.Config.AllowedLogins = []string{phone.Login, coretest.Caller.Login}
	b.serve()
	id := b.startOne().ID
	b.deliver(id, state(1, 1, stateWorking), state(2, 1, stateIdle))
	return id
}

func TestTheSameStartTwiceStartsOnce(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	body := map[string]any{"prompt": "fix it", "targets": []map[string]any{target(workshop), target(attic)}}
	answers := make([][]AgentSession, 4)
	var group sync.WaitGroup
	for index := range answers {
		group.Go(func() {
			response := b.phone.Post("/agent-sessions", keyed("start-0001"), body)
			if response.Code != http.StatusCreated {
				t.Errorf("status = %d: %s", response.Code, response.Body)
				return
			}
			answers[index] = coretest.Decode[AgentSessionList](t, response.Body.Bytes()).Items
		})
	}
	group.Wait()
	for _, sessions := range answers {
		if len(sessions) != 2 || sessions[0].ID != answers[0][0].ID || sessions[1].ID != answers[0][1].ID || sessions[0].NodeID != workshop {
			t.Fatalf("one request was answered with %+v and %+v", answers[0], sessions)
		}
	}
	if len(b.node.started) != 2 {
		t.Fatalf("%d agents started, want 2", len(b.node.started))
	}

	body["prompt"] = "fix something else"
	coretest.WantStatus(t, b.phone.Post("/agent-sessions", keyed("start-0001"), body).Code, http.StatusConflict)
	coretest.WantStatus(t, b.laptop.Post("/agent-sessions", keyed("start-0001"), body).Code, http.StatusCreated)
	coretest.WantStatus(t, b.phone.Post("/agent-sessions", body).Code, http.StatusCreated)
	coretest.WantStatus(t, b.phone.Post("/agent-sessions", body).Code, http.StatusCreated)
}

func TestTheSameMessageTwiceArrivesOnce(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.linked(workshop)
	id, other := b.idle(), b.startOne().ID
	var group sync.WaitGroup
	for range 4 {
		group.Go(func() {
			response := b.phone.Post("/agent-sessions/"+id+"/messages", keyed("message-1"), map[string]any{"text": "go on"})
			if response.Code != http.StatusAccepted {
				t.Errorf("status = %d: %s", response.Code, response.Body)
			}
		})
	}
	group.Wait()
	b.wantSent("go on")
	b.say(b.phone, id, "message-1", "something else", http.StatusConflict)
	b.say(b.phone, other, "message-1", "go on", http.StatusConflict)
	b.say(b.phone, id, "message-2", "go on", http.StatusAccepted)
	b.say(b.laptop, id, "message-1", "go on", http.StatusAccepted)
	b.wantSent("go on", "go on", "go on")
	b.wantWaiting(id)
}

func TestMessagesWaitForTheComputerAndArriveInOrder(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.idle()
	b.linked()
	for index, text := range []string{"first", "second", "third"} {
		if !b.say(b.phone, id, "message-"+text, text, http.StatusAccepted) {
			t.Fatalf("message %d does not wait", index)
		}
	}
	if !b.say(b.phone, id, "message-first", "first", http.StatusAccepted) {
		t.Fatal("a repeated message does not wait any more")
	}
	b.wantWaiting(id, "first", "second", "third")
	b.deliverAll()
	b.wantSent()

	b.serve()
	coretest.WantStatus(t, b.laptop.Delete("/agent-sessions/"+id+"/messages/"+b.waiting(id)[1].ID).Code, http.StatusNoContent)
	b.wantWaiting(id, "first", "third")
	b.comeBack(id)
	b.wantSent("first", "third")
	b.wantWaiting(id)
	b.deliverAll()
	b.wantSent("first", "third")
	if b.say(b.phone, id, "message-first", "first", http.StatusAccepted) {
		t.Fatal("a delivered message waits again")
	}
	b.say(b.phone, id, "message-second", "second", http.StatusConflict)
	b.wantSent("first", "third")
}

func TestAStoppedSessionGetsNoWaitingMessage(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.idle()
	b.linked()
	b.say(b.phone, id, "message-1", "go on", http.StatusAccepted)
	coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+id+"/stop").Code, http.StatusAccepted)
	b.wantWaiting(id)
	b.comeBack(id)
	b.wantSent()
	b.wantState(id, stateStopped)
	if len(b.node.started) != 1 {
		t.Fatalf("%d starts, want 1", len(b.node.started))
	}
}

func TestAStopBetweenTwoWaitingMessagesKeepsTheSecondBack(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.idle()
	b.linked()
	b.say(b.phone, id, "message-1", "first", http.StatusAccepted)
	b.say(b.phone, id, "message-2", "second", http.StatusAccepted)
	handlers := b.node.handlers()
	send := handlers[nodelink.MethodAgentSend]
	handlers[nodelink.MethodAgentSend] = func(nodeID string, parameters any) (any, error) {
		if code := b.laptop.Post("/agent-sessions/" + id + "/stop").Code; code != http.StatusAccepted {
			t.Errorf("status = %d", code)
		}
		return send(nodeID, parameters)
	}
	b.fixture.Nodes.Handlers = handlers
	b.comeBack(id)
	b.wantSent("first")
	b.wantState(id, stateStopped)
	b.wantWaiting(id)
	if len(b.node.started) != 1 {
		t.Fatalf("a stopped agent started again: %+v", b.node.started)
	}
}

func TestAMessageIsNotDeliveredAfterADay(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.idle()
	b.linked()
	b.say(b.phone, id, "message-1", "go on", http.StatusAccepted)
	b.clock.advance(messageKeptFor - time.Second)
	b.deliverAll()
	b.wantWaiting(id, "go on")
	b.clock.advance(time.Second)
	b.deliverAll()
	b.wantWaiting(id)
	b.wantPushed("Finished on workshop", "Your message was not delivered to workshop")
	b.comeBack(id)
	b.wantSent()
	last := b.events(id)[len(b.events(id))-1]
	if last.Kind != kindError || last.Text != "Not delivered, because the computer was away for 24 hours:\ngo on" {
		t.Fatalf("the owner reads %+v", last)
	}
	b.say(b.phone, id, "message-1", "go on", http.StatusConflict)
}

func TestAMessageOfALoginThatIsNoLongerAllowedIsNotDelivered(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.idle()
	b.linked()
	b.say(b.phone, id, "message-1", "go on", http.StatusAccepted)
	b.fixture.Dependencies.Config.AllowedLogins = []string{"other@example.com"}
	b.serve()
	b.comeBack(id)
	b.wantSent()
	b.wantWaiting(id)
}

func TestAComputerWithAnAllowedTagMaySendMessages(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.idle()
	b.fixture.Dependencies.Config.AllowedTags = []string{"tag:trusted"}
	b.serve()
	b.linked(workshop)
	server := coretest.Serve(t, b.service, identity.Caller{DeviceID: "n9", DeviceName: "server.example.ts.net", Tags: []string{"tag:trusted"}})
	b.say(server, id, "message-1", "go on", http.StatusAccepted)
	b.wantSent("go on")
}

func TestALostAnswerOfTheComputerIsRepeatedOnlyWhenItKnowsMessages(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.idle()
	b.linked(workshop)
	b.node.sendErr = context.DeadlineExceeded
	b.say(b.phone, id, "message-1", "go on", http.StatusGatewayTimeout)
	b.wantWaiting(id)

	b.comeBack(id)
	if !b.say(b.phone, id, "message-2", "go further", http.StatusAccepted) {
		t.Fatal("a message whose arrival is unknown does not wait")
	}
	b.node.sendErr = nil
	b.deliverAll()
	b.wantSent("go on", "go further", "go further")
	first, again := b.node.sent[1].MessageID, b.node.sent[2].MessageID
	if first == "" || first != again {
		t.Fatalf("the computer cannot tell %q and %q apart from two messages", first, again)
	}
}

func TestAWaitingMessageThatIsRefusedIsGivenUpUnlessItMayWorkLater(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.idle()
	b.linked()
	b.say(b.phone, id, "message-1", "go on", http.StatusAccepted)
	b.node.sendErr = nodelink.Errorf(nodelink.CodeUnavailable, "the agent is ending its turn")
	b.comeBack(id)
	b.wantWaiting(id, "go on")
	b.node.sendErr = nodelink.Errorf(nodelink.CodeInternal, "the agent does not listen")
	b.deliverAll()
	b.deliverAll()
	b.wantWaiting(id)
	b.wantSent("go on", "go on")
	b.wantPushed("Finished on workshop", "Your message was not delivered to workshop")
}

func TestOnlySoManyMessagesWait(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.idle()
	b.linked()
	for index := range waitingMessages {
		b.say(b.phone, id, "message-"+strings.Repeat("x", index+1), "go on", http.StatusAccepted)
	}
	b.say(b.phone, id, "message-more", "go on", http.StatusConflict)
	coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+id+"/messages", keyed("a b"), map[string]any{"text": "go on"}).Code, http.StatusUnprocessableEntity)
	coretest.WantStatus(t, b.phone.Delete("/agent-sessions/"+id+"/messages/"+id).Code, http.StatusNotFound)
}

func TestAWaitingMessageStartsAnEndedSessionAgain(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.idle()
	coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+id+"/stop").Code, http.StatusAccepted)
	b.linked()
	b.say(b.phone, id, "message-1", "go on", http.StatusAccepted)
	b.wantState(id, stateStopped)
	b.comeBack(id)
	b.wantState(id, stateStarting)
	started := b.node.started[len(b.node.started)-1]
	if started.Prompt != "go on" || started.MessageID == "" || started.ResumeToken != "token" {
		t.Fatalf("the agent started with %+v", started)
	}
	b.wantWaiting(id)
}
