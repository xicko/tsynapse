package agents

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
)

type AgentApprovalCommand struct {
	Line   string `json:"line" doc:"The command, character for character. Without the shell that an agent puts around it"`
	Place  string `json:"place" doc:"The name of the repository, or of the folder when it has no address"`
	Folder string `json:"folder" doc:"Where in it the command runs, with a dot for its top"`
	Shared bool   `json:"shared,omitempty" doc:"True when other computers can be chosen, too, because the repository has an address"`
	Never  string `json:"never,omitempty" enum:"not_fixed,runs_any,may_delete,sends_out,holds_secret,auto" doc:"Why this command always asks. Missing when it can be allowed always"`

	OnlyReads bool   `json:"onlyReads,omitempty" doc:"True for a short list of commands that only read. The agent can change what any other one runs"`
	Policy    string `json:"policy,omitempty" enum:"ask,edit" doc:"The widest approval policy of a session where always would count. Missing when it cannot be allowed always"`
	Days      int    `json:"days" doc:"How long always lasts"`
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
	NodeID     string     `json:"nodeId" doc:"The one computer where it is allowed"`
	Policy     string     `json:"policy" enum:"ask,edit" doc:"The widest approval policy of a session that may use it"`
	MadeBy     string     `json:"madeBy" doc:"The name of the device that allowed it"`
	MadeAt     time.Time  `json:"madeAt"`
	EndsAt     time.Time  `json:"endsAt" doc:"When the command asks again, also when it is used until then"`
	UsedAt     *time.Time `json:"usedAt,omitempty" doc:"When it was used last. Missing when it never was"`
	Uses       int64      `json:"uses"`
	Off        bool       `json:"off,omitempty" doc:"True after a restore of the hub from a backup. The command asks until somebody turns this on again"`
}

type AgentApprovalRuleList struct {
	Items   []AgentApprovalRule `json:"items" nullable:"false"`
	Workers []AgentWorkerRule   `json:"workers,omitempty" nullable:"false" doc:"The computers where the agents of a project may start workers without a question. Remove them and turn them on like a command"`
}

type ApprovalRulePathInput struct {
	RuleID string `path:"ruleId" format:"uuid"`
}

func (s *Service) registerApprovalRules(api huma.API) {
	huma.Register(api, core.Operation("list-agent-approval-rules", http.MethodGet, "/agent-approval-rules", tag, "List the commands that agents may always run, and where they may start workers, newest first", http.StatusOK), s.listApprovalRules)
	huma.Register(api, core.Operation("remove-agent-approval-rule", http.MethodDelete, "/agent-approval-rules/{ruleId}", tag, "Let a command or the workers of a project ask again", http.StatusNoContent), s.removeApprovalRule)
	huma.Register(api, core.Operation("turn-on-agent-approval-rule", http.MethodPut, "/agent-approval-rules/{ruleId}/yes", tag, "Turn on again what is off since a restore of the hub", http.StatusOK), s.turnOnApprovalRule)
}

func (s *Service) listApprovalRules(ctx context.Context, _ *struct{}) (*core.Output[AgentApprovalRuleList], error) {
	rows, err := s.queries.ListAgentApprovalRules(ctx, s.now().Add(-approvalRuleLasts))
	if err != nil {
		return nil, fmt.Errorf("list approval rules: %w", err)
	}
	list := AgentApprovalRuleList{Items: make([]AgentApprovalRule, 0, len(rows))}
	for _, row := range rows {
		list.Items = append(list.Items, toApprovalRule(row))
	}
	workers, err := s.queries.ListAgentWorkerRules(ctx)
	if err != nil {
		return nil, fmt.Errorf("list where workers may start: %w", err)
	}
	for _, row := range workers {
		list.Workers = append(list.Workers, toWorkerRule(row.AgentApprovalRule, row.AgentProject))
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
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, problem(errUnknownRule)
	}
	if err != nil {
		return nil, fmt.Errorf("remove an approval rule: %w", err)
	}
	action := removeRuleAction
	if removed.ProjectID != nil {
		action = removeWorkersAction
	}
	s.record(ctx, action, ruleID.String(), core.Succeeded)
	return &core.Empty{}, nil
}

func toApprovalRule(kept store.AgentApprovalRule) AgentApprovalRule {
	return AgentApprovalRule{
		ID:         kept.ID.String(),
		Line:       kept.Line,
		Place:      placeName(kept.Repository, kept.Main),
		Repository: kept.Repository,
		Folder:     kept.Folder,
		NodeID:     kept.NodeID,
		Policy:     kept.Policy,
		MadeBy:     kept.MadeBy,
		MadeAt:     kept.MadeAt,
		EndsAt:     kept.MadeAt.Add(approvalRuleLasts),
		UsedAt:     kept.UsedAt,
		Uses:       kept.Uses,
		Off:        kept.OffSince != nil,
	}
}

func placeName(repository, main string) string {
	if repository != "" {
		return path.Base(repository)
	}
	return path.Base(strings.ReplaceAll(main, `\`, "/"))
}

func toApprovalCommand(row store.AgentApproval) (*AgentApprovalCommand, error) {
	command, err := commandOf(row)
	if command == nil || err != nil {
		return nil, err
	}
	asked := &AgentApprovalCommand{
		Line: command.Line, Place: placeName(command.Repository, command.Main), Folder: command.Folder, Shared: command.Repository != "",
		Never: string(command.Never), OnlyReads: command.OnlyReads, Days: int(approvalRuleLasts.Hours() / 24),
	}
	if command.mayBeAlways() {
		asked.Policy = command.Policy
	}
	return asked, nil
}
