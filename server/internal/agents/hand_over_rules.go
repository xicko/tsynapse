package agents

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"net/http"
	"slices"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
)

const (
	handsOver     = "on"
	keepsWaiting  = "off"
	asInTheRules  = "default"
	handOverRule  = "agent.hand_over.rule"
	sameAsSession = ""
)

var (
	agentNames   = map[string]string{"claude": "Claude Code", "codex": "Codex"}
	usualTargets = map[string]string{"claude": "codex", "codex": "claude"}
)

type AgentHandOverRule struct {
	Provider       string `json:"provider" doc:"The agent that reached its usage limit"`
	Target         string `json:"target" doc:"The agent that goes on with the task"`
	Enabled        bool   `json:"enabled" doc:"For every session that has no choice of its own. Off until the owner turns it on"`
	Model          string `json:"model,omitempty" doc:"The model of the target. Without it the agent decides"`
	Effort         string `json:"effort,omitempty" doc:"How hard the target thinks. Without it the agent decides"`
	ApprovalPolicy string `json:"approvalPolicy,omitempty" enum:"ask,read_only,edit" doc:"What the target may do at most. The policy of the session that stopped counts when it allows less, and always without this"`
}

type AgentHandOverRuleList struct {
	Items []AgentHandOverRule `json:"items" nullable:"false"`
}

type ChangeHandOverRuleInput struct {
	Provider string `path:"provider" pattern:"^[a-z][a-z0-9_-]{0,39}$"`
	Body     struct {
		Target         string `json:"target" pattern:"^[a-z][a-z0-9_-]{0,39}$"`
		Enabled        bool   `json:"enabled"`
		Model          string `json:"model,omitempty" maxLength:"100"`
		Effort         string `json:"effort,omitempty" pattern:"^[a-z][a-z0-9_-]{0,39}$"`
		ApprovalPolicy string `json:"approvalPolicy,omitempty" enum:"ask,read_only,edit"`
	}
}

type AgentHandOver struct {
	Choice       string `json:"choice,omitempty" enum:"on,off" doc:"What the owner chose for this session. Without it the setting for its agent counts"`
	FromID       string `json:"fromId,omitempty" format:"uuid" doc:"The session whose task this one took over"`
	FromProvider string `json:"fromProvider,omitempty"`
	ToID         string `json:"toId,omitempty" format:"uuid" doc:"The session that took over the task of this one last"`
	ToProvider   string `json:"toProvider,omitempty"`
	Waits        bool   `json:"waits,omitempty" doc:"The other session works on the task now, so this one does not go on before it is done"`
}

func (s *Service) registerHandOver(api huma.API) {
	huma.Register(api, core.Operation("list-agent-hand-overs", http.MethodGet, "/agent-hand-overs", tag, "List which agent goes on when another one reaches its usage limit", http.StatusOK), s.listHandOverRules)
	huma.Register(api, core.Operation("change-agent-hand-over", http.MethodPut, "/agent-hand-overs/{provider}", tag, "Choose which agent goes on when this one reaches its usage limit", http.StatusOK), s.changeHandOverRule)
}

func nameOf(provider string) string {
	return cmp.Or(agentNames[provider], provider)
}

func (s *Service) handOverRules(ctx context.Context) (map[string]store.AgentHandOverRule, error) {
	saved, err := s.queries.ListAgentHandOverRules(ctx)
	if err != nil {
		return nil, fmt.Errorf("list which agents hand over: %w", err)
	}
	rules := map[string]store.AgentHandOverRule{}
	for provider, target := range usualTargets {
		rules[provider] = store.AgentHandOverRule{Provider: provider, Target: target}
	}
	for _, rule := range saved {
		rules[rule.Provider] = rule
	}
	return rules, nil
}

func (s *Service) listHandOverRules(ctx context.Context, _ *core.Empty) (*core.Output[AgentHandOverRuleList], error) {
	rules, err := s.handOverRules(ctx)
	if err != nil {
		return nil, err
	}
	list := AgentHandOverRuleList{Items: []AgentHandOverRule{}}
	for _, provider := range slices.Sorted(maps.Keys(rules)) {
		list.Items = append(list.Items, AgentHandOverRule(rules[provider]))
	}
	return &core.Output[AgentHandOverRuleList]{Body: list}, nil
}

func (s *Service) changeHandOverRule(ctx context.Context, input *ChangeHandOverRuleInput) (*core.Output[AgentHandOverRule], error) {
	if _, err := callerOf(ctx); err != nil {
		return nil, err
	}
	if input.Provider == input.Body.Target {
		return nil, huma.Error422UnprocessableEntity("an agent cannot hand over to itself")
	}
	saved, err := s.queries.SaveAgentHandOverRule(ctx, store.SaveAgentHandOverRuleParams{
		Provider: input.Provider, Target: input.Body.Target, Enabled: input.Body.Enabled,
		Model: storable(input.Body.Model), Effort: input.Body.Effort, ApprovalPolicy: input.Body.ApprovalPolicy,
	})
	if err != nil {
		return nil, fmt.Errorf("save which agent goes on after a usage limit: %w", err)
	}
	s.record(ctx, handOverRule, input.Provider, core.Succeeded)
	s.events.Publish(events.SettingsUpdated, nil)
	s.expectDeliveries()
	return &core.Output[AgentHandOverRule]{Body: AgentHandOverRule(saved)}, nil
}

func (s *Service) ruleFor(ctx context.Context, session store.AgentSession) (rule store.AgentHandOverRule, isWanted bool, err error) {
	if session.HandsOver == keepsWaiting {
		return rule, false, nil
	}
	rules, err := s.handOverRules(ctx)
	if err != nil {
		return rule, false, err
	}
	rule = rules[session.Provider]
	return rule, rule.Target != "" && (rule.Enabled || session.HandsOver == handsOver), nil
}

func narrower(own, most string) string {
	if most == sameAsSession || slices.Index(policies, most) >= slices.Index(policies, own) {
		return own
	}
	return most
}
