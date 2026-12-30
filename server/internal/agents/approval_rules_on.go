package agents

import (
	"context"
	"errors"
	"fmt"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
)

const turnOnRuleAction = "agent.approval_rule.turn_on"

func (s *Service) turnOnApprovalRule(ctx context.Context, input *ApprovalRulePathInput) (*core.Output[AgentApprovalRule], error) {
	caller, err := callerOf(ctx)
	if err != nil {
		return nil, err
	}
	ruleID, err := uuid.Parse(input.RuleID)
	if err != nil {
		return nil, problem(errUnknownRule)
	}
	rule, err := s.queries.GetAgentApprovalRule(ctx, ruleID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, problem(errUnknownRule)
	}
	if err != nil {
		return nil, fmt.Errorf("read an approval rule: %w", err)
	}
	action := turnOnRuleAction
	if rule.ProjectID != nil {
		action = turnOnWorkersAction
		err = s.checkWorkerGiver(ctx, caller, rule.NodeID)
	} else {
		err = s.checkRuleGiver(ctx, caller, rule)
	}
	if refusal := notGiverError(""); errors.As(err, &refusal) {
		s.record(ctx, action, ruleID.String(), core.Refused)
		return nil, huma.Error403Forbidden(refusal.Error())
	}
	if err != nil {
		return nil, err
	}
	turnedOn, err := s.queries.TurnOnAgentApprovalRule(ctx, ruleID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, problem(errUnknownRule)
	}
	if err != nil {
		return nil, fmt.Errorf("turn an approval rule on: %w", err)
	}
	s.record(ctx, action, ruleID.String(), core.Succeeded)
	return &core.Output[AgentApprovalRule]{Body: toApprovalRule(turnedOn)}, nil
}

func (s *Service) checkRuleGiver(ctx context.Context, caller identity.Caller, rule store.AgentApprovalRule) error {
	command := &askedCommand{Line: rule.Line, Repository: rule.Repository, Main: rule.Main, Folder: rule.Folder, Login: caller.Login}
	key, err := command.keyOn(rule.NodeID)
	if err != nil {
		return err
	}
	if key != rule.Key {
		return notGiverError("only the person who allowed this command can turn it on again")
	}
	return s.checkGiver(ctx, caller, command, []string{rule.NodeID})
}
