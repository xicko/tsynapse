package agents

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/events"
)

const (
	deleteAction = "agent.delete"

	historyInterval = time.Hour
	summaryKeptFor  = 365 * 24 * time.Hour
	eventsAtOnce    = 5_000

	outputWholeFor = 14 * 24 * time.Hour
	longestOutput  = 4096
	endOfOutput    = 1024
)

var errStillRuns = errors.New("the agent still works, stop it before you delete the session")

func isResting(state string) bool {
	return state == stateIdle || !isActive(state)
}

func (s *Service) remove(ctx context.Context, sessionID uuid.UUID) error {
	release, err := s.locks.acquire(ctx, sessionID)
	if err != nil {
		return err
	}
	defer release()
	ctx = context.WithoutCancel(ctx)
	session, err := s.find(ctx, sessionID)
	if err != nil {
		return err
	}
	if err := s.keepsNoWriter(ctx, session); err != nil {
		return err
	}
	if isResting(session.State) {
		if err := s.endOpinionsOn(ctx, sessionID); err != nil {
			return err
		}
	}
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
	err = s.arrange(ctx, func(ctx context.Context, made *arrangement) error {
		session, err := lockSession(ctx, made.queries, sessionID)
		if err != nil {
			return err
		}
		if err := check(session); err != nil {
			return err
		}
		removed = session
		linked, err := made.queries.ListLinkedAgentAttachments(ctx, sessionID)
		if err != nil {
			return fmt.Errorf("list the attachments of an agent session: %w", err)
		}
		attachments = linked
		return made.queries.DeleteAgentSession(ctx, sessionID)
	})
	if err != nil {
		return store.AgentSession{}, false, err
	}
	s.discardLoose(ctx, attachments)
	s.push.Withdraw(sessionKey(removed))
	s.events.Publish(events.AgentSessionDeleted, events.AgentSessionData{SessionID: sessionID.String()})
	if removed.OpinionOf != nil {
		s.announceJudged(removed)
	}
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
		if err := s.forgetApprovalRules(ctx); err != nil && ctx.Err() == nil {
			s.logger.Error("forget unused approval rules", "error", err)
		}
		if err := s.archiveQuestions(ctx); err != nil && ctx.Err() == nil {
			s.logger.Error("archive old questions", "error", err)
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
		s.forgetBeginnings(ctx, now.Add(-settings.AgentHistory)),
		s.shortenOutputs(ctx, now.Add(-outputWholeFor)),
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
		attached, err := s.removeOutput(ctx, sessionID, s.now(), func(session store.AgentSession) bool { return isOld(session, before) })
		if err != nil && !isOvertaken(err) {
			return fmt.Errorf("remove the output of session %s: %w", sessionID, err)
		}
		if attached != "" {
			s.forgetFolder(ctx, attached, sessionID)
		}
	}
	return nil
}

func (s *Service) forgetBeginnings(ctx context.Context, before time.Time) error {
	long, err := s.queries.ListAgentSessionsWithOldEvents(ctx, before)
	if err != nil {
		return fmt.Errorf("list agent sessions with an old beginning: %w", err)
	}
	for _, sessionID := range long {
		_, err := s.removeOutput(ctx, sessionID, before, func(session store.AgentSession) bool { return !session.Pinned })
		if err != nil && !isOvertaken(err) {
			return fmt.Errorf("remove the beginning of session %s: %w", sessionID, err)
		}
	}
	return nil
}

func (s *Service) shortenOutputs(ctx context.Context, before time.Time) error {
	long, err := s.queries.ListAgentSessionsWithLongOutputs(ctx, before)
	if err != nil {
		return fmt.Errorf("list agent sessions with long outputs: %w", err)
	}
	for _, sessionID := range long {
		for reached := int64(eventsAtOnce); reached == eventsAtOnce; {
			reached, err = s.queries.ShortenAgentOutputs(ctx, store.ShortenAgentOutputsParams{
				SessionID: sessionID, Before: before, RowLimit: eventsAtOnce, Longest: longestOutput, EachEnd: endOfOutput,
			})
			if err != nil {
				return fmt.Errorf("shorten the outputs of session %s: %w", sessionID, err)
			}
		}
	}
	return nil
}

func (s *Service) removeOutput(ctx context.Context, sessionID uuid.UUID, before time.Time, mayGo func(store.AgentSession) bool) (attachedOn string, err error) {
	var attachments []uuid.UUID
	for goesOn := true; goesOn; {
		err := s.locked(ctx, sessionID, func(ctx context.Context, queries *store.Queries, session store.AgentSession) error {
			if !mayGo(session) {
				return errChanged
			}
			result, err := queries.RemoveAgentEvents(ctx, store.RemoveAgentEventsParams{SessionID: sessionID, Before: before, RowLimit: eventsAtOnce})
			if err != nil {
				return fmt.Errorf("remove agent events: %w", err)
			}
			goesOn = result.Removed == eventsAtOnce
			unlinked, err := removeBeside(ctx, queries, sessionID, before, max(session.RemovedThrough, result.Last))
			if err != nil {
				return err
			}
			if len(unlinked) > 0 {
				attachedOn, attachments = session.NodeID, append(attachments, unlinked...)
			}
			return nil
		})
		if err != nil {
			return "", err
		}
	}
	s.discardLoose(ctx, attachments)
	s.events.Publish(events.AgentSessionUpdated, events.AgentSessionData{SessionID: sessionID.String()})
	return attachedOn, nil
}

func removeBeside(ctx context.Context, queries *store.Queries, sessionID uuid.UUID, before time.Time, through int64) ([]uuid.UUID, error) {
	if err := queries.RemoveAgentHelpers(ctx, store.RemoveAgentHelpersParams{SessionID: sessionID, Before: before}); err != nil {
		return nil, fmt.Errorf("remove the helpers of an agent: %w", err)
	}
	if err := queries.RemoveAgentApprovals(ctx, store.RemoveAgentApprovalsParams{SessionID: sessionID, Before: before}); err != nil {
		return nil, fmt.Errorf("remove agent approvals: %w", err)
	}
	if err := queries.RemoveAgentArtifacts(ctx, store.RemoveAgentArtifactsParams{SessionID: sessionID, Through: through}); err != nil {
		return nil, fmt.Errorf("remove what an agent left: %w", err)
	}
	if err := queries.TakeStarredAgentArtifactsOutOfChat(ctx, store.TakeStarredAgentArtifactsOutOfChatParams{SessionID: sessionID, Through: through}); err != nil {
		return nil, fmt.Errorf("keep what has a star: %w", err)
	}
	if err := queries.RemoveAgentCrewNotes(ctx, store.RemoveAgentCrewNotesParams{WorkerID: sessionID, Before: before}); err != nil {
		return nil, fmt.Errorf("remove what a worker told its manager: %w", err)
	}
	unlinked, err := queries.UnlinkAgentAttachments(ctx, store.UnlinkAgentAttachmentsParams{SessionID: sessionID, Before: before})
	if err != nil {
		return nil, fmt.Errorf("let go of the attachments of an agent session: %w", err)
	}
	if err := queries.NoteRemovedAgentEvents(ctx, store.NoteRemovedAgentEventsParams{ID: sessionID, RemovedThrough: through}); err != nil {
		return nil, fmt.Errorf("note what was removed of an agent session: %w", err)
	}
	return unlinked, nil
}

func isOld(session store.AgentSession, before time.Time) bool {
	return session.UpdatedAt.Before(before) && !session.Pinned && isResting(session.State)
}

func isOvertaken(err error) bool {
	return errors.Is(err, errChanged) || errors.Is(err, errUnknownSession)
}
