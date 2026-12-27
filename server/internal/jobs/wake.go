package jobs

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/jobs/store"
)

const (
	wakingUp    = "the computer is waking up"
	didNotCome  = "the computer is not connected, although the hub tried to wake it"
	onWithoutUs = "the computer is on, but tsynapse is not connected there"
)

func (s *Service) wakeFor(ctx context.Context, run store.JobRun, away core.PromptProgress, now time.Time) string {
	computer, err := s.dependencies.Devices.Find(ctx, away.NodeID)
	switch {
	case err != nil:
		s.dependencies.Logger.Warn("read the computer that a prompt waits for", "device", away.NodeID, "error", err)
		return away.Reason
	case computer.Online && run.WokenAt != nil:
		return onWithoutUs
	case computer.Online:
		return away.Reason
	case run.WokenAt == nil:
		return s.wakeOnce(ctx, run, away, now)
	case now.Sub(*run.WokenAt) < core.WakePatience:
		return wakingUp
	default:
		return didNotCome
	}
}

func (s *Service) wakeOnce(ctx context.Context, run store.JobRun, away core.PromptProgress, now time.Time) string {
	err := s.waker.WakeForPrompt(ctx, away.NodeID)
	if refused := huma.StatusError(nil); errors.As(err, &refused) {
		return fmt.Sprintf("the computer is not connected, and %s", refused.Error())
	}
	if err == nil {
		err = s.queries.NoteRunWoken(ctx, store.NoteRunWokenParams{JobID: run.JobID, ID: run.ID, At: now})
	}
	if err != nil {
		s.dependencies.Logger.Error("wake a computer for a prompt", "device", away.NodeID, "run", run.ID, "error", err)
		return away.Reason
	}
	return wakingUp
}
