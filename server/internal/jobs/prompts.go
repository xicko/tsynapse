package jobs

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"tailscale.com/tstime"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/jobs/store"
	"github.com/xicko/tsynapse/server/internal/poke"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	statusSkipped = "skipped"

	overDone     = "done"
	overEnded    = "ended"
	overRuns     = "runs"
	overFailures = "failures"
	overGone     = "gone"

	followInterval = 15 * time.Second
	followPause    = 200 * time.Millisecond
	followTimeout  = 2 * time.Minute
	failuresInRow  = 3
	doneKeptFor    = 30 * 24 * time.Hour

	longestLateness = 49 * time.Hour

	hubWasOff = "the hub was off at that time"
	turnedOff = "its schedule was turned off"

	scheduleDeleted = "its schedule was deleted"
)

var errSentAlready = errors.New("this prompt was sent already, write a new one")

func (s *Service) expectPrompts() {
	poke.Send(s.prompted)
}

func (s *Service) runPrompts(ctx context.Context) {
	var running sync.WaitGroup
	defer running.Wait()
	for {
		wait, err := s.sweepPrompts(ctx, &running)
		if err != nil && ctx.Err() == nil {
			s.dependencies.Logger.Error("send the scheduled prompts", "error", err)
			wait = reloadWait
		}
		select {
		case <-ctx.Done():
			return
		case <-s.prompted:
		case <-s.promptsMoved():
			tstime.Sleep(ctx, followPause)
		case <-time.After(wait):
		}
	}
}

func (s *Service) promptsMoved() <-chan struct{} {
	if s.dependencies.Prompts == nil {
		return nil
	}
	return s.dependencies.Prompts.PromptsMoved()
}

func (s *Service) sweepPrompts(ctx context.Context, running *sync.WaitGroup) (time.Duration, error) {
	ctx, cancel := context.WithTimeout(ctx, storeTimeout)
	defer cancel()
	now := s.dependencies.Now()
	due, err := s.queries.ListDuePrompts(ctx, now)
	if err != nil {
		return 0, fmt.Errorf("list the prompts that are due: %w", err)
	}
	for _, jobID := range due {
		if err := s.takeDue(ctx, jobID, now); err != nil {
			return 0, fmt.Errorf("begin the run of job %s: %w", jobID, err)
		}
		s.publish(jobID)
	}
	open, err := s.queries.ListOpenPromptRuns(ctx)
	if err != nil {
		return 0, fmt.Errorf("list the prompts that are on their way: %w", err)
	}
	for _, run := range open {
		s.followInTurn(ctx, running, run)
	}
	gone, err := s.queries.DeleteDoneJobs(ctx, new(now.Add(-doneKeptFor)))
	if err != nil {
		return 0, fmt.Errorf("delete prompts that went out long ago: %w", err)
	}
	for _, jobID := range gone {
		s.publish(jobID)
	}
	return s.untilNextPrompt(ctx, now, len(open) > 0)
}

func (s *Service) untilNextPrompt(ctx context.Context, now time.Time, follows bool) (time.Duration, error) {
	wait := longestWait
	if follows {
		wait = followInterval
	}
	next, err := s.queries.NextDuePrompt(ctx)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && next == nil {
		return wait, nil
	}
	if err != nil {
		return 0, fmt.Errorf("read when the next prompt is due: %w", err)
	}
	return max(min(wait, next.Sub(now)), 0), nil
}

func (s *Service) takeDue(ctx context.Context, jobID uuid.UUID, now time.Time) error {
	return pgx.BeginFunc(ctx, s.dependencies.Database, func(transaction pgx.Tx) error {
		queries := s.queries.WithTx(transaction)
		job, err := queries.GetJobForUpdate(ctx, jobID)
		if errors.Is(err, pgx.ErrNoRows) || err == nil && (!job.Enabled || job.DueAt == nil || job.DueAt.After(now)) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("read a job: %w", err)
		}
		wanted, err := definitionOf(job)
		if err != nil {
			return err
		}
		if err := queries.SetJobDue(ctx, store.SetJobDueParams{ID: jobID, DueAt: wanted.dueAfter(now)}); err != nil {
			return fmt.Errorf("note when a prompt is due again: %w", err)
		}
		_, err = queries.GetOpenRun(ctx, jobID)
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		return s.openRun(ctx, queries, jobID, cause{trigger: triggerSchedule}, wanted.waitsUntil(wanted.lastDue(*job.DueAt, now), now), now)
	})
}

func (s *Service) openRun(ctx context.Context, queries *store.Queries, jobID uuid.UUID, why cause, until, now time.Time) error {
	if _, err := queries.StartPromptRun(ctx, store.StartPromptRunParams{JobID: jobID, Trigger: why.trigger, StartedBy: why.by.String(), StartedByTexts: why.by, At: now, WaitUntil: until}); err != nil {
		return fmt.Errorf("store a job run: %w", err)
	}
	if err := queries.FoldRuns(ctx, store.FoldRunsParams{JobID: jobID, Newest: newestRuns}); err != nil {
		return fmt.Errorf("fold the runs of a job that ended the same way: %w", err)
	}
	return queries.TrimRuns(ctx, store.TrimRunsParams{JobID: jobID, Keep: keptRuns})
}

func (d *definition) dueAfter(now time.Time) *time.Time {
	if d.runAt != nil {
		return nil
	}
	return d.next(now)
}

func (d *definition) lastDue(dueAt, now time.Time) time.Time {
	from := now.Add(-longestLateness)
	if d.runAt != nil || !dueAt.Before(now) {
		return dueAt
	}
	if from.After(dueAt) {
		dueAt = from
	}
	for {
		next := d.next(dueAt)
		if next == nil || next.After(now) {
			return dueAt
		}
		dueAt = *next
	}
}

func (d *definition) waitsUntil(dueAt, now time.Time) time.Time {
	agent := d.parameters.Agent.withDefaults()
	until := dueAt.Add(time.Duration(agent.WaitHours) * time.Hour)
	if agent.WhenAway == whenAwaySkip && now.Sub(dueAt) > lateLimit {
		until = dueAt.Add(lateLimit)
	}
	if d.limits.EndsAt != nil && d.limits.EndsAt.Before(until) {
		until = *d.limits.EndsAt
	}
	return until
}

func (s *Service) startNow(ctx context.Context, jobID uuid.UUID, why cause) (store.JobRun, error) {
	job, err := s.queries.GetJob(ctx, jobID)
	if err != nil {
		return store.JobRun{}, missing(err)
	}
	if job.Kind == kindCommand {
		return s.pressCommand(ctx, jobID, why)
	}
	if job.Kind != kindAgentPrompt {
		return s.requestStart(ctx, jobID, why)
	}
	run, err := s.openNow(ctx, jobID, why)
	if err != nil {
		return store.JobRun{}, err
	}
	s.recordPrompt(ctx, job)
	s.announceChange(jobID)
	return run, nil
}

func (s *Service) openNow(ctx context.Context, jobID uuid.UUID, why cause) (run store.JobRun, err error) {
	now := s.dependencies.Now()
	err = pgx.BeginFunc(ctx, s.dependencies.Database, func(transaction pgx.Tx) error {
		queries := s.queries.WithTx(transaction)
		job, err := queries.GetJobForUpdate(ctx, jobID)
		if err != nil {
			return missing(err)
		}
		wanted, err := definitionOf(job)
		if err != nil {
			return err
		}
		if wanted.parameters.Agent == nil || wanted.parameters.Agent.Text == "" {
			return errSentAlready
		}
		if _, err := queries.GetOpenRun(ctx, jobID); !errors.Is(err, pgx.ErrNoRows) {
			return cmp.Or(err, errAlreadyRunning)
		}
		wanted.limits = JobLimits{}
		if job.RunAt != nil {
			if err := queries.SetJobDue(ctx, store.SetJobDueParams{ID: jobID}); err != nil {
				return fmt.Errorf("send a prompt before its time: %w", err)
			}
		}
		if err := s.openRun(ctx, queries, jobID, why, wanted.waitsUntil(now, now), now); err != nil {
			return err
		}
		run, err = queries.GetOpenRun(ctx, jobID)
		return err
	})
	return run, err
}

func (s *Service) followInTurn(ctx context.Context, running *sync.WaitGroup, run store.JobRun) {
	claimed, release, err := s.active.claim(context.WithoutCancel(ctx), run.JobID)
	if err != nil {
		return
	}
	running.Go(func() {
		defer release()
		following, cancel := context.WithTimeout(claimed, followTimeout)
		defer cancel()
		if err := s.follow(following, run.JobID, run.ID); err != nil && !errors.Is(err, context.Canceled) {
			s.dependencies.Logger.Error("follow a scheduled prompt", "job", run.JobID, "run", run.ID, "error", err)
		}
	})
}

func (s *Service) follow(ctx context.Context, jobID, runID uuid.UUID) error {
	run, job, err := s.openPrompt(ctx, jobID)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && run.ID != runID {
		return nil
	}
	if err != nil {
		return err
	}
	wanted, err := definitionOf(job)
	if err != nil {
		return err
	}
	now := s.dependencies.Now()
	if run.WaitUntil != nil && now.After(*run.WaitUntil) {
		if calledOff, err := s.callOff(ctx, run, cmp.Or(run.Message, hubWasOff)); calledOff || err != nil {
			return err
		}
	}
	prompt := promptOf(wanted, run.ID, makerOf(job))
	prompt.Begun = run.SessionID != "" && prompt.SessionID == ""
	progress, err := s.dependencies.Prompts.DeliverPrompt(ctx, prompt)
	if err != nil {
		return fmt.Errorf("hand a prompt to an agent: %w", err)
	}
	if _, _, err := s.openPrompt(ctx, jobID); errors.Is(err, pgx.ErrNoRows) {
		return s.callOffDeleted(ctx, runID)
	}
	if progress.State == core.PromptWaits {
		return s.keepWaiting(ctx, job, run, progress, *wanted.parameters.Agent, now)
	}
	return s.noteProgress(ctx, run, progress)
}

func (s *Service) keepWaiting(ctx context.Context, job store.Job, run store.JobRun, progress core.PromptProgress, agent AgentPrompt, now time.Time) error {
	reason := ""
	isTurnedOff := !job.Enabled && run.Trigger == triggerSchedule
	if progress.Away && agent.Wake && !isTurnedOff {
		progress.Reason = s.wakeFor(identity.WithCaller(ctx, makerOf(job)), run, progress, now)
	}
	switch {
	case isTurnedOff:
		reason = turnedOff
	case progress.Away && agent.WhenAway == whenAwaySkip && now.Sub(run.StartedAt) >= lateLimit:
		reason = progress.Reason
	}
	if reason != "" {
		if calledOff, err := s.callOff(ctx, run, reason); calledOff || err != nil {
			return err
		}
	}
	return s.noteProgress(ctx, run, progress)
}

func (s *Service) callOff(ctx context.Context, run store.JobRun, reason string) (bool, error) {
	calledOff, err := s.dependencies.Prompts.CallOffPrompt(ctx, run.ID, reason)
	if err != nil {
		return false, fmt.Errorf("call off a prompt: %w", err)
	}
	if !calledOff {
		return false, nil
	}
	return true, s.settleRun(ctx, run, core.PromptProgress{State: core.PromptDropped, Reason: reason})
}

func (s *Service) openPrompt(ctx context.Context, jobID uuid.UUID) (run store.JobRun, job store.Job, err error) {
	if run, err = s.queries.GetOpenPromptRun(ctx, jobID); err != nil {
		return run, job, fmt.Errorf("read the open run of a job: %w", err)
	}
	if job, err = s.queries.GetJob(ctx, jobID); err != nil {
		return run, job, fmt.Errorf("read a job: %w", err)
	}
	return run, job, nil
}

func (s *Service) callOffDeleted(ctx context.Context, runID uuid.UUID) error {
	if _, err := s.dependencies.Prompts.CallOffPrompt(ctx, runID, scheduleDeleted); err != nil {
		return fmt.Errorf("call off a prompt whose schedule was deleted: %w", err)
	}
	return nil
}

func (s *Service) noteProgress(ctx context.Context, run store.JobRun, progress core.PromptProgress) error {
	if !slices.Contains([]core.PromptState{core.PromptWaits, core.PromptWorks}, progress.State) {
		return s.settleRun(ctx, run, progress)
	}
	changed, err := s.queries.NoteRunProgress(ctx, store.NoteRunProgressParams{
		JobID: run.JobID, ID: run.ID, SessionID: progress.SessionID, Message: shorten.Printable(progress.Reason, messageLimit),
	})
	if err != nil {
		return fmt.Errorf("note how far a job run is: %w", err)
	}
	if changed > 0 {
		s.publish(run.JobID)
	}
	return nil
}

func (s *Service) settleRun(ctx context.Context, run store.JobRun, progress core.PromptProgress) error {
	var ended ending
	var isSettled bool
	err := pgx.BeginFunc(ctx, s.dependencies.Database, func(transaction pgx.Tx) error {
		queries := s.queries.WithTx(transaction)
		job, err := queries.GetJobForUpdate(ctx, run.JobID)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("read a job: %w", err)
		}
		finished, err := queries.FinishPromptRun(ctx, store.FinishPromptRunParams{
			JobID: run.JobID, ID: run.ID, Status: statusOf(progress.State), Message: shorten.Printable(progress.Reason, messageLimit),
			SessionID: progress.SessionID, At: s.dependencies.Now(),
		})
		if err != nil || finished == 0 {
			return err
		}
		isSettled = true
		ended, err = endingOf(job, run.Trigger, progress)
		if err != nil {
			return err
		}
		return queries.SettleJob(ctx, store.SettleJobParams{
			ID: job.ID, RunsMade: ended.runsMade, FailuresInRow: ended.failures, Parameters: ended.parameters, Over: ended.over, At: s.dependencies.Now(),
		})
	})
	if err != nil {
		return fmt.Errorf("record a job run: %w", err)
	}
	if !ended.tells.IsEmpty() {
		s.tellOver(ctx, ended)
	}
	s.publish(run.JobID)
	if isSettled {
		s.tellEnd(run.JobID, progress.State == core.PromptFailed, progress.State != core.PromptDropped)
	}
	return nil
}

func statusOf(state core.PromptState) string {
	switch state {
	case core.PromptFinished:
		return statusSucceeded
	case core.PromptDropped:
		return statusSkipped
	default:
		return statusFailed
	}
}

func withoutText(job store.Job) ([]byte, error) {
	parameters, err := parametersOf(job)
	if err != nil || parameters.Agent == nil {
		return job.Parameters, err
	}
	parameters.Agent.Text = ""
	encoded, err := json.Marshal(parameters)
	if err != nil {
		return nil, fmt.Errorf("encode the parameters of a job: %w", err)
	}
	return encoded, nil
}
