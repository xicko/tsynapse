package agents

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/ownerkey"
	"github.com/xicko/tsynapse/server/internal/until"
)

type stepsBench struct {
	*bench
	id      string
	asked   *pendingAsk
	signed  []nodelink.AgentSignStep
	refusal error
}

func newStepsBench(t *testing.T) *stepsBench {
	t.Helper()
	b := &stepsBench{bench: newBench(t)}
	b.fixture.Nodes.Handlers[nodelink.MethodAgentAskStep] = func(_ string, parameters any) (any, error) {
		asked, _ := parameters.(nodelink.AgentStepAsk)
		if string(asked.PublicKey) != "allowed" {
			return nodelink.AgentOwnerAsked{Program: "/bin/tsyn"}, b.refusal
		}
		return nodelink.AgentOwnerAsked{Statement: &ownerkey.Statement{Action: ownerkey.DangerousStep, Subject: asked.ApprovalID, About: asked.Language, Number: []byte{1}}}, b.refusal
	}
	b.fixture.Nodes.Handlers[nodelink.MethodAgentSignStep] = func(_ string, parameters any) (any, error) {
		given, _ := parameters.(nodelink.AgentSignStep)
		b.signed = append(b.signed, given)
		return struct{}{}, b.refusal
	}
	b.linked(workshop)
	b.id = b.startOne().ID
	b.asked = b.askFor(nodelink.AgentApproval{
		ID: uuid.Must(uuid.NewV7()).String(), SessionID: b.id, Run: 1, Tool: "Bash", Summary: "command: sudo make install", AnswerSeconds: b.patience, Dangers: []string{"becomes_root"},
	})
	until.True(t, "the request is there", func() bool { return b.phone.Get("/agent-approvals/"+b.asked.id).Code == http.StatusOK })
	return b
}

func (b *stepsBench) decide(body map[string]any) *httptest.ResponseRecorder {
	return b.phone.Post("/agent-approvals/"+b.asked.id+"/decision", body)
}

func (b *stepsBench) question(key string) *httptest.ResponseRecorder {
	return b.phone.Post("/agent-approvals/"+b.asked.id+"/question", map[string]any{"publicKey": []byte(key)})
}

func TestADangerousStepNeedsTheSignatureOfTheOwner(t *testing.T) {
	t.Parallel()
	b := newStepsBench(t)
	if got := b.approval(b.asked.id); !slices.Equal(got.Dangers, []string{"becomes_root"}) || got.Status != statusPending {
		t.Fatalf("the request is %+v", got)
	}
	before := len(b.fixture.Push.Sent())
	for _, yes := range []map[string]any{{"decision": "allow"}, {"decision": "allow", "keep": true}} {
		refused := b.decide(yes)
		if refused.Code != http.StatusForbidden || !strings.Contains(refused.Body.String(), core.ProblemType(core.NeedsPhone)) {
			t.Fatalf("without a signature the phone got %d %s", refused.Code, refused.Body)
		}
	}
	if sent := b.fixture.Push.Sent()[before:]; len(sent) == 0 || sent[0].Data["approvalId"] != b.asked.id {
		t.Fatalf("the phone was not asked once more: %+v", sent)
	}
	for _, more := range []string{"forSession", "always"} {
		yes := map[string]any{"decision": "allow", "signature": []byte("signed")}
		yes[more] = map[string]any{"forSession": true, "always": map[string]any{"nodeIds": []string{workshop}}}[more]
		coretest.WantStatus(t, b.decide(yes).Code, http.StatusUnprocessableEntity)
	}
	if len(b.signed) > 0 {
		t.Fatalf("the computer got %+v", b.signed)
	}

	response := b.question("other")
	coretest.WantStatus(t, response.Code, http.StatusOK)
	if told := coretest.Decode[OwnerQuestion](t, response.Body.Bytes()); told.Statement != nil || told.Program != "/bin/tsyn" {
		t.Fatalf("for another key the phone got %+v", told)
	}
	told := coretest.Decode[OwnerQuestion](t, b.question("allowed").Body.Bytes())
	if told.Statement == nil || told.Statement.Subject != b.asked.id {
		t.Fatalf("the phone got %+v", told)
	}
	coretest.WantStatus(t, b.decide(map[string]any{"decision": "allow", "signature": []byte("signed")}).Code, http.StatusOK)
	if got := <-b.asked.result; !got.Allowed {
		t.Fatalf("the computer got %+v", got)
	}
	if len(b.signed) != 1 || b.signed[0].ApprovalID != b.asked.id || b.signed[0].SessionID != b.id || b.signed[0].Run != 1 || string(b.signed[0].Signature) != "signed" {
		t.Fatalf("the computer got %+v", b.signed)
	}
	if got := b.lastEvent(b.id); got.Detail != "allowed from phone with a fingerprint" {
		t.Fatalf("the session says %q", got.Detail)
	}
	coretest.WantStatus(t, b.decide(map[string]any{"decision": "allow", "signature": []byte("signed")}).Code, http.StatusOK)
	coretest.WantStatus(t, b.question("allowed").Code, http.StatusConflict)
	if len(b.signed) != 1 || !b.wrote(allowDangerousAction, core.Succeeded) {
		t.Fatalf("the computer got %+v and the audit log has %+v", b.signed, b.fixture.Audit.Entries())
	}
}

func (b *stepsBench) wrote(action string, outcome core.Outcome) bool {
	return slices.ContainsFunc(b.fixture.Audit.Entries(), func(entry coretest.AuditEntry) bool {
		return entry.Action == action && entry.Target == b.asked.id && entry.Outcome == outcome
	})
}

func TestASignatureThatTheComputerRefusesAllowsNothing(t *testing.T) {
	t.Parallel()
	b := newStepsBench(t)
	for _, test := range []struct {
		refusal error
		status  int
	}{
		{nodelink.Errorf(nodelink.CodeForbidden, "the signature does not fit"), http.StatusForbidden},
		{nodelink.Errorf(nodelink.CodeNotFound, "over"), http.StatusConflict},
		{nodelink.ErrDisconnected, http.StatusServiceUnavailable},
	} {
		b.refusal = test.refusal
		coretest.WantStatus(t, b.decide(map[string]any{"decision": "allow", "signature": []byte("signed")}).Code, test.status)
		coretest.WantStatus(t, b.question("allowed").Code, test.status)
		if got := b.approval(b.asked.id); got.Status != statusPending || got.KeptAnswer != nil {
			t.Fatalf("after %v the request is %+v", test.refusal, got)
		}
	}
	if !b.wrote(allowDangerousAction, core.Refused) {
		t.Fatalf("the audit log has %+v", b.fixture.Audit.Entries())
	}
	b.refusal = nil
	coretest.WantStatus(t, b.laptop.Post("/agent-approvals/"+b.asked.id+"/decision", map[string]any{"decision": "deny"}).Code, http.StatusOK)
	if got := <-b.asked.result; got.Allowed {
		t.Fatalf("the computer got %+v", got)
	}
}

func TestAnOrdinaryRequestNeedsNoSignature(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.linked(workshop)
	asked := b.ask(b.startOne().ID)
	coretest.WantStatus(t, b.phone.Post("/agent-approvals/"+asked.id+"/question", map[string]any{"publicKey": []byte("allowed")}).Code, http.StatusConflict)
	coretest.WantStatus(t, b.phone.Post("/agent-approvals/"+asked.id+"/decision", map[string]any{"decision": "allow", "signature": []byte("signed")}).Code, http.StatusOK)
	if got := <-asked.result; !got.Allowed {
		t.Fatalf("the computer got %+v", got)
	}
}

func TestAComputerSaysWhetherItAsksForAFingerprint(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	var refusal error
	b.fixture.Nodes.Handlers[nodelink.MethodAgentStepGuard] = func(_ string, parameters any) (any, error) {
		asked, _ := parameters.(nodelink.AgentStepGuardAsk)
		return nodelink.AgentStepGuard{IsOn: true, KnowsKey: string(asked.PublicKey) == "allowed", Program: "/bin/tsyn"}, refusal
	}
	ask := func(body map[string]any) *httptest.ResponseRecorder {
		return b.phone.Post("/agent-step-guards/"+workshop+"/question", body)
	}
	b.linked()
	if got := ask(map[string]any{}).Code; got == http.StatusOK {
		t.Fatal("a computer that is away gave an answer")
	}
	b.linked(workshop)
	for key, want := range map[string]bool{"allowed": true, "other": false} {
		told := coretest.Decode[AgentStepGuard](t, ask(map[string]any{"publicKey": []byte(key)}).Body.Bytes())
		if !told.IsOn || told.KnowsKey != want || told.Program != "/bin/tsyn" {
			t.Errorf("with the key %q the computer says %+v", key, told)
		}
	}
	coretest.WantStatus(t, ask(map[string]any{}).Code, http.StatusOK)
	refusal = nodelink.Errorf(nodelink.CodeUnknownMethod, "unknown")
	if older := ask(map[string]any{}); older.Code != http.StatusConflict || !strings.Contains(older.Body.String(), core.ProblemType(olderNode)) {
		t.Errorf("an older computer: %d %s", older.Code, older.Body)
	}
}
