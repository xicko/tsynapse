package jobs

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/jobs/store"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	triggerSchedule = "schedule"
	triggerManual   = "manual"
	triggerReturn   = "return"

	statusSucceeded = "succeeded"
	statusFailed    = "failed"

	stoppedMessage = "the hub stopped during this run"
	lostMessage    = "the result of this run was lost"

	messageLimit  = 500
	shortestRetry = time.Second
	longestRetry  = time.Minute
)

var (
	errAlreadyRunning = errors.New("the job is already running")
	errDisabled       = errors.New("the job is disabled")
	errTooLate        = errors.New("the database was away for too long after the scheduled time")
)

type startResult struct {
	run store.JobRun
	err error
}

type cause struct {
	trigger   string
	by        wording.Text
	confirmed bool
	waitHours int32
}

func (c cause) isReturn() bool {
	return c.trigger == triggerReturn
}

type startRequest struct {
	cause
	jobID   uuid.UUID
	started chan<- startResult
}

func (s *Service) requestStart(ctx context.Context, jobID uuid.UUID, why cause) (store.JobRun, error) {
	started := make(chan startResult, 1)
	select {
	case s.requests <- startRequest{cause: why, jobID: jobID, started: started}:
	case <-s.stopped:
		return store.JobRun{}, context.Canceled
	case <-ctx.Done():
		return store.JobRun{}, ctx.Err()
	}
	select {
	case result := <-started:
		return result.run, result.err
	case <-ctx.Done():
		return store.JobRun{}, ctx.Err()
	}
}

func (s *Service) execute(ctx context.Context, request startRequest) {
	ctx, release, err := s.active.claim(ctx, request.jobID)
	if err != nil {
		s.reportStart(request, store.JobRun{}, err)
		return
	}
	job, run, err := s.startRun(ctx, request)
	if err != nil && ctx.Err() != nil {
		err = context.Cause(ctx)
	}
	if err != nil {
		release()
		s.reportStart(request, run, err)
		return
	}
	s.reportStart(request, run, nil)
	if request.isReturn() && s.asksAgain(ctx, job, run) {
		release()
		return
	}
	result := s.perform(ctx, job, run, request.cause)
	if result.waits {
		release()
		s.publish(job.ID)
		time.AfterFunc(reloadWait, s.lookAtWaits)
		return
	}
	recorded := s.record(ctx, job, run.ID, result)
	isNews := ctx.Err() == nil && result.isNews(job)
	release()
	if recorded {
		s.publish(request.jobID)
		s.tellEnd(job.ID, result.failed, isNews)
	}
}

func (s *Service) startRun(ctx context.Context, request startRequest) (job store.Job, run store.JobRun, err error) {
	if request.trigger != triggerSchedule {
		return s.begin(ctx, request)
	}
	wanted := s.dependencies.Now()
	retry(ctx, func() (done bool) {
		if s.dependencies.Now().Sub(wanted).Abs() > lateLimit {
			err = errTooLate
			return true
		}
		job, run, err = s.begin(ctx, request)
		if err == nil || isExpectedSkip(err) || ctx.Err() != nil {
			return true
		}
		s.dependencies.Logger.Warn("start a job, trying again", "job", request.jobID, "error", err)
		return false
	})
	return job, run, err
}

func retry(ctx context.Context, attempt func() (done bool)) {
	for wait := shortestRetry; !attempt(); wait = min(2*wait, longestRetry) {
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}

func (s *Service) reportStart(request startRequest, run store.JobRun, err error) {
	switch {
	case request.started != nil:
		request.started <- startResult{run: run, err: err}
	case errors.Is(err, errAlreadyRunning) && request.trigger == triggerSchedule:
		s.dependencies.Logger.Info("skip a job that is still running", "job", request.jobID)
	case err != nil && !isExpectedSkip(err):
		s.dependencies.Logger.Error("start a job", "job", request.jobID, "error", err)
	}
}

func isExpectedSkip(err error) bool {
	return errors.Is(err, core.ErrNotFound) || errors.Is(err, errDisabled) || errors.Is(err, errWaitsForYes) || errors.Is(err, errNothingWaits) || errors.Is(err, errAlreadyRunning) || errors.Is(err, context.Canceled)
}

func (s *Service) begin(ctx context.Context, request startRequest) (job store.Job, run store.JobRun, err error) {
	ctx, cancel := context.WithTimeout(ctx, storeTimeout)
	defer cancel()
	now := s.dependencies.Now()
	err = pgx.BeginFunc(ctx, s.dependencies.Database, func(transaction pgx.Tx) error {
		queries := s.queries.WithTx(transaction)
		if job, err = queries.GetJobForRun(ctx, request.jobID); err != nil {
			return missing(err)
		}
		if request.trigger == triggerSchedule && !job.Enabled {
			return errDisabled
		}
		if err := refusalOf(job, request.cause); err != nil {
			return err
		}
		waiting, isFound, err := s.waitingRunFor(ctx, queries, job, request.trigger)
		if err != nil || isFound {
			run = waiting
			return err
		}
		if _, err = queries.FailRunningRuns(ctx, store.FailRunningRunsParams{JobID: &request.jobID, Message: lostMessage, At: now}); err != nil {
			return fmt.Errorf("close a lost job run: %w", err)
		}
		if run, err = queries.StartRun(ctx, store.StartRunParams{JobID: request.jobID, Trigger: request.trigger, StartedBy: request.by.String(), StartedByTexts: request.by, At: now}); err != nil {
			return fmt.Errorf("store a job run: %w", err)
		}
		if err := queries.FoldRuns(ctx, store.FoldRunsParams{JobID: request.jobID, Newest: newestRuns}); err != nil {
			return fmt.Errorf("fold the runs of a job that ended the same way: %w", err)
		}
		return queries.TrimRuns(ctx, store.TrimRunsParams{JobID: request.jobID, Keep: keptRuns})
	})
	return job, run, err
}

func (s *Service) record(ctx context.Context, job store.Job, runID uuid.UUID, result outcome) (recorded bool) {
	retry(ctx, func() (done bool) {
		var err error
		if recorded, err = s.finish(context.WithoutCancel(ctx), job, runID, result); err != nil {
			s.dependencies.Logger.Error("record a job run", "job", job.ID, "run", runID, "error", err)
		}
		return err == nil
	})
	return recorded
}

func (s *Service) finish(ctx context.Context, job store.Job, runID uuid.UUID, result outcome) (recorded bool, err error) {
	ctx, cancel := context.WithTimeout(ctx, storeTimeout)
	defer cancel()
	status := statusSucceeded
	if result.failed {
		status = statusFailed
	}
	err = pgx.BeginFunc(ctx, s.dependencies.Database, func(transaction pgx.Tx) error {
		queries := s.queries.WithTx(transaction)
		if result.healthy != nil {
			err := queries.StoreHealth(ctx, store.StoreHealthParams{ID: job.ID, Healthy: *result.healthy, Parameters: job.Parameters})
			if err != nil {
				return err
			}
		}
		count, err := queries.FinishRun(ctx, store.FinishRunParams{
			JobID: job.ID, ID: runID, Status: status, Message: printable(result.message), At: s.dependencies.Now(), WasAway: result.away,
		})
		if err != nil {
			return err
		}
		recorded = count > 0
		return s.storeEnd(ctx, queries, job.ID, runID, result.command)
	})
	return recorded, err
}

func missing(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return core.ErrNotFound
	}
	return fmt.Errorf("read a job: %w", err)
}

func printable(message string) string {
	kept := strings.Map(func(character rune) rune {
		if unicode.IsPrint(character) {
			return character
		}
		return -1
	}, strings.ToValidUTF8(message, ""))
	if characters := []rune(kept); len(characters) > messageLimit {
		return string(characters[:messageLimit])
	}
	return kept
}
