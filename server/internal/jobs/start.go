package jobs

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
)

func (s *Service) Startable(ctx context.Context, jobID uuid.UUID) (core.ActionTarget, error) {
	job, err := s.queries.GetJob(ctx, jobID)
	if err != nil {
		return core.ActionTarget{}, missing(err)
	}
	return core.ActionTarget{Name: job.Name, StartsAgent: job.Kind == kindAgentPrompt}, nil
}

func (s *Service) MayStart(ctx context.Context, jobID uuid.UUID) error {
	job, err := s.queries.GetJob(ctx, jobID)
	if err != nil {
		return missing(err)
	}
	if refusal := refusalOf(job, cause{trigger: triggerManual}); refusal != nil {
		return startProblem(refusal)
	}
	return nil
}

func (s *Service) Start(ctx context.Context, jobID uuid.UUID, source core.ActionSource) error {
	_, err := s.startNow(ctx, jobID, cause{trigger: string(source.Kind), by: source.Name})
	if err == nil || errors.Is(err, core.ErrNotFound) {
		return err
	}
}
