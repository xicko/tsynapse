package jobs

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"tailscale.com/tstime"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/jobs/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/poke"
	"github.com/xicko/tsynapse/server/internal/shorten"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	hoursPerDay = 24

	takenOff         = "it was removed"
	nextTimeCame     = "its next time came"
	commandChanged   = "the command was changed"
	backupWasBrought = "a backup of the hub was restored while it waited"
)

var (
	errNothingWaits  = errors.New("no run of this job waits")
	errWaitsNoLonger = errors.New("this run does not wait any more")
)

func (s *Service) LinkHandlers(string) map[string]nodelink.Handler {
	return nil
}

func (s *Service) NodeChanged(_ context.Context, _ string, used []nodelink.Capability) {
	if slices.Contains(used, nodelink.CapabilityTerminal) {
		s.lookAtWaits()
	}
}

func (s *Service) lookAtWaits() {
	poke.Send(s.returned)
}

func (s *Service) runWaits(ctx context.Context) {
	var running sync.WaitGroup
	defer running.Wait()
	for {
		wait, err := s.sweepWaits(ctx, &running)
		if err != nil && ctx.Err() == nil {
			s.dependencies.Logger.Error("look at the commands that wait for their computer", "error", err)
			wait = reloadWait
		}
		var again <-chan time.Time
		if wait > 0 {
			again = time.After(wait)
		}
		select {
		case <-ctx.Done():
			return
		case <-s.returned:
			tstime.Sleep(ctx, followPause)
		case <-again:
		}
	}
}

func (s *Service) sweepWaits(ctx context.Context, running *sync.WaitGroup) (time.Duration, error) {
	reading, cancel := context.WithTimeout(ctx, storeTimeout)
	defer cancel()
	rows, err := s.queries.ListWaitingRuns(reading)
	if err != nil || len(rows) == 0 {
		return 0, err
	}
	now, next := s.dependencies.Now(), longestWait
	ready := s.dependencies.Nodes.WithCapability(nodelink.CapabilityTerminal)
	for _, row := range rows {
		left := row.WaitUntil.Sub(now)
		if left <= 0 {
			running.Go(func() { s.giveUp(ctx, row) })
			continue
		}
		next = min(next, left)
		if row.AskedAt == nil && slices.Contains(ready, row.NodeID) {
			running.Go(func() { s.execute(ctx, startRequest{jobID: row.JobID, cause: cause{trigger: triggerReturn}}) })
		}
	}
	return next, nil
}

func (s *Service) giveUp(ctx context.Context, waited store.ListWaitingRunsRow) {
	claimed, release, err := s.active.claim(ctx, waited.JobID)
	if err != nil {
		return
	}
	defer release()
	job, err := s.queries.GetJob(claimed, waited.JobID)
	if err != nil {
		return
	}
	name, limit := s.nameOf(claimed, waited.NodeID), hoursInWords(waited.WaitUntil.Sub(waited.StartedAt))
	reason := wording.Say("%s did not come back within %s", name, limit)
	if waited.AskedAt != nil {
		reason = wording.Say("%s was back, but nobody said yes within %s", name, limit)
	}
	ended, err := s.endWait(claimed, s.queries, waited.JobID, waited.ID, statusFailed, reason.String())
	if err != nil {
		s.dependencies.Logger.Error("end a command that waited", "job", waited.JobID, "error", err)
	}
	if !ended {
		return
	}
	s.push(claimed, job, waited.ID, didNotRun(reason), "")
	s.publish(waited.JobID)
	s.tellEnd(waited.JobID, true, true)
}

func (s *Service) nameOf(ctx context.Context, nodeID string) wording.Text {
	computer, err := s.dependencies.Devices.Find(ctx, nodeID)
	if err != nil {
		return wording.Say("its computer")
	}
	return wording.AsIs(core.ShortName(computer.Name))
}

func hoursInWords(limit time.Duration) wording.Text {
	hours := limit.Round(time.Hour) / time.Hour
	switch {
	case hours == 1:
		return wording.Say("1 hour")
	case hours > hoursPerDay && hours%hoursPerDay == 0:
		return wording.Say("%d days", hours/hoursPerDay)
	default:
		return wording.Say("%d hours", hours)
	}
}

func (s *Service) endWait(ctx context.Context, queries *store.Queries, jobID, runID uuid.UUID, status, reason string) (ended bool, err error) {
	count, err := queries.EndWaitingRun(ctx, store.EndWaitingRunParams{JobID: jobID, ID: runID, Status: status, Message: reason, At: s.dependencies.Now()})
	if err != nil {
		return false, fmt.Errorf("end a run that waits: %w", err)
	}
	return count > 0, nil
}

func (s *Service) waitingRunFor(ctx context.Context, queries *store.Queries, job store.Job, trigger string) (run store.JobRun, isFound bool, err error) {
	if job.Kind != kindCommand {
		return run, false, nil
	}
	run, err = queries.GetWaitingRun(ctx, job.ID)
	switch {
	case errors.Is(err, pgx.ErrNoRows) && trigger == triggerReturn:
		return run, false, errNothingWaits
	case errors.Is(err, pgx.ErrNoRows):
		return run, false, nil
	case err != nil:
		return run, false, fmt.Errorf("read the run that waits: %w", err)
	case trigger == triggerSchedule && !waitsByItself(job):
		return run, false, errAlreadyRunning
	case trigger == triggerSchedule:
		_, err = s.endWait(ctx, queries, job.ID, run.ID, statusSkipped, nextTimeCame)
		return run, false, err
	default:
		return run, true, nil
	}
}

func waitsByItself(job store.Job) bool {
	wanted, err := parametersOf(job)
	return err == nil && wanted.Command != nil && wanted.Command.WaitHours > 0
}

func (s *Service) endChangedWait(ctx context.Context, queries *store.Queries, before, after store.Job) (ended bool, err error) {
	isPaused, isChanged := before.Enabled && !after.Enabled, !bytes.Equal(before.Parameters, after.Parameters)
	if after.Kind != kindCommand || !isPaused && !isChanged {
		return false, nil
	}
	run, err := queries.GetWaitingRun(ctx, after.ID)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && !isChanged && run.Trigger != triggerSchedule {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("read the run that waits: %w", err)
	}
	reason := turnedOff
	if isChanged {
		reason = commandChanged
	}
	return s.endWait(ctx, queries, after.ID, run.ID, statusSkipped, reason)
}

func (s *Service) asksAgain(ctx context.Context, job store.Job, run store.JobRun) bool {
	wanted, err := parametersOf(job)
	if err != nil || wanted.Command == nil || !wanted.Command.AsksFirst {
		return false
	}
	name := s.nameOf(ctx, wanted.Command.NodeID)
	asked, err := s.queries.AskForWaitingRun(ctx, store.AskForWaitingRunParams{
		JobID: job.ID, ID: run.ID, At: s.dependencies.Now(), Message: wording.Say("%s is back, and this command asks first", name).String(),
	})
	if err != nil {
		s.dependencies.Logger.Error("ask before a command runs late", "job", job.ID, "error", err)
	}
	if asked > 0 {
		s.push(ctx, job, run.ID, wording.Say("%s is back. Run it now?", name), "")
		s.publish(job.ID)
	}
	return true
}

func (s *Service) letWait(ctx context.Context, call commandCall, reason wording.Text) bool {
	cause, waitedBefore := context.Cause(ctx), call.run.WaitUntil != nil
	if call.waitHours == 0 && !waitedBefore || errors.Is(cause, errStoppedByHand) || errors.Is(cause, errWaitsNoLonger) {
		return false
	}
	until := call.run.StartedAt.Add(time.Duration(call.waitHours) * time.Hour)
	if waitedBefore {
		until = *call.run.WaitUntil
	} else if !until.After(s.dependencies.Now()) {
		return false
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), storeTimeout)
	defer cancel()
	waits, err := s.queries.LetRunWait(ctx, store.LetRunWaitParams{
		JobID: call.job.ID, ID: call.run.ID, WaitUntil: until, Message: shorten.Printable(reason.String(), messageLimit), Parameters: call.job.Parameters,
	})
	if err != nil {
		s.dependencies.Logger.Error("let a command wait for its computer", "job", call.job.ID, "error", err)
		return false
	}
	return waits > 0 || waitedBefore
}

func (s *Service) beginWaiting(ctx context.Context, call commandCall) error {
	if !slices.Contains(s.dependencies.Nodes.NodeIDs(), call.computer.ID) {
		return nodelink.ErrDisconnected
	}
	begun, err := s.queries.BeginWaitingRun(ctx, store.BeginWaitingRunParams{JobID: call.job.ID, ID: call.run.ID, At: s.dependencies.Now()})
	if err != nil {
		return fmt.Errorf("begin a run that waited: %w", err)
	}
	if begun == 0 {
		return errWaitsNoLonger
	}
	return nil
}
