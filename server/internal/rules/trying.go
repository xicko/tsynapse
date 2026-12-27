package rules

import (
	"cmp"
	"context"
	"errors"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/httperror"
	"github.com/xicko/tsynapse/server/internal/rules/store"
)

func (s *Service) try(ctx context.Context, input *PathInput) (*core.Output[RuleTrial], error) {
	row, err := s.find(ctx, input.RuleID)
	if err != nil {
		return nil, err
	}
	trigger, actions, err := partsOf(row)
	if err != nil {
		return nil, err
	}
	problem, err := s.obstacle(ctx, row, trigger)
	if err != nil {
		return nil, err
	}
	trial := RuleTrial{Works: problem == "", Problem: problem, Steps: make([]RuleTrialStep, 0, len(actions))}
	for _, action := range actions {
		text, err := s.actions.Preview(ctx, action)
		step := RuleTrialStep{Text: cmp.Or(text, "Does nothing")}
		if err != nil {
			step.Problem = httperror.BeginLarge(s.inWords(row, err))
			trial.Works = false
		}
		trial.Steps = append(trial.Steps, step)
	}
	return &core.Output[RuleTrial]{Body: trial}, nil
}

func (s *Service) obstacle(ctx context.Context, row store.Rule, trigger RuleTrigger) (string, error) {
	_, err := s.nameOf(ctx, trigger)
	if errors.Is(err, core.ErrNotFound) {
		if trigger.JobID != "" {
			return "The job that starts it is gone", nil
		}
		if trigger.TagID != "" {
			return "The tag that starts it is gone", nil
		}
		return "The device that starts it is gone", nil
	}
	if err != nil {
		return "", err
	}
	return s.refusal(ctx, row, trigger)
}
