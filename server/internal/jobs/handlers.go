package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/httpx"
	"github.com/xicko/tsynapse/server/internal/jobs/store"
)

const uniqueViolation = "23505"

func (s *Service) list(ctx context.Context, input *core.PageInput) (*core.Output[core.Page[Job]], error) {
	before, err := core.DecodeCursor(input.Cursor)
	if err != nil {
		return nil, err
	}
	rows, err := s.queries.ListJobs(ctx, store.ListJobsParams{Before: before, RowLimit: int64(input.Limit) + 1})
	if err != nil {
		return nil, fmt.Errorf("list jobs: %w", err)
	}
	items, err := s.present(ctx, rows...)
	if err != nil {
		return nil, err
	}
	page := core.NewPage(items, input.Limit,
		func(item presented) Job { return item.job },
		func(item presented) uuid.UUID { return item.id })
	return &core.Output[core.Page[Job]]{Body: page}, nil
}

func (s *Service) create(ctx context.Context, input *CreateJobInput) (*core.Created[Job], error) {
	now := s.dependencies.Now()
	wanted := definition{
		name:       input.Body.Name,
		kind:       input.Body.Kind,
		schedule:   input.Body.Schedule,
		timeZone:   input.Body.TimeZone,
		parameters: input.Body.Parameters,
		enabled:    *input.Body.Enabled,
		runAt:      input.Body.RunAt,
		limits:     limitsFrom(input.Body.Limits),
	}
	if err := wanted.check(now); err != nil {
		return nil, err
	}
	planned, err := s.planned(ctx, &wanted, now)
	if err != nil {
		return nil, err
	}
	parameters, err := json.Marshal(wanted.parameters)
	if err != nil {
		return nil, fmt.Errorf("encode the parameters of a job: %w", err)
	}
	count, err := s.queries.CountJobs(ctx)
	if err != nil {
		return nil, fmt.Errorf("count the jobs: %w", err)
	}
	if count >= jobLimit {
		return nil, huma.Error409Conflict(fmt.Sprintf("there are already %d jobs, delete one first", count))
	}
	row, err := s.queries.CreateJob(ctx, store.CreateJobParams{
		Name:       wanted.name,
		Kind:       wanted.kind,
		Schedule:   wanted.schedule,
		TimeZone:   wanted.timeZone,
		Parameters: parameters,
		Enabled:    wanted.enabled,
		At:         now,
		RunAt:      wanted.runAt,
		DueAt:      planned.dueAt,
		EndsAt:     wanted.limits.EndsAt,
		MostRuns:   wanted.limits.MostRuns,
		CreatedBy:  planned.maker.DeviceID,
		Login:      planned.maker.Login,
		Tags:       planned.maker.Tags,
		AllowedAt:  planned.allowedAt,
		AllowedBy:  planned.allowedBy,
	})
	if err != nil {
		return nil, storeProblem("create a job", err)
	}
	s.recordPrompt(ctx, row)
	s.settleYes(ctx, row, nil)
	s.announceChange(row.ID)
	items, err := s.present(ctx, row)
	if err != nil {
		return nil, err
	}
	return &core.Created[Job]{Location: httpx.BasePath + "/jobs/" + row.ID.String(), Body: items[0].job}, nil
}

func (s *Service) get(ctx context.Context, input *PathInput) (*core.Output[Job], error) {
	row, err := s.find(ctx, input.JobID)
	if err != nil {
		return nil, err
	}
	return s.answer(ctx, row)
}

func (s *Service) update(ctx context.Context, input *UpdateJobInput) (*core.Output[Job], error) {
	jobID, err := parseID(input.JobID)
	if err != nil {
		return nil, err
	}
	var row store.Job
	var allowedBefore *time.Time
	var endsWait bool
	err = pgx.BeginFunc(ctx, s.dependencies.Database, func(transaction pgx.Tx) error {
		queries := s.queries.WithTx(transaction)
		current, err := queries.GetJobForUpdate(ctx, jobID)
		if err != nil {
			return missing(err)
		}
		allowedBefore = current.AllowedAt
		if row, err = s.applyChanges(ctx, queries, current, input); err != nil {
			return err
		}
		endsWait, err = s.endChangedWait(ctx, queries, current, row)
		return err
	})
	if err != nil {
		return nil, storeProblem("change a job", err)
	}
	if endsWait {
		s.active.cancel(row.ID, errWaitsNoLonger)
		s.dependencies.Push.Withdraw(endKey(row.ID))
	}
	s.recordPrompt(ctx, row)
	s.settleYes(ctx, row, allowedBefore)
	s.announceChange(row.ID)
	return s.answer(ctx, row)
}

func (s *Service) applyChanges(ctx context.Context, queries *store.Queries, current store.Job, input *UpdateJobInput) (store.Job, error) {
	wanted, err := definitionOf(current)
	if err != nil {
		return store.Job{}, err
	}
	replace(&wanted.name, input.Body.Name)
	replace(&wanted.schedule, input.Body.Schedule)
	replace(&wanted.timeZone, input.Body.TimeZone)
	replace(&wanted.parameters, input.Body.Parameters)
	replace(&wanted.enabled, input.Body.Enabled)
	wanted.replaceTimes(input)
	now := s.dependencies.Now()
	if err := wanted.check(now); err != nil {
		return store.Job{}, err
	}
	planned, err := s.plannedAgain(ctx, &wanted, current, input, now)
	if err != nil {
		return store.Job{}, err
	}
	parameters, err := json.Marshal(wanted.parameters)
	if err != nil {
		return store.Job{}, fmt.Errorf("encode the parameters of a job: %w", err)
	}
	return queries.UpdateJob(ctx, store.UpdateJobParams{
		ID:         current.ID,
		Name:       wanted.name,
		Schedule:   wanted.schedule,
		TimeZone:   wanted.timeZone,
		Parameters: parameters,
		Enabled:    wanted.enabled,
		At:         now,
		RunAt:      wanted.runAt,
		DueAt:      planned.dueAt,
		EndsAt:     wanted.limits.EndsAt,
		MostRuns:   wanted.limits.MostRuns,
		BeginsAnew: planned.beginsAnew,
		CreatedBy:  planned.maker.DeviceID,
		Login:      planned.maker.Login,
		Tags:       planned.maker.Tags,
		AllowedAt:  planned.allowedAt,
		AllowedBy:  planned.allowedBy,
	})
}

func (s *Service) remove(ctx context.Context, input *PathInput) (*core.Empty, error) {
	jobID, err := parseID(input.JobID)
	if err != nil {
		return nil, err
	}
	open, _, err := s.openPrompt(ctx, jobID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	count, err := s.queries.DeleteJob(ctx, jobID)
	if err != nil {
		return nil, fmt.Errorf("delete a job: %w", err)
	}
	if count == 0 {
		return nil, notFound()
	}
	s.active.cancelDeleted(jobID)
	s.dependencies.Push.Withdraw(yesKey(jobID), endKey(jobID))
	s.announceChange(jobID)
	if open.ID != uuid.Nil {
		return &core.Empty{}, s.callOffDeleted(ctx, open.ID)
	}
	return &core.Empty{}, nil
}

func (s *Service) listRuns(ctx context.Context, input *RunsInput) (*core.Output[core.Page[JobRun]], error) {
	before, err := core.DecodeCursor(input.Cursor)
	if err != nil {
		return nil, err
	}
	job, err := s.find(ctx, input.JobID)
	if err != nil {
		return nil, err
	}
	rows, err := s.queries.ListRuns(ctx, store.ListRunsParams{JobID: job.ID, Before: before, RowLimit: int64(input.Limit) + 1})
	if err != nil {
		return nil, fmt.Errorf("list the runs of a job: %w", err)
	}
	page := core.NewPage(rows, input.Limit, s.presentRun, func(row store.JobRun) uuid.UUID { return row.ID })
	if err := s.markOutputs(ctx, commandsAmong(job), page.Items); err != nil {
		return nil, err
	}
	return &core.Output[core.Page[JobRun]]{Body: page}, nil
}

func (s *Service) runNow(ctx context.Context, input *RunJobInput) (*core.Output[JobRun], error) {
	jobID, err := parseID(input.JobID)
	if err != nil {
		return nil, err
	}
	run, err := s.startNow(ctx, jobID, cause{trigger: triggerManual, confirmed: input.isConfirmed()})
	if err != nil {
		return nil, startProblem(err)
	}
	return &core.Output[JobRun]{Body: s.presentRun(run)}, nil
}

func (s *Service) find(ctx context.Context, text string) (store.Job, error) {
	jobID, err := parseID(text)
	if err != nil {
		return store.Job{}, err
	}
	row, err := s.queries.GetJob(ctx, jobID)
	if err != nil {
		return store.Job{}, storeProblem("read a job", err)
	}
	return row, nil
}

func (s *Service) answer(ctx context.Context, row store.Job) (*core.Output[Job], error) {
	items, err := s.present(ctx, row)
	if err != nil {
		return nil, err
	}
	return &core.Output[Job]{Body: items[0].job}, nil
}

func parseID(text string) (uuid.UUID, error) {
	id, err := uuid.Parse(text)
	if err != nil {
		return uuid.UUID{}, notFound()
	}
	return id, nil
}

func replace[T any](current, wanted *T) {
	if wanted != nil {
		*current = *wanted
	}
}

func notFound() error {
	return huma.Error404NotFound("there is no such job")
}

func startProblem(err error) error {
	switch {
	case errors.Is(err, core.ErrNotFound):
		return notFound()
	case errors.Is(err, errAlreadyRunning), errors.Is(err, errSentAlready), errors.Is(err, errWaitsForYes), errors.Is(err, errAsksFirst):
		return huma.Error409Conflict(err.Error())
	case errors.Is(err, context.Canceled):
		return huma.Error503ServiceUnavailable("the hub is stopping")
	default:
		return fmt.Errorf("start a job: %w", err)
	}
}

func storeProblem(action string, err error) error {
	var known huma.StatusError
	var refused *pgconn.PgError
	switch {
	case errors.As(err, &known):
		return err
	case errors.Is(err, core.ErrNotFound), errors.Is(err, pgx.ErrNoRows):
		return notFound()
	case errors.As(err, &refused) && refused.Code == uniqueViolation:
		return huma.Error409Conflict("a job with this name already exists",
			&huma.ErrorDetail{Location: "body.name", Message: "another job already has this name"})
	default:
		return fmt.Errorf("%s: %w", action, err)
	}
}
