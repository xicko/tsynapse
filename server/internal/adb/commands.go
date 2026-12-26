package adb

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/adb/policy"
	"github.com/xicko/tsynapse/server/internal/core"
)

func (s *Service) run(ctx context.Context, input *RunADBInput) (*core.Output[ADBResult], error) {
	device, err := s.find(ctx, input.DeviceID)
	if err != nil {
		return nil, err
	}
	name, refusal := policy.Check(input.Body.Arguments)
	action := "adb.run"
	if name != "" {
		action += "." + name
	}
	if refusal != nil {
		s.record(ctx, action, device.deviceID, core.Refused)
		return nil, huma.Error422UnprocessableEntity(refusal.Error())
	}
	nodeID, result, err := s.perform(ctx, device, order{arguments: input.Body.Arguments})
	outcome := outcomeOf(err)
	if result.ExitCode != 0 || result.TimedOut {
		outcome = core.Failed
	}
	s.record(ctx, action, device.deviceID, outcome)
	if err != nil {
		return nil, err
	}
	s.noteUse(ctx, device.deviceID)
	return &core.Output[ADBResult]{Body: ADBResult{
		NodeID:    nodeID,
		ExitCode:  result.ExitCode,
		Output:    result.Output,
		Truncated: result.Truncated,
		TimedOut:  result.TimedOut,
	}}, nil
}
