package agents

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

func (b *bench) askThenLeave(sessionID string) string {
	b.t.Helper()
	asked := b.ask(sessionID)
	asked.cancel()
	asked.waitForLoss(b.t)
	return asked.id
}

func (b *bench) keep(api humatest.TestAPI, approvalID, decision string) AgentApproval {
	b.t.Helper()
	response := api.Post("/agent-approvals/"+approvalID+"/decision", map[string]any{"decision": decision, "keep": true})
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[AgentApproval](b.t, response.Body.Bytes())
}

func (b *bench) waitUntilHeard(approvalID string) {
	b.t.Helper()
	until.True(b.t, "the computer waits for an answer", func() bool {
		return b.service.waiters.present(waiting{nodeID: workshop, approvalID: uuid.MustParse(approvalID)})
	})
}

func (b *bench) withdrawAnswer(approvalID string) int {
	b.t.Helper()
	return b.phone.Delete("/agent-approvals/" + approvalID + "/decision").Code
}

func (b *bench) toldOfDropped() []string {
	var bodies []string
	for _, message := range b.fixture.Push.Sent() {
		if strings.HasPrefix(message.Key, "answer:") {
			if message.Data["approvalId"] != "" || message.Data["sessionId"] == "" {
				b.t.Errorf("a word about an answer passes for a request: %v", message.Data)
			}
			bodies = append(bodies, message.Body.String())
		}
	}
	return bodies
}

func TestAYesWaitsForTheComputerThatAsked(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	approvalID := b.askThenLeave(id)
	kept := b.keep(b.phone, approvalID, "allow")
	if kept.Status != statusPending || kept.DecidedBy != "" || kept.KeptAnswer == nil || kept.KeptAnswer.Decision != "allow" || kept.KeptAnswer.GivenBy != phone.DeviceID {
		t.Fatalf("the hub keeps %+v", kept)
	}
	b.wantState(id, stateWaiting)
	if taken := b.fixture.Push.Withdrawn(); !slices.Contains(taken, "approval:"+approvalID) {
		t.Fatalf("the phones forget %v", taken)
	}
	for range 2 {
		if !b.askAgain(id, approvalID).wait(t).Allowed {
			t.Fatal("the yes did not reach the computer")
		}
	}
	if given := b.approval(approvalID); given.Status != statusAllowed || given.DecidedBy != phone.DeviceID || given.KeptAnswer != nil {
		t.Fatalf("the request is %+v", given)
	}
	b.wantState(id, stateWorking)
	timeline := b.events(id)
	if count := len(slices.DeleteFunc(timeline, func(event AgentEvent) bool { return !strings.HasPrefix(event.Detail, "allowed from phone") })); count != 1 {
		t.Fatalf("the timeline says %d times that it was allowed", count)
	}
	coretest.WantStatus(t, b.withdrawAnswer(approvalID), http.StatusConflict)
	if told := b.toldOfDropped(); len(told) > 0 {
		t.Fatalf("the owner hears %q", told)
	}
}

func TestAKeptAnswerIsNotReplacedByAnother(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	approvalID := b.askThenLeave(id)
	b.keep(b.laptop, approvalID, "deny")
	for name, other := range map[string]map[string]any{
		"a yes to keep":             {"decision": "allow", "keep": true},
		"a yes for now":             {"decision": "allow"},
		"a no with a reason":        {"decision": "deny", "keep": true, "reason": "other folder"},
		"a no with a reason, plain": {"decision": "deny", "reason": "other folder"},
	} {
		if code := b.phone.Post("/agent-approvals/"+approvalID+"/decision", other).Code; code != http.StatusConflict {
			t.Errorf("%s gives %d", name, code)
		}
	}
	if kept := b.keep(b.phone, approvalID, "deny"); kept.KeptAnswer == nil || kept.KeptAnswer.Decision != "deny" || kept.KeptAnswer.GivenBy != coretest.Caller.DeviceID {
		t.Fatalf("the hub keeps %+v", kept)
	}
	coretest.WantStatus(t, b.withdrawAnswer(approvalID), http.StatusOK)
	b.keep(b.phone, approvalID, "allow")
	if !b.askAgain(id, approvalID).wait(t).Allowed {
		t.Fatal("the yes that came after the no was taken back did not reach the computer")
	}
}

func TestANoReplacesAKeptYes(t *testing.T) {
	t.Parallel()
	for name, keep := range map[string]bool{"from a page": true, "from a bubble": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			id := b.startOne().ID
			approvalID := b.askThenLeave(id)
			b.keep(b.phone, approvalID, "allow")
			response := b.laptop.Post("/agent-approvals/"+approvalID+"/decision", map[string]any{"decision": "deny", "keep": keep, "reason": "other folder"})
			coretest.WantStatus(t, response.Code, http.StatusOK)
			if decision := b.askAgain(id, approvalID).wait(t); decision.Allowed || decision.Reason != "other folder" {
				t.Fatalf("the agent received %+v", decision)
			}
			if told := b.toldOfDropped(); len(told) > 0 {
				t.Fatalf("the owner hears %q", told)
			}
		})
	}
}

func TestTheSameAnswerToAQuestionCountsOnceAndANoDoesNotReplaceIt(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	asked := b.request(id, kindQuestion, "Which?", nodelink.AgentQuestion{Text: "Which?", Choices: []nodelink.AgentChoice{{Label: "This"}, {Label: "That"}}})
	asked.cancel()
	asked.waitForLoss(t)
	inWords := map[string]any{"decision": "allow", "keep": true, "answers": []map[string]any{{"choices": []int{}, "text": "neither"}}}
	give := func(answer map[string]any) int {
		return b.phone.Post("/agent-approvals/"+asked.id+"/decision", answer).Code
	}
	for range 2 {
		coretest.WantStatus(t, give(inWords), http.StatusOK)
	}
	coretest.WantStatus(t, give(map[string]any{"decision": "deny", "keep": true}), http.StatusConflict)
	if kept := b.approval(asked.id).KeptAnswer; kept == nil || len(kept.Answers) != 1 || kept.Answers[0].Text != "neither" {
		t.Fatalf("the hub keeps %+v", kept)
	}
}

func TestAnAnswerIsNotKeptForAComputerThatListens(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	asked := b.ask(b.startOne().ID)
	if given := b.keep(b.phone, asked.id, "allow"); given.Status != statusAllowed || given.KeptAnswer != nil {
		t.Fatalf("the request is %+v", given)
	}
	if !asked.wait(t).Allowed {
		t.Fatal("the yes did not reach the computer")
	}
}

func TestAKeptAnswerIsTakenBack(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	approvalID := b.askThenLeave(id)
	coretest.WantStatus(t, b.withdrawAnswer(approvalID), http.StatusConflict)
	b.keep(b.phone, approvalID, "allow")
	coretest.WantStatus(t, b.withdrawAnswer(approvalID), http.StatusOK)
	entries := b.fixture.Audit.Entries()
	if last := entries[len(entries)-1]; last != (coretest.AuditEntry{Action: takeBackAnswerAction, Target: approvalID, Outcome: core.Succeeded}) {
		t.Fatalf("the last audit entry is %+v", last)
	}
	if open := b.approval(approvalID); open.Status != statusPending || open.KeptAnswer != nil {
		t.Fatalf("the request is %+v", open)
	}
	again := b.askAgain(id, approvalID)
	b.waitUntilHeard(approvalID)
	coretest.WantStatus(t, b.decide(b.phone, approvalID, "deny", "other folder"), http.StatusOK)
	if decision := again.wait(t); decision.Allowed || decision.Reason != "other folder" {
		t.Fatalf("the agent received %+v", decision)
	}
}

func TestAKeptYesCountsOnlyForItsQuestion(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	approvalID := b.askThenLeave(id)
	b.keep(b.phone, approvalID, "allow")
	other := nodelink.AgentApproval{ID: approvalID, SessionID: id, Run: 1, Tool: "Bash", Summary: "command: rm -rf everything"}
	if err := b.link(t.Context(), workshop, nodelink.MethodAgentApproval, other, nil); !refusedWith(err, nodelink.CodeForbidden) {
		t.Fatalf("another question was answered with %v", err)
	}
	b.deliver(id, nodelink.AgentEvent{Number: 1, Run: 1, Kind: "state", ApprovalID: approvalID})
	dropped := b.approval(approvalID)
	if dropped.Status != statusDenied || dropped.DecidedBy != "" || dropped.KeptAnswer == nil {
		t.Fatalf("the request is %+v", dropped)
	}
	if told := b.toldOfDropped(); !slices.Equal(told, []string{"Your answer did not count, the agent on workshop no longer waited for it"}) {
		t.Fatalf("the owner hears %q", told)
	}
}

func TestAKeptAnswerEndsWithTheRequest(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	approvalID := b.askThenLeave(id)
	b.keep(b.phone, approvalID, "allow")
	b.clock.advance(defaultAnswerWindow)
	if decision := b.askAgain(id, approvalID).wait(t); decision.Allowed || !decision.Expired || decision.Reason != cameTooLate {
		t.Fatalf("the agent received %+v", decision)
	}
	if late := b.approval(approvalID); late.Status != statusExpired || late.KeptAnswer == nil {
		t.Fatalf("the request is %+v", late)
	}
	if told := b.toldOfDropped(); !slices.Equal(told, []string{"Your answer did not count, workshop was not back in time"}) {
		t.Fatalf("the owner hears %q", told)
	}
}

func TestAStoppedAgentNeedsNoWordAboutItsAnswer(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	approvalID := b.askThenLeave(id)
	b.keep(b.phone, approvalID, "allow")
	coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+id+"/stop").Code, http.StatusAccepted)
	b.wantState(id, stateStopped)
	if told := b.toldOfDropped(); len(told) > 0 {
		t.Fatalf("the owner hears %q", told)
	}
}

func TestAKeptAnswerOfALoginThatIsGoneDoesNotCount(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	approvalID := b.askThenLeave(id)
	b.keep(b.phone, approvalID, "allow")
	b.service.mayUse = func(identity.Caller) bool { return false }
	asked := len(b.fixture.Push.Sent())
	again := b.askAgain(id, approvalID)
	until.True(t, "the kept yes is forgotten", func() bool { return b.approval(approvalID).KeptAnswer == nil })
	b.waitUntilHeard(approvalID)
	if open := b.approval(approvalID); open.Status != statusPending {
		t.Fatalf("the request is %+v", open)
	}
	until.True(t, "the phones ask again", func() bool { return len(b.fixture.Push.Sent()) > asked })
	if sent := b.fixture.Push.Sent()[asked:]; len(sent) != 1 || sent[0].Key != "approval:"+approvalID {
		t.Fatalf("pushed %+v", sent)
	}
	b.decide(b.laptop, approvalID, "deny", "")
	if again.wait(t).Allowed {
		t.Fatal("the yes of a login that is gone counted")
	}
}

func TestAKeptYesOfALostPhoneDoesNotCount(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	approvalID := b.askThenLeave(id)
	b.keep(b.phone, approvalID, "allow")
	b.fixture.Devices.Items = append(b.fixture.Devices.Items, core.Device{ID: phone.DeviceID, HasNoAccess: true})
	again := b.askAgain(id, approvalID)
	until.True(t, "the kept yes is forgotten", func() bool { return b.approval(approvalID).KeptAnswer == nil })
	b.waitUntilHeard(approvalID)
	b.decide(b.laptop, approvalID, "deny", "")
	if again.wait(t).Allowed {
		t.Fatal("the yes of a phone without access counted")
	}
}
