package jobs

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/wording"
)

func (s *Service) Startable(ctx context.Context, jobID uuid.UUID) (core.ActionTarget, error) {
	job, err := s.queries.GetJob(ctx, jobID)
	if err != nil {
		return core.ActionTarget{}, missing(err)
	}
	return core.ActionTarget{Name: wording.AsIs(job.Name), StartsAgent: job.Kind == kindAgentPrompt}, nil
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

func (s *Service) Start(ctx context.Context, jobID uuid.UUID, source core.ActionSource) (computerID string, err error) {
	_, err = s.startNow(ctx, jobID, cause{trigger: string(source.Kind), by: source.Name})
	switch {
	case errors.Is(err, core.ErrNotFound):
		return "", err
	case err != nil:
		return "", startProblem(err)
	}
	if computerID, err = s.computerOf(ctx, jobID); err != nil {
		s.dependencies.Logger.Error("find out on which computer a job works", "job", jobID, "error", err)
	}
	return computerID, nil
}

func (s *Service) computerOf(ctx context.Context, jobID uuid.UUID) (string, error) {
	job, err := s.queries.GetJob(ctx, jobID)
	if err != nil {
		return "", missing(err)
	}
	wanted, err := definitionOf(job)
	switch {
	case err != nil:
		return "", err
	case wanted.parameters.Command != nil:
		return wanted.parameters.Command.NodeID, nil
	case wanted.parameters.Agent != nil:
		return s.dependencies.Prompts.ComputerOf(ctx, promptOf(wanted, uuid.UUID{}, makerOf(job)))
	default:
		return "", nil
	}
}
