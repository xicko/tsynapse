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
	if refusal := refusalOf(job, startRequest{trigger: triggerManual}); refusal != nil {
		return startProblem(refusal)
	}
	return nil
}

func (s *Service) Start(ctx context.Context, jobID uuid.UUID) error {
	_, err := s.startByHand(ctx, jobID, false)
	if err == nil || errors.Is(err, core.ErrNotFound) {
		return err
	}
	return startProblem(err)
}
