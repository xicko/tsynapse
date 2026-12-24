package agents

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/events"
)

const (
	deleteAction = "agent.delete"

	historyInterval = time.Hour
	summaryKeptFor  = 365 * 24 * time.Hour
	eventsAtOnce    = 5_000
)

var errStillRuns = errors.New("the agent still works, stop it before you delete the session")

func isResting(state string) bool {
	return state == stateIdle || !isActive(state)
}

func (s *Service) keep(ctx context.Context, sessionID uuid.UUID, kept bool) (store.AgentSession, error) {
	session, err := s.queries.KeepAgentSession(ctx, store.KeepAgentSessionParams{ID: sessionID, Kept: kept})
	if errors.Is(err, pgx.ErrNoRows) {
		return store.AgentSession{}, errUnknownSession
	}
	if err != nil {
		return store.AgentSession{}, fmt.Errorf("keep an agent session: %w", err)
	}
	s.events.Publish(events.AgentSessionUpdated, events.AgentSessionData{SessionID: sessionID.String()})
	return session, nil
}

func (s *Service) remove(ctx context.Context, sessionID uuid.UUID) error {
	release, err := s.locks.acquire(ctx, sessionID)
	if err != nil {
		return err
	}
	defer release()
	ctx = context.WithoutCancel(ctx)
	removed, attached, err := s.removeIf(ctx, sessionID, func(session store.AgentSession) error {
		if !isResting(session.State) {
			return errStillRuns
		}
		return nil
	})
	if err != nil {
		return err
	}
	if removed.State == stateIdle && s.isLinked(removed.NodeID) {
		s.stopRun(ctx, removed)
	}
	if attached {
		s.forgetFolder(ctx, removed.NodeID, sessionID)
	}
	s.forgetBeginning(ctx, removed)
	return nil
}

func (s *Service) removeIf(ctx context.Context, sessionID uuid.UUID, check func(session store.AgentSession) error) (removed store.AgentSession, attached bool, err error) {
	var attachments []uuid.UUID
	err = s.locked(ctx, sessionID, func(ctx context.Context, queries *store.Queries, session store.AgentSession) error {
		if err := check(session); err != nil {
			return err
		}
		removed = session
		linked, err := queries.ListLinkedAgentAttachments(ctx, sessionID)
		if err != nil {
			return fmt.Errorf("list the attachments of an agent session: %w", err)
		}
		attachments = linked
		return queries.DeleteAgentSession(ctx, sessionID)
	})
	if err != nil {
		return store.AgentSession{}, false, err
	}
	s.discardLoose(ctx, attachments)
	s.push.Withdraw(sessionKey(removed))
	s.events.Publish(events.AgentSessionDeleted, events.AgentSessionData{SessionID: sessionID.String()})
	return removed, len(attachments) > 0, nil
}

func (s *Service) forgetOld(ctx context.Context) {
	ticker := time.NewTicker(historyInterval)
	defer ticker.Stop()
	for {
		if err := s.forget(ctx); err != nil && ctx.Err() == nil {
			s.logger.Error("remove what old agent sessions did", "error", err)
		}
		if err := s.forgetUnused(ctx); err != nil && ctx.Err() == nil {
			s.logger.Error("remove attachments that belong to no prompt", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (s *Service) forget(ctx context.Context) error {
	settings, err := s.settings.Current(ctx)
	if err != nil {
		return fmt.Errorf("read how long agent sessions are kept: %w", err)
	}
	if settings.AgentHistory <= 0 {
		return nil
	}
	now := s.now()
	return errors.Join(
		s.forgetSessions(ctx, now.Add(-max(settings.AgentHistory, summaryKeptFor))),
		s.forgetOutput(ctx, now.Add(-settings.AgentHistory)),
	)
}

func (s *Service) forgetSessions(ctx context.Context, before time.Time) error {
	old, err := s.queries.ListForgottenAgentSessions(ctx, before)
	if err != nil {
		return fmt.Errorf("list old agent sessions: %w", err)
	}
	for _, sessionID := range old {
		removed, attached, err := s.removeIf(ctx, sessionID, func(session store.AgentSession) error {
			if !isOld(session, before) {
				return errChanged
			}
			return nil
		})
		if err != nil && !isOvertaken(err) {
			return fmt.Errorf("remove old session %s: %w", sessionID, err)
		}
		if attached {
			s.forgetFolder(ctx, removed.NodeID, sessionID)
		}
		if err == nil {
			s.forgetBeginning(ctx, removed)
		}
	}
	return nil
}

func (s *Service) forgetOutput(ctx context.Context, before time.Time) error {
	old, err := s.queries.ListAgentSessionsWithOldOutput(ctx, before)
	if err != nil {
		return fmt.Errorf("list agent sessions with old output: %w", err)
	}
	for _, sessionID := range old {
		if err := s.removeOutput(ctx, sessionID, before); err != nil && !isOvertaken(err) {
			return fmt.Errorf("remove the output of session %s: %w", sessionID, err)
		}
	}
	return nil
}

func (s *Service) removeOutput(ctx context.Context, sessionID uuid.UUID, before time.Time) error {
	var nodeID string
	var attachments []uuid.UUID
	for goesOn := true; goesOn; {
		err := s.locked(ctx, sessionID, func(ctx context.Context, queries *store.Queries, session store.AgentSession) error {
			if !isOld(session, before) {
				return errChanged
			}
			result, err := queries.RemoveAgentEvents(ctx, store.RemoveAgentEventsParams{SessionID: sessionID, RowLimit: eventsAtOnce})
			if err != nil {
				return fmt.Errorf("remove agent events: %w", err)
			}
			goesOn = result.Removed == eventsAtOnce
			if err := queries.RemoveAgentApprovals(ctx, sessionID); err != nil {
				return fmt.Errorf("remove agent approvals: %w", err)
			}
			unlinked, err := queries.UnlinkAgentAttachments(ctx, sessionID)
			if err != nil {
				return fmt.Errorf("let go of the attachments of an agent session: %w", err)
			}
			nodeID, attachments = session.NodeID, append(attachments, unlinked...)
			return queries.NoteRemovedAgentEvents(ctx, store.NoteRemovedAgentEventsParams{
				ID:             sessionID,
				RemovedThrough: max(session.RemovedThrough, result.Last),
			})
		})
		if err != nil {
			return err
		}
	}
	if len(attachments) > 0 {
		s.discardLoose(ctx, attachments)
		s.forgetFolder(ctx, nodeID, sessionID)
	}
	s.events.Publish(events.AgentSessionUpdated, events.AgentSessionData{SessionID: sessionID.String()})
	return nil
}

func isOld(session store.AgentSession, before time.Time) bool {
	return session.UpdatedAt.Before(before) && !session.Kept && isResting(session.State)
}

func isOvertaken(err error) bool {
	return errors.Is(err, errChanged) || errors.Is(err, errUnknownSession)
}
