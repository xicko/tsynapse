package jobs

import (
	"cmp"
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/jobs/store"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const stoppedAfter = "it was stopped after "

type presented struct {
	id  uuid.UUID
	job Job
}

func (s *Service) present(ctx context.Context, rows ...store.Job) ([]presented, error) {
	jobIDs := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		jobIDs = append(jobIDs, row.ID)
	}
	runs, err := s.queries.ListLastRuns(ctx, jobIDs)
	if err != nil {
		return nil, fmt.Errorf("read the last runs: %w", err)
	}
	shown := make([]JobRun, len(runs))
	for index, run := range runs {
		shown[index] = s.presentRun(run)
	}
	if err := s.markOutputs(ctx, commandsAmong(rows...), shown); err != nil {
		return nil, err
	}
	lastRuns := make(map[uuid.UUID]JobRun, len(runs))
	for index, run := range runs {
		lastRuns[run.JobID] = shown[index]
	}
	items := make([]presented, 0, len(rows))
	for _, row := range rows {
		job, err := s.presentJob(row)
		if err != nil {
			return nil, err
		}
		if run, found := lastRuns[row.ID]; found {
			job.LastRun = &run
		}
		items = append(items, presented{id: row.ID, job: job})
	}
	return items, nil
}

func commandsAmong(rows ...store.Job) []uuid.UUID {
	var found []uuid.UUID
	for _, row := range rows {
		if row.Kind == kindCommand {
			found = append(found, row.ID)
		}
	}
	return found
}

func (s *Service) presentJob(row store.Job) (Job, error) {
	parameters, err := parametersOf(row)
	if err != nil {
		return Job{}, err
	}
	job := Job{
		ID:         row.ID.String(),
		Name:       row.Name,
		Kind:       row.Kind,
		Schedule:   row.Schedule,
		TimeZone:   row.TimeZone,
		Parameters: parameters,
		Enabled:    row.Enabled,
		Healthy:    row.Healthy,
		RunAt:      row.RunAt,
		RunsMade:   row.RunsMade,
		Over:       row.Over,
		CreatedAt:  row.CreatedAt,
		UpdatedAt:  row.UpdatedAt,

		WaitsForYes: row.Kind == kindCommand && row.AllowedAt == nil,
	}
	if row.EndsAt != nil || row.MostRuns != nil {
		job.Limits = &JobLimits{EndsAt: row.EndsAt, MostRuns: row.MostRuns}
	}
	if row.Kind == kindAgentPrompt {
		job.NextRunAt = row.DueAt
		return job, nil
	}
	if row.Enabled && !job.WaitsForYes {
		if entry, err := newTiming(row.ID, row.Schedule, row.TimeZone); err == nil {
			next := entry.next(s.dependencies.Now())
			job.NextRunAt = &next
		}
	}
	return job, nil
}

func (s *Service) presentRun(row store.JobRun) JobRun {
	run := JobRun{
		ID:         row.ID.String(),
		Trigger:    row.Trigger,
		StartedBy:  cmp.Or(row.StartedByTexts.String(), row.StartedBy),
		Status:     row.Status,
		Message:    row.Message,
		StartedAt:  row.StartedAt,
		FinishedAt: row.FinishedAt,
		ExitCode:   row.ExitCode,
		SessionID:  row.SessionID,
		WokenAt:    row.WokenAt,
		Delivery:   s.deliveryOf(row),

		ComputerAway: row.WasAway,
		starter:      row.StartedByTexts,
	}
	if row.WaitsIn != nil {
		run.Waited, run.WaitUntil, run.AsksSince = row.RunCount <= 1, row.WaitUntil, row.AskedAt
	}
	if row.RunCount > 1 {
		run.Count, run.LastStartedAt, run.WokenAt = row.RunCount, row.LastStartedAt, nil
	}
	return run
}

func (r JobRun) ToldIn(reader wording.Language) any {
	isPrinted := r.ExitCode != nil && !strings.HasPrefix(r.Message, stoppedAfter)
	if !isPrinted {
		r.Message = wording.Known(r.Message).In(reader)
	}
	r.StartedBy = cmp.Or(r.starter.In(reader), r.StartedBy)
	return r
}
