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
)

const (
	messageWaiting   = "waiting"
	messageDelivered = "delivered"
	messageDropped   = "dropped"

	waitingMessages  = 20
	messageKeptFor   = 24 * time.Hour
	deliveryInterval = time.Minute
	deliveriesAtOnce = 8

	tooOldReason     = "the computer was away for 24 hours"
	notAllowedReason = "its sender may no longer use this hub"
)

var (
	errReused         = errors.New("this Idempotency-Key belongs to another request")
	errDropped        = errors.New("this message was taken back or never delivered")
	errFull           = fmt.Errorf("%d messages already wait for this computer", waitingMessages)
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
	message, err := s.keepMessage(ctx, caller, session, asked, key)
	if err != nil || message.Status == messageDelivered {
		return false, err
	}
	if err := s.deliverWaiting(ctx, sessionID, message.ID); err != nil {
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
	if len(waiting) >= waitingMessages {
		return store.AgentMessage{}, errFull
	}
	id, err := uuid.NewV7()
	if err != nil {
		return store.AgentMessage{}, fmt.Errorf("name an agent message: %w", err)
	}
	return s.storeMessage(ctx, store.KeepAgentMessageParams{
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
	})
}

func (s *Service) storeMessage(ctx context.Context, wanted store.KeepAgentMessageParams) (store.AgentMessage, error) {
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
		message = kept
		return nil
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

func (s *Service) deliverWaiting(running context.Context, sessionID, askedFor uuid.UUID) error {
	for running.Err() == nil {
		goesOn, err := s.deliverNext(context.WithoutCancel(running), sessionID, askedFor)
		if err != nil || !goesOn {
			return err
		}
	}
	return running.Err()
}

func (s *Service) deliverNext(ctx context.Context, sessionID, askedFor uuid.UUID) (goesOn bool, err error) {
	session, err := s.find(ctx, sessionID)
	if err != nil {
		return false, err
	}
	waiting, err := s.queries.ListWaitingAgentMessages(ctx, sessionID)
	if err != nil {
		return false, fmt.Errorf("list waiting agent messages: %w", err)
	}
	if len(waiting) == 0 {
		return false, nil
	}
	message := waiting[0]
	if reason := s.outlived(message); reason != "" {
		return true, s.giveUp(ctx, session, message, reason)
	}
	if !s.isLinked(session.NodeID) {
		return false, nil
	}
	refusal := s.pass(ctx, session, request{text: message.Body, messageID: message.ID.String(), attachments: message.Attachments})
	switch {
	case refusal == nil:
		_, err := s.queries.SettleAgentMessage(ctx, store.SettleAgentMessageParams{ID: message.ID, Status: messageDelivered})
		return true, err
	case isAway(refusal) && s.isCareful(session.NodeID):
		return false, nil
	case message.ID == askedFor:
		return false, errors.Join(refusal, s.queries.ForgetAgentMessage(ctx, message.ID))
	case mayWorkLater(refusal):
		return false, nil
	default:
		return true, s.giveUp(ctx, session, message, explain(refusal))
	}
}

func (s *Service) outlived(message store.AgentMessage) string {
	switch {
	case s.now().Sub(message.CreatedAt) >= messageKeptFor:
		return tooOldReason
	case !s.mayUse(identity.Caller{Login: message.Login, Tags: message.Tags}):
		return notAllowedReason
	default:
		return ""
	}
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
	body := "Not delivered, because " + reason
	if message.Body != "" {
		body += ":\n" + message.Body
	}
	_, err = s.change(ctx, session.ID, func(_ context.Context, made *change) error {
		made.add(store.CreateAgentEventsParams{
			Kind:        kindError,
			Body:        clipped(body, promptLimit),
			At:          made.now,
			Attachments: message.Attachments,
		})
		return nil
	})
	if err != nil {
		return fmt.Errorf("record an undelivered message: %w", err)
	}
	s.announceMessages(session.ID)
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
	waiting, err := s.queries.ListWaitingAgentMessages(ctx, sessionID)
	if err != nil {
		return fmt.Errorf("list waiting agent messages: %w", err)
	}
	if !slices.ContainsFunc(waiting, func(message store.AgentMessage) bool { return message.ID == messageID }) {
		return errUnknownMessage
	}
	if _, err := s.queries.SettleAgentMessage(ctx, store.SettleAgentMessageParams{ID: messageID, Status: messageDropped}); err != nil {
		return fmt.Errorf("take back an agent message: %w", err)
	}
	s.announceMessages(sessionID)
	return nil
}

func (s *Service) expectDeliveries() {
	select {
	case s.deliveries <- struct{}{}:
	default:
	}
}

func (s *Service) deliver(ctx context.Context) {
	ticker := time.NewTicker(deliveryInterval)
	defer ticker.Stop()
	for {
		if err := s.deliverAll(ctx); err != nil && !errors.Is(err, context.Canceled) {
			s.logger.Error("deliver waiting agent messages", "error", err)
		}
		if err := s.goOn(ctx); err != nil && !errors.Is(err, context.Canceled) {
			s.logger.Error("let interrupted agents go on", "error", err)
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
	sessions, err := s.queries.ListSessionsWithWaitingMessages(ctx)
	if err != nil {
		return fmt.Errorf("list sessions with waiting messages: %w", err)
	}
	group := errgroup.Group{}
	group.SetLimit(deliveriesAtOnce)
	for _, session := range sessions {
		if !s.isLinked(session.NodeID) && s.now().Sub(session.Oldest) < messageKeptFor {
			continue
		}
		group.Go(func() error {
			release, err := s.locks.acquire(ctx, session.SessionID)
			if err != nil {
				return err
			}
			defer release()
			if err := s.deliverWaiting(ctx, session.SessionID, uuid.Nil); err != nil {
				return fmt.Errorf("deliver the messages of session %s: %w", session.SessionID, err)
			}
			s.announceMessages(session.SessionID)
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
