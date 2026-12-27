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
	approvalRuleLasts   = 90 * 24 * time.Hour
	placeLimit          = 4 << 10

	policyAsk  = "ask"
	policyEdit = "edit"
	policyAuto = "auto"

	neverInAuto commandline.Refusal = "auto"
)

var (
	errNeverAlways = errors.New("this request cannot be allowed always")
	errOtherPlaces = errors.New("the computer that asked has to be among them, and other computers need a repository with an address")
	errNotTrusted  = errors.New("a command can only be allowed always on computers that may run agents")
	errManyRules   = fmt.Errorf("%d commands are always allowed already, take one off first", approvalRulesAtMost)
	errUnknownRule = errors.New("the approval rule does not exist")

	policiesThatCover = map[string][]string{policyAsk: {policyAsk, policyEdit}, policyEdit: {policyEdit}}
)

type askedCommand struct {
	Line       string              `json:"line"`
	Repository string              `json:"repository,omitempty"`
	Main       string              `json:"main"`
	Folder     string              `json:"folder"`
	Login      string              `json:"login"`
	Policy     string              `json:"policy"`
	OnlyReads  bool                `json:"onlyReads,omitempty"`
	Never      commandline.Refusal `json:"never,omitempty"`
}

func commandAsked(session store.AgentSession, asked *nodelink.AgentShellCommand) *askedCommand {
	if asked == nil || asked.Main == "" || asked.Folder == "" || len(asked.Repository)+len(asked.Main)+len(asked.Folder) > placeLimit {
		return nil
	}
	if session.AskedLogin == "" || len(session.AskedTags) > 0 {
		return nil
	}
	judged := commandline.Judge(asked.Line)
	command := &askedCommand{
		Line: storable(judged.Line), Repository: storable(asked.Repository), Main: storable(asked.Main), Folder: storable(asked.Folder),
		Login: session.AskedLogin, Policy: session.ApprovalPolicy, OnlyReads: judged.OnlyReads, Never: judged.Never,
	}
	if session.ApprovalPolicy == policyAuto {
		command.Never = neverInAuto
	}
	return command
}

func (c *askedCommand) encoded() ([]byte, error) {
	if c == nil {
		return nil, nil
	}
	encoded, err := json.Marshal(c)
	if err != nil {
		return nil, fmt.Errorf("encode the command of an agent: %w", err)
	}
	return encoded, nil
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

func (c *askedCommand) mayBeAlways() bool {
	return c != nil && c.Never == "" && policiesThatCover[c.Policy] != nil
}

func (c *askedCommand) mainOfRule() string {
	if c.Repository != "" {
		return ""
	}
	return c.Main
}

func (c *askedCommand) keyOn(nodeID string) (string, error) {
	encoded, err := json.Marshal([]string{c.Login, nodeID, c.Repository, c.mainOfRule(), c.Folder, c.Line})
	if err != nil {
		return "", fmt.Errorf("encode the place of a command: %w", err)
	}
	digest := sha256.Sum256(encoded)
	return hex.EncodeToString(digest[:]), nil
}

func (s *Service) approvalRuleFor(ctx context.Context, made *change, command *askedCommand) (*store.AgentApprovalRule, error) {
	if !command.mayBeAlways() || made.session.Plan == planWanted || !s.mayUse(identity.Caller{Login: command.Login}) {
		return nil, nil
	}
	key, err := command.keyOn(made.session.NodeID)
	if err != nil {
		return nil, err
	}
	rule, err := made.queries.UseAgentApprovalRule(ctx, store.UseAgentApprovalRuleParams{
		Key: key, Policies: policiesThatCover[command.Policy], Now: made.now, MadeAfter: made.now.Add(-approvalRuleLasts),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("look for an approval rule: %w", err)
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
	c.add(store.CreateAgentEventsParams{Kind: kindState, Body: c.session.State, Tool: approval.Tool, Detail: fmt.Sprintf("always allowed from %s", rule.MadeBy), At: c.now})
	return approval, nil
}

func (s *Service) checkAlways(ctx context.Context, caller identity.Caller, approval store.AgentApproval, nodeIDs []string) error {
	command, err := commandOf(approval)
	if err != nil {
		return err
	}
	if !command.mayBeAlways() {
		return errNeverAlways
	}
	session, err := s.queries.GetAgentSession(ctx, approval.SessionID)
	if err != nil {
		return fmt.Errorf("read the session of an approval: %w", err)
	}
	if !slices.Contains(nodeIDs, session.NodeID) || command.Repository == "" && len(nodeIDs) > 1 {
		return errOtherPlaces
	}
	if err := s.checkGiver(ctx, caller, command, nodeIDs); err != nil {
		return err
	}
	trusted, err := s.trust.TrustedWith(ctx, nodelink.CapabilityAgent)
	if err != nil {
		return fmt.Errorf("list the computers that may run agents: %w", err)
	}
	for _, nodeID := range nodeIDs {
		if !slices.ContainsFunc(trusted, func(node core.TrustedNode) bool { return node.ID == nodeID }) {
			return errNotTrusted
		}
	}
	return nil
}

func (s *Service) checkGiver(ctx context.Context, caller identity.Caller, command *askedCommand, nodeIDs []string) error {
	refusal, err := s.givers.WhyNotGiver(ctx, caller)
	switch {
	case err != nil:
		return fmt.Errorf("find out who may allow a command always: %w", err)
	case refusal != "":
		return notGiverError(refusal)
	case slices.Contains(nodeIDs, caller.DeviceID):
		return notGiverError("a computer cannot allow this for itself, use another device")
	case caller.Login != command.Login:
		return notGiverError("only the person who gave the agent its task can allow this")
	}
	return nil
}

type notGiverError string

func (e notGiverError) Error() string {
	return string(e)
}

func (c *change) keepRules(ctx context.Context, asked store.AgentApproval, given answer) (*uuid.UUID, error) {
	command, err := commandOf(asked)
	if err != nil {
		return nil, err
	}
	if !command.mayBeAlways() {
		return nil, errNeverAlways
	}
	var ruleID *uuid.UUID
	for _, nodeID := range given.always {
		kept, err := c.keepRule(ctx, command, nodeID, given.by)
		if err != nil {
			return nil, err
		}
		if nodeID == c.session.NodeID {
			ruleID = &kept
		}
	}
	count, err := c.queries.CountAgentApprovalRules(ctx)
	if err != nil {
		return nil, fmt.Errorf("count approval rules: %w", err)
	}
	if count > approvalRulesAtMost {
		return nil, errManyRules
	}
	return ruleID, nil
}

func (c *change) keepRule(ctx context.Context, command *askedCommand, nodeID, madeBy string) (uuid.UUID, error) {
	key, err := command.keyOn(nodeID)
	if err != nil {
		return uuid.UUID{}, err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("create an id for an approval rule: %w", err)
	}
	kept, err := c.queries.KeepAgentApprovalRule(ctx, store.KeepAgentApprovalRuleParams{
		ID: id, Key: key, NodeID: nodeID, Line: command.Line, Repository: command.Repository, Main: command.mainOfRule(), Folder: command.Folder,
		Policy: command.Policy, MadeBy: madeBy, MadeAt: c.now,
	})
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("store an approval rule: %w", err)
	}
	return kept, nil
}

func (s *Service) TrustEnded(ctx context.Context, nodeID string, capability nodelink.Capability) {
	if capability != nodelink.CapabilityAgent {
		return
	}
	if err := s.queries.RemoveAgentApprovalRulesOfNode(ctx, nodeID); err != nil {
		s.logger.Error("remove the approval rules of a computer", "node", nodeID, "error", err)
	}
}

func (s *Service) forgetApprovalRules(ctx context.Context) error {
	if err := s.queries.ForgetAgentApprovalRules(ctx, s.now().Add(-approvalRuleLasts)); err != nil {
		return fmt.Errorf("remove old approval rules: %w", err)
	}
	return nil
}
