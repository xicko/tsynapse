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
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	betweenAsks  = 2 * time.Second
	linkPatience = 30 * time.Second
)

var (
	onButSilent    = wording.Say("it is on, but tsynapse does not run there")
	didNotWakeUp   = wording.Say("it did not come, although the hub tried to wake it")
	couldNotBeWoke = wording.Say("the hub could not wake it")
)

type stillAsleepError struct{ reason wording.Text }

func (e *stillAsleepError) Error() string {
	return e.reason.String()
}

type commandCall struct {
	job       store.Job
	run       store.JobRun
	computer  core.Device
	wanted    *JobCommand
	waitHours int32
	isBack    bool
}

func (s *Service) callOnce(ctx context.Context, call commandCall, hear func(nodelink.TerminalPart)) (nodelink.TerminalRan, error) {
	if call.run.WaitUntil == nil {
		return s.callComputer(ctx, call.computer, call.wanted, hear)
	}
	if err := s.beginWaiting(ctx, call); err != nil {
		return nodelink.TerminalRan{}, err
	}
	ran, err := s.callComputer(ctx, call.computer, call.wanted, hear)
	if errors.Is(err, nodelink.ErrDisconnected) {
		s.letWait(ctx, call, wording.Say("%s is not connected", core.ShortName(call.computer.Name)))
	}
	return ran, err
}

func (s *Service) callAwake(ctx context.Context, call commandCall, hear func(nodelink.TerminalPart)) (nodelink.TerminalRan, error) {
	ran, err := s.callOnce(ctx, call, hear)
	if !call.wanted.Wake || call.isBack || !errors.Is(err, nodelink.ErrDisconnected) {
		return ran, err
	}
	job, runID, computer := call.job, call.run.ID, call.computer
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
			return ran, &stillAsleepError{reason: wording.Say("the hub stopped during this run")}
		case <-time.After(betweenAsks):
		}
		ran, err = s.callOnce(ctx, call, func(part nodelink.TerminalPart) {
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
		return &stillAsleepError{reason: wording.Known(refused.Error())}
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
