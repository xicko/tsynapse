package jobs

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/jobs/store"
)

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
	lastRuns := make(map[uuid.UUID]JobRun, len(runs))
	for _, run := range runs {
		lastRuns[run.JobID] = s.presentRun(run)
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
	}
	if row.EndsAt != nil || row.MostRuns != nil {
		job.Limits = &JobLimits{EndsAt: row.EndsAt, MostRuns: row.MostRuns}
	}
	if row.Kind == kindAgentPrompt {
		job.NextRunAt = row.DueAt
		return job, nil
	}
	if row.Enabled {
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
		Status:     row.Status,
		Message:    row.Message,
		StartedAt:  row.StartedAt,
		FinishedAt: row.FinishedAt,
		SessionID:  row.SessionID,
		WokenAt:    row.WokenAt,
		Delivery:   s.deliveryOf(row),
	}
	if row.RunCount > 1 {
		run.Count, run.LastStartedAt, run.WokenAt = row.RunCount, row.LastStartedAt, nil
	}
	return run
}
