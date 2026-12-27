package agents

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/commandline"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	allowAlwaysAction = "agent.allow_always"
	allowByRuleAction = "agent.allow_by_rule"
	removeRuleAction  = "agent.approval_rule.remove"

	approvalRulesAtMost = 200
	unusedRuleLifetime  = 90 * 24 * time.Hour
	placeLimit          = 4 << 10
	policyReadOnly      = "read_only"
)

var (
	errNeverAlways = errors.New("this request cannot be allowed always")
	errOtherPlaces = errors.New("a rule needs the computer that asked, and other computers only for a repository with an address")
	errNotTrusted  = errors.New("a rule can only name computers that may run agents")
	errManyRules   = fmt.Errorf("%d commands are always allowed already, take one off first", approvalRulesAtMost)
	errUnknownRule = errors.New("the approval rule does not exist")
)

type askedCommand struct {
	Line       string              `json:"line"`
	Repository string              `json:"repository,omitempty"`
	Main       string              `json:"main,omitempty"`
	Folder     string              `json:"folder"`
	Never      commandline.Refusal `json:"never,omitempty"`
}

func judged(asked *nodelink.AgentShellCommand) (*askedCommand, []byte, error) {
	if asked == nil || asked.Main == "" || asked.Folder == "" || len(asked.Repository)+len(asked.Main)+len(asked.Folder) > placeLimit {
		return nil, nil, nil
	}
	line, refusal := commandline.Judge(storable(asked.Line))
	command := &askedCommand{Line: line, Repository: storable(asked.Repository), Main: storable(asked.Main), Folder: storable(asked.Folder), Never: refusal}
	encoded, err := json.Marshal(command)
	if err != nil {
		return nil, nil, fmt.Errorf("encode the command of an agent: %w", err)
	}
	return command, encoded, nil
}

func commandOf(row store.AgentApproval) (*askedCommand, error) {
	if row.Command == nil {
		return nil, nil
	}
	var command askedCommand
	if err := json.Unmarshal(row.Command, &command); err != nil {
		return nil, fmt.Errorf("read the command of an agent: %w", err)
	}
	return &command, nil
}

func (c askedCommand) mainOfRule() string {
	if c.Repository != "" {
		return ""
	}
	return c.Main
}

func (c askedCommand) key() (string, error) {
	encoded, err := json.Marshal([]string{c.Repository, c.mainOfRule(), c.Folder, c.Line})
	if err != nil {
		return "", fmt.Errorf("encode the place of a command: %w", err)
	}
	digest := sha256.Sum256(encoded)
	return hex.EncodeToString(digest[:]), nil
}

func (s *Service) approvalRuleFor(ctx context.Context, made *change, command *askedCommand) (*store.AgentApprovalRule, error) {
	if command == nil || command.Never != "" || made.session.ApprovalPolicy == policyReadOnly || made.session.Plan == planWanted {
		return nil, nil
	}
	key, err := command.key()
	if err != nil {
		return nil, err
	}
	rule, err := made.queries.FindAgentApprovalRule(ctx, store.FindAgentApprovalRuleParams{
		Key: key, NodeID: made.session.NodeID, UsedAfter: made.now.Add(-unusedRuleLifetime),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("look for an approval rule: %w", err)
	}
	if !s.mayUse(identity.Caller{Login: rule.MadeByLogin}) {
		return nil, nil
	}
	used, err := made.queries.UseAgentApprovalRule(ctx, store.UseAgentApprovalRuleParams{ID: rule.ID, UsedAt: made.now})
	if err != nil {
		return nil, fmt.Errorf("note the use of an approval rule: %w", err)
	}
	if used == 0 {
		return nil, nil
	}
	return &rule, nil
}

func (c *change) allowBy(ctx context.Context, rule store.AgentApprovalRule, asked store.CreateAgentApprovalParams) (store.AgentApproval, error) {
	asked.SessionID, asked.CreatedAt, asked.ExpiresAt = c.session.ID, c.now, c.now
	if _, err := c.queries.CreateAgentApproval(ctx, asked); err != nil {
		return store.AgentApproval{}, fmt.Errorf("store an agent approval: %w", err)
	}
	approval, err := c.settle(ctx, asked.ID, answer{allow: true, ruleID: &rule.ID})
	if err != nil {
		return store.AgentApproval{}, err
	}
	c.add(store.CreateAgentEventsParams{Kind: kindState, Body: c.session.State, Tool: approval.Tool, Detail: "always allowed since " + rule.MadeBy + " said so", At: c.now})
	return approval, nil
}

func (s *Service) checkAlways(ctx context.Context, caller identity.Caller, approval store.AgentApproval, nodeIDs []string) error {
	command, err := commandOf(approval)
	if err != nil {
		return err
	}
	if command == nil || command.Never != "" {
		return errNeverAlways
	}
	session, err := s.queries.GetAgentSession(ctx, approval.SessionID)
	if err != nil {
		return fmt.Errorf("read the session of an approval: %w", err)
	}
	if !slices.Contains(nodeIDs, session.NodeID) || command.Repository == "" && len(nodeIDs) > 1 {
		return errOtherPlaces
	}
	refusal, err := s.givers.WhyNotGiver(ctx, caller)
	if err != nil {
		return fmt.Errorf("find out who may allow a command always: %w", err)
	}
	if refusal != "" {
		return notGiverError(refusal)
	}
	trusted, err := s.trust.TrustedWith(ctx, nodelink.CapabilityAgent)
	if err != nil {
		return fmt.Errorf("list the computers that may run agents: %w", err)
	}
	isUntrusted := func(nodeID string) bool {
		return !slices.ContainsFunc(trusted, func(node core.TrustedNode) bool { return node.ID == nodeID })
	}
	if slices.ContainsFunc(nodeIDs, isUntrusted) {
		return errNotTrusted
	}
	return nil
}

type notGiverError string

func (e notGiverError) Error() string {
	return string(e)
}

func (c *change) keepRule(ctx context.Context, asked store.AgentApproval, given answer) (*uuid.UUID, error) {
	command, err := commandOf(asked)
	if err != nil {
		return nil, err
	}
	if command == nil || command.Never != "" {
		return nil, errNeverAlways
	}
	key, err := command.key()
	if err != nil {
		return nil, err
	}
	others, err := c.queries.CountAgentApprovalRules(ctx, key)
	if err != nil {
		return nil, fmt.Errorf("count approval rules: %w", err)
	}
	if others >= approvalRulesAtMost {
		return nil, errManyRules
	}
	id, err := uuid.NewV7()
	if err != nil {
		return nil, fmt.Errorf("create an id for an approval rule: %w", err)
	}
	rule, err := c.queries.KeepAgentApprovalRule(ctx, store.KeepAgentApprovalRuleParams{
		ID: id, Key: key, Line: command.Line, Repository: command.Repository, Main: command.mainOfRule(), Folder: command.Folder,
		MadeBy: given.by, MadeByLogin: given.login, MadeAt: c.now,
	})
	if err != nil {
		return nil, fmt.Errorf("store an approval rule: %w", err)
	}
	if err := c.queries.ExtendAgentApprovalRule(ctx, store.ExtendAgentApprovalRuleParams{RuleID: rule.ID, NodeIds: given.always}); err != nil {
		return nil, fmt.Errorf("store the computers of an approval rule: %w", err)
	}
	return &rule.ID, nil
}

func (s *Service) TrustEnded(ctx context.Context, nodeID string, capability nodelink.Capability) {
	if capability != nodelink.CapabilityAgent {
		return
	}
	if err := errors.Join(s.queries.RemoveNodeFromAgentApprovalRules(ctx, nodeID), s.forgetApprovalRules(ctx)); err != nil {
		s.logger.Error("take a computer out of the approval rules", "node", nodeID, "error", err)
	}
}

func (s *Service) forgetApprovalRules(ctx context.Context) error {
	if _, err := s.queries.ForgetAgentApprovalRules(ctx, s.now().Add(-unusedRuleLifetime)); err != nil {
		return fmt.Errorf("remove unused approval rules: %w", err)
	}
	return nil
}
