package devices

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/devices/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	wakeAction  = "device.wake"
	wakeRest    = time.Minute
	wakeTimeout = 5 * time.Second
)

func (s *Service) wake(ctx context.Context, deviceID string) error {
	row, err := s.find(ctx, deviceID)
	if err != nil {
		return err
	}
	addresses, err := s.wakeAddresses(ctx, row)
	if err != nil {
		return err
	}
	ctx = context.WithoutCancel(ctx)
	outcome, err := s.sendWake(ctx, deviceID, addresses)
	if auditErr := s.dependencies.Audit.Record(ctx, wakeAction, deviceID, outcome); auditErr != nil {
		s.dependencies.Logger.Error("record a wake", "device", deviceID, "error", auditErr)
	}
	return err
}

func (s *Service) sendWake(ctx context.Context, deviceID string, addresses []string) (core.Outcome, error) {
	settings, err := s.dependencies.Settings.Current(ctx)
	if err != nil {
		return core.Failed, err
	}
	if !settings.WakeEnabled {
		return core.Refused, huma.Error403Forbidden("wake-on-LAN is turned off in the settings")
	}
	if len(addresses) == 0 {
		return core.Refused, huma.Error422UnprocessableEntity("no network card of this device is known yet. Start tsyn node on it once, or type its MAC address")
	}
	nodeIDs := s.dependencies.Nodes.WithCapability(nodelink.CapabilityWake)
	if len(nodeIDs) == 0 {
		return core.Failed, huma.Error503ServiceUnavailable("no connected node can send wake-on-LAN packets")
	}
	now := s.dependencies.Now()
	claimed, err := s.queries.ClaimWake(ctx, store.ClaimWakeParams{
		DeviceID:    deviceID,
		AttemptedAt: now,
		RestedAt:    now.Add(-wakeRest),
	})
	if err != nil {
		return core.Failed, fmt.Errorf("claim a wake: %w", err)
	}
	if claimed == 0 {
		return core.Refused, huma.Error429TooManyRequests("this device was woken less than a minute ago")
	}
	if err := s.wakeFrom(ctx, nodeIDs, deviceID, addresses); err != nil {
		return core.Failed, core.NodeError(err)
	}
	return core.Succeeded, nil
}

func (s *Service) wakeFrom(ctx context.Context, nodeIDs []string, deviceID string, addresses []string) error {
	ctx, cancel := context.WithTimeout(ctx, wakeTimeout)
	defer cancel()
	request := nodelink.WakeSend{MACAddress: addresses[0], MACAddresses: addresses}
	failures := make([]error, len(nodeIDs))
	var group sync.WaitGroup
	for index, nodeID := range nodeIDs {
		group.Go(func() {
			failures[index] = s.dependencies.Nodes.Call(ctx, nodeID, nodelink.MethodWakeSend, request, nil)
		})
	}
	group.Wait()
	if !slices.Contains(failures, nil) {
		return errors.Join(failures...)
	}
	for index, err := range failures {
		if err != nil {
			s.dependencies.Logger.Warn("a node could not send a wake-on-LAN packet", "node", nodeIDs[index], "device", deviceID, "error", err)
		}
	}
	return nil
}
