package agents

import (
	"net/http"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func overloaded(number, run int64, state string) nodelink.AgentEvent {
	return nodelink.AgentEvent{Number: number, Run: run, Kind: "state", State: state, Detail: "at capacity", Overloaded: true}
}

func (b *bench) overloads(state string) string {
	b.t.Helper()
	b.linked(workshop)
	id := b.startOne().ID
	b.deliver(
		id, nodelink.AgentEvent{Number: 1, Run: 1, Kind: "state", State: stateWorking, ResumeToken: "token"},
		nodelink.AgentEvent{Number: 2, Run: 1, Kind: "state", Running: &nodelink.AgentRunning{Model: "claude-opus-5-6"}},
		overloaded(3, 1, state),
	)
	return id
}

func (b *bench) answersOverload(id string, answer map[string]any) (int, AgentSession) {
	b.t.Helper()
	response := b.phone.Post("/agent-sessions/"+id+"/overload", answer)
	if response.Code != http.StatusOK {
		return response.Code, AgentSession{}
	}
	return response.Code, coretest.Decode[AgentSession](b.t, response.Body.Bytes())
}

func TestTheOwnerIsAskedWhenAModelIsOverloaded(t *testing.T) {
	t.Parallel()
	for state, tries := range map[string]bool{stateFailed: false, stateWorking: true} {
		t.Run(state, func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			id := b.overloads(state)
			if asked := b.session(id).Overload; asked == nil || *asked != (AgentOverload{Model: "claude-opus-5-6", Tries: tries}) {
				t.Fatalf("the session shows %+v", asked)
			}
			sent := b.fixture.Push.Sent()
			if len(sent) != 1 || !sent[0].Urgent || sent[0].Data["sessionId"] != id || sent[0].Body.String() != "The model is overloaded on workshop. Continue with another one?" {
				t.Fatalf("the owner got %+v", sent)
			}
			if len(b.node.started) != 1 || len(b.sends()) != 0 {
				t.Fatal("something happened without an answer")
			}
			status, waits := b.answersOverload(id, map[string]any{"answer": "wait"})
			coretest.WantStatus(t, status, http.StatusOK)
			if waits.Overload != nil || waits.State != state || waits.SwitchedFrom != "" || len(b.node.started) != 1 {
				t.Fatalf("after waiting the session is %+v", waits)
			}
			status, _ = b.answersOverload(id, map[string]any{"answer": "again"})
			coretest.WantStatus(t, status, http.StatusConflict)
		})
	}
}

func TestAnotherFailureAsksNothing(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	b.deliver(id, nodelink.AgentEvent{Number: 1, Run: 1, Kind: "state", State: stateWorking, ResumeToken: "token"}, state(2, 1, stateFailed))
	if asked := b.session(id).Overload; asked != nil {
		t.Fatalf("the session shows %+v", asked)
	}
	status, _ := b.answersOverload(id, map[string]any{"answer": "switch", "model": "sonnet"})
	coretest.WantStatus(t, status, http.StatusConflict)
	if b.session(id).Model != "" || len(b.node.started) != 1 {
		t.Fatal("the model changed all the same")
	}
}

func TestAnEndedTurnContinuesWithTheOtherModel(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.answerChanges(nodelink.Errorf(nodelink.CodeNotFound, "the agent is not running"))
	id := b.overloads(stateFailed)
	status, switched := b.answersOverload(id, map[string]any{"answer": "switch", "model": "sonnet"})
	coretest.WantStatus(t, status, http.StatusOK)
	if switched.Model != "sonnet" || switched.SwitchedFrom != "claude-opus-5-6" || switched.Overload != nil || switched.Failure != "" {
		t.Fatalf("the session is %+v", switched)
	}
	if last := b.node.started[len(b.node.started)-1]; last.Run != 2 || last.Model != "sonnet" || last.Prompt != overloadPrompt || last.ResumeToken != "token" {
		t.Fatalf("the next run started with %+v", last)
	}
	b.deliver(id, state(4, 2, stateWorking), state(5, 2, stateIdle))
	status, back, _ := b.changeTo(id, map[string]any{"model": "claude-opus-5-6"})
	coretest.WantStatus(t, status, http.StatusOK)
	if back.SwitchedFrom != "" || back.Model != "claude-opus-5-6" {
		t.Fatalf("after the way back the session is %+v", back)
	}
}

func TestATurnThatStillTriesBeginsAgain(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		answer map[string]any
		model  string
		from   string
	}{
		"with another model":  {map[string]any{"answer": "switch", "model": "sonnet"}, "sonnet", "claude-opus-5-6"},
		"with the same model": {map[string]any{"answer": "again"}, "", ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			asked := b.answerChanges(nil)
			id := b.overloads(stateWorking)
			status, session := b.answersOverload(id, test.answer)
			coretest.WantStatus(t, status, http.StatusOK)
			if session.Overload != nil || session.State != stateWorking || session.Model != test.model || session.SwitchedFrom != test.from {
				t.Fatalf("the session is %+v", session)
			}
			want := []nodelink.AgentAdjust{{SessionID: id, Run: 1, Model: test.model, ApprovalPolicy: "ask", Again: overloadPrompt}}
			if !slices.Equal(*asked, want) || len(b.node.started) != 1 {
				t.Fatalf("the node was asked %+v", *asked)
			}
		})
	}
}

func TestTheQuestionGoesWhenTheModelAnswers(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.overloads(stateWorking)
	b.deliver(id, state(4, 1, stateWorking))
	if asked := b.session(id).Overload; asked != nil {
		t.Fatalf("the session still shows %+v", asked)
	}
	if !slices.Contains(b.fixture.Push.Withdrawn(), "overload:"+id) {
		t.Fatal("the notification stays")
	}
}

func TestACardStaysWhenTheComputerIsAway(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.overloads(stateFailed)
	b.linked()
	status, _ := b.answersOverload(id, map[string]any{"answer": "switch", "model": "sonnet"})
	coretest.WantStatus(t, status, http.StatusServiceUnavailable)
	if session := b.session(id); session.Overload == nil || session.Model != "" {
		t.Fatalf("the session is %+v", session)
	}
}
