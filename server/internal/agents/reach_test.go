package agents

import (
	"errors"
	"strconv"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) plansInAuto() string {
	b.t.Helper()
	b.planner()
	b.offers(nodelink.AgentProvider{Name: "claude"}, nodelink.AgentProvider{Name: "codex", Plans: true})
	wanted := scheduledFor("")
	wanted.ApprovalPolicy = autoPolicy
	id := b.wantProgress(wanted, core.PromptWorks, "").SessionID
	b.compared(id)
	b.prompted(id, "", 1)
	b.deliver(id, limited(3, stateIdle, b.reset()))
	return id
}

func TestAnAgentInAutoHandsOverWithinItsRule(t *testing.T) {
	t.Parallel()
	for begun, begin := range map[string]func(*bench) string{
		"by the owner": func(b *bench) string {
			b.fixture.Settings.Values.AgentPolicies = map[string]string{"claude": autoPolicy}
			return b.atLimit()
		},
		"by a plan": (*bench).plansInAuto,
	} {
		for most, want := range map[string]string{"": autoPolicy, "ask": askPolicy, "edit": "edit", "read_only": readOnlyPolicy, "auto": autoPolicy} {
			t.Run(begun+", at most "+most, func(t *testing.T) {
				t.Parallel()
				b := newBench(t)
				rule := map[string]any{}
				if most != "" {
					rule["approvalPolicy"] = most
				}
				b.handsOver("claude", rule)
				if first := b.session(begin(b)); first.ApprovalPolicy != autoPolicy {
					t.Fatalf("the first session runs with %q", first.ApprovalPolicy)
				}
				b.handOver()
				if started := b.wantStarts(2); started.Provider != "codex" || started.ApprovalPolicy != want {
					t.Fatalf("%s got %q, want %q", started.Provider, started.ApprovalPolicy, want)
				}
			})
		}
	}
}

func TestWhatWorksInAutoAloneAsksOnAnOlderComputer(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.handsOver("claude", nil)
	b.knowsNoAuto()
	planned := b.plansInAuto()
	b.handOver()
	if last := b.wantStarts(4); last.Provider != "codex" || last.ApprovalPolicy != askPolicy {
		t.Fatalf("the next agent started with %+v", last)
	}
	for _, id := range []string{planned, b.session(planned).HandOver.ToID} {
		b.wantActing(id, askPolicy, computerHasNoAuto)
	}
}

func TestAPlanSettlesItsPolicyWhenItIsMade(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.planner()
	b.fixture.Settings.Values.AgentPolicies = map[string]string{"claude": autoPolicy}
	b.fixture.Settings.Values.AgentPolicyExceptions = map[string]string{attic: readOnlyPolicy}
	for _, one := range []struct{ nodeID, chosen, want string }{
		{workshop, "", autoPolicy}, {workshop, "ask", askPolicy}, {workshop, "edit", "edit"},
		{attic, "", readOnlyPolicy}, {attic, "auto", autoPolicy},
	} {
		wanted := scheduledFor("")
		wanted.NodeID, wanted.ApprovalPolicy = one.nodeID, one.chosen
		if checked, err := b.service.CheckPrompt(t.Context(), wanted); err != nil || checked.ApprovalPolicy != one.want {
			t.Errorf("%q on %s is planned with %q, %v, want %q", one.chosen, one.nodeID, checked.ApprovalPolicy, err, one.want)
		}
	}
	wanted := scheduledFor("")
	wanted.NodeID, wanted.ApprovalPolicy, wanted.PlanFirst = attic, "", true
	var refused *core.RefusedPromptError
	if _, err := b.service.CheckPrompt(t.Context(), wanted); !errors.As(err, &refused) || refused.Field != "planFirst" {
		t.Fatalf("a plan that nothing can follow was refused with %v", err)
	}
}

func TestAPlanGetsNoMoreThanItWasMadeWith(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.planner()
	b.fixture.Settings.Values.AgentPolicies = map[string]string{"claude": autoPolicy}
	for index, one := range []struct{ stored, want string }{
		{"ask", askPolicy}, {"edit", "edit"}, {"read_only", readOnlyPolicy}, {"a word from a later version", readOnlyPolicy},
	} {
		wanted := scheduledFor("")
		wanted.ApprovalPolicy, wanted.Directory = one.stored, "/work/"+strconv.Itoa(index)
		b.hand(wanted)
		if started := b.wantStarts(index + 1); started.ApprovalPolicy != one.want {
			t.Fatalf("a plan with %q started with %q, want %q", one.stored, started.ApprovalPolicy, one.want)
		}
	}
}
