package agents

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func newAskingBench(t *testing.T, loads map[string]nodelink.AgentLoad) *crewBench {
	t.Helper()
	b, _ := newPlaceBench(t, loads)
	b.run("DELETE FROM agent_approval_rules")
	b.service.UseTrust(&trusting{workshop, attic, cellar})
	b.service.UseGivers(&b.givers)
	return b
}

func (b *crewBench) hubRestarts() {
	b.t.Helper()
	b.serve()
	b.service.UseTrust(&trusting{workshop, attic, cellar})
	b.service.UseGivers(&b.givers)
	for _, nodeID := range []string{workshop, attic, cellar} {
		if err := b.link(b.t.Context(), nodeID, nodelink.MethodAgentSync, nodelink.AgentSync{Instance: instance, KnowsMessages: true, KnowsQueue: true}, nil); err != nil {
			b.t.Fatal(err)
		}
	}
}

func (b *crewBench) startsAnswered() {
	b.t.Helper()
	if err := b.service.startAnsweredWorkers(b.t.Context()); err != nil {
		b.t.Fatal(err)
	}
}

func (b *crewBench) asksFor(computer, name string) AgentApproval {
	b.t.Helper()
	b.manage(nodelink.CrewStartWorker, nodelink.CrewStart{Computer: computer, Name: name, Task: "do " + name}, "waits in the hub", "do not start this worker again")
	return b.onlyAsk()
}

func (b *crewBench) onlyAsk() AgentApproval {
	b.t.Helper()
	pending := b.approvals(statusPending)
	if len(pending) != 1 {
		b.t.Fatalf("the owner is asked %+v", pending)
	}
	return pending[0]
}

func (b *crewBench) ownerSays(asked AgentApproval, decision, reason string) {
	b.t.Helper()
	coretest.WantStatus(b.t, b.decide(b.phone, asked.ID, decision, reason), http.StatusOK)
	b.startsAnswered()
}

func (b *crewBench) begunOn() []string {
	b.begun.mutex.Lock()
	defer b.begun.mutex.Unlock()
	return slices.Clone(b.begun.nodes)
}

func (b *crewBench) hears(parts ...string) string {
	b.t.Helper()
	b.rests()
	b.tells()
	b.node.mutex.Lock()
	defer b.node.mutex.Unlock()
	if len(b.node.sent) == 0 {
		b.t.Fatal("the manager was told nothing")
	}
	text := b.node.sent[len(b.node.sent)-1].Text
	wantParts(b.t, text, parts...)
	return text
}

func (b *crewBench) rules() AgentApprovalRuleList {
	b.t.Helper()
	response := b.phone.Get("/agent-approval-rules")
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[AgentApprovalRuleList](b.t, response.Body.Bytes())
}

func TestTheOwnerIsAskedOnceBeforeWorkersStartOnAnotherComputer(t *testing.T) {
	t.Parallel()
	b := newAskingBench(t, nil)
	asked := b.asksFor("attic", "fix")
	if asked.Kind != kindPermission || asked.Tool != "Start a worker on another computer" || asked.SessionID != b.manager.ID || asked.Repeatable || asked.Command != nil {
		t.Fatalf("the owner is asked %+v", asked)
	}
	if asked.Worker == nil || *asked.Worker != (AgentWorker{Name: "fix", Project: "app", NodeID: attic}) {
		t.Fatalf("the worker of the request is %+v", asked.Worker)
	}
	wantParts(t, asked.Summary, "computer: attic", "project: app", "counts for: every worker of this project on this computer, until you take it back", "agent: Claude", "worker: fix", "task: do fix")
	if pushed := b.fixture.Push.Sent(); !slices.ContainsFunc(pushed, func(message core.Message) bool { return message.Data["approvalId"] == asked.ID }) {
		t.Fatalf("no phone was told: %+v", pushed)
	}
	b.wantState(b.manager.ID, stateWorking)
	b.manage(nodelink.CrewListWorkers, struct{}{}, `"fix" waits in the hub until the owner answers`)
	b.manage(nodelink.CrewWaitForWorkers, nodelink.CrewWait{}, `"fix" waits in the hub`, "End your turn")
	b.manage(nodelink.CrewStartWorker, nodelink.CrewStart{Computer: "attic", Name: "test", Task: "do test"}, "already asked")
	b.startsAnswered()
	if again := b.onlyAsk(); again.ID != asked.ID || len(b.begunOn()) != 0 {
		t.Fatalf("a second start asked %+v, and workers began on %v", again, b.begunOn())
	}

	b.ownerSays(asked, "allow", "")
	if nodes := b.begunOn(); !slices.Equal(nodes, []string{attic, attic}) {
		t.Fatalf("after the yes workers began on %v", nodes)
	}
	b.startsAnswered()
	if fix := b.worker("fix"); fix.Role != nodelink.CrewWorker || fix.NodeID != attic || !strings.Contains(fix.Prompt, "do fix") {
		t.Fatalf("the worker is %+v", fix)
	}
	b.manage(nodelink.CrewStartWorker, nodelink.CrewStart{Computer: "attic", Name: "third", Task: "x"}, "Its news come to you by themselves.")
	if nodes := b.begunOn(); len(nodes) != 3 || len(b.approvals(statusPending)) != 0 {
		t.Fatalf("the third worker began on %v, and the owner is asked %+v", nodes, b.approvals(statusPending))
	}
	news := newsIn(b.hears("fix (", ") on attic began, because the owner allows workers of this project there. Its branch is agent-", "test ("))
	if len(news) != 2 || news[0].Kind != noteBegun || news[0].Computer != "attic" || !strings.HasPrefix(news[0].Branch, "agent-") {
		t.Fatalf("the app reads %+v", news)
	}
	workers := b.rules().Workers
	if len(workers) != 1 || workers[0].NodeID != attic || workers[0].Project != "app" || workers[0].Uses != 3 || workers[0].MadeBy != "phone" {
		t.Fatalf("the owner can take back %+v", workers)
	}
	for _, entry := range []coretest.AuditEntry{{Action: allowWorkersAction, Target: asked.ID, Outcome: core.Succeeded}, {Action: startByRuleAction, Target: workers[0].ID + " " + b.worker("third").ID, Outcome: core.Succeeded}} {
		if !slices.Contains(b.fixture.Audit.Entries(), entry) {
			t.Errorf("the audit log lacks %+v", entry)
		}
	}
}

func TestAStartOnTheSameComputerAsksNobody(t *testing.T) {
	t.Parallel()
	b := newAskingBench(t, nil)
	b.manage(nodelink.CrewStartWorker, nodelink.CrewStart{Computer: "workshop", Name: "fix", Task: "x"})
	if nodes := b.begunOn(); !slices.Equal(nodes, []string{workshop}) || len(b.approvals("")) != 0 {
		t.Fatalf("workers began on %v, and the owner was asked %+v", nodes, b.approvals(""))
	}
}

func TestANoToWorkersHoldsUntilTheOwnerWrites(t *testing.T) {
	t.Parallel()
	b := newAskingBench(t, map[string]nodelink.AgentLoad{workshop: loaded(90, 20), attic: loaded(1, 30)})
	b.connected(workshop, attic)
	asked := b.asksFor("attic", "fix")
	b.clock.advance(time.Minute)
	b.ownerSays(asked, "deny", "it is needed for a call")
	if len(b.begunOn()) != 0 || len(b.rules().Workers) != 0 {
		t.Fatalf("after the no workers began on %v with %+v", b.begunOn(), b.rules())
	}
	b.hears(`The worker "fix" did not start on attic. The owner does not want workers of this project on attic. The reason: it is needed for a call. Do not ask again`)
	b.clock.advance(time.Minute)
	b.deliver(b.manager.ID, state(3, 1, stateWorking))
	b.refused(nodelink.CrewStartWorker, nodelink.CrewStart{Computer: "attic", Name: "again", Task: "x"}, "The owner does not want workers of this project on attic.", "Do not ask again")
	b.manage(nodelink.CrewListComputers, struct{}{}, "The owner does not want workers of this project on attic")
	if nodeID := b.placed("elsewhere", "The hub chose workshop"); nodeID != workshop {
		t.Fatalf("the hub chose %s", nodeID)
	}
	if len(b.approvals(statusPending)) != 0 {
		t.Fatal("the owner was asked again")
	}
	b.deliver(b.manager.ID, nodelink.AgentEvent{Number: 4, Run: 1, Kind: kindPrompt, Text: "you may use the attic now", At: b.clock.read()})
	if again := b.asksFor("attic", "again"); again.ID == asked.ID {
		t.Fatal("the old request came back")
	}
}

func TestNoAnswerAboutWorkersIsANo(t *testing.T) {
	t.Parallel()
	b := newAskingBench(t, nil)
	b.asksFor("attic", "fix")
	b.clock.advance(defaultAnswerWindow)
	if err := b.service.expireOverdue(t.Context()); err != nil {
		t.Fatal(err)
	}
	b.startsAnswered()
	b.wantState(b.manager.ID, stateWorking)
	b.refused(nodelink.CrewStartWorker, nodelink.CrewStart{Computer: "attic", Name: "again", Task: "x"}, "The owner did not answer")
	b.hears(`The worker "fix" did not start on attic. The owner did not answer`)
	if len(b.begunOn()) != 0 {
		t.Fatalf("workers began on %v", b.begunOn())
	}
}

func TestAPermissionForWorkersCanBeTakenBack(t *testing.T) {
	t.Parallel()
	b := newAskingBench(t, nil)
	b.ownerSays(b.asksFor("attic", "fix"), "allow", "")
	fix := b.worker("fix")
	coretest.WantStatus(t, b.phone.Delete("/agent-approval-rules/"+b.rules().Workers[0].ID).Code, http.StatusNoContent)
	if left := b.rules().Workers; len(left) != 0 {
		t.Fatalf("still allowed: %+v", left)
	}
	b.finishes(fix, "done")
	b.manage(nodelink.CrewMessageWorker, nodelink.CrewMessage{Worker: "fix", Text: "go on"})
	if sent := b.sentTo(fix); len(sent) != 1 || !strings.Contains(sent[0], "go on") {
		t.Fatalf("the worker that ran already heard %q", sent)
	}
	b.asksFor("attic", "next")
	if entries := b.fixture.Audit.Entries(); !slices.ContainsFunc(entries, func(entry coretest.AuditEntry) bool { return entry.Action == removeWorkersAction }) {
		t.Fatalf("the audit log has %+v", entries)
	}
}

func TestAPermissionThatIsTakenBackAtOnceStartsNobody(t *testing.T) {
	t.Parallel()
	b := newAskingBench(t, nil)
	coretest.WantStatus(t, b.decide(b.phone, b.asksFor("attic", "fix").ID, "allow", ""), http.StatusOK)
	b.run("DELETE FROM agent_approval_rules")
	b.startsAnswered()
	if len(b.begunOn()) != 0 {
		t.Fatalf("workers began on %v", b.begunOn())
	}
	b.hears("The owner took the permission back before the worker started.")
}

func TestAWaitingStartSurvivesARestartOfTheHub(t *testing.T) {
	t.Parallel()
	b := newAskingBench(t, nil)
	asked := b.asksFor("attic", "fix")
	b.hubRestarts()
	if again := b.onlyAsk(); again.ID != asked.ID {
		t.Fatalf("after the restart the owner is asked %+v", again)
	}
	coretest.WantStatus(t, b.decide(b.phone, asked.ID, "allow", ""), http.StatusOK)
	b.hubRestarts()
	b.connected(workshop)
	b.startsAnswered()
	if len(b.begunOn()) != 0 {
		t.Fatalf("workers began on %v", b.begunOn())
	}
	b.connected(workshop, attic)
	b.startsAnswered()
	b.startsAnswered()
	if nodes := b.begunOn(); !slices.Equal(nodes, []string{attic}) {
		t.Fatalf("after the restarts workers began on %v", nodes)
	}
}

func TestAWorkerThatBeganBeforeTheHubStoppedBeginsOnce(t *testing.T) {
	t.Parallel()
	b := newAskingBench(t, nil)
	b.ownerSays(b.asksFor("attic", "fix"), "allow", "")
	b.run(`UPDATE agent_worker_starts SET settled_at = NULL, told_at = NULL, wanted = '{"computer":"n8","task":"do fix","name":"fix"}'`)
	b.hubRestarts()
	b.startsAnswered()
	if nodes := b.begunOn(); !slices.Equal(nodes, []string{attic}) {
		t.Fatalf("workers began on %v", nodes)
	}
}

func TestAnAllowedWorkerIsNotAwaitedForever(t *testing.T) {
	t.Parallel()
	b := newAskingBench(t, nil)
	coretest.WantStatus(t, b.decide(b.phone, b.asksFor("attic", "fix").ID, "allow", ""), http.StatusOK)
	b.connected(workshop)
	b.startsAnswered()
	b.clock.advance(yesKeptFor)
	b.startsAnswered()
	b.connected(workshop, attic)
	b.startsAnswered()
	if len(b.begunOn()) != 0 {
		t.Fatalf("workers began on %v", b.begunOn())
	}
	b.hears(`The worker "fix" did not start on attic.`)
}

func TestTheHubPrefersAComputerWhereWorkersMayStart(t *testing.T) {
	t.Parallel()
	b := newAskingBench(t, map[string]nodelink.AgentLoad{workshop: loaded(80, 20), attic: loaded(1, 30), cellar: loaded(70, 20)})
	if nodeID := b.placed("here", "It is the only one that can take this worker now without a question to the owner"); nodeID != workshop {
		t.Fatalf("the worker went to %s", nodeID)
	}
	b.allowsWorkersOn(cellar)
	if nodeID := b.placed("there", "It has the most room of the 2 computers that can take this worker now without a question to the owner"); nodeID != cellar {
		t.Fatalf("the worker went to %s", nodeID)
	}
	b.reports(workshop, b.worker("here"), state(1, 1, stateWorking))
	b.reports(cellar, b.worker("there"), state(1, 1, stateWorking))
	b.service.UseLoads(&fakeLoads{loads: map[string]nodelink.AgentLoad{workshop: loaded(80, 1), attic: loaded(1, 30), cellar: loaded(70, 1)}})
	if asked := b.asksFor("", "far"); asked.Worker.NodeID != attic {
		t.Fatalf("the owner is asked about %+v", asked.Worker)
	}
}

func TestStoppingTheManagerDropsTheWorkersThatWait(t *testing.T) {
	t.Parallel()
	for name, stop := range map[string]func(b *crewBench){
		"the manager": func(b *crewBench) { b.ends(b.manager.ID) },
		"all agents":  func(b *crewBench) { b.phone.Post("/agents/stop") },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newAskingBench(t, nil)
			asked := b.asksFor("attic", "fix")
			stop(b)
			if pending := b.approvals(statusPending); len(pending) != 0 {
				t.Fatalf("the owner is still asked %+v", pending)
			}
			coretest.WantStatus(t, b.decide(b.phone, asked.ID, "allow", ""), http.StatusConflict)
			b.startsAnswered()
			if len(b.begunOn()) != 0 || len(b.rules().Workers) != 0 {
				t.Fatalf("workers began on %v with %+v", b.begunOn(), b.rules())
			}
		})
	}
}

func TestAComputerAllowsNoWorkers(t *testing.T) {
	t.Parallel()
	b := newAskingBench(t, nil)
	b.approvers.onlyPhone = true
	asked := b.asksFor("attic", "fix")
	coretest.WantStatus(t, b.decide(b.laptop, asked.ID, "allow", ""), http.StatusForbidden)
	b.startsAnswered()
	if len(b.begunOn()) != 0 || b.onlyAsk().ID != asked.ID {
		t.Fatalf("workers began on %v", b.begunOn())
	}
	b.ownerSays(asked, "allow", "")
	b.run("UPDATE agent_approval_rules SET off_since = now()")
	rule := b.rules().Workers[0]
	if !rule.Off {
		t.Fatalf("after a restore the rule is %+v", rule)
	}
	b.asksFor("attic", "after the restore")
	b.givers = "only a phone or tablet can allow this"
	coretest.WantStatus(t, b.laptop.Put("/agent-approval-rules/"+rule.ID+"/yes").Code, http.StatusForbidden)
	b.givers = ""
	coretest.WantStatus(t, b.phone.Put("/agent-approval-rules/"+rule.ID+"/yes").Code, http.StatusOK)
	if b.rules().Workers[0].Off {
		t.Fatal("the rule is still off")
	}
}

func TestAComputerAllowsNoWorkersOnItself(t *testing.T) {
	t.Parallel()
	b := newAskingBench(t, nil)
	asked := b.asksFor("attic", "fix")
	itself := coretest.Serve(t, b.service, identity.Caller{Login: coretest.Caller.Login, DeviceID: attic})
	coretest.WantStatus(t, b.decide(itself, asked.ID, "allow", ""), http.StatusForbidden)
	b.startsAnswered()
	if len(b.begunOn()) != 0 || b.onlyAsk().ID != asked.ID {
		t.Fatalf("workers began on %v", b.begunOn())
	}
}

func TestADeviceThatMayApproveButNotTrustAllowsNoWorkers(t *testing.T) {
	t.Parallel()
	b := newAskingBench(t, nil)
	asked := b.asksFor("attic", "fix")
	b.givers = "only a phone or tablet can allow this"
	refused := b.decide(b.laptop, asked.ID, "allow", "")
	coretest.WantStatus(t, refused, http.StatusForbidden)
	b.startsAnswered()
	if len(b.begunOn()) != 0 || len(b.rules().Workers) != 0 || b.onlyAsk().ID != asked.ID {
		t.Fatalf("workers began on %v, allowed are %+v", b.begunOn(), b.rules().Workers)
	}
	b.givers = ""
	coretest.WantStatus(t, b.decide(b.laptop, asked.ID, "deny", ""), http.StatusOK)
}

func TestWorkersNeedAComputerThatMayStillRunAgents(t *testing.T) {
	t.Parallel()
	b := newAskingBench(t, nil)
	asked := b.asksFor("attic", "fix")
	b.service.UseTrust(&trusting{workshop})
	coretest.WantStatus(t, b.decide(b.phone, asked.ID, "allow", ""), http.StatusConflict)
	b.service.UseTrust(&trusting{workshop, attic})
	b.ownerSays(asked, "allow", "")
	b.service.TrustEnded(t.Context(), attic, nodelink.CapabilityAgent)
	if left := b.rules().Workers; len(left) != 0 {
		t.Fatalf("still allowed: %+v", left)
	}
}

func TestAnOlderAppAnswersForWorkers(t *testing.T) {
	t.Parallel()
	b := newAskingBench(t, nil)
	asked := b.asksFor("attic", "fix")
	response := b.phone.Post("/agent-approvals/"+asked.ID+"/decision", map[string]any{"decision": "allow", "keep": true})
	coretest.WantStatus(t, response.Code, http.StatusOK)
	if decided := coretest.Decode[AgentApproval](t, response.Body.Bytes()); decided.Status != statusAllowed || decided.KeptAnswer != nil || decided.RuleID == "" {
		t.Fatalf("the answer is %+v", decided)
	}
	b.startsAnswered()
	if nodes := b.begunOn(); !slices.Equal(nodes, []string{attic}) {
		t.Fatalf("workers began on %v", nodes)
	}
	if commands := b.rules().Items; len(commands) != 0 {
		t.Fatalf("an older app lists %+v as commands", commands)
	}
}

func TestARequestForWorkersDoesNotHoldTheManager(t *testing.T) {
	t.Parallel()
	b := newAskingBench(t, nil)
	b.asksFor("attic", "fix")
	command := b.askFor(nodelink.AgentApproval{
		ID: "01940000-0000-7000-8000-000000000001", SessionID: b.manager.ID, Run: b.runOf(b.manager.ID), Tool: "Bash", Summary: "command: make", AnswerSeconds: b.patience,
	})
	b.wantState(b.manager.ID, stateWaiting)
	coretest.WantStatus(t, b.decide(b.phone, command.id, "allow", ""), http.StatusOK)
	command.wait(t)
	b.wantState(b.manager.ID, stateWorking)
	b.onlyAsk()
}
