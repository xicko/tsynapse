package agents

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	continuesRestart = "restart"

	automaticPrompt = "automatic"
	restartPrompt   = "The computer restarted while you worked. Look at what is already done and go on."
	restartNote     = "Continued after a restart"

	interruptedFor  = time.Hour
	restartsAnHour  = 2
	failureHeldBack = time.Minute

	awayTooLong     = "the computer was away for more than an hour"
	interruptedMore = "it was interrupted several times within an hour"
	switchedOff     = "going on by itself was turned off"
)

func isAutomatic(prompt string) bool {
	return prompt == restartPrompt
}

func (c *change) goOnAfterRestart(interruptedAt time.Time) {
	if !c.mayGoOn || c.session.State != stateFailed || c.session.ResumeToken == "" || c.now.Sub(interruptedAt) > interruptedFor {
		return
	}
	c.session.Continues, c.session.ContinueAt = continuesRestart, &interruptedAt
	c.outcome = outcome{}
}

func (c *change) goOnNever() {
	c.session.Continues, c.session.ContinueAt, c.session.ContinueTold = "", nil, false
}

func (s *Service) agentsGoOn(ctx context.Context) bool {
	settings, err := s.settings.Current(ctx)
	if err != nil {
		s.logger.Error("read whether agents go on by themselves", "error", err)
	}
	return settings.AgentsGoOn
}

func (s *Service) goOn(ctx context.Context) error {
	sessions, err := s.queries.ListAgentSessionsThatGoOn(ctx)
	if err != nil {
		return fmt.Errorf("list agent sessions that go on: %w", err)
	}
	group := errgroup.Group{}
	group.SetLimit(deliveriesAtOnce)
	for _, sessionID := range sessions {
		group.Go(func() error {
			release, err := s.locks.acquire(ctx, sessionID)
			if err != nil {
				return err
			}
			defer release()
			if err := s.continueOne(context.WithoutCancel(ctx), sessionID); err != nil && !errors.Is(err, errUnknownSession) {
				return fmt.Errorf("continue session %s: %w", sessionID, err)
			}
			return nil
		})
	}
	return group.Wait()
}

func (s *Service) continueOne(ctx context.Context, sessionID uuid.UUID) error {
	session, err := s.find(ctx, sessionID)
	if err != nil {
		return err
	}
	if session.Continues == "" || session.ContinueAt == nil || !isResting(session.State) {
		return nil
	}
	obstacle, err := s.whyNot(ctx, session)
	if err != nil {
		return err
	}
	if obstacle != "" {
		return s.continueNever(ctx, sessionID, obstacle)
	}
	waiting, err := s.queries.ListWaitingAgentMessages(ctx, sessionID)
	if err != nil {
		return fmt.Errorf("list waiting agent messages: %w", err)
	}
	if len(waiting) > 0 || !s.isLinked(session.NodeID) {
		return s.tellInterrupted(ctx, sessionID)
	}
	refusal := s.resume(ctx, session, request{text: restartPrompt, because: restartNote})
	if errors.Is(refusal, errChanged) || nodelink.HasCode(refusal, nodelink.CodeUnavailable) {
		return s.tellInterrupted(ctx, sessionID)
	}
	if refusal != nil && !isAway(refusal) {
		return s.continueNever(ctx, sessionID, explain(refusal))
	}
	note := store.NoteAgentContinuationParams{SessionID: sessionID, Reason: session.Continues, At: s.now()}
	if err := s.queries.NoteAgentContinuation(ctx, note); err != nil {
		return fmt.Errorf("note that an agent went on: %w", err)
	}
	return nil
}

func (s *Service) whyNot(ctx context.Context, session store.AgentSession) (string, error) {
	now := s.now()
	if now.Sub(*session.ContinueAt) > interruptedFor {
		return awayTooLong, nil
	}
	if !s.agentsGoOn(ctx) {
		return switchedOff, nil
	}
	earlier, err := s.queries.CountAgentContinuations(ctx, store.CountAgentContinuationsParams{
		SessionID: session.ID,
		Reason:    session.Continues,
		After:     now.Add(-interruptedFor),
	})
	if err != nil {
		return "", fmt.Errorf("count how often an agent went on: %w", err)
	}
	if earlier >= restartsAnHour {
		return interruptedMore, nil
	}
	return "", nil
}

func (s *Service) continueNever(ctx context.Context, sessionID uuid.UUID, reason string) error {
	_, err := s.change(ctx, sessionID, func(_ context.Context, made *change) error {
		if made.session.Continues == "" {
			return nil
		}
		if !made.session.ContinueTold {
			made.outcome = outcome{text: failedOutcome}
		}
		made.goOnNever()
		made.add(store.CreateAgentEventsParams{Kind: kindError, Body: "Not continued by itself, because " + reason, At: made.now})
		return nil
	})
	return err
}

func (s *Service) tellInterrupted(ctx context.Context, sessionID uuid.UUID) error {
	_, err := s.change(ctx, sessionID, func(_ context.Context, made *change) error {
		if made.session.Continues == "" || made.session.ContinueTold || made.now.Sub(made.session.UpdatedAt) < failureHeldBack {
			return nil
		}
		made.session.ContinueTold = true
		made.outcome = outcome{text: interruptedOutcome, then: goesOnLater}
		return nil
	})
	return err
}
