package agents

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
)

type approving struct{ onlyPhone bool }

func (a *approving) WhyNotApprover(_ context.Context, caller identity.Caller) (string, error) {
	if a.onlyPhone && caller.DeviceID != phone.DeviceID {
		return "only your phone or tablet can approve this", nil
	}
	return "", nil
}

func (a *approving) WhyNotPhone(ctx context.Context, caller identity.Caller) (refusal string, canAsk bool, err error) {
	refusal, err = a.WhyNotApprover(ctx, caller)
	return refusal, true, err
}

func TestOnlyAPhoneApprovesARequest(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.approvers.onlyPhone, b.repeatable = true, true
	b.linked(workshop)
	asked := b.ask(b.startOne().ID)
	decision := "/agent-approvals/" + asked.id + "/decision"
	before := len(b.fixture.Push.Sent())

	for _, yes := range []map[string]any{{"decision": "allow"}, {"decision": "allow", "keep": true}, {"decision": "allow", "forSession": true}} {
		refused := b.laptop.Post(decision, yes)
		if refused.Code != http.StatusForbidden || !strings.Contains(refused.Body.String(), core.ProblemType(core.NeedsPhone)) {
			t.Fatalf("a computer got %d %s for %v", refused.Code, refused.Body, yes)
		}
	}
	if got := b.approval(asked.id); got.Status != statusPending || got.KeptAnswer != nil {
		t.Fatalf("the request is %+v", got)
	}
	sent := b.fixture.Push.Sent()[before:]
	if len(sent) == 0 || sent[0].Data["approvalId"] != asked.id || !sent[0].Urgent {
		t.Fatalf("the phone got %+v", sent)
	}
	coretest.WantStatus(t, b.phone.Post(decision, map[string]any{"decision": "allow"}).Code, http.StatusOK)
	if got := <-asked.result; !got.Allowed {
		t.Fatalf("the computer got %+v", got)
	}
}

func TestAComputerSaysNoAndAnswersQuestions(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.approvers.onlyPhone = true
	b.linked(workshop)
	id := b.startOne().ID
	asked := b.ask(id)
	coretest.WantStatus(t, b.laptop.Post("/agent-approvals/"+asked.id+"/decision", map[string]any{"decision": "deny"}).Code, http.StatusOK)
	if got := <-asked.result; got.Allowed {
		t.Fatalf("the computer got %+v", got)
	}
	for policy, want := range map[string]int{askPolicy: http.StatusOK, "edit": http.StatusForbidden, autoPolicy: http.StatusForbidden} {
		if _, err := b.fixture.Dependencies.Database.Exec(t.Context(), "UPDATE agent_sessions SET approval_policy = $1", policy); err != nil {
			t.Fatal(err)
		}
		plan := b.request(id, kindPlan, "1. Write it")
		if got := b.laptop.Post("/agent-approvals/"+plan.id+"/decision", map[string]any{"decision": "allow"}).Code; got != want {
			t.Errorf("a computer that approves a plan under %s gets %d, want %d", policy, got, want)
		}
		if want != http.StatusOK {
			coretest.WantStatus(t, b.laptop.Post("/agent-approvals/"+plan.id+"/decision", map[string]any{"decision": "deny", "reason": "smaller"}).Code, http.StatusOK)
		}
	}
}
