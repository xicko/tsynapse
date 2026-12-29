package care

import (
	"context"
	"fmt"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/care/store"
	"github.com/xicko/tsynapse/server/internal/core"
)

const settleAction = "problems.settle"

type SettleProblemInput struct {
	Kind string `path:"kind" maxLength:"64"`
}

func (s *Service) settle(ctx context.Context, input *SettleProblemInput) (*core.Empty, error) {
	check, isKnown := s.find(input.Kind)
	if !isKnown || check.Settle == nil {
		return nil, huma.Error404NotFound("the hub closes this kind of problem by itself")
	}
	if err := check.Settle(ctx); err != nil {
		return nil, fmt.Errorf("settle a problem: %w", err)
	}
	if _, err := s.queries.CloseProblems(ctx, store.CloseProblemsParams{Now: s.dependencies.Now(), Kind: check.Kind}); err != nil {
		return nil, fmt.Errorf("close a problem: %w", err)
	}
	if err := s.dependencies.Audit.Record(ctx, settleAction, check.Kind, core.Succeeded); err != nil {
		s.dependencies.Logger.Error("record a settled problem", "error", err)
	}
	s.publish()
	return nil, nil
}
