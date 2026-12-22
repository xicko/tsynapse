package adb

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/adb/policy"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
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
	nodeID, result, err := s.runOn(ctx, device, input.Body.Arguments)
	outcome := outcomeOf(err)
	if result.ExitCode != 0 {
		outcome = core.Failed
	}
	s.record(ctx, action, device.deviceID, outcome)
	if err != nil {
		return nil, err
	}
	return &core.Output[ADBResult]{Body: ADBResult{
		NodeID:    nodeID,
		ExitCode:  result.ExitCode,
		Output:    result.Output,
		Truncated: result.Truncated,
	}}, nil
}

func (s *Service) runOn(ctx context.Context, device target, arguments []string) (string, nodelink.ADBResult, error) {
	nodeID, err := s.ready(ctx, device.serial)
	if err != nil {
		return "", nodelink.ADBResult{}, err
	}
	result, err := s.execute(ctx, nodeID, device.serial, "", arguments)
	return nodeID, result, err
}
