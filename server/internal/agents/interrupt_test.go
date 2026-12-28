package agents

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) interrupt(id string, seen ...any) (int, huma.ErrorModel) {
	b.t.Helper()
	response := b.phone.Post("/agent-sessions/"+id+"/interrupt", seen...)
	if response.Code < http.StatusBadRequest {
		return response.Code, huma.ErrorModel{}
	}
	return response.Code, coretest.Decode[huma.ErrorModel](b.t, response.Body.Bytes())
}

func (b *bench) answerInterrupts(answer error) *[]nodelink.AgentInterrupt {
	var asked []nodelink.AgentInterrupt
	b.fixture.Nodes.Handlers[nodelink.MethodAgentInterrupt] = func(_ string, parameters any) (any, error) {
		request, _ := parameters.(nodelink.AgentInterrupt)
		asked = append(asked, request)
		return nil, answer
	}
	return &asked
}

func TestAStoppedTurnIsNotTheEndOfTheSession(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	asked := b.answerInterrupts(nil)
	id := b.startOne().ID
	b.deliver(id, state(1, 1, "working"))
	status, _ := b.interrupt(id)
	coretest.WantStatus(t, status, http.StatusAccepted)
	if !slices.Equal(*asked, []nodelink.AgentInterrupt{{SessionID: id, Run: 1, SeenThrough: 1}}) {
		t.Fatalf("the node was asked %+v", *asked)
	}
	idle := state(2, 1, "idle")
	idle.Interrupted, idle.Detail = true, "the turn was stopped"
	b.deliver(id, idle)
	b.wantState(id, "idle")
	events := b.events(id)
	if last := events[len(events)-1]; last.Text != "idle" || last.Detail != "the turn was stopped" {
		t.Fatalf("the timeline ends with %+v", last)
	}
	if sent := b.fixture.Push.Sent(); len(sent) > 0 {
		t.Fatalf("the owner was told what they just did: %+v", sent)
	}
	status, _ = b.interrupt(id)
	coretest.WantStatus(t, status, http.StatusAccepted)
	if len(*asked) != 1 {
		t.Fatal("an idle agent was asked to stop")
	}
	b.deliver(id, state(3, 1, "working"), state(4, 1, "idle"))
	if sent := b.fixture.Push.Sent(); len(sent) != 1 || sent[0].Body.String() != "Finished on workshop" {
		t.Fatalf("the next turn pushed %+v", sent)
	}
	if entries := b.fixture.Audit.Entries(); !slices.ContainsFunc(entries, func(entry coretest.AuditEntry) bool {
		return entry.Action == interruptAction && entry.Target == id && entry.Outcome == core.Succeeded
	}) {
		t.Fatalf("the audit log has %+v", entries)
	}
}

func TestAStopThatComesLateLeavesTheNextTurnAlone(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	asked := b.answerInterrupts(nil)
	id := b.startOne().ID
	b.deliver(id, state(1, 1, "working"))
	seen := map[string]any{"seenThrough": len(b.events(id))}
	b.deliver(id, said(2, "Still at it"))
	status, _ := b.interrupt(id, seen)
	coretest.WantStatus(t, status, http.StatusAccepted)
	b.deliver(id, state(3, 1, "idle"), state(4, 1, "working"))
	status, problem := b.interrupt(id, seen)
	coretest.WantStatus(t, status, http.StatusConflict)
	if problem.Detail != errOtherTurn.Error() || len(*asked) != 1 {
		t.Fatalf("the hub says %q and asked the node %d times", problem.Detail, len(*asked))
	}
	status, _ = b.interrupt(id, map[string]any{"seenThrough": len(b.events(id))})
	coretest.WantStatus(t, status, http.StatusAccepted)
}

func TestAStopThatComesLateLeavesTheQueueAlone(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.inTurn()
	seen := map[string]any{"seenThrough": len(b.events(id))}
	b.queue(b.phone, id, "next")
	b.deliver(id, state(2, 1, stateIdle))
	status, problem := b.interrupt(id, seen)
	coretest.WantStatus(t, status, http.StatusConflict)
	if problem.Detail != errOtherTurn.Error() {
		t.Fatalf("the hub says %q", problem.Detail)
	}
	b.wantHeld(id, "")
	status, _ = b.interrupt(id, map[string]any{"seenThrough": len(b.events(id))})
	coretest.WantStatus(t, status, http.StatusAccepted)
	b.wantHeld(id, heldStopped)
}

func TestAStopAfterTheLastTurnIsQuiet(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.inTurn()
	seen := map[string]any{"seenThrough": len(b.events(id))}
	b.deliver(id, state(2, 1, stateIdle))
	status, _ := b.interrupt(id, seen)
	coretest.WantStatus(t, status, http.StatusAccepted)
}

func TestATurnThatCannotBeStoppedSaysWhy(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		answer error
		status int
		kind   string
	}{
		"an older node":    {nodelink.Errorf(nodelink.CodeUnknownMethod, "unknown"), http.StatusConflict, "urn:tsynapse:" + olderNode},
		"no such run":      {nodelink.Errorf(nodelink.CodeNotFound, "not running"), http.StatusConflict, ""},
		"the next turn":    {nodelink.Errorf(nodelink.CodeTurnOver, "over"), http.StatusConflict, ""},
		"a computer away":  {nodelink.ErrDisconnected, http.StatusServiceUnavailable, ""},
		"another disorder": {nodelink.Errorf(nodelink.CodeInternal, "broken"), http.StatusBadGateway, ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			b.answerInterrupts(test.answer)
			id := b.startOne().ID
			b.deliver(id, state(1, 1, "working"))
			status, problem := b.interrupt(id)
			coretest.WantStatus(t, status, test.status)
			if test.kind != "" && problem.Type != test.kind {
				t.Fatalf("the problem is %+v", problem)
			}
			b.wantState(id, "working")
			b.deliver(id, state(2, 1, "failed"))
			status, _ = b.interrupt(id)
			coretest.WantStatus(t, status, http.StatusConflict)
		})
	}
	b := newBench(t)
	status, _ := b.interrupt("0190a1b2-0000-7000-8000-000000000000")
	coretest.WantStatus(t, status, http.StatusNotFound)
}

func TestATurnEndsAndBeginsWhileAHelperWaitsForAnAnswer(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.inTurn()
	asked := b.ask(id)
	b.deliver(id, said(2, "The helper goes on"), state(3, 1, stateIdle))
	b.wantState(id, stateWaiting)
	b.deliver(id, state(4, 1, stateWorking))
	b.wantState(id, stateWaiting)
	if code := b.decide(b.phone, asked.id, "allow", ""); code != http.StatusOK {
		t.Fatalf("the answer got %d", code)
	}
	b.wantState(id, stateWorking)
	var told []string
	for _, event := range b.events(id) {
		if event.Kind == kindState {
			told = append(told, strings.TrimSpace(event.Text+" "+event.Tool))
		}
	}
	if want := []string{"working", "waiting Bash", "idle", "working", "working Bash"}; !slices.Equal(told, want) {
		t.Fatalf("the timeline tells %q, want %q", told, want)
	}
}
