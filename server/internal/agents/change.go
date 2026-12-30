package agents

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/poke"
)

const sessionEnded = "the session ended before an answer reached it"

var errUnknownSession = errors.New("the agent session does not exist")

type change struct {
	queries   *store.Queries
	session   store.AgentSession
	now       time.Time
	entries   []store.CreateAgentEventsParams
	places    []place
	approvals []store.AgentApproval
	asked     *store.AgentApproval
	reminded  *store.AgentApproval
	outcome   outcome
	mayGoOn   bool
	limited   bool
	touched   bool
	onlyRoom  bool
	arrived   bool
	scheduled bool
	byManager bool
	paused    bool
	prompted  bool
	noted     bool
	left      bool
	helpers   helperWork

	maySuggest  bool
	byAllowance bool
	isQuietStop bool

	overloads       bool
	settledOverload bool
}

func (s *Service) locked(ctx context.Context, sessionID uuid.UUID, work func(ctx context.Context, queries *store.Queries, session store.AgentSession) error) error {
	ctx, cancel := context.WithTimeout(ctx, finishTimeout)
	defer cancel()
	return pgx.BeginFunc(ctx, s.database, func(tx pgx.Tx) error {
		queries := s.queries.WithTx(tx)
		session, err := lockSession(ctx, queries, sessionID)
		if err != nil {
			return err
		}
		return work(ctx, queries, session)
	})
}

func lockSession(ctx context.Context, queries *store.Queries, sessionID uuid.UUID) (store.AgentSession, error) {
	session, err := queries.LockAgentSession(ctx, sessionID)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.AgentSession{}, errUnknownSession
	}
	if err != nil {
		return store.AgentSession{}, fmt.Errorf("lock an agent session: %w", err)
	}
	return session, nil
}

func (s *Service) change(ctx context.Context, sessionID uuid.UUID, apply func(ctx context.Context, made *change) error) (store.AgentSession, error) {
	made := &change{now: s.now()}
	err := s.locked(ctx, sessionID, func(ctx context.Context, queries *store.Queries, session store.AgentSession) error {
		made.queries, made.session = queries, session
		if err := apply(ctx, made); err != nil {
			return err
		}
		return made.save(ctx, session)
	})
	if err != nil {
		return store.AgentSession{}, err
	}
	s.announce(ctx, made)
	return made.session, nil
}

func (c *change) save(ctx context.Context, before store.AgentSession) error {
	if err := c.saveHelpers(ctx); err != nil {
		return err
	}
	if len(c.entries) > 0 {
		if _, err := c.queries.CreateAgentEvents(ctx, c.entries); err != nil {
			return fmt.Errorf("store agent events: %w", err)
		}
	}
	if reflect.DeepEqual(c.session, before) {
		return nil
	}
	fillsRoom := c.session.RoomUsed != before.RoomUsed || c.session.RoomSize != before.RoomSize
	isNews := c.session.State != before.State || c.session.Failure != before.Failure || c.session.Unanswered != before.Unanswered ||
		before.QuietSince != nil || c.session.Continues != before.Continues || !sameMoment(c.session.ContinueAt, before.ContinueAt) || c.session.Background != before.Background ||
		settingsOf(c.session) != settingsOf(before) ||
		c.session.WorktreeDirectory != before.WorktreeDirectory || c.session.RunningModel != before.RunningModel || c.session.RunningEffort != before.RunningEffort ||
		!bytes.Equal(c.session.Tasks, before.Tasks) || !bytes.Equal(c.session.Goal, before.Goal) || c.session.QueueHeld != before.QueueHeld ||
		c.session.Helpers != before.Helpers || c.session.SuggestedMessage != before.SuggestedMessage || c.session.SuggestedTitle != before.SuggestedTitle || !sameMoment(c.session.WithoutChecksSince, before.WithoutChecksSince) ||
		!bytes.Equal(c.session.Loops, before.Loops) || !slices.Equal(c.session.Rewound, before.Rewound) ||
		c.session.IsOverloaded != before.IsOverloaded || c.session.SwitchedFrom != before.SwitchedFrom
	c.touched, c.onlyRoom = isNews || fillsRoom, fillsRoom && !isNews
	if err := c.endScheduled(ctx, before); err != nil {
		return err
	}
	if err := c.noteForManager(ctx); err != nil {
		return err
	}
	saved, err := c.queries.SaveAgentSession(ctx, store.SaveAgentSessionParams{
		ID:           c.session.ID,
		State:        c.session.State,
		Failure:      c.session.Failure,
		ResumeToken:  c.session.ResumeToken,
		Run:          c.session.Run,
		NodeInstance: c.session.NodeInstance,
		NodeEvent:    c.session.NodeEvent,
		LastSequence: c.session.LastSequence,
		UpdatedAt:    c.now,
		EndedAt:      c.session.EndedAt,
		AgentIdle:    c.session.AgentIdle,
		Unanswered:   c.session.Unanswered,
		LastTool:     c.session.LastTool,
		ToldQuiet:    c.session.ToldQuiet,
		ToldAway:     c.session.ToldAway,
		Continues:    c.session.Continues,
		ContinueAt:   c.session.ContinueAt,
		ContinueTold: c.session.ContinueTold,
		Background:   c.session.Background,

		Model:             c.session.Model,
		Effort:            c.session.Effort,
		ApprovalPolicy:    c.session.ApprovalPolicy,
		RunningPolicy:     c.session.RunningPolicy,
		WithoutAuto:       c.session.WithoutAuto,
		SettingsEvent:     c.session.SettingsEvent,
		RoomUsed:          c.session.RoomUsed,
		RoomSize:          c.session.RoomSize,
		Plan:              c.session.Plan,
		WorktreeDirectory: c.session.WorktreeDirectory,
		WorktreeBranch:    c.session.WorktreeBranch,
		RunningModel:      c.session.RunningModel,
		RunningEffort:     c.session.RunningEffort,
		QueueHeld:         c.session.QueueHeld,
		Tasks:             c.session.Tasks,
		Goal:              c.session.Goal,
		Helpers:           c.session.Helpers,
		HelpersRevision:   c.session.HelpersRevision,
		Directory:         c.session.Directory,
		SuggestedMessage:  c.session.SuggestedMessage,
		SuggestedTitle:    c.session.SuggestedTitle,
		Loops:             c.session.Loops,
		StoppedLoops:      c.session.StoppedLoops,
		Rewound:           c.session.Rewound,

		WithoutChecksSince: c.session.WithoutChecksSince,
		ChecksEvent:        c.session.ChecksEvent,

		IsOverloaded:    c.session.IsOverloaded,
		OverloadedModel: c.session.OverloadedModel,
		SwitchedFrom:    c.session.SwitchedFrom,
	})
	if err != nil {
		return fmt.Errorf("save an agent session: %w", err)
	}
	c.session = saved
	return nil
}

func sameMoment(left, right *time.Time) bool {
	return left == right || left != nil && right != nil && left.Equal(*right)
}

func (c *change) add(entry store.CreateAgentEventsParams) {
	c.session.LastSequence++
	entry.SessionID = c.session.ID
	entry.Sequence = c.session.LastSequence
	entry.Attachments = append([]uuid.UUID{}, entry.Attachments...)
	c.entries = append(c.entries, entry)
}

func (c *change) note(state, tool, detail string) {
	c.session.State = state
	c.record(state, tool, detail)
}

func (c *change) record(state, tool, detail string) {
	c.add(store.CreateAgentEventsParams{Kind: kindState, Body: state, Tool: tool, Detail: detail, At: c.now})
}

func (c *change) beginTurn() error {
	c.session.LastTool, c.session.SuggestedMessage = "", ""
	c.session.ToldQuiet, c.session.ToldAway = false, false
	c.leaveDoneTasks()
	return c.goesOnWithGoal()
}

func (c *change) end(ctx context.Context, state, detail string) error {
	if err := c.closeApprovals(ctx, sessionEnded); err != nil {
		return err
	}
	if state == stateStopped {
		if err := c.closeWorkerAsks(ctx, sessionEnded); err != nil {
			return err
		}
	}
	if err := c.loseHelpers(ctx, detail); err != nil {
		return err
	}
	c.loseWithoutChecks()
	c.note(state, "", detail)
	c.session.EndedAt = &c.now
	c.session.Failure, c.session.Unanswered, c.session.Background, c.session.SuggestedMessage = "", "", 0, ""
	c.session.QueueHeld = state
	c.goOnNever()
	c.forgetOverload()
	c.outcome = outcome{text: stoppedOutcome}
	if state == stateFailed {
		c.session.Failure = detail
		c.outcome.text = failedOutcome
	}
	return c.endWithLoops(state)
}

func (c *change) closeApprovals(ctx context.Context, reason string) error {
	return c.closePending(ctx, reason, func(approval store.AgentApproval) bool { return approval.Worker == nil })
}

func (c *change) closeWorkerAsks(ctx context.Context, reason string) error {
	return c.closePending(ctx, reason, func(approval store.AgentApproval) bool { return approval.Worker != nil })
}

func (c *change) closePending(ctx context.Context, reason string, isMeant func(store.AgentApproval) bool) error {
	pending, err := c.queries.ListPendingAgentApprovals(ctx, c.session.ID)
	if err != nil {
		return fmt.Errorf("list pending agent approvals: %w", err)
	}
	for _, approval := range pending {
		if !isMeant(approval) {
			continue
		}
		if _, err := c.settle(ctx, approval.ID, answer{reason: reason}); err != nil {
			return err
		}
	}
	return nil
}

func (c *change) settle(ctx context.Context, approvalID uuid.UUID, given answer) (store.AgentApproval, error) {
	answers, err := given.encoded()
	if err != nil {
		return store.AgentApproval{}, err
	}
	approval, err := c.queries.DecideAgentApproval(ctx, store.DecideAgentApprovalParams{
		ID:         approvalID,
		Status:     given.status(),
		Reason:     given.reason,
		DecidedBy:  given.deviceID,
		ForSession: given.forSession,
		DecidedAt:  &c.now,
		Answers:    answers,
		RuleID:     given.ruleID,
	})
	if err != nil {
		return store.AgentApproval{}, fmt.Errorf("decide an agent approval: %w", err)
	}
	c.approvals = append(c.approvals, approval)
	return approval, nil
}

func (c *change) numbers() *events.AgentSessionNumbers {
	if !c.onlyRoom || c.arrived || c.left {
		return nil
	}
	room := events.AgentSessionRoom{Used: c.session.RoomUsed, Size: c.session.RoomSize}
	return &events.AgentSessionNumbers{LastSequence: c.session.LastSequence, UpdatedAt: &c.session.UpdatedAt, Room: &room}
}

func (s *Service) announce(ctx context.Context, made *change) {
	s.live.stored(made.session, made.places)
	s.wakeAfter(made)
	s.announceCrew(made)
	s.publish(made)
	for _, approval := range made.approvals {
		s.announceApproval(ctx, made, approval)
	}
	if made.asked != nil {
		s.pushRequest(ctx, made.session, *made.asked)
	}
	if made.reminded != nil {
		s.pushReminder(ctx, made.session, *made.reminded)
	}
	if made.limited && isHeld(made.session, made.now) {
		s.expectDeliveries()
		if !s.mayHandOver(ctx, made.session) && s.limitPushes.isNews(made.session, *made.session.ContinueAt) {
			made.outcome = limitOutcome(*made.session.ContinueAt, made.now)
		}
	}
	if made.prompted {
		s.finishes.forget(made.session.ID)
	}
	if isAsked := s.announceOverload(ctx, made); made.outcome.text != "" && !isAsked {
		s.pushOutcome(ctx, made.session, made.outcome)
	}
}

func (s *Service) wakeAfter(made *change) {
	if made.touched && made.session.State == stateIdle {
		s.expectDeliveries()
	}
	if made.touched && isTurnOver(made.session) {
		poke.Send(s.promptsMoved)
	}
	if made.touched && made.session.ChainID != nil {
		poke.Send(s.projectsMoved)
	}
	if made.touched || made.asked != nil || len(made.approvals) > 0 {
		poke.Send(s.workMoved)
	}
}

func (s *Service) publish(made *change) {
	sessionID := made.session.ID.String()
	if made.touched || made.arrived || made.left {
		s.events.Publish(events.AgentSessionUpdated, events.AgentSessionData{SessionID: sessionID, Numbers: made.numbers()})
	}
	if made.left {
		s.events.Publish(events.AgentArtifactsUpdated, events.AgentArtifactsData{SessionID: sessionID})
	}
	if made.touched && !made.onlyRoom && made.session.OpinionOf != nil {
		s.announceJudged(made.session)
	}
	if len(made.entries) > 0 {
		s.events.Publish(events.AgentEventCreated, events.AgentEventData{SessionID: sessionID, Sequence: made.session.LastSequence})
	}
	if made.helpers.isNews {
		s.events.Publish(events.AgentHelperUpdated, events.AgentHelperData{SessionID: sessionID, Revision: made.session.HelpersRevision})
	}
}

func (s *Service) announceApproval(ctx context.Context, made *change, approval store.AgentApproval) {
	isSettled, wasAnswered := approval.Status != statusPending, approval.KeptAnswer != nil
	s.events.Publish(events.AgentApprovalUpdated, events.AgentApprovalData{ApprovalID: approval.ID.String(), SessionID: made.session.ID.String()})
	s.waiters.wake(waiting{nodeID: made.session.NodeID, approvalID: approval.ID})
	if isSettled || wasAnswered {
		s.push.Withdraw(approvalKey(approval))
	}
	if isSettled && approval.Worker != nil {
		s.expectDeliveries()
	}
	if isSettled && wasAnswered && made.session.State != stateStopped {
		s.pushDropped(ctx, made.session, approval)
	}
}
