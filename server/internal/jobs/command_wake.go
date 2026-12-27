package jobs

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/jobs/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	betweenAsks  = 2 * time.Second
	linkPatience = 30 * time.Second

	onButSilent    = "it is on, but tsyn does not run there"
	didNotWakeUp   = "it did not come, although the hub tried to wake it"
	couldNotBeWoke = "the hub could not wake it"
)

type stillAsleepError struct{ reason string }

func (e *stillAsleepError) Error() string {
	return e.reason
}

func (s *Service) callAwake(ctx context.Context, job store.Job, runID uuid.UUID, computer core.Device, wanted *JobCommand, hear func(nodelink.TerminalPart)) (nodelink.TerminalRan, error) {
	ran, err := s.callComputer(ctx, computer, wanted, hear)
	if !wanted.Wake || !errors.Is(err, nodelink.ErrDisconnected) {
		return ran, err
	}
	patience, silent := linkPatience, onButSilent
	if !computer.Online {
		patience, silent = core.WakePatience, didNotWakeUp
		if err := s.wakeForCommand(ctx, job, runID, computer.ID); err != nil {
			return ran, err
		}
	}
	awake := sync.OnceFunc(func() { s.sayWhatItWaitsFor(ctx, job.ID, runID, "") })
	begun := s.dependencies.Now()
	for s.dependencies.Now().Sub(begun) < patience {
		select {
		case <-ctx.Done():
			return ran, ctx.Err()
		case <-time.After(betweenAsks):
		}
		ran, err = s.callComputer(ctx, computer, wanted, func(part nodelink.TerminalPart) {
			awake()
			hear(part)
		})
		if !errors.Is(err, nodelink.ErrDisconnected) {
			return ran, err
		}
	}
	return ran, &stillAsleepError{reason: silent}
}

func (s *Service) wakeForCommand(ctx context.Context, job store.Job, runID uuid.UUID, nodeID string) error {
	err := s.waker.WakeForCommand(identity.WithCaller(ctx, makerOf(job)), nodeID)
	if refused := huma.StatusError(nil); errors.As(err, &refused) {
		return &stillAsleepError{reason: refused.Error()}
	}
	if err != nil {
		s.dependencies.Logger.Error("wake a computer for a command", "device", nodeID, "job", job.ID, "error", err)
		return &stillAsleepError{reason: couldNotBeWoke}
	}
	if err := s.queries.NoteRunWoken(ctx, store.NoteRunWokenParams{JobID: job.ID, ID: runID, At: s.dependencies.Now()}); err != nil {
		s.dependencies.Logger.Error("note that a command woke its computer", "job", job.ID, "error", err)
	}
	s.sayWhatItWaitsFor(ctx, job.ID, runID, wakingUp)
	return nil
}

func (s *Service) sayWhatItWaitsFor(ctx context.Context, jobID, runID uuid.UUID, reason string) {
	if _, err := s.queries.NoteRunProgress(ctx, store.NoteRunProgressParams{JobID: jobID, ID: runID, Message: reason}); err != nil {
		s.dependencies.Logger.Error("say what a command waits for", "job", jobID, "error", err)
	}
	s.publish(jobID)
}
