package adb

import (
	"context"
	"slices"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const runConsent = "adb.run"

func (s *Service) needPhoneToRun(ctx context.Context, device target, arguments []string) error {
	caller, _ := identity.FromContext(ctx)
	if slices.Contains(s.dependencies.Nodes.WithCapability(nodelink.CapabilityADB), caller.DeviceID) {
		nodeID, err := s.ready(ctx, device)
		if err != nil || nodeID == caller.DeviceID {
			return err
		}
	}
	return s.dependencies.Consents.Need(ctx, core.Consent{
		Kind: runConsent, Subject: []any{device.deviceID, arguments}, Detail: nodelink.CommandLine(arguments),
		Says: wording.Say("Run commands on %s", core.NameOf(ctx, s.dependencies.Devices, device.deviceID)),
	})
}
