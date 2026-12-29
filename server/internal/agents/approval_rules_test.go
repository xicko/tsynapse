package agents

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

const shop = "example.com/me/shop"

type trusting []string

func (t *trusting) TrustedWith(context.Context, nodelink.Capability) ([]core.TrustedNode, error) {
	var trusted []core.TrustedNode
	for _, nodeID := range *t {
		trusted = append(trusted, core.TrustedNode{ID: nodeID})
	}
	return trusted, nil
}

type rulesBench struct {
	*bench
	session string
	givers  *giving
	trusted *trusting
}

func newRulesBench(t *testing.T) *rulesBench {
	t.Helper()
	b := &rulesBench{bench: newBench(t), givers: new(giving), trusted: &trusting{workshop, attic, phone.DeviceID}}
	b.service.UseGivers(b.givers)
	b.service.UseTrust(b.trusted)
	_, err := b.fixture.Dependencies.Database.Exec(t.Context(),
		"INSERT INTO nodes (id, name, version, os, arch, capabilities, connected_at) SELECT id, id, '1', 'linux', 'amd64', '{agent}', now() FROM unnest($1::text[]) AS id", []string{workshop, attic})
	if err != nil {
		t.Fatal(err)
	}
	b.session = b.work(workshop)
	return b
}

func (b *rulesBench) work(nodeID string) string {
	b.t.Helper()
	id := b.start(target(nodeID))[0].ID
	receipt := nodelink.AgentReceipt{}
	if err := b.link(b.t.Context(), nodeID, nodelink.MethodAgentEvents, nodelink.AgentEvents{SessionID: id, Events: []nodelink.AgentEvent{state(1, 1, stateWorking)}}, &receipt); err != nil {
		b.t.Fatal(err)
	}
	return id
}

func commandIn(repository, folder, line string) *nodelink.AgentShellCommand {
	return &nodelink.AgentShellCommand{Line: line, Repository: repository, Main: "/work/shop", Folder: folder}
}

func (b *rulesBench) runs(nodeID, sessionID string, command *nodelink.AgentShellCommand) (approvalID string, isAllowed bool) {
	b.t.Helper()
	id, err := uuid.NewV7()
	if err != nil {
		b.t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(b.t.Context())
	defer cancel()
	allowed, ended := make(chan bool, 1), make(chan struct{})
	go func() {
		defer close(ended)
		var decision nodelink.AgentDecision
		err := b.link(ctx, nodeID, nodelink.MethodAgentApproval, nodelink.AgentApproval{
			ID: id.String(), SessionID: sessionID, Run: 1, Tool: "Bash", Summary: "command: " + command.Line, Command: command,
		}, &decision)
		if err == nil {
			allowed <- decision.Allowed
		}
	}()
	defer func() { cancel(); until.Received(b.t, ended) }()
	for {
		select {
		case isAllowed := <-allowed:
			return id.String(), isAllowed
		case <-time.After(5 * time.Millisecond):
			if slices.ContainsFunc(b.approvals(statusPending), func(approval AgentApproval) bool { return approval.ID == id.String() }) {
				return id.String(), false
			}
		}
	}
}

func (b *rulesBench) allowAlways(approvalID string, nodeIDs ...string) int {
	b.t.Helper()
	return b.phone.Post("/agent-approvals/"+approvalID+"/decision", map[string]any{"decision": "allow", "always": map[string]any{"nodeIds": nodeIDs}}).Code
}

func (b *rulesBench) alwaysRuns(command *nodelink.AgentShellCommand, nodeIDs ...string) {
	b.t.Helper()
	asked := b.askFor(nodelink.AgentApproval{ID: uuid.Must(uuid.NewV7()).String(), SessionID: b.session, Run: 1, Tool: "Bash", Summary: "command: " + command.Line, Command: command})
	coretest.WantStatus(b.t, b.allowAlways(asked.id, nodeIDs...), http.StatusOK)
	if !asked.wait(b.t).Allowed {
		b.t.Fatal("the yes did not reach the agent")
	}
}

func (b *rulesBench) rules() []AgentApprovalRule {
	b.t.Helper()
	response := b.laptop.Get("/agent-approval-rules")
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[AgentApprovalRuleList](b.t, response.Body.Bytes()).Items
}

func TestACommandThatIsAlwaysAllowedAsksNoMore(t *testing.T) {
	t.Parallel()
	b := newRulesBench(t)
	b.alwaysRuns(commandIn(shop, "web", "pnpm test"), workshop, attic)
	pushed := len(b.fixture.Push.Sent())

	other := b.work(attic)
	approvalID, isAllowed := b.runs(attic, other, &nodelink.AgentShellCommand{Line: "bash -lc 'pnpm test'", Repository: shop, Main: "/Users/me/shop", Folder: "web"})
	if !isAllowed {
		t.Fatal("the same command asks again in a clone on another computer")
	}
	if len(b.fixture.Push.Sent()) != pushed {
		t.Error("a command that is always allowed was pushed")
	}
	rules := b.rules()
	if len(rules) != 2 {
		t.Fatalf("the rules are %+v", rules)
	}
	rule := rules[slices.IndexFunc(rules, func(rule AgentApprovalRule) bool { return rule.NodeID == attic })]
	if rule.Uses != 1 || rule.UsedAt == nil || rule.Line != "pnpm test" || rule.Place != "shop" || rule.Policy != policyAsk {
		t.Fatalf("the rule is %+v", rule)
	}
	if approval := b.approval(approvalID); approval.Status != statusAllowed || approval.RuleID != rule.ID || approval.DecidedBy != "" {
		t.Errorf("the request is kept as %+v", approval)
	}
	if last := b.events(other)[1]; last.Kind != kindState || last.Tool != "Bash" || !strings.HasPrefix(last.Detail, "always allowed from") {
		t.Errorf("the session tells %+v", last)
	}
	b.wantState(other, stateWorking)
	entries := b.fixture.Audit.Entries()
	if last := entries[len(entries)-1]; last != (coretest.AuditEntry{Action: allowByRuleAction, Target: rule.ID + " " + approvalID, Outcome: core.Succeeded}) {
		t.Errorf("the last audit entry is %+v", last)
	}

	coretest.WantStatus(t, b.laptop.Delete("/agent-approval-rules/"+rule.ID).Code, http.StatusNoContent)
	coretest.WantStatus(t, b.laptop.Delete("/agent-approval-rules/"+rule.ID).Code, http.StatusNotFound)
	if _, isAllowed := b.runs(attic, other, commandIn(shop, "web", "pnpm test")); isAllowed {
		t.Fatal("a rule that was taken off still allows")
	}
	if _, isAllowed := b.runs(workshop, b.session, commandIn(shop, "web", "pnpm test")); !isAllowed {
		t.Fatal("the other computer lost its rule, too")
	}
}

func TestEverythingElseStillAsks(t *testing.T) {
	t.Parallel()
	b := newRulesBench(t)
	b.alwaysRuns(commandIn(shop, "web", "pnpm test"), workshop)
	b.alwaysRuns(commandIn("", "web", "make"), workshop)
	elsewhere := b.work(attic)
	for name, asked := range map[string]struct {
		nodeID, session string
		command         *nodelink.AgentShellCommand
	}{
		"with one more word":     {workshop, b.session, commandIn(shop, "web", "pnpm test --watch")},
		"with one more space":    {workshop, b.session, commandIn(shop, "web", "pnpm  test")},
		"with something behind":  {workshop, b.session, commandIn(shop, "web", "pnpm test; rm -rf .")},
		"in another folder":      {workshop, b.session, commandIn(shop, ".", "pnpm test")},
		"in another repository":  {workshop, b.session, commandIn("example.com/me/other", "web", "pnpm test")},
		"without its repository": {workshop, b.session, commandIn("", "web", "pnpm test")},
		"on another computer":    {attic, elsewhere, commandIn(shop, "web", "pnpm test")},
		"in a folder elsewhere":  {workshop, b.session, &nodelink.AgentShellCommand{Line: "make", Main: "/work/other", Folder: "web"}},
	} {
		if _, isAllowed := b.runs(asked.nodeID, asked.session, asked.command); isAllowed {
			t.Errorf("a command %s was allowed", name)
		}
	}
	if _, isAllowed := b.runs(workshop, b.session, commandIn("", "web", "make")); !isAllowed {
		t.Error("a folder without an address has no rule")
	}
}

func TestARuleEndsWithWhatItStoodOn(t *testing.T) {
	t.Parallel()
	command := commandIn(shop, ".", "pnpm test")
	for name, end := range map[string]func(b *rulesBench){
		"the trust in its computer":     func(b *rulesBench) { b.service.TrustEnded(b.t.Context(), workshop, nodelink.CapabilityAgent) },
		"90 days, also when it is used": func(b *rulesBench) { b.clock.advance(approvalRuleLasts) },
		"the plan":                      func(b *rulesBench) { b.exec("UPDATE agent_sessions SET plan = 'wanted'") },
		"the right to change":           func(b *rulesBench) { b.exec("UPDATE agent_sessions SET approval_policy = 'read_only'") },
		"its narrow policy":             func(b *rulesBench) { b.exec("UPDATE agent_sessions SET approval_policy = 'edit'") },
		"the check of its program":      func(b *rulesBench) { b.exec("UPDATE agent_sessions SET approval_policy = 'auto'") },
		"its person":                    func(b *rulesBench) { b.exec("UPDATE agent_sessions SET asked_login = 'other@example.com'") },
		"a person at all":               func(b *rulesBench) { b.exec("UPDATE agent_sessions SET asked_tags = '{tag:server}'") },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newRulesBench(t)
			b.alwaysRuns(command, workshop)
			b.service.TrustEnded(t.Context(), workshop, nodelink.CapabilityTerminal)
			if _, isAllowed := b.runs(workshop, b.session, command); !isAllowed {
				t.Fatal("the rule allows nothing")
			}
			end(b)
			if _, isAllowed := b.runs(workshop, b.session, command); isAllowed {
				t.Errorf("the rule still allows after the end of %s", name)
			}
		})
	}
}

func TestARuleOfAWiderSessionCountsInANarrowOne(t *testing.T) {
	t.Parallel()
	b := newRulesBench(t)
	command := commandIn(shop, ".", "pnpm test")
	b.exec("UPDATE agent_sessions SET approval_policy = 'edit'")
	b.alwaysRuns(command, workshop)
	for _, policy := range []string{policyEdit, policyAsk} {
		b.exec("UPDATE agent_sessions SET approval_policy = '" + policy + "'")
		if _, isAllowed := b.runs(workshop, b.session, command); !isAllowed {
			t.Errorf("the rule allows nothing in %s", policy)
		}
	}
}

func TestInAutoNothingIsAllowedAlways(t *testing.T) {
	t.Parallel()
	b := newRulesBench(t)
	b.exec("UPDATE agent_sessions SET approval_policy = 'auto'")
	approvalID, _ := b.runs(workshop, b.session, commandIn(shop, ".", "pnpm test"))
	if asked := b.approval(approvalID); asked.Command == nil || asked.Command.Never != string(neverInAuto) {
		t.Fatalf("the request says %+v", asked.Command)
	}
	coretest.WantStatus(t, b.allowAlways(approvalID, workshop), http.StatusUnprocessableEntity)
}

func (b *bench) exec(statement string) {
	b.t.Helper()
	if _, err := b.fixture.Dependencies.Database.Exec(b.t.Context(), statement); err != nil {
		b.t.Fatal(err)
	}
}

func TestWhatCannotBeAllowedAlways(t *testing.T) {
	t.Parallel()
	b := newRulesBench(t)
	plain := commandIn(shop, ".", "pnpm test")
	for name, test := range map[string]struct {
		command *nodelink.AgentShellCommand
		nodeIDs []string
		refusal string
		status  int
	}{
		"nothing plain":                   {nil, []string{workshop}, "", http.StatusUnprocessableEntity},
		"what may delete":                 {commandIn(shop, ".", "rm -rf build"), []string{workshop}, "", http.StatusUnprocessableEntity},
		"without the asking computer":     {plain, []string{attic}, "", http.StatusUnprocessableEntity},
		"on a computer without trust":     {plain, []string{workshop, "n9"}, "", http.StatusUnprocessableEntity},
		"elsewhere without an address":    {commandIn("", ".", "pnpm test"), []string{workshop, attic}, "", http.StatusUnprocessableEntity},
		"from a device that may not":      {plain, []string{workshop}, "only a phone or tablet can allow this", http.StatusForbidden},
		"for the device that says so":     {plain, []string{workshop, phone.DeviceID}, "", http.StatusForbidden},
		"from a device that may, at last": {plain, []string{workshop}, "", http.StatusOK},
	} {
		t.Run(name, func(t *testing.T) {
			*b.givers = giving(test.refusal)
			b.exec("DELETE FROM agent_approval_rules")
			asked := b.askFor(nodelink.AgentApproval{ID: uuid.Must(uuid.NewV7()).String(), SessionID: b.session, Run: 1, Tool: "Bash", Summary: "command: x", Command: test.command})
			coretest.WantStatus(t, b.allowAlways(asked.id, test.nodeIDs...), test.status)
			if test.status == http.StatusOK {
				return
			}
			if waits := b.approval(asked.id); waits.Status != statusPending || len(b.rules()) != 0 {
				t.Errorf("after the refusal the request is %+v and the rules are %+v", waits, b.rules())
			}
		})
	}
}

func TestAlwaysIsNeverKeptForAComputerThatIsAway(t *testing.T) {
	t.Parallel()
	b := newRulesBench(t)
	question := nodelink.AgentApproval{
		ID: uuid.Must(uuid.NewV7()).String(), SessionID: b.session, Run: 1, Tool: "Bash", Summary: "command: pnpm test", Command: commandIn(shop, "web", "pnpm test"),
	}
	asked := b.askFor(question)
	asked.cancel()
	asked.waitForLoss(t)
	always := func(keep bool) int {
		return b.phone.Post("/agent-approvals/"+asked.id+"/decision", map[string]any{"decision": "allow", "keep": keep, "always": map[string]any{"nodeIds": []string{workshop}}}).Code
	}
	for _, keep := range []bool{false, true} {
		coretest.WantStatus(t, always(keep), http.StatusServiceUnavailable)
	}
	if open := b.approval(asked.id); open.Status != statusPending || open.KeptAnswer != nil {
		t.Fatalf("the request is %+v", open)
	}

	b.keep(b.phone, asked.id, "allow")
	for _, keep := range []bool{false, true} {
		coretest.WantStatus(t, always(keep), http.StatusConflict)
	}
	if kept := b.rules(); len(kept) > 0 {
		t.Fatalf("a yes that only waits made the rules %+v", kept)
	}
	if !b.askFor(question).wait(t).Allowed {
		t.Fatal("the kept yes did not reach the computer")
	}
	if kept := b.rules(); len(kept) > 0 {
		t.Fatalf("a kept yes made the rules %+v", kept)
	}
	if _, isAllowed := b.runs(workshop, b.session, commandIn(shop, "web", "pnpm test")); isAllowed {
		t.Fatal("the next one was allowed without a question")
	}
}

func TestARuleThatARestoreTurnedOffAsksUntilItsPersonTurnsItOn(t *testing.T) {
	t.Parallel()
	b := newRulesBench(t)
	command := commandIn(shop, "web", "pnpm test")
	b.alwaysRuns(command, workshop)
	rule := b.rules()[0]
	if _, err := b.fixture.Dependencies.Database.Exec(t.Context(), "UPDATE agent_approval_rules SET off_since = now()"); err != nil {
		t.Fatal(err)
	}
	if _, isAllowed := b.runs(workshop, b.session, command); isAllowed {
		t.Fatal("a rule that is off allowed the command")
	}
	if kept := b.rules(); len(kept) != 1 || !kept[0].Off {
		t.Fatalf("the rules are %+v", kept)
	}

	turnOn := func(caller identity.Caller) int {
		return coretest.Serve(t, b.service, caller).Put("/agent-approval-rules/" + rule.ID + "/yes").Code
	}
	coretest.WantStatus(t, turnOn(guest), http.StatusForbidden)
	coretest.WantStatus(t, turnOn(identity.Caller{Login: phone.Login, DeviceID: workshop}), http.StatusForbidden)
	*b.givers = "only a phone or tablet can allow this"
	coretest.WantStatus(t, turnOn(phone), http.StatusForbidden)
	if _, isAllowed := b.runs(workshop, b.session, command); isAllowed {
		t.Fatal("somebody who may not turned the rule on")
	}
	*b.givers = ""
	coretest.WantStatus(t, turnOn(phone), http.StatusOK)
	if _, isAllowed := b.runs(workshop, b.session, command); !isAllowed {
		t.Fatal("the rule is on and the command still asks")
	}
}
