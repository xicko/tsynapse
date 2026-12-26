package devices

import (
	"context"
	"slices"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/devices/store"
	"github.com/xicko/tsynapse/server/internal/identity"
)

const (
	agentUseAction  = "device.agent_use."
	agentWakeAction = "agent.device.wake"
)

var agentUses = []string{core.AgentsNever, core.AgentsAsk, core.AgentsAllow}

func (s *Service) UseGivers(givers core.Givers) {
	s.givers = givers
}

func (s *Service) whyNotMore(ctx context.Context, wanted *string) (string, error) {
	if wanted == nil || *wanted == core.AgentsNever {
		return "", nil
	}
	caller, _ := identity.FromContext(ctx)
	return s.givers.WhyNotGiver(ctx, caller)
}

func givesAgentsMore(from, to string) bool {
	return slices.Index(agentUses, to) > slices.Index(agentUses, from)
}

func (s *Service) recordAgentUse(ctx context.Context, deviceID, use string, outcome core.Outcome) {
	if err := s.dependencies.Audit.Record(context.WithoutCancel(ctx), agentUseAction+use, deviceID, outcome); err != nil {
		s.dependencies.Logger.Error("record what agents may do with a device", "device", deviceID, "error", err)
	}
}

func (s *Service) WhyNotWake(ctx context.Context, deviceID string) error {
	row, err := s.find(ctx, deviceID)
	if err != nil {
		return err
	}
	_, _, err = s.planWake(ctx, row)
	return err
}

func (s *Service) WakeForAgent(ctx context.Context, deviceID string) error {
	return s.wake(ctx, deviceID, agentWakeAction)
}

func toPercent(row store.GetDeviceRow) *core.BatteryLevel {
	battery := toBattery(row)
	if battery == nil {
		return nil
	}
	return &core.BatteryLevel{Percent: battery.Level, Charging: battery.Charging}
}
