package adb

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/adb/policy"
	"github.com/xicko/tsynapse/server/internal/core"
)

const liveAction = "adb.live"

func (s *Service) ReadyForLive(ctx context.Context, deviceID string, arguments []string) (core.LivePhone, error) {
	device, err := s.find(ctx, deviceID)
	if err != nil {
		return core.LivePhone{}, err
	}
	if len(arguments) == 0 {
		arguments = []string{"shell"}
	}
	name, refusal := policy.Check(arguments)
	action := liveAction
	if name != "" {
		action += "." + name
	}
	if refusal != nil {
		s.record(ctx, action, device.deviceID, core.Refused)
		return core.LivePhone{}, huma.Error422UnprocessableEntity(refusal.Error())
	}
	ready, err := s.readyFor(ctx, action, device)
	ready.Command = name
	return ready, err
}

func (s *Service) ReadyForScreen(ctx context.Context, deviceID string) (core.LivePhone, error) {
	device, err := s.find(ctx, deviceID)
	if err != nil {
		return core.LivePhone{}, err
	}
	device.near = true
	return s.readyFor(ctx, core.ScreenAction, device)
}

func (s *Service) readyFor(ctx context.Context, action string, device target) (core.LivePhone, error) {
	device = s.vouchedFor(ctx, device)
	if device.guessed {
		s.record(ctx, action, device.deviceID, core.Refused)
		return core.LivePhone{}, core.Problem(http.StatusConflict, unconfirmed, guessedPort)
	}
	nodeID, err := s.ready(ctx, device)
	if err != nil {
		s.record(ctx, action, device.deviceID, core.Failed)
	}
	return core.LivePhone{NodeID: nodeID, Serial: device.serial}, err
}
