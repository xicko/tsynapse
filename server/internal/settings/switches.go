package settings

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
)

const (
	summariesAction = "settings.sum_up_notifications"
	readingAction   = "settings.agents_read_notifications"
	approvingAction = "settings.computers_approve"
)

func (s *Service) mayTurnOn(ctx context.Context, action string, wanted *bool) error {
	if wanted == nil || !*wanted {
		return nil
	}
	caller, _ := identity.FromContext(ctx)
	refusal, err := s.givers.WhyNotGiver(ctx, caller)
	if err != nil {
		return err
	}
	if refusal != "" {
		s.recordSwitch(ctx, action, wanted, core.Refused)
		return huma.Error403Forbidden(refusal)
	}
	return nil
}

func (s *Service) recordSwitch(ctx context.Context, action string, wanted *bool, outcome core.Outcome) {
	if wanted == nil {
		return
	}
	target := "off"
	if *wanted {
		target = "on"
	}
	if err := s.audit.Record(context.WithoutCancel(ctx), action, target, outcome); err != nil {
		s.logger.Error("record a changed setting", "action", action, "error", err)
	}
}
