package agents

import (
	"net/http"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) pushed() []string {
	b.t.Helper()
	var bodies []string
	for _, message := range b.fixture.Push.Sent() {
		bodies = append(bodies, message.Body)
	}
	return bodies
}

func TestAnAgentThatEndedItsTurnWhileARequestWaitedIsIdleAfterwards(t *testing.T) {
	t.Parallel()
	endings := map[string]func(b *bench, id string, asked *pendingAsk){
		"allowed": func(b *bench, _ string, asked *pendingAsk) {
			coretest.WantStatus(b.t, b.decide(b.phone, asked.id, "allow", ""), http.StatusOK)
		},
		"denied": func(b *bench, _ string, asked *pendingAsk) {
			coretest.WantStatus(b.t, b.decide(b.phone, asked.id, "deny", ""), http.StatusOK)
		},
		"expired": func(b *bench, _ string, _ *pendingAsk) {
			b.clock.advance(defaultAnswerWindow)
			if err := b.service.expireOverdue(b.t.Context()); err != nil {
				b.t.Fatal(err)
			}
		},
		"withdrawn": func(b *bench, id string, asked *pendingAsk) {
			b.deliver(id, nodelink.AgentEvent{Number: 3, Run: 1, Kind: "state", ApprovalID: asked.id})
		},
	}
	afterwards := map[string]string{
		"allowed":   "Answered from phone",
		"denied":    "Answered from phone",
		"withdrawn": "workshop no longer waits for an answer",
	}
	for name, end := range endings {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			id := b.startOne().ID
			b.deliver(id, state(1, 1, stateWorking))
			asked := b.ask(id)
			b.deliver(id, state(2, 1, stateIdle))
			b.wantState(id, stateWaiting)
			end(b, id, asked)
			b.wantState(id, stateIdle)
			want := []string{"workshop waits for your answer: Bash", "Finished on workshop"}
			if last := afterwards[name]; last != "" {
				want = append(want, last)
			}
			if got := b.pushed(); !slices.Equal(got, want) {
				t.Fatalf("pushed %q, want %q", got, want)
			}
			if unanswered := b.session(id).Unanswered; (unanswered == "Bash") != (name == "expired") {
				t.Fatalf("the session says that nobody answered %q", unanswered)
			}
		})
	}
}

func TestARequestOfAnIdleAgentLeavesItIdle(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	b.deliver(id, state(1, 1, stateWorking), state(2, 1, stateIdle))
	first, second := b.ask(id), b.ask(id)
	b.wantState(id, stateWaiting)
	coretest.WantStatus(t, b.decide(b.phone, first.id, "allow", ""), http.StatusOK)
	b.wantState(id, stateWaiting)
	coretest.WantStatus(t, b.decide(b.phone, second.id, "allow", ""), http.StatusOK)
	b.wantState(id, stateIdle)
	b.deliver(id, state(3, 1, stateWorking))
	b.wantState(id, stateWorking)
}

func TestAnAgentThatWorksAgainWhileARequestWaitsKeepsWorking(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	b.deliver(id, state(1, 1, stateWorking), state(2, 1, stateIdle))
	asked := b.ask(id)
	b.deliver(id, state(3, 1, stateWorking))
	b.wantState(id, stateWaiting)
	coretest.WantStatus(t, b.decide(b.phone, asked.id, "deny", ""), http.StatusOK)
	b.wantState(id, stateWorking)
}

func TestARefusedMessageIsNotCarriedOutLater(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	b.deliver(id, state(1, 1, stateWorking), state(2, 1, stateIdle))
	b.node.sendErr = nodelink.Errorf(nodelink.CodeNotFound, "the agent is not running")
	b.node.startErr = func(string) error { return nodelink.ErrDisconnected }
	b.node.stopErr = nodelink.ErrDisconnected
	message := map[string]any{"text": "go on"}
	coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+id+"/messages", message).Code, http.StatusServiceUnavailable)
	b.wantState(id, stateIdle)

	refused := b.node.started[len(b.node.started)-1].Run
	report := nodelink.AgentSync{Instance: instance, Running: []nodelink.AgentRun{{SessionID: id, Run: refused}}}
	var result nodelink.AgentSyncResult
	if err := b.link(t.Context(), workshop, nodelink.MethodAgentSync, report, &result); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(result.Stop, report.Running) {
		t.Fatalf("the returning computer must stop %+v, was told %+v", report.Running, result.Stop)
	}
	b.deliver(id, state(3, refused, stateWorking))
	b.wantState(id, stateIdle)

	b.node.startErr, b.node.stopErr = nil, nil
	coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+id+"/messages", message).Code, http.StatusAccepted)
	if again := b.node.started[len(b.node.started)-1].Run; again <= refused {
		t.Fatalf("run %d started after run %d", again, refused)
	}
}

func TestEveryFailureIsPushed(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.node.startErr = func(string) error { return nodelink.ErrDisconnected }
	b.wantState(b.startOne().ID, stateFailed)
	if got := b.pushed(); !slices.Equal(got, []string{"Failed on workshop"}) {
		t.Fatalf("a failed start pushed %q", got)
	}

	b.node.startErr = nil
	id := b.startOne().ID
	b.deliver(id, state(1, 1, stateWorking))
	b.node.sendErr = nodelink.Errorf(nodelink.CodeNotFound, "the agent is not running")
	b.node.startErr = func(string) error { return nodelink.ErrDisconnected }
	coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+id+"/messages", map[string]any{"text": "go on"}).Code, http.StatusServiceUnavailable)
	b.wantState(id, stateFailed)
	if got := b.pushed(); !slices.Equal(got, []string{"Failed on workshop", "Failed on workshop"}) {
		t.Fatalf("a failed message pushed %q", got)
	}
}
