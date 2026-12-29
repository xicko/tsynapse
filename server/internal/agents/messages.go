package agents

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"golang.org/x/sync/errgroup"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/poke"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	messageWaiting   = "waiting"
	messageDelivered = "delivered"
	messageDropped   = "dropped"

	waitingMessages  = 20
	messageKeptFor   = 24 * time.Hour
	deliveryInterval = time.Minute
	deliveriesAtOnce = 8

	tooOldReason     = "the computer was offline for 24 hours"
	notAllowedReason = "its sender may no longer use this hub"
)

var (
	errReused         = errors.New("this Idempotency-Key belongs to another request")
	errDropped        = errors.New("this message was taken back or never delivered")
	errFull           = fmt.Errorf("%d messages already wait for this agent", waitingMessages)
	errUnknownMessage = errors.New("no such message waits")
)

func (s *Service) say(ctx context.Context, caller identity.Caller, sessionID uuid.UUID, asked request, key string) (bool, error) {
	release, err := s.locks.acquire(ctx, sessionID)
	if err != nil {
		return false, err
	}
	defer release()
	ctx = context.WithoutCancel(ctx)
	session, err := s.find(ctx, sessionID)
	if err != nil {
		return false, err
	}
	if err := s.mayWrite(ctx, caller, session); err != nil {
		return false, err
	}
	message, err := s.keepMessage(ctx, caller, session, asked, key)
	if err != nil || message.Status == messageDelivered {
		return false, err
	}
	if _, err := s.deliverWaiting(ctx, sessionID, expected{message: message.ID, isNew: true}); err != nil {
		return false, err
	}
	return s.isWaiting(ctx, message)
}

func (s *Service) isWaiting(ctx context.Context, message store.AgentMessage) (bool, error) {
	now, err := s.queries.GetRepeatedAgentMessage(ctx, store.GetRepeatedAgentMessageParams{CreatedBy: message.CreatedBy, RequestKey: message.RequestKey})
	switch {
	case err != nil:
		return false, fmt.Errorf("read an agent message: %w", err)
	case now.Status == messageDropped:
		return false, errDropped
	case now.Status == messageWaiting:
		s.announceMessages(now.SessionID)
		return true, nil
	default:
		return false, nil
	}
}

func (s *Service) keepMessage(ctx context.Context, caller identity.Caller, session store.AgentSession, asked request, key string) (store.AgentMessage, error) {
	digest := asked.digest()
	earlier, err := s.queries.GetRepeatedAgentMessage(ctx, store.GetRepeatedAgentMessageParams{CreatedBy: caller.DeviceID, RequestKey: key})
	switch {
	case err == nil:
		return earlier, sameMessage(earlier, session.ID, digest)
	case !errors.Is(err, pgx.ErrNoRows):
		return store.AgentMessage{}, fmt.Errorf("look for an earlier agent message: %w", err)
	}
	if !isActive(session.State) && session.ResumeToken == "" {
		return store.AgentMessage{}, errCannotContinue
	}
	waiting, err := s.queries.ListWaitingAgentMessages(ctx, session.ID)
	if err != nil {
		return store.AgentMessage{}, fmt.Errorf("list waiting agent messages: %w", err)
	}
	if asked.afterTurn && !s.knowsQueue(session.NodeID) {
		return store.AgentMessage{}, errNoQueue
	}
	if len(waiting) >= waitingMessages {
		return store.AgentMessage{}, errFull
	}
	id, err := asked.id()
	if err != nil {
		return store.AgentMessage{}, err
	}
	return s.storeMessage(ctx, asked, store.KeepAgentMessageParams{
		ID:          id,
		SessionID:   session.ID,
		RequestKey:  key,
		Body:        asked.text,
		Digest:      digest,
		CreatedBy:   caller.DeviceID,
		Login:       caller.Login,
		Tags:        append([]string{}, caller.Tags...),
		CreatedAt:   s.now(),
		Attachments: append([]uuid.UUID{}, asked.attachments...),
		AfterTurn:   asked.afterTurn,
	})
}

func (r request) id() (uuid.UUID, error) {
	if r.runID != nil {
		return *r.runID, nil
	}
	id, err := uuid.NewV7()
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("name an agent message: %w", err)
	}
	return id, nil
}

func (s *Service) storeMessage(ctx context.Context, asked request, wanted store.KeepAgentMessageParams) (store.AgentMessage, error) {
	var message store.AgentMessage
	err := pgx.BeginFunc(ctx, s.database, func(tx pgx.Tx) error {
		queries := s.queries.WithTx(tx)
		if err := s.attach(ctx, queries, wanted.SessionID, wanted.Attachments); err != nil {
			return err
		}
		kept, err := queries.KeepAgentMessage(ctx, wanted)
		if errors.Is(err, pgx.ErrNoRows) {
			return errReused
		}
		if err != nil {
			return fmt.Errorf("keep an agent message: %w", err)
		}
		if err := queries.TakeAgentSessionFromArchive(ctx, wanted.SessionID); err != nil {
			return fmt.Errorf("take an agent session from the archive: %w", err)
		}
		message = kept
		if err := asked.settleTodo(ctx, queries, kept.ID, s.now()); err != nil {
			return err
		}
		return s.noteScheduled(ctx, queries, asked.runID, wanted.SessionID, resultWaiting)
	})
	return message, err
}

func sameMessage(earlier store.AgentMessage, sessionID uuid.UUID, digest []byte) error {
	switch {
	case earlier.SessionID != sessionID, !bytes.Equal(earlier.Digest, digest):
		return errReused
	case earlier.Status == messageDropped:
		return errDropped
	default:
		return nil
	}
}

type expected struct {
	message uuid.UUID
	isNew   bool
}

type delivery int

const (
	nothingLeft delivery = iota
	turnBegun
	mayGoOn
)

func (s *Service) deliverWaiting(running context.Context, sessionID uuid.UUID, asked expected) (delivered bool, err error) {
	for running.Err() == nil {
		done, err := s.deliverNext(context.WithoutCancel(running), sessionID, asked)
		delivered = delivered || done != nothingLeft
		if err != nil || done != mayGoOn {
			return delivered, err
		}
	}
	return delivered, running.Err()
}

func (s *Service) deliverNext(ctx context.Context, sessionID uuid.UUID, asked expected) (delivery, error) {
	session, err := s.find(ctx, sessionID)
	if err != nil {
		return nothingLeft, err
	}
	waiting, err := s.queries.ListWaitingAgentMessages(ctx, sessionID)
	if err != nil {
		return nothingLeft, fmt.Errorf("list waiting agent messages: %w", err)
	}
	message, isExpected := firstForNow(waiting)
	if !isExpected {
		return s.deliverQueued(ctx, session, waiting, asked)
	}
	if reason := s.outlived(message); reason != "" {
		return mayGoOn, s.giveUp(ctx, session, message, reason)
	}
	if !s.isLinked(session.NodeID) || !s.hasCompared(session.NodeID) {
		return nothingLeft, nil
	}
	now := requestOf(message)
	now.renews = true
	refusal := s.pass(ctx, session, now)
	switch {
	case refusal == nil:
		return mayGoOn, s.settle(ctx, message)
	case isAway(refusal) && s.isCareful(session.NodeID), errors.Is(refusal, errStillTelling):
		return nothingLeft, nil
	case message.ID == asked.message:
		return nothingLeft, errors.Join(refusal, s.forgetNew(ctx, asked))
	case mayWorkLater(refusal):
		return nothingLeft, nil
	default:
		return mayGoOn, s.giveUp(ctx, session, message, explain(refusal))
	}
}

func requestOf(message store.AgentMessage) request {
	return request{text: message.Body, messageID: message.ID.String(), attachments: message.Attachments, afterTurn: message.AfterTurn, isKept: true}
}

func (s *Service) settle(ctx context.Context, message store.AgentMessage) error {
	settled, err := s.queries.SettleAgentMessage(ctx, store.SettleAgentMessageParams{ID: message.ID, Status: messageDelivered})
	if err != nil {
		return fmt.Errorf("note that an agent message arrived: %w", err)
	}
	if settled == 0 {
		return nil
	}
	return s.noteAsker(ctx, message.SessionID, senderOf(message))
}

func (s *Service) forgetNew(ctx context.Context, asked expected) error {
	if !asked.isNew {
		return nil
	}
	if err := s.queries.ForgetAgentMessage(ctx, asked.message); err != nil {
		return fmt.Errorf("forget a refused agent message: %w", err)
	}
	return nil
}

func (s *Service) outlived(message store.AgentMessage) string {
	switch {
	case s.now().Sub(message.CreatedAt) >= messageKeptFor:
		return tooOldReason
	case !s.isAllowed(message):
		return notAllowedReason
	default:
		return ""
	}
}

func (s *Service) isAllowed(message store.AgentMessage) bool {
	return s.mayUse(senderOf(message))
}

func senderOf(message store.AgentMessage) identity.Caller {
	return identity.Caller{Login: message.Login, Tags: message.Tags}
}

func (s *Service) isCareful(nodeID string) bool {
	careful, _ := s.careful.Load(nodeID)
	return careful == true
}

func (s *Service) isLinked(nodeID string) bool {
	return slices.Contains(s.nodes.WithCapability(nodelink.CapabilityAgent), nodeID)
}

func isAway(err error) bool {
	return errors.Is(err, nodelink.ErrDisconnected) || errors.Is(err, context.DeadlineExceeded)
}

func mayWorkLater(err error) bool {
	return errors.Is(err, errChanged) || nodelink.HasCode(err, nodelink.CodeUnavailable)
}

func (s *Service) giveUp(ctx context.Context, session store.AgentSession, message store.AgentMessage, reason string) error {
	settled, err := s.queries.SettleAgentMessage(ctx, store.SettleAgentMessageParams{ID: message.ID, Status: messageDropped})
	if err != nil {
		return fmt.Errorf("give up an agent message: %w", err)
	}
	if settled == 0 {
		return nil
	}
	if err := s.settleScheduled(ctx, message.ID, resultFailed); err != nil {
		return err
	}
	body := fmt.Sprintf("Not delivered, because %s", reason)
	if message.Body != "" {
		body += belowIt + message.Body
	}
	_, err = s.change(ctx, session.ID, func(_ context.Context, made *change) error {
		made.add(store.CreateAgentEventsParams{
			Kind:        kindError,
			Body:        shorten.Counted(body, promptLimit),
			At:          made.now,
			Attachments: message.Attachments,
		})
		return nil
	})
	if err != nil {
		return fmt.Errorf("record an undelivered message: %w", err)
	}
	s.announceMessages(session.ID)
	s.announceTodos(session.ID)
	s.pushUndelivered(ctx, session)
	return nil
}

func (s *Service) announceMessages(sessionID uuid.UUID) {
	s.events.Publish(events.AgentSessionUpdated, events.AgentSessionData{SessionID: sessionID.String()})
}

func (s *Service) takeBack(ctx context.Context, sessionID, messageID uuid.UUID) error {
	release, err := s.locks.acquire(ctx, sessionID)
	if err != nil {
		return err
	}
	defer release()
	ctx = context.WithoutCancel(ctx)
	if _, err := s.findWaiting(ctx, sessionID, messageID); err != nil {
		return err
	}
	if _, err := s.queries.SettleAgentMessage(ctx, store.SettleAgentMessageParams{ID: messageID, Status: messageDropped}); err != nil {
		return fmt.Errorf("take back an agent message: %w", err)
	}
	if err := s.settleScheduled(ctx, messageID, resultDropped); err != nil {
		return err
	}
	s.announceMessages(sessionID)
	s.announceTodos(sessionID)
	s.expectDeliveries()
	return nil
}

func (s *Service) findWaiting(ctx context.Context, sessionID, messageID uuid.UUID) (store.AgentMessage, error) {
	waiting, err := s.queries.ListWaitingAgentMessages(ctx, sessionID)
	if err != nil {
		return store.AgentMessage{}, fmt.Errorf("list waiting agent messages: %w", err)
	}
	index := slices.IndexFunc(waiting, func(message store.AgentMessage) bool { return message.ID == messageID })
	if index < 0 {
		return store.AgentMessage{}, errUnknownMessage
	}
	return waiting[index], nil
}

func (s *Service) expectDeliveries() {
	poke.Send(s.deliveries)
	poke.Send(s.promptsMoved)
}

func (s *Service) deliver(ctx context.Context) {
	ticker := time.NewTicker(deliveryInterval)
	defer ticker.Stop()
	for {
		if err := s.deliverAll(ctx); err != nil && !errors.Is(err, context.Canceled) {
			s.logger.Error("deliver waiting agent messages", "error", err)
		}
		if err := s.deliverQueuedToCrew(ctx); err != nil && !errors.Is(err, context.Canceled) {
			s.logger.Error("deliver the messages of managers that wait for room", "error", err)
		}
		if err := s.launchLate(ctx); err != nil && !errors.Is(err, context.Canceled) {
			s.logger.Error("start the agents that wait for their computer", "error", err)
		}
		if err := s.handOver(ctx); err != nil && !errors.Is(err, context.Canceled) {
			s.logger.Error("hand over the tasks of agents at their usage limit", "error", err)
		}
		if err := s.restOpinions(ctx); err != nil && !errors.Is(err, context.Canceled) {
			s.logger.Error("end the opinions that are written", "error", err)
		}
		if err := s.goOn(ctx); err != nil && !errors.Is(err, context.Canceled) {
			s.logger.Error("let interrupted agents go on", "error", err)
		}
		if err := errors.Join(s.tellAllStoppedLoops(ctx), s.runLoops(ctx)); err != nil && !errors.Is(err, context.Canceled) {
			s.logger.Error("begin the next rounds of loops", "error", err)
		}
		if err := errors.Join(s.tellRoles(ctx), s.tellManagers(ctx)); err != nil && !errors.Is(err, context.Canceled) {
			s.logger.Error("tell managers and workers what is new", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		case <-s.deliveries:
		}
	}
}

func (s *Service) deliverAll(ctx context.Context) error {
	sessions, err := s.queries.ListSessionsWithWaitingMessages(ctx, s.now().Add(-messageKeptFor))
	if err != nil {
		return fmt.Errorf("list sessions with waiting messages: %w", err)
	}
	group := errgroup.Group{}
	group.SetLimit(deliveriesAtOnce)
	for _, session := range sessions {
		if !s.isLinked(session.NodeID) && !session.Outlived {
			continue
		}
		group.Go(func() error {
			release, err := s.locks.acquire(ctx, session.SessionID)
			if err != nil {
				return err
			}
			defer release()
			delivered, err := s.deliverWaiting(ctx, session.SessionID, expected{})
			if delivered {
				s.announceMessages(session.SessionID)
			}
			if err != nil {
				return fmt.Errorf("deliver the messages of session %s: %w", session.SessionID, err)
			}
			return nil
		})
	}
	return group.Wait()
}

func clientError(err error) error {
	var refused *nodelink.Error
	if isAway(err) || errors.As(err, &refused) {
		return core.NodeError(err)
	}
	return err
}
