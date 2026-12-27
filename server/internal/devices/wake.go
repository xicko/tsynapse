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
	"github.com/xicko/tsynapse/server/internal/poke"
)

const (
	wakeAction  = "device.wake"
	wakeRest    = time.Minute
	wakeTimeout = 5 * time.Second
)

var (
	errAbsent       = errors.New("this computer has left the network of the device")
	errWokenJustNow = huma.Error429TooManyRequests("this device was woken less than a minute ago")
)

type wakePlan struct {
	sleeper
	nodeIDs []string
	request nodelink.WakeSend
}

type wakeCall struct {
	nodeID  string
	request nodelink.WakeSend
	err     error
}

func (s *Service) Wake(ctx context.Context, deviceID string) error {
	return s.wake(ctx, deviceID, wakeAction)
}

func (s *Service) Wakeable(ctx context.Context, deviceID string) error {
	row, err := s.find(ctx, deviceID)
	if err != nil {
		return err
	}
	_, _, err = s.planWake(ctx, row)
	return err
}

func (s *Service) wake(ctx context.Context, deviceID, action string) error {
	row, err := s.find(ctx, deviceID)
	if err != nil {
		return err
	}
	ctx = context.WithoutCancel(ctx)
	outcome, err := s.startWake(ctx, row)
	s.recordWake(ctx, action, deviceID, outcome)
	return err
}

func (s *Service) recordWake(ctx context.Context, action, deviceID string, outcome core.Outcome) {
	if err := s.dependencies.Audit.Record(ctx, action, deviceID, outcome); err != nil {
		s.dependencies.Logger.Error("record a wake", "device", deviceID, "error", err)
	}
}

func (s *Service) startWake(ctx context.Context, row store.GetDeviceRow) (core.Outcome, error) {
	plan, outcome, err := s.planWake(ctx, row)
	if err != nil {
		return outcome, err
	}
	now := s.dependencies.Now()
	claimed, err := s.queries.ClaimWake(ctx, store.ClaimWakeParams{
		DeviceID:    plan.deviceID,
		AttemptedAt: now,
		RestedAt:    now.Add(-wakeRest),
	})
	if err != nil {
		return core.Failed, fmt.Errorf("claim a wake: %w", err)
	}
	if claimed == 0 {
		return core.Refused, errWokenJustNow
	}
	calls, sure, err := s.sendWake(ctx, plan)
	if err != nil {
		released := s.queries.ReleaseWake(ctx, store.ReleaseWakeParams{DeviceID: plan.deviceID, AttemptedAt: now})
		if released != nil {
			s.dependencies.Logger.Error("forget a wake that was not sent", "device", plan.deviceID, "error", released)
		}
		return core.Failed, core.NodeError(err)
	}
	for _, call := range calls {
		if call.err != nil {
			s.dependencies.Logger.Warn("a node could not send a wake-on-LAN packet", "node", call.nodeID, "device", plan.deviceID, "error", call.err)
		}
	}
	if sure {
		if err := s.queries.MarkWakeSure(ctx, store.MarkWakeSureParams{DeviceID: plan.deviceID, AttemptedAt: now}); err != nil {
			s.dependencies.Logger.Error("remember how a wake was sent", "device", plan.deviceID, "error", err)
		}
	}
	s.publishUpdate(plan.deviceID)
	poke.Send(s.wakeStarted)
	return core.Succeeded, nil
}

func (s *Service) planWake(ctx context.Context, row store.GetDeviceRow) (wakePlan, core.Outcome, error) {
	plan := wakePlan{sleeper: sleeper{deviceID: row.Device.ID}}
	if s.hostsHub(row.Device.ID) {
		return plan, core.Refused, errHubStaysOn
	}
	settings, err := s.dependencies.Settings.Current(ctx)
	if err != nil {
		return plan, core.Failed, err
	}
	if !settings.WakeEnabled {
		return plan, core.Refused, huma.Error403Forbidden("wake-on-LAN is turned off in the settings")
	}
	plan.cards, err = s.queries.ListCards(ctx, row.Device.ID)
	if err != nil {
		return plan, core.Failed, fmt.Errorf("read the network cards: %w", err)
	}
	addresses := wakeAddresses(row.MacAddress.String(), plan.cards)
	if len(addresses) == 0 {
		return plan, core.Refused, huma.Error422UnprocessableEntity("no network card of this device is known yet. Open tsynapse on it once, or set its MAC address in its settings here")
	}
	plan.request = nodelink.WakeSend{MACAddress: addresses[0], MACAddresses: addresses}
	plan.nodeIDs = s.wakersOf(row.Device.ID)
	if len(plan.nodeIDs) == 0 {
		return plan, core.Failed, huma.Error503ServiceUnavailable("no other computer with tsynapse is connected, and one has to send the signal that wakes this device")
	}
	plan.places, err = s.placesByDevice(ctx)
	if err != nil {
		return plan, core.Failed, err
	}
	return plan, core.Succeeded, nil
}

func (s *Service) wakersOf(deviceID string) []string {
	return slices.DeleteFunc(slices.Clone(s.dependencies.Nodes.WithCapability(nodelink.CapabilityWake)), func(nodeID string) bool {
		return nodeID == deviceID
	})
}

func wakeAddresses(typed string, cards []store.DeviceCard) []string {
	if typed != "" {
		return []string{typed}
	}
	var addresses []string
	for _, found := range cards[:min(len(cards), mostWokenCards)] {
		addresses = append(addresses, found.MacAddress.String())
	}
	return addresses
}

func (s *Service) sendWake(ctx context.Context, plan wakePlan) (calls []wakeCall, sure bool, err error) {
	var nearby, anywhere []wakeCall
	for _, nodeID := range plan.nodeIDs {
		anywhere = append(anywhere, wakeCall{nodeID: nodeID, request: plan.request})
		if networks, isBeside := s.networksBeside(plan.sleeper, nodeID); isBeside {
			call := wakeCall{nodeID: nodeID, request: plan.request}
			call.request.Networks = networks
			nearby = append(nearby, call)
		}
	}
	s.askNodes(ctx, nearby)
	if slices.ContainsFunc(nearby, wakeCall.sent) {
		return nearby, true, nil
	}
	if index := slices.IndexFunc(nearby, wakeCall.wasRefused); index >= 0 {
		return nil, false, nearby[index].err
	}
	s.askNodes(ctx, anywhere)
	if slices.ContainsFunc(anywhere, wakeCall.sent) {
		return anywhere, false, nil
	}
	var failures []error
	for _, call := range anywhere {
		failures = append(failures, call.err)
	}
	return nil, false, errors.Join(failures...)
}

func (c wakeCall) sent() bool {
	return c.err == nil
}

func (c wakeCall) wasRefused() bool {
	return nodelink.HasCode(c.err, nodelink.CodeUnavailable)
}

func (s *Service) askNodes(ctx context.Context, calls []wakeCall) {
	ctx, cancel := context.WithTimeout(ctx, wakeTimeout)
	defer cancel()
	var group sync.WaitGroup
	for index := range calls {
		group.Go(func() {
			call := &calls[index]
			var answer nodelink.WakeSent
			call.err = s.dependencies.Nodes.Call(ctx, call.nodeID, nodelink.MethodWakeSend, call.request, &answer)
			if call.err == nil && answer.Absent {
				call.err = errAbsent
			}
		})
	}
	group.Wait()
}
