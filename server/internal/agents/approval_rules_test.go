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
	"github.com/xicko/tsynapse/server/internal/nodelink"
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
	b := &rulesBench{bench: newBench(t), givers: new(giving), trusted: &trusting{workshop, attic}}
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
	defer func() { cancel(); <-ended }()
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
	if len(rules) != 1 || rules[0].Uses != 1 || rules[0].UsedAt == nil || rules[0].Line != "pnpm test" || rules[0].Place != "shop" || !slices.Equal(rules[0].NodeIDs, []string{workshop, attic}) {
		t.Fatalf("the rules are %+v", rules)
	}
	if approval := b.approval(approvalID); approval.Status != statusAllowed || approval.RuleID != rules[0].ID || approval.DecidedBy != "" {
		t.Errorf("the request is kept as %+v", approval)
	}
	if last := b.events(other)[1]; last.Kind != kindState || last.Tool != "Bash" || !strings.HasPrefix(last.Detail, "always allowed since") {
		t.Errorf("the session tells %+v", last)
	}
	b.wantState(other, stateWorking)
	entries := b.fixture.Audit.Entries()
	if last := entries[len(entries)-1]; last != (coretest.AuditEntry{Action: allowByRuleAction, Target: rules[0].ID + " " + approvalID, Outcome: core.Succeeded}) {
		t.Errorf("the last audit entry is %+v", last)
	}

	coretest.WantStatus(t, b.laptop.Delete("/agent-approval-rules/"+rules[0].ID).Code, http.StatusNoContent)
	coretest.WantStatus(t, b.laptop.Delete("/agent-approval-rules/"+rules[0].ID).Code, http.StatusNotFound)
	if _, isAllowed := b.runs(attic, other, commandIn(shop, "web", "pnpm test")); isAllowed {
		t.Fatal("a rule that was taken off still allows")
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
		"the trust in its computer": func(b *rulesBench) { b.service.TrustEnded(b.t.Context(), workshop, nodelink.CapabilityAgent) },
		"the access of its maker": func(b *rulesBench) {
			b.exec("UPDATE agent_approval_rules SET made_by_login = 'gone@example.com'")
		},
		"its use":  func(b *rulesBench) { b.clock.advance(unusedRuleLifetime) },
		"the plan": func(b *rulesBench) { b.exec("UPDATE agent_sessions SET plan = 'wanted'") },
		"the right to change": func(b *rulesBench) {
			b.exec("UPDATE agent_sessions SET approval_policy = 'read_only'")
		},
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
				t.Errorf("the rule still allows without %s", name)
			}
		})
	}
}

func (b *rulesBench) exec(statement string) {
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
