package agents

import (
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
)

const (
	heldStopped    = stateStopped
	heldFailed     = stateFailed
	heldUnanswered = "unanswered"
	heldLimit      = "limit"
	heldRefused    = "refused"
	heldOld        = "old"
	heldEditing    = "editing"
	heldOutdated   = "outdated"

	editingFor = 2 * time.Minute
)

var (
	errNoQueue   = errors.New(core.TooOld(core.ThisComputer, "keep a message until the turn has ended"))
	errEdited    = errors.New("this message was changed somewhere else in the meantime")
	errNotQueued = errors.New("this message no longer waits for the end of the turn")
)

func firstForNow(waiting []store.AgentMessage) (store.AgentMessage, bool) {
	index := slices.IndexFunc(waiting, func(message store.AgentMessage) bool { return !message.AfterTurn })
	if index < 0 {
		return store.AgentMessage{}, false
	}
	return waiting[index], true
}

func firstQueued(waiting []store.AgentMessage) (store.AgentMessage, bool) {
	index := slices.IndexFunc(waiting, func(message store.AgentMessage) bool { return message.AfterTurn })
	if index < 0 {
		return store.AgentMessage{}, false
	}
	return waiting[index], true
}

func (s *Service) knowsQueue(nodeID string) bool {
	knows, isTold := s.queues.Load(nodeID)
	return !isTold || knows == true
}

func isTurnOver(session store.AgentSession) bool {
	return isResting(session.State) && session.Continues == ""
}

func (s *Service) queueHeld(session store.AgentSession, waiting []store.AgentMessage) string {
	first, isQueued := firstQueued(waiting)
	switch {
	case !isQueued:
		return ""
	case !s.knowsQueue(session.NodeID):
		return heldOutdated
	case !isTurnOver(session):
		return ""
	case session.QueueHeld != "":
		return session.QueueHeld
	case !isActive(session.State):
		return session.State
	case s.now().Sub(first.CreatedAt) >= messageKeptFor:
		return heldOld
	case first.EditedUntil != nil && s.now().Before(*first.EditedUntil):
		return heldEditing
	default:
		return ""
	}
}

func (s *Service) deliverQueued(ctx context.Context, session store.AgentSession, waiting []store.AgentMessage, asked expected) (delivery, error) {
	message, isQueued := firstQueued(waiting)
	if !isQueued || !isTurnOver(session) || s.queueHeld(session, waiting) != "" {
		return nothingLeft, nil
	}
	if !s.isAllowed(message) {
		return mayGoOn, s.giveUp(ctx, session, message, notAllowedReason)
	}
	if !s.isLinked(session.NodeID) || !s.hasCompared(session.NodeID) {
		return nothingLeft, nil
	}
	next := requestOf(message)
	next.renews = message.ID == asked.message
	refusal := s.pass(ctx, session, next)
	switch {
	case refusal == nil:
		return turnBegun, s.settle(ctx, message)
	case isAway(refusal), mayWorkLater(refusal), errors.Is(refusal, errNoQueue):
		return nothingLeft, nil
	case message.ID == asked.message:
		return nothingLeft, errors.Join(refusal, s.forgetNew(ctx, asked))
	default:
		return nothingLeft, s.holdRefused(ctx, session, refusal)
	}
}

func (s *Service) holdRefused(ctx context.Context, session store.AgentSession, refusal error) error {
	_, err := s.change(ctx, session.ID, func(_ context.Context, made *change) error {
		made.session.QueueHeld = heldRefused
		made.add(store.CreateAgentEventsParams{Kind: kindError, Body: fmt.Sprintf("The next message waits, because %s", explain(refusal)), At: made.now})
		return nil
	})
	if err != nil {
		return fmt.Errorf("hold the messages of a session: %w", err)
	}
	s.pushUndelivered(ctx, session)
	return nil
}

func (s *Service) stopQueue(ctx context.Context, made *change, isOver bool) error {
	waiting, err := made.queries.ListWaitingAgentMessages(ctx, made.session.ID)
	switch {
	case err != nil:
		return fmt.Errorf("list waiting agent messages: %w", err)
	case !s.goesOn(made.session, waiting):
	case isOver:
		return errOtherTurn
	default:
		made.session.QueueHeld = heldStopped
	}
	return nil
}

func (c *change) holdQueue(event nodelink.AgentEvent) {
	switch {
	case event.State == stateWorking:
		c.session.QueueHeld = ""
	case event.State != stateIdle:
	case event.WaitsUntil != nil:
		c.session.QueueHeld = heldLimit
	case event.Interrupted:
		c.session.QueueHeld = heldStopped
	case event.Tool != "":
		c.session.QueueHeld = heldUnanswered
	}
}

func (c *change) noteArrival(ctx context.Context, messageID uuid.UUID) error {
	arrived, err := c.queries.NoteArrivedAgentMessage(ctx, store.NoteArrivedAgentMessageParams{ID: messageID, SessionID: c.session.ID})
	if err != nil {
		return fmt.Errorf("note that a queued agent message arrived: %w", err)
	}
	c.arrived = c.arrived || arrived > 0
	return nil
}

func (s *Service) goesOn(session store.AgentSession, waiting []store.AgentMessage) bool {
	_, isQueued := firstQueued(waiting)
	return isQueued && isTurnOver(session) && s.queueHeld(session, waiting) == ""
}

func (s *Service) finishQuietly(ctx context.Context, made *change) error {
	isFinished := made.outcome.text == finishedOutcome
	if isFinished || !isResting(made.session.State) {
		s.withheld.Delete(made.session.ID)
	}
	if !isFinished || !s.isLinked(made.session.NodeID) {
		return nil
	}
	waiting, err := made.queries.ListWaitingAgentMessages(ctx, made.session.ID)
	if err != nil {
		return fmt.Errorf("list waiting agent messages: %w", err)
	}
	if s.goesOn(made.session, waiting) {
		made.outcome = outcome{}
		s.withheld.Store(made.session.ID, made.session.NodeID)
	}
	return nil
}

func (s *Service) tellWithheld(ctx context.Context, nodeID string) error {
	if s.isLinked(nodeID) {
		return nil
	}
	var failures []error
	s.withheld.Range(func(key, on any) bool {
		sessionID, isID := key.(uuid.UUID)
		if !isID || on != nodeID {
			return true
		}
		if err := s.tellFinished(ctx, sessionID); err != nil && !errors.Is(err, errUnknownSession) {
			failures = append(failures, fmt.Errorf("tell that session %s finished: %w", sessionID, err))
			return true
		}
		s.withheld.Delete(sessionID)
		s.announceMessages(sessionID)
		return true
	})
	return errors.Join(failures...)
}

func (s *Service) tellFinished(ctx context.Context, sessionID uuid.UUID) error {
	session, err := s.find(ctx, sessionID)
	if err != nil {
		return err
	}
	waiting, err := s.queries.ListWaitingAgentMessages(ctx, sessionID)
	if err != nil {
		return fmt.Errorf("list waiting agent messages: %w", err)
	}
	if s.goesOn(session, waiting) {
		s.pushOutcome(ctx, session, outcome{text: finishedOutcome, then: waitsForComputer})
	}
	return nil
}

func (s *Service) sendNow(ctx context.Context, sessionID, messageID uuid.UUID) (bool, error) {
	release, err := s.locks.acquire(ctx, sessionID)
	if err != nil {
		return false, err
	}
	defer release()
	ctx = context.WithoutCancel(ctx)
	message, err := s.findWaiting(ctx, sessionID, messageID)
	switch {
	case err != nil:
		return false, err
	case !message.AfterTurn:
		return false, errNotQueued
	}
	message, err = s.queries.SendAgentMessageNow(ctx, store.SendAgentMessageNowParams{ID: messageID, Now: s.now()})
	if err != nil {
		return false, fmt.Errorf("send a queued agent message now: %w", err)
	}
	defer s.announceMessages(sessionID)
	if _, err := s.deliverWaiting(ctx, sessionID, expected{message: messageID}); err != nil {
		return false, errors.Join(err, s.queries.QueueAgentMessage(ctx, messageID))
	}
	return s.isWaiting(ctx, message)
}

type edit struct {
	revision    int64
	text        *string
	attachments []uuid.UUID
	isEditing   bool
}

func (s *Service) editMessage(ctx context.Context, caller identity.Caller, sessionID, messageID uuid.UUID, wanted edit) (store.AgentMessage, error) {
	release, err := s.locks.acquire(ctx, sessionID)
	if err != nil {
		return store.AgentMessage{}, err
	}
	defer release()
	ctx = context.WithoutCancel(ctx)
	message, err := s.findWaiting(ctx, sessionID, messageID)
	switch {
	case err != nil:
		return message, err
	case !message.AfterTurn:
		return message, errNotQueued
	case message.Revision != wanted.revision:
		return message, errEdited
	}
	defer s.expectDeliveries()
	if wanted.text == nil {
		return s.holdMessage(ctx, message, wanted.isEditing)
	}
	session, err := s.find(ctx, sessionID)
	if err == nil {
		err = s.mayWrite(ctx, caller, session)
	}
	if err != nil {
		return message, err
	}
	err = pgx.BeginFunc(ctx, s.database, func(tx pgx.Tx) error {
		queries := s.queries.WithTx(tx)
		if err := s.attach(ctx, queries, sessionID, wanted.attachments); err != nil {
			return err
		}
		message, err = queries.EditAgentMessage(ctx, store.EditAgentMessageParams{
			ID: messageID, Body: *wanted.text, Attachments: append([]uuid.UUID{}, wanted.attachments...),
		})
		if err != nil {
			return fmt.Errorf("change a queued agent message: %w", err)
		}
		return nil
	})
	if err != nil {
		return message, err
	}
	s.announceMessages(sessionID)
	return message, nil
}

func (s *Service) holdMessage(ctx context.Context, message store.AgentMessage, isEditing bool) (store.AgentMessage, error) {
	wasHeld := message.EditedUntil != nil && s.now().Before(*message.EditedUntil)
	var until *time.Time
	if isEditing {
		end := s.now().Add(editingFor)
		until = &end
	}
	held, err := s.queries.HoldAgentMessage(ctx, store.HoldAgentMessageParams{ID: message.ID, EditedUntil: until})
	if err != nil {
		return message, fmt.Errorf("hold a queued agent message: %w", err)
	}
	if wasHeld != isEditing {
		s.announceMessages(message.SessionID)
	}
	return held, nil
}
