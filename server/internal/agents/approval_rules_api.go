package agents

import (
	"context"
	"fmt"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
)

type AgentApprovalCommand struct {
	Line   string `json:"line" doc:"The command, character for character. Without the shell that an agent puts around it"`
	Place  string `json:"place" doc:"The name of the repository, or of the folder when it has no address"`
	Folder string `json:"folder" doc:"Where in it the command runs, with a dot for its top"`
	Shared bool   `json:"shared,omitempty" doc:"True when a rule can also name other computers, because the repository has an address"`
	Never  string `json:"never,omitempty" enum:"not_fixed,runs_any,may_delete,sends_out" doc:"Why this command always asks. Missing when it can be allowed always"`
}

type AlwaysAllow struct {
	NodeIDs []string `json:"nodeIds" nullable:"false" minItems:"1" maxItems:"50" doc:"The computers where the command no longer asks. The one that asked is always among them"`
}

type AgentApprovalRule struct {
	ID         string     `json:"id" format:"uuid"`
	Line       string     `json:"line" doc:"The one command that is allowed, character for character"`
	Place      string     `json:"place" doc:"The name of the repository, or of the folder when it has no address"`
	Repository string     `json:"repository,omitempty" doc:"The address of the repository"`
	Folder     string     `json:"folder" doc:"Where in it the command may run, with a dot for its top"`
	NodeIDs    []string   `json:"nodeIds" nullable:"false"`
	MadeBy     string     `json:"madeBy"`
	MadeAt     time.Time  `json:"madeAt"`
	UsedAt     *time.Time `json:"usedAt,omitempty" doc:"When it allowed a command last. Missing when it never did"`
	Uses       int64      `json:"uses"`
}

type AgentApprovalRuleList struct {
	Items []AgentApprovalRule `json:"items" nullable:"false"`
}

type ApprovalRulePathInput struct {
	RuleID string `path:"ruleId" format:"uuid"`
}

func (s *Service) registerApprovalRules(api huma.API) {
	huma.Register(api, core.Operation("list-agent-approval-rules", http.MethodGet, "/agent-approval-rules", tag, "List the commands that agents may always run, newest first", http.StatusOK), s.listApprovalRules)
	huma.Register(api, core.Operation("remove-agent-approval-rule", http.MethodDelete, "/agent-approval-rules/{ruleId}", tag, "Let a command ask again", http.StatusNoContent), s.removeApprovalRule)
}

func (s *Service) listApprovalRules(ctx context.Context, _ *struct{}) (*core.Output[AgentApprovalRuleList], error) {
	rows, err := s.queries.ListAgentApprovalRules(ctx, s.now().Add(-unusedRuleLifetime))
	if err != nil {
		return nil, fmt.Errorf("list approval rules: %w", err)
	}
	list := AgentApprovalRuleList{Items: make([]AgentApprovalRule, 0, len(rows))}
	for _, row := range rows {
		list.Items = append(list.Items, toApprovalRule(row))
	}
	return &core.Output[AgentApprovalRuleList]{Body: list}, nil
}

func (s *Service) removeApprovalRule(ctx context.Context, input *ApprovalRulePathInput) (*core.Empty, error) {
	if _, err := callerOf(ctx); err != nil {
		return nil, err
	}
	ruleID, err := uuid.Parse(input.RuleID)
	if err != nil {
		return nil, problem(errUnknownRule)
	}
	removed, err := s.queries.RemoveAgentApprovalRule(ctx, ruleID)
	if err != nil {
		return nil, fmt.Errorf("remove an approval rule: %w", err)
	}
	if removed == 0 {
		return nil, problem(errUnknownRule)
	}
	s.record(ctx, removeRuleAction, ruleID.String(), core.Succeeded)
	return &core.Empty{}, nil
}

func toApprovalRule(row store.ListAgentApprovalRulesRow) AgentApprovalRule {
	kept := row.AgentApprovalRule
	rule := AgentApprovalRule{
		ID:         kept.ID.String(),
		Line:       kept.Line,
		Place:      askedCommand{Repository: kept.Repository, Main: kept.Main}.place(),
		Repository: kept.Repository,
		Folder:     kept.Folder,
		NodeIDs:    row.NodeIds,
		MadeBy:     kept.MadeBy,
		MadeAt:     kept.MadeAt,
		Uses:       kept.Uses,
	}
	if kept.Uses > 0 {
		rule.UsedAt = &kept.UsedAt
	}
	return rule
}

func (c askedCommand) place() string {
	if c.Repository != "" {
		return path.Base(c.Repository)
	}
	return path.Base(strings.ReplaceAll(c.Main, `\`, "/"))
}

func toApprovalCommand(row store.AgentApproval) (*AgentApprovalCommand, error) {
	command, err := commandOf(row)
	if command == nil || err != nil {
		return nil, err
	}
	return &AgentApprovalCommand{
		Line: command.Line, Place: command.place(), Folder: command.Folder, Shared: command.Repository != "", Never: string(command.Never),
	}, nil
}
