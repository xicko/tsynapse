package agents

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const usedUpPush = "Stopped on workshop, its allowance is used up"

func (b *bench) allows(id string, wanted map[string]any, status int) {
	b.t.Helper()
	coretest.WantStatus(b.t, b.phone.Put("/agent-sessions/"+id+"/allowance", wanted).Code, status)
}

func (b *bench) worksFor(span time.Duration) {
	b.t.Helper()
	for passed := time.Duration(0); passed < span; passed += allowanceInterval {
		b.clock.advance(allowanceInterval)
		if err := b.service.watchAllowances(b.t.Context(), allowanceInterval); err != nil {
			b.t.Fatal(err)
		}
	}
}

func (b *bench) uses(id string, output int64) {
	b.t.Helper()
	spans := []nodelink.AgentTokensInSpan{{At: b.session(id).CreatedAt.Truncate(nodelink.TokenSpan), AgentTokens: nodelink.AgentTokens{CacheRead: 1_000_000, Output: output}}}
	b.answerWith(nodelink.MethodAgentTokens, nodelink.AgentTokensUsed{Conversations: []nodelink.AgentConversationTokens{{SessionID: id, Spans: spans}}}, nil)
	b.clock.advance(time.Millisecond)
	if _, err := b.fixture.Dependencies.Database.Exec(b.t.Context(), "UPDATE agent_sessions SET tokens_counted_at = NULL WHERE id = $1", id); err != nil {
		b.t.Fatal(err)
	}
	if err := b.service.countTokensOn(b.t.Context(), workshop); err != nil {
		b.t.Fatal(err)
	}
}

func (b *bench) wantAllowance(id string, want AgentAllowanceUse) {
	b.t.Helper()
	if got := b.session(id).Allowance; got == nil || *got != want {
		b.t.Fatalf("the allowance is %+v, want %+v", got, want)
	}
}

func TestASessionStopsWhenItsTokensAreUsedUp(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.work()
	b.uses(id, 7000)
	b.allows(id, map[string]any{"tokens": 5000}, http.StatusOK)
	b.uses(id, 11_999)
	b.worksFor(allowanceInterval)
	b.wantState(id, stateWorking)
	b.wantAllowance(id, AgentAllowanceUse{AgentAllowance: AgentAllowance{Tokens: 5000}, UsedTokens: 4999})
	b.queue(b.phone, id, "next")
	b.uses(id, 12_000)
	b.worksFor(allowanceInterval)
	b.wantState(id, stateStopped)
	if detail := b.lastDetail(id); detail != errAllowanceUsed.Error() || len(b.node.stops()) != 1 {
		t.Fatalf("the session ended with %q after %d stops", detail, len(b.node.stops()))
	}
	b.wantPushed(usedUpPush)
	b.wantHeld(id, heldStopped)
	b.wantWaiting(id, "next")
	b.wantAllowance(id, AgentAllowanceUse{AgentAllowance: AgentAllowance{Tokens: 5000}, UsedTokens: 5000, WorkedMinutes: 1, UsedUp: true})

	b.say(b.phone, id, "message-0001", "continue", http.StatusAccepted)
	b.wantState(id, stateStarting)
	b.wantAllowance(id, AgentAllowanceUse{AgentAllowance: AgentAllowance{Tokens: 5000}})
	b.worksFor(allowanceInterval)
	b.wantState(id, stateStarting)
}

func TestOnlyWorkCountsAsTime(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.work()
	b.allows(id, map[string]any{"minutes": 10}, http.StatusOK)
	b.worksFor(4 * time.Minute)
	b.deliver(id, state(4, 1, stateIdle))
	b.worksFor(time.Hour)
	b.deliver(id, state(5, 1, stateWorking))
	b.linked()
	b.worksFor(time.Hour)
	b.linked(workshop)
	b.worksFor(5 * time.Minute)
	b.wantState(id, stateWorking)
	b.wantAllowance(id, AgentAllowanceUse{AgentAllowance: AgentAllowance{Minutes: 10}, WorkedMinutes: 9})
	b.worksFor(time.Minute)
	b.wantState(id, stateStopped)
	b.wantAllowance(id, AgentAllowanceUse{AgentAllowance: AgentAllowance{Minutes: 10}, WorkedMinutes: 10, UsedUp: true})
}

func TestTheOwnerChangesAnAllowance(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.linked(workshop)
	response := b.phone.Post("/agent-sessions", map[string]any{"prompt": "fix it", "targets": []map[string]any{target(workshop)}, "allowance": map[string]any{"tokens": 1000, "minutes": 1}})
	coretest.WantStatus(t, response.Code, http.StatusCreated)
	started := coretest.Decode[AgentSessionList](t, response.Body.Bytes()).Items[0]
	b.wantAllowance(started.ID, AgentAllowanceUse{AgentAllowance: AgentAllowance{Tokens: 1000, Minutes: 1}})
	b.deliver(started.ID, state(1, 1, stateWorking))
	b.worksFor(allowanceInterval)
	b.allows(started.ID, map[string]any{"minutes": 1}, http.StatusOK)
	b.worksFor(allowanceInterval)
	b.wantState(started.ID, stateWorking)
	coretest.WantStatus(t, b.phone.Delete("/agent-sessions/"+started.ID+"/allowance").Code, http.StatusNoContent)
	b.worksFor(10 * time.Minute)
	if session := b.wantState(started.ID, stateWorking); session.Allowance != nil {
		t.Fatalf("the allowance is still %+v", session.Allowance)
	}
	b.allows(started.ID, map[string]any{}, http.StatusUnprocessableEntity)
	b.allows("0197e9c4-0000-7000-8000-000000000000", map[string]any{"minutes": 1}, http.StatusNotFound)
}

func TestNothingButTheOwnerContinuesAfterAnAllowance(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.asleep(b.hourly("loop", time.Hour))
	b.allows(id, map[string]any{"tokens": 1000}, http.StatusOK)
	b.uses(id, 1000)
	b.clock.advance(time.Hour + loopGrace)
	b.runLoops()
	b.wantStarts(1)
	if session := b.session(id); len(session.Loops) != 0 {
		t.Fatalf("the agent still repeats %+v", session.Loops)
	}
	b.refuseNext(nil)
	first := b.inTurn()
	b.allows(first, map[string]any{"tokens": 1000}, http.StatusOK)
	b.queue(b.phone, first, "next")
	b.uses(first, 1000)
	b.deliver(first, state(2, 1, stateIdle))
	b.compared(first)
	b.deliverAll()
	b.wantSent()
	b.wantHeld(first, heldRefused)
	b.wantWaiting(first, "next")
}

func TestAHandedOverSessionKeepsWhatIsLeftOfItsAllowance(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.handsOver("claude", nil)
	first := b.atLimit()
	b.uses(first, 500)
	b.allows(first, map[string]any{"tokens": 1000}, http.StatusOK)
	b.uses(first, 900)
	b.handOver()
	second := b.session(first).HandOver.ToID
	b.wantAllowance(second, AgentAllowanceUse{AgentAllowance: AgentAllowance{Tokens: 1000}, UsedTokens: 400})
}

func TestAManagerCannotContinueAWorkerWithoutAllowance(t *testing.T) {
	t.Parallel()
	b := newCrewBench(t)
	b.linked(workshop, attic)
	worker := b.hired("workshop", "docs")
	b.reports(worker.NodeID, worker, state(1, 1, stateWorking))
	b.allows(worker.ID, map[string]any{"minutes": 1}, http.StatusOK)
	b.worksFor(time.Minute)
	b.wantState(worker.ID, stateStopped)
	b.refused(nodelink.CrewMessageWorker, nodelink.CrewMessage{Worker: "docs", Text: "continue"}, "allowance", "only the owner")
	b.manage(nodelink.CrewListWorkers, struct{}{}, "because the allowance that the owner gave it is used up")
	b.rests()
	b.tells()
	if told := b.sentTo(b.manager); len(told) != 1 || !slices.ContainsFunc(newsIn(told[0]), func(news AgentWorkerNews) bool { return news.Kind == noteAllowance }) {
		t.Fatalf("the manager heard %q", told)
	}
	b.allows(worker.ID, map[string]any{"minutes": 5}, http.StatusOK)
	b.manage(nodelink.CrewMessageWorker, nodelink.CrewMessage{Worker: "docs", Text: "continue"})
}
