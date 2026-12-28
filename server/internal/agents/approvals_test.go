package agents

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"
	"github.com/xicko/tsynapse/server/internal/wording"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestAnotherDeviceDecides(t *testing.T) {
	t.Parallel()
	for _, decision := range []string{"allow", "deny"} {
		t.Run(decision, func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			id := b.startOne().ID
			b.deliver(id, state(1, 1, stateWorking))
			asked := b.ask(id)
			b.wantState(id, stateWaiting)
			pending := b.approvals(statusPending)
			if len(pending) != 1 || pending[0].Tool != "Bash" || pending[0].Summary != "command: rm -rf secret-build" || pending[0].SessionID != id {
				t.Fatalf("pending = %+v", pending)
			}
			coretest.WantStatus(t, b.decide(b.phone, asked.id, decision, " keep it "), http.StatusOK)
			answer := asked.wait(t)
			if answer.Allowed != (decision == "allow") || answer.Expired || answer.Reason != "keep it" {
				t.Fatalf("the agent received %+v", answer)
			}
			decided := b.approvals("")[0]
			if decided.DecidedBy != phone.DeviceID || decided.DecidedAt == nil || decided.Status == statusPending {
				t.Fatalf("unexpected approval %+v", decided)
			}
			b.wantState(id, stateWorking)
			timeline := b.events(id)
			if last := timeline[len(timeline)-1]; last.Tool != "Bash" || !strings.HasPrefix(last.Detail, decided.Status+" from phone") {
				t.Fatalf("the last event is %+v", last)
			}
			wanted := core.Succeeded
			entries := b.fixture.Audit.Entries()
			if last := entries[len(entries)-1]; last != (coretest.AuditEntry{Action: "agent." + decision, Target: asked.id, Outcome: wanted}) {
				t.Fatalf("the last audit entry is %+v", last)
			}
			if !slices.Contains(b.fixture.Events.Published(), events.AgentApprovalUpdated) {
				t.Fatal("no device was told about the approval")
			}
			if taken := b.fixture.Push.Withdrawn(); !slices.Equal(taken, []string{"approval:" + asked.id}) {
				t.Fatalf("the phones forget %v", taken)
			}
		})
	}
}

func TestOneRequestCanBeReadAtAnyTime(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	asked := b.ask(b.startOne().ID)
	asking := b.approval(asked.id)
	if asking.Status != statusPending || !asking.ExpiresAt.Equal(asking.CreatedAt.Add(defaultAnswerWindow)) {
		t.Fatalf("the waiting request is %+v", asking)
	}
	b.clock.advance(time.Minute)
	b.decide(b.laptop, asked.id, "deny", "not now")
	decided := b.approval(asked.id)
	if decided.Status != statusDenied || decided.Reason != "not now" || !decided.ExpiresAt.Equal(asking.ExpiresAt) {
		t.Fatalf("the answered request is %+v", decided)
	}
	coretest.WantStatus(t, b.phone.Get("/agent-approvals/"+uuid.NewString()).Code, http.StatusNotFound)
}

func TestADecisionIsFinal(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	asked := b.ask(b.startOne().ID)
	coretest.WantStatus(t, b.decide(b.phone, asked.id, "deny", ""), http.StatusOK)
	coretest.WantStatus(t, b.decide(b.laptop, asked.id, "deny", ""), http.StatusOK)
	coretest.WantStatus(t, b.decide(b.laptop, asked.id, "allow", ""), http.StatusConflict)
	if asked.wait(t).Allowed {
		t.Fatal("a denied request was allowed")
	}
	if again := b.askAgain(b.approvals("")[0].SessionID, asked.id).wait(t); again.Allowed {
		t.Fatal("asking again changed the answer")
	}
}

func TestACutRequestTakesOnlyANo(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	for _, kind := range []string{"", nodelink.AgentAsksPlan} {
		asked := b.askFor(nodelink.AgentApproval{
			ID: uuid.NewString(), SessionID: id, Run: 1, Tool: "Bash", Kind: kind, Summary: nodelink.CutRequest(7, "command: ls"),
		})
		coretest.WantStatus(t, b.decide(b.phone, asked.id, "allow", ""), http.StatusUnprocessableEntity)
		coretest.WantStatus(t, b.decide(b.phone, asked.id, "deny", ""), http.StatusOK)
		if asked.wait(t).Allowed {
			t.Fatalf("a cut request of the kind %q was allowed", kind)
		}
	}
}

func TestOnlyOneOfTwoAnswersCounts(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	asked := b.ask(b.startOne().ID)
	var accepted atomic.Int32
	var group sync.WaitGroup
	for _, decision := range []string{"allow", "deny"} {
		group.Go(func() {
			if b.decide(b.phone, asked.id, decision, "") == http.StatusOK {
				accepted.Add(1)
			}
		})
	}
	group.Wait()
	if accepted.Load() != 1 {
		t.Fatalf("%d answers were accepted", accepted.Load())
	}
	if allowed := b.approvals(statusAllowed); asked.wait(t).Allowed != (len(allowed) == 1) {
		t.Fatal("the agent and the hub disagree")
	}
}

func TestSilenceIsANo(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	asked := b.ask(id)
	other := b.ask(id)
	b.clock.advance(defaultAnswerWindow - time.Second)
	if err := b.service.expireOverdue(t.Context()); err != nil {
		t.Fatal(err)
	}
	if pending := b.approvals(statusPending); len(pending) != 2 {
		t.Fatalf("%d requests wait one second before the end", len(pending))
	}
	b.clock.advance(time.Second)
	coretest.WantStatus(t, b.decide(b.phone, asked.id, "allow", ""), http.StatusConflict)
	if decision := asked.wait(t); decision.Allowed || !decision.Expired || decision.Reason != unansweredReason {
		t.Fatalf("the late answer gave %+v", decision)
	}
	if err := b.service.expireOverdue(t.Context()); err != nil {
		t.Fatal(err)
	}
	if other.wait(t).Allowed {
		t.Fatal("an unanswered request was allowed")
	}
	if expired := b.approvals(statusExpired); len(expired) != 2 || expired[0].DecidedBy != "" {
		t.Fatalf("expired = %+v", expired)
	}
	b.wantState(id, stateWorking)
}

func TestARequestExpiresByItself(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.service.longestAnswer = 50 * time.Millisecond
	b.fixture.Dependencies.Now = time.Now
	asked := b.ask(b.startOne().ID)
	if decision := asked.wait(t); decision.Allowed || decision.Reason != unansweredReason {
		t.Fatalf("the agent received %+v", decision)
	}
}

func TestARequestExpiresWithoutItsComputer(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	asked := b.ask(id)
	asked.cancel()
	asked.waitForLoss(t)
	b.clock.advance(defaultAnswerWindow)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	go func() { _ = b.service.Run(ctx) }()
	until.True(b.t, "the request expires", func() bool { return len(b.approvals(statusExpired)) == 1 })
	b.wantState(id, stateWorking)
	until.True(b.t, "the phones forget it", func() bool { return slices.Equal(b.fixture.Push.Withdrawn(), []string{"approval:" + asked.id}) })
}

func TestARestartedHubStillTakesTheAnswer(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	asked := b.ask(id)
	asked.cancel()
	asked.waitForLoss(t)
	b.serve()
	b.wantState(id, stateWaiting)
	coretest.WantStatus(t, b.decide(b.phone, asked.id, "allow", ""), http.StatusServiceUnavailable)
	if pending := b.approvals(statusPending); len(pending) != 1 {
		t.Fatalf("a yes that nobody could receive changed the request: %+v", pending)
	}
	again := b.askAgain(id, asked.id)
	until.True(b.t, "the computer asks again", func() bool {
		return b.service.waiters.present(waiting{nodeID: workshop, approvalID: uuid.MustParse(asked.id)})
	})
	coretest.WantStatus(t, b.decide(b.phone, asked.id, "allow", ""), http.StatusOK)
	if !again.wait(t).Allowed {
		t.Fatal("the answer after the restart did not arrive")
	}
	if len(b.approvals("")) != 1 {
		t.Fatal("asking again made a second request")
	}
	b.wantPushed(firstBody)
}

func TestANoIsTakenWithoutTheComputer(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	asked := b.ask(id)
	asked.cancel()
	asked.waitForLoss(t)
	coretest.WantStatus(t, b.decide(b.phone, asked.id, "deny", "wrong folder"), http.StatusOK)
	if decision := b.askAgain(id, asked.id).wait(t); decision.Allowed || decision.Reason != "wrong folder" {
		t.Fatalf("the agent received %+v", decision)
	}
}

func TestAYesFromBeforeTheStopIsNotRepeated(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	asked := b.ask(id)
	coretest.WantStatus(t, b.decide(b.phone, asked.id, "allow", ""), http.StatusOK)
	if !asked.wait(t).Allowed {
		t.Fatal("the yes did not arrive")
	}
	again := nodelink.AgentApproval{ID: asked.id, SessionID: id, Run: 1, Tool: "Bash", Summary: "command: rm -rf secret-build"}
	var decision nodelink.AgentDecision
	if err := b.link(t.Context(), workshop, nodelink.MethodAgentApproval, again, &decision); err != nil || !decision.Allowed {
		t.Fatalf("asking again gave %+v, %v", decision, err)
	}
	coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+id+"/stop").Code, http.StatusAccepted)
	if err := b.link(t.Context(), workshop, nodelink.MethodAgentApproval, again, nil); !refusedWith(err, nodelink.CodeForbidden) {
		t.Fatalf("a stopped session was told %v", err)
	}
}

func TestAWithdrawnRequestIsClosed(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	asked := b.ask(id)
	asked.cancel()
	asked.waitForLoss(t)
	b.deliver(id, nodelink.AgentEvent{Number: 1, Run: 1, Kind: "state", ApprovalID: asked.id})
	if denied := b.approvals(statusDenied); len(denied) != 1 {
		t.Fatalf("denied = %+v", denied)
	}
	b.wantState(id, stateWorking)
	other := b.startOne().ID
	kept := b.ask(id)
	b.deliver(other, nodelink.AgentEvent{Number: 1, Run: 1, Kind: "state", ApprovalID: kept.id})
	if pending := b.approvals(statusPending); len(pending) != 1 {
		t.Fatal("one session closed the request of another")
	}
}

func TestRequestsThatMakeNoSenseAreANo(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	other := b.startOne().ID
	existing := b.ask(id)
	valid := nodelink.AgentApproval{ID: uuid.NewString(), SessionID: id, Run: 1, Tool: "Bash", Summary: "ls"}
	tests := map[string]struct {
		change func(*nodelink.AgentApproval)
		code   nodelink.Code
	}{
		"id":              {func(asked *nodelink.AgentApproval) { asked.ID = "x" }, nodelink.CodeInvalid},
		"session":         {func(asked *nodelink.AgentApproval) { asked.SessionID = "x" }, nodelink.CodeInvalid},
		"tool":            {func(asked *nodelink.AgentApproval) { asked.Tool = " \n" }, nodelink.CodeInvalid},
		"summary":         {func(asked *nodelink.AgentApproval) { asked.Summary = strings.Repeat("a", summaryLimit+1) }, nodelink.CodeInvalid},
		"run":             {func(asked *nodelink.AgentApproval) { asked.Run = 2 }, nodelink.CodeForbidden},
		"another session": {func(asked *nodelink.AgentApproval) { asked.ID, asked.SessionID = existing.id, other }, nodelink.CodeForbidden},
	}
	for name, test := range tests {
		asked := valid
		test.change(&asked)
		if err := b.link(t.Context(), workshop, nodelink.MethodAgentApproval, asked, nil); !refusedWith(err, test.code) {
			t.Errorf("%s: %v", name, err)
		}
	}
	for range pendingLimit - 1 {
		b.ask(id)
	}
	if err := b.link(t.Context(), workshop, nodelink.MethodAgentApproval, valid, nil); !refusedWith(err, nodelink.CodeForbidden) {
		t.Fatalf("request %d: %v", pendingLimit+1, err)
	}
	if len(b.approvals(statusPending)) != pendingLimit {
		t.Fatalf("%d requests wait", len(b.approvals(statusPending)))
	}
}

func TestPushMessagesNameTheSessionButNothingPrivate(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	asked := b.ask(id)
	b.decide(b.phone, asked.id, "deny", "private reason")
	asked.wait(t)
	failed := state(3, 1, stateFailed)
	failed.Detail = "private failure"
	b.deliver(id, said(1, "private words"), state(2, 1, stateIdle))
	b.deliver(id, failed)
	stopped := b.startOne().ID
	b.phone.Post("/agent-sessions/" + stopped + "/stop")

	sent := b.fixture.Push.Sent()
	ends := sent[0].EndsAt
	if !ends.Equal(b.approval(asked.id).ExpiresAt) {
		t.Errorf("the request ends at %v, its push message says %v", b.approval(asked.id).ExpiresAt, ends)
	}
	want := []core.Message{
		{Title: wording.AsIs("claude in app"), Body: wording.Say("%s waits for your answer: %s", "workshop", "Bash"), Category: core.CategoryAgents, Key: "approval:" + asked.id, Urgent: true, EndsAt: ends, Data: map[string]string{"sessionId": id, "approvalId": asked.id}},
		{Title: wording.AsIs("claude in app"), Body: wording.Say("Finished on %s", "workshop"), Category: core.CategoryAgents, Key: "session:" + id, OnComputers: true, Data: map[string]string{"sessionId": id}},
		{Title: wording.AsIs("claude in app"), Body: wording.Say("Failed on %s", "workshop"), Category: core.CategoryAgents, Key: "session:" + id, OnComputers: true, Data: map[string]string{"sessionId": id}},
		{Title: wording.AsIs("claude in app"), Body: wording.Say("Stopped on %s", "workshop"), Category: core.CategoryAgents, Key: "session:" + stopped, OnComputers: true, Data: map[string]string{"sessionId": stopped}, ExcludeDeviceID: phone.DeviceID},
	}
	got, err := json.Marshal(sent)
	if err != nil {
		t.Fatal(err)
	}
	wanted, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(wanted) {
		t.Fatalf("pushed %s, want %s", got, wanted)
	}
	for _, private := range []string{"private", "secret"} {
		if strings.Contains(string(got), private) {
			t.Fatalf("a push message holds %q", private)
		}
	}
}
