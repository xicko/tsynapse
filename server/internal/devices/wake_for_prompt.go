package devices

import (
	"context"
	"errors"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/devices/store"
	"github.com/xicko/tsynapse/server/internal/identity"
)

const (
	promptWakeAction  = "agent.schedule.wake"
	commandWakeAction = "job.command.wake"
)

var errOfAnother = huma.Error403Forbidden("it belongs to somebody else, so nothing wakes it for this")

func (s *Service) WakeForPrompt(ctx context.Context, deviceID string) error {
	return s.wakeForJob(ctx, deviceID, promptWakeAction)
}

func (s *Service) WakeForCommand(ctx context.Context, deviceID string) error {
	return s.wakeForJob(ctx, deviceID, commandWakeAction)
}

func (s *Service) wakeForJob(ctx context.Context, deviceID, action string) error {
	row, err := s.find(ctx, deviceID)
	if err != nil {
		return err
	}
	if !s.mayPlanFor(ctx, row.Device) {
		return errOfAnother
	}
	ctx = context.WithoutCancel(ctx)
	outcome, err := s.startWake(ctx, row)
	if errors.Is(err, errWokenJustNow) {
		return nil
	}
	if err == nil {
		s.recordWake(ctx, action, deviceID, outcome)
	}
	return err
}

func (s *Service) mayPlanFor(ctx context.Context, device store.Device) bool {
	caller, isKnown := identity.FromContext(ctx)
	return isKnown && s.dependencies.StillAllows(caller) && (device.OwnerLogin == "" || s.mayLocate(caller, device))
}
