package agents

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	allowAction           = "agent.allow"
	denyAction            = "agent.deny"
	allowForSessionAction = "agent.allow_for_session"

	unansweredReason = "nobody answered in time"
	pendingLimit     = 20
	summaryLimit     = 64 << 10
	toolLimit        = 100
	stopArrival      = 5 * time.Second
)

var (
	errUnknownApproval = errors.New("the approval does not exist")
	errDecided         = errors.New("the request already has another answer")
	errNotRepeatable   = errors.New("only a yes to a command can count for the rest of the session")
	errTooLate         = errors.New("the request expired before this answer")
	errAskedAgain      = nodelink.Errorf(nodelink.CodeUnavailable, "the computer asked again")
	errTooMany         = nodelink.Errorf(nodelink.CodeUnavailable, "too many requests of this computer wait for an answer")
	errNotAsking       = errors.New("the computer is not connected, so it cannot receive the answer")
)

func (s *Service) await(ctx context.Context, nodeID string, asked nodelink.AgentApproval) (nodelink.AgentDecision, error) {
	approvalID, err := uuid.Parse(asked.ID)
	if err != nil {
		return nodelink.AgentDecision{}, nodelink.Errorf(nodelink.CodeInvalid, "the approval id is not valid")
	}
	waiter, err := s.waiters.join(waiting{nodeID: nodeID, approvalID: approvalID})
	if err != nil {
		return nodelink.AgentDecision{}, err
	}
	defer s.waiters.leave(waiter)

	approval, err := s.ask(ctx, nodeID, approvalID, asked)
	if err != nil {
		return nodelink.AgentDecision{}, err
	}
	deadline := time.NewTimer(approval.ExpiresAt.Sub(s.now()))
	defer deadline.Stop()
	for approval.Status == statusPending {
		select {
		case <-ctx.Done():
			return nodelink.AgentDecision{}, ctx.Err()
		case <-waiter.replaced:
			return nodelink.AgentDecision{}, errAskedAgain
		case <-waiter.woken:
			approval, err = s.queries.GetAgentApproval(ctx, approvalID)
		case <-deadline.C:
			approval, err = s.expire(ctx, approval)
		}
		if err != nil {
			return nodelink.AgentDecision{}, fmt.Errorf("wait for an answer: %w", err)
		}
	}
	if approval.Status == statusDenied && approval.DecidedBy == "" {
		select {
		case <-ctx.Done():
			return nodelink.AgentDecision{}, ctx.Err()
		case <-time.After(stopArrival):
		}
	}
	return s.decisionOf(ctx, approval)
}

func (s *Service) ask(ctx context.Context, nodeID string, approvalID uuid.UUID, asked nodelink.AgentApproval) (store.AgentApproval, error) {
	sessionID, err := uuid.Parse(asked.SessionID)
	if err != nil {
		return store.AgentApproval{}, nodelink.Errorf(nodelink.CodeInvalid, "the session id is not valid")
	}
	tool, summary := shorten.Line(asked.Tool, toolLimit), storable(asked.Summary)
	if tool == "" || len(summary) > summaryLimit {
		return store.AgentApproval{}, nodelink.Errorf(nodelink.CodeInvalid, "the request needs a tool and a summary of at most %d bytes", summaryLimit)
	}
	kind, questions, err := questionsOf(asked)
	if err != nil {
		return store.AgentApproval{}, err
	}
	helper, err := helperNameOf(asked.Helper)
	if err != nil {
		return store.AgentApproval{}, err
	}
	window := s.answerWindow(ctx)
	if asked.AnswerSeconds > 0 {
		window = min(window, time.Duration(min(asked.AnswerSeconds, int64(nodelink.LongestAnswer/time.Second)))*time.Second)
	} else {
		window = min(window, olderAnswerWindow)
	}
	var approval store.AgentApproval
	var rule *store.AgentApprovalRule
	_, err = s.change(ctx, sessionID, func(ctx context.Context, made *change) error {
		if made.session.NodeID != nodeID {
			return errUnknownSession
		}
		if made.session.Run != asked.Run || !isActive(made.session.State) {
			return nodelink.Errorf(nodelink.CodeForbidden, "the session is not running")
		}
		existing, err := made.queries.GetAgentApproval(ctx, approvalID)
		switch {
		case err == nil && existing.SessionID == sessionID:
			approval, err = s.passKept(ctx, made, existing, tool, summary)
			return err
		case err == nil:
			return nodelink.Errorf(nodelink.CodeForbidden, "the approval belongs to another session")
		case !errors.Is(err, pgx.ErrNoRows):
			return fmt.Errorf("read an agent approval: %w", err)
		}
		request := store.CreateAgentApprovalParams{
			ID: approvalID, Tool: tool, Summary: summary, Repeatable: asked.Repeatable, Kind: kind, Questions: questions, Helper: helper, Dangers: dangersIn(asked.Dangers),
		}
		if kind == kindPermission {
			command := commandAsked(made.session, asked.Command)
			if request.Command, err = command.encoded(); err != nil {
				return err
			}
			if rule, err = s.approvalRuleFor(ctx, made, command); err != nil {
				return err
			}
		}
		if rule != nil {
			approval, err = made.allowBy(ctx, *rule, request)
			return err
		}
		approval, err = made.ask(ctx, request, window)
		return err
	})
	if errors.Is(err, errUnknownSession) {
		return store.AgentApproval{}, nodelink.Errorf(nodelink.CodeNotFound, "the session does not exist")
	}
	if err == nil && rule != nil {
		s.record(ctx, allowByRuleAction, rule.ID.String()+" "+approvalID.String(), core.Succeeded)
	}
	return approval, err
}

func (c *change) ask(ctx context.Context, asked store.CreateAgentApprovalParams, window time.Duration) (store.AgentApproval, error) {
	approval, err := c.request(ctx, asked, window)
	if err != nil {
		return store.AgentApproval{}, err
	}
	c.note(stateWaiting, asked.Tool, "waiting for an answer")
	return approval, nil
}

func (c *change) request(ctx context.Context, asked store.CreateAgentApprovalParams, window time.Duration) (store.AgentApproval, error) {
	pending, err := c.queries.ListPendingAgentApprovals(ctx, c.session.ID)
	if err != nil {
		return store.AgentApproval{}, fmt.Errorf("list pending agent approvals: %w", err)
	}
	if len(pending) >= pendingLimit {
		return store.AgentApproval{}, nodelink.Errorf(nodelink.CodeForbidden, "%d requests already wait for an answer", pendingLimit)
	}
	asked.SessionID, asked.CreatedAt, asked.ExpiresAt = c.session.ID, c.now, c.now.Add(window)
	approval, err := c.queries.CreateAgentApproval(ctx, asked)
	if err != nil {
		return store.AgentApproval{}, fmt.Errorf("store an agent approval: %w", err)
	}
	c.approvals = append(c.approvals, approval)
	c.asked = &approval
	return approval, nil
}

func (s *Service) findApproval(ctx context.Context, approvalID uuid.UUID) (store.AgentApproval, error) {
	approval, err := s.queries.GetAgentApproval(ctx, approvalID)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.AgentApproval{}, errUnknownApproval
	}
	if err != nil {
		return store.AgentApproval{}, fmt.Errorf("read an agent approval: %w", err)
	}
	return approval, nil
}

func (s *Service) decide(ctx context.Context, caller identity.Caller, approvalID uuid.UUID, given answer) (store.AgentApproval, error) {
	approval, err := s.findApproval(ctx, approvalID)
	if err != nil {
		return store.AgentApproval{}, err
	}
	if err := s.checkApprover(ctx, caller, approval, given); err != nil {
		s.record(ctx, given.action(approval.Kind), approvalID.String(), core.Refused)
		return approval, err
	}
	ctx = context.WithoutCancel(ctx)
	given.deviceID, given.by, given.sender = caller.DeviceID, core.CallerName(ctx, s.devices, caller), caller
	given.isSigned = len(approval.Dangers) > 0 && given.allow
	given.forWorkers = approval.Worker != nil
	switch {
	case len(given.always) > 0:
		err = s.checkAlways(ctx, caller, approval, given.always)
	case given.forWorkers && given.allow:
		err = s.checkWorkerYes(ctx, caller, approval)
	}
	if err == nil {
		err = given.fits(approval)
	}
	if err == nil {
		err = s.handSignature(ctx, approval, given)
	}
	if err == nil {
		approval, err = s.answer(ctx, approval, given)
	}
	s.record(ctx, given.action(approval.Kind), approvalID.String(), outcomeOf(err))
	s.noteUse(ctx, approval.SessionID, err)
	return approval, err
}

func outcomeOf(err error) core.Outcome {
	switch {
	case err == nil:
		return core.Succeeded
	case errors.Is(err, errTooLate), errors.Is(err, errDecided), errors.Is(err, errNotAsking), errors.Is(err, errNotRepeatable),
		errors.Is(err, errNeedsAnswers), errors.Is(err, errWrongAnswers), errors.Is(err, errOnlyWords), errors.Is(err, errCutRequest),
		errors.Is(err, errNeverAlways), errors.Is(err, errOtherPlaces), errors.Is(err, errNotTrusted), errors.Is(err, errManyRules), errors.Is(err, errWorkerProject), errors.Is(err, errWorkerComputer), errors.As(err, new(notGiverError)), isRefusal(err):
		return core.Refused
	default:
		return core.Failed
	}
}

type answer struct {
	allow      bool
	keep       bool
	forSession bool
	forWorkers bool
	expired    bool
	reason     string
	signature  []byte
	isSigned   bool
	deviceID   string
	by         string
	sender     identity.Caller
	answers    []AgentAnswer
	always     []string
	ruleID     *uuid.UUID
}

func (a answer) action(kind string) string {
	switch {
	case !a.allow:
		return denyAction
	case a.isSigned:
		return allowDangerousAction
	case kind == kindQuestion:
		return answerAction
	case kind == kindPlan:
		return approvePlanAction
	case a.forSession:
		return allowForSessionAction
	case a.forWorkers:
		return allowWorkersAction
	case len(a.always) > 0:
		return allowAlwaysAction
	default:
		return allowAction
	}
}

func (a answer) status() string {
	switch {
	case a.expired:
		return statusExpired
	case a.allow:
		return statusAllowed
	default:
		return statusDenied
	}
}

func (a answer) detail() string {
	if a.forSession {
		return fmt.Sprintf("allowed from %s, and the same command for the rest of the session", a.by)
	}
	if len(a.always) > 0 {
		return fmt.Sprintf("allowed from %s, and the same command always from now on", a.by)
	}
	if a.isSigned {
		return fmt.Sprintf("allowed from %s with a fingerprint", a.by)
	}
	if a.allow {
		return fmt.Sprintf("allowed from %s", a.by)
	}
	return quoting(fmt.Sprintf("denied from %s", a.by), a.reason)
}

func (s *Service) isHeard(session store.AgentSession, asked store.AgentApproval) bool {
	return asked.Worker != nil || s.waiters.present(waiting{nodeID: session.NodeID, approvalID: asked.ID})
}

func (s *Service) answer(ctx context.Context, asked store.AgentApproval, given answer) (store.AgentApproval, error) {
	if err := given.fits(asked); err != nil {
		return asked, err
	}
	var refusal error
	approval := asked
	_, err := s.change(ctx, asked.SessionID, func(ctx context.Context, made *change) error {
		current, err := made.queries.GetAgentApproval(ctx, asked.ID)
		if err != nil {
			return fmt.Errorf("read an agent approval: %w", err)
		}
		approval = current
		isHeard := s.isHeard(made.session, current)
		isRepeated, err := given.repeats(current)
		if err != nil {
			return err
		}
		kept, err := keptIn(current)
		if err != nil {
			return err
		}
		switch {
		case isRepeated:
			return nil
		case current.Status == statusExpired:
			refusal = errTooLate
			return nil
		case current.Status != statusPending:
			refusal = errDecided
			return nil
		case !made.now.Before(current.ExpiresAt):
			refusal = errTooLate
			approval, err = made.expire(ctx, current)
			return err
		case kept != nil && !kept.isOverruledBy(given, current.Kind):
			if !kept.isRepeatedBy(given) {
				refusal = errDecided
			}
			return nil
		case given.allow && !isHeard && (!given.keep || len(given.always) > 0 || given.isSigned):
			refusal = errNotAsking
			return nil
		}
		if err := s.attach(ctx, made.queries, asked.SessionID, attachmentsIn(given.answers)); err != nil {
			return err
		}
		if given.keep && !isHeard {
			approval, err = made.keep(ctx, current.ID, given)
			return err
		}
		approval, err = made.decide(ctx, current, given)
		return err
	})
	return approval, errors.Join(err, refusal)
}

func (c *change) decide(ctx context.Context, asked store.AgentApproval, given answer) (store.AgentApproval, error) {
	if len(given.always) > 0 {
		var err error
		if given.ruleID, err = c.keepRules(ctx, asked, given); err != nil {
			return store.AgentApproval{}, err
		}
	}
	if given.allow && asked.Worker != nil {
		var err error
		if given.ruleID, err = c.keepWorkerRule(ctx, asked, given.by); err != nil {
			return store.AgentApproval{}, err
		}
	}
	settled, err := c.settle(ctx, asked.ID, given)
	if err != nil || asked.Worker != nil {
		return settled, err
	}
	if given.allow && asked.Kind == kindPlan {
		c.session.Plan = planApproved
	}
	return settled, c.proceed(ctx, settled, given.detailOf(asked.Kind))
}

func (s *Service) answerWindow(ctx context.Context) time.Duration {
	settings, err := s.settings.Current(ctx)
	if err != nil {
		s.logger.Error("read how long agents wait for an answer", "error", err)
	}
	return min(cmp.Or(settings.AgentAnswer, defaultAnswerWindow), s.longestAnswer)
}

func (c *change) proceed(ctx context.Context, settled store.AgentApproval, detail string) error {
	if c.session.State != stateWaiting {
		return nil
	}
	pending, err := c.queries.ListPendingAgentApprovals(ctx, c.session.ID)
	if err != nil {
		return fmt.Errorf("list pending agent approvals: %w", err)
	}
	state := stateWorking
	switch {
	case slices.ContainsFunc(pending, func(approval store.AgentApproval) bool { return approval.Worker == nil }):
		state = stateWaiting
	case c.session.AgentIdle:
		state = stateIdle
	}
	asked, err := c.told(settled)
	if err != nil {
		return err
	}
	given, err := read[AgentAnswer](settled.Answers)
	if err != nil {
		return err
	}
	c.session.State = state
	c.add(store.CreateAgentEventsParams{Kind: kindState, Body: state, Tool: settled.Tool, Detail: detail, At: c.now, Asked: asked, Attachments: attachmentsIn(given)})
	return nil
}

func (c *change) expire(ctx context.Context, approval store.AgentApproval) (store.AgentApproval, error) {
	reason := unansweredReason
	if approval.KeptAnswer != nil {
		reason = cameTooLate
	}
	expired, err := c.settle(ctx, approval.ID, answer{expired: true, reason: reason})
	if err != nil || approval.Worker != nil {
		return expired, err
	}
	waited := c.session.State == stateWaiting
	if err := c.proceed(ctx, expired, reason); err != nil {
		return store.AgentApproval{}, err
	}
	if waited && c.session.State == stateIdle {
		c.session.Unanswered, c.session.QueueHeld = approval.Tool, heldUnanswered
	}
	return expired, nil
}

func (s *Service) expire(ctx context.Context, asked store.AgentApproval) (store.AgentApproval, error) {
	approval := asked
	_, err := s.change(ctx, asked.SessionID, func(ctx context.Context, made *change) error {
		current, err := made.queries.GetAgentApproval(ctx, asked.ID)
		if err != nil {
			return fmt.Errorf("read an agent approval: %w", err)
		}
		approval = current
		if current.Status != statusPending {
			return nil
		}
		approval, err = made.expire(ctx, current)
		return err
	})
	return approval, err
}

func (s *Service) expireOverdue(ctx context.Context) error {
	overdue, err := s.queries.ListOverdueAgentApprovals(ctx, s.now())
	if err != nil {
		return fmt.Errorf("list overdue agent approvals: %w", err)
	}
	var failures []error
	for _, approval := range overdue {
		if _, err := s.expire(ctx, approval); err != nil {
			failures = append(failures, fmt.Errorf("expire approval %s: %w", approval.ID, err))
		}
	}
	return errors.Join(failures...)
}
