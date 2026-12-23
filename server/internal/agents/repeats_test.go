package agents

import (
	"net/http"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) decideForSession(approvalID, decision string) int {
	b.t.Helper()
	return b.phone.Post("/agent-approvals/"+approvalID+"/decision", map[string]any{"decision": decision, "forSession": true}).Code
}

func TestAYesCanCountForTheRestOfTheSession(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.repeatable = true
	id := b.startOne().ID
	b.deliver(id, state(1, 1, stateWorking))
	asked := b.ask(id)
	if !b.approval(asked.id).Repeatable {
		t.Fatal("the app cannot know that the command may be allowed for the session")
	}
	coretest.WantStatus(t, b.decideForSession(asked.id, "deny"), http.StatusUnprocessableEntity)
	coretest.WantStatus(t, b.decideForSession(asked.id, "allow"), http.StatusOK)
	if answer := asked.wait(t); !answer.Allowed || !answer.ForSession {
		t.Fatalf("the agent received %+v", answer)
	}
	if decided := b.approval(asked.id); !decided.ForSession || decided.Status != statusAllowed {
		t.Fatalf("the decided request is %+v", decided)
	}
	entries := b.fixture.Audit.Entries()
	if last := entries[len(entries)-1]; last != (coretest.AuditEntry{Action: allowForSessionAction, Target: asked.id, Outcome: core.Succeeded}) {
		t.Fatalf("the last audit entry is %+v", last)
	}
	b.deliver(id, nodelink.AgentEvent{Number: 2, Run: 1, Kind: "state", Tool: "Bash", Detail: "allowed, because you said yes before"})
	timeline := b.events(id)
	if last := timeline[len(timeline)-1]; last.Kind != "state" || last.Tool != "Bash" || last.Detail != "allowed, because you said yes before" {
		t.Fatalf("the timeline ends with %+v", last)
	}
	b.wantState(id, stateWorking)
}

func TestOnlyACommandIsAllowedForTheRestOfTheSession(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	b.deliver(id, state(1, 1, stateWorking))
	asked := b.ask(id)
	coretest.WantStatus(t, b.decideForSession(asked.id, "allow"), http.StatusUnprocessableEntity)
	if waits := b.approval(asked.id); waits.Status != statusPending || waits.Repeatable {
		t.Fatalf("the request is %+v", waits)
	}
	coretest.WantStatus(t, b.decide(b.phone, asked.id, "allow", ""), http.StatusOK)
	if answer := asked.wait(t); !answer.Allowed || answer.ForSession {
		t.Fatalf("the agent received %+v", answer)
	}
	coretest.WantStatus(t, b.decideForSession(asked.id, "allow"), http.StatusUnprocessableEntity)
}

func TestAYesDoesNotGrowAfterwards(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.repeatable = true
	id := b.startOne().ID
	b.deliver(id, state(1, 1, stateWorking))
	asked := b.ask(id)
	coretest.WantStatus(t, b.decide(b.phone, asked.id, "allow", ""), http.StatusOK)
	coretest.WantStatus(t, b.decideForSession(asked.id, "allow"), http.StatusConflict)
	if b.approval(asked.id).ForSession {
		t.Fatal("a second answer made the first one wider")
	}
}
