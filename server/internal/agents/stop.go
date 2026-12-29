package agents

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const stopAction = "agent.stop"

type halt struct {
	detail    string
	deviceID  string
	byManager bool
	rests     bool

	byAllowance bool
}

func (s *Service) stop(ctx context.Context, caller identity.Caller, sessionID uuid.UUID) error {
	return s.endSession(ctx, sessionID, halt{detail: fmt.Sprintf("stopped from %s", core.CallerName(ctx, s.devices, caller)), deviceID: caller.DeviceID})
}

func (s *Service) endSession(ctx context.Context, sessionID uuid.UUID, wanted halt) error {
	ctx = context.WithoutCancel(ctx)
	session, ended, err := s.markEnded(ctx, sessionID, wanted)
	if err != nil {
		return err
	}
	if ended && !s.stopRun(ctx, session) {
		return s.warnUnconfirmed(ctx, sessionID)
	}
	return nil
}

func (s *Service) markEnded(ctx context.Context, sessionID uuid.UUID, wanted halt) (session store.AgentSession, ended bool, err error) {
	session, err = s.change(ctx, sessionID, func(ctx context.Context, made *change) error {
		if !goesOnByItself(made.session) {
			return nil
		}
		ended = isActive(made.session.State)
		if !wanted.byAllowance {
			if err := made.queries.DropWaitingAgentMessages(ctx, sessionID); err != nil {
				return fmt.Errorf("drop waiting agent messages: %w", err)
			}
			if _, err := made.queries.DropQueuedAgentCrewNotes(ctx, store.DropQueuedAgentCrewNotesParams{WorkerID: sessionID, At: made.now}); err != nil {
				return fmt.Errorf("drop the messages of a manager that wait: %w", err)
			}
		}
		err := made.end(ctx, stateStopped, wanted.detail)
		made.outcome.deviceID, made.byManager, made.byAllowance = wanted.deviceID, wanted.byManager, wanted.byAllowance
		if wanted.byAllowance {
			made.outcome.then = wording.Say("its allowance is used up")
		}
		if wanted.rests {
			made.outcome, made.isQuietStop = outcome{}, true
		}
		return err
	})
	if err != nil {
		return session, false, err
	}
	s.announceTodos(sessionID)
	return session, ended, nil
}

func (s *Service) warnUnconfirmed(ctx context.Context, sessionID uuid.UUID) error {
	_, err := s.change(ctx, sessionID, func(_ context.Context, made *change) error {
		made.add(store.CreateAgentEventsParams{
			Kind: kindError,
			Body: "the computer did not confirm the stop, so the agent may still run there. It is stopped when the computer connects again",
			At:   made.now,
		})
		return nil
	})
	return err
}
