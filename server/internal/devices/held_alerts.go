package devices

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/devices/store"
)

const outageDoubt = 3 * time.Minute

type heldAlerts map[string]store.DeviceHeldAlert

func (s *Service) heldAlerts(ctx context.Context) (heldAlerts, error) {
	rows, err := s.queries.ListHeldAlerts(ctx)
	if err != nil {
		return nil, fmt.Errorf("read which alerts are held back: %w", err)
	}
	held := make(heldAlerts, len(rows))
	for _, row := range rows {
		held[row.DeviceID] = row
	}
	return held, nil
}

func (h heldAlerts) wentWithPlace(deviceID string, within time.Duration, now time.Time) bool {
	outAt := h[deviceID].PlaceOutAt
	return outAt != nil && now.Sub(*outAt) < within
}

func (h heldAlerts) waits(deviceID string) bool {
	one, isHeld := h[deviceID]
	return isHeld && !one.ExpectedOn && one.PlaceOutAt == nil
}

func (h heldAlerts) isToldOtherwise(deviceID string, now time.Time) bool {
	one, isHeld := h[deviceID]
	return isHeld && (one.ExpectedOn || one.PlaceOutAt == nil || h.wentWithPlace(deviceID, goneAfter, now))
}

func (s *Service) withoutHeld(ctx context.Context, alerts []alert) []alert {
	held, err := s.heldAlerts(ctx)
	if err != nil {
		s.dependencies.Logger.Warn("hold alerts back", "error", err)
		return alerts
	}
	left := s.hold(ctx, held, alerts)
	due, err := s.dueAlerts(ctx, held)
	if err != nil {
		s.dependencies.Logger.Warn("find out if a whole place is offline", "error", err)
	}
	over := slices.Clone(due)
	for deviceID := range held {
		if seen := s.presence.sightings[deviceID]; seen.settled && seen.latest {
			over = append(over, deviceID)
		}
	}
	if len(over) == 0 {
		return left
	}
	if err := s.queries.ForgetHeldAlerts(ctx, over); err != nil {
		s.dependencies.Logger.Warn("forget alerts that were held back", "error", err)
		return left
	}
	for _, deviceID := range due {
		left = append(left, alert{deviceID: deviceID, body: offlineBody})
	}
	return left
}

func (s *Service) hold(ctx context.Context, held heldAlerts, alerts []alert) []alert {
	now := s.dependencies.Now()
	var left []alert
	for _, one := range alerts {
		if one.body == onlineBody {
			if !held.isToldOtherwise(one.deviceID, now) {
				left = append(left, one)
			}
			continue
		}
		added := store.DeviceHeldAlert{DeviceID: one.deviceID, HeldAt: now, ExpectedOn: s.isExpected(ctx, one.deviceID)}
		err := s.queries.HoldAlert(ctx, store.HoldAlertParams{DeviceID: added.DeviceID, HeldAt: added.HeldAt, ExpectedOn: added.ExpectedOn})
		if err != nil {
			s.dependencies.Logger.Warn("hold an alert back", "device", one.deviceID, "error", err)
			left = append(left, one)
			continue
		}
		held[one.deviceID] = added
	}
	return left
}

func (s *Service) dueAlerts(ctx context.Context, held heldAlerts) ([]string, error) {
	isWaiting := false
	for deviceID := range held {
		isWaiting = isWaiting || held.waits(deviceID)
	}
	if !isWaiting {
		return nil, nil
	}
	rows, err := s.queries.ListDevices(ctx)
	if err != nil {
		return nil, fmt.Errorf("read where the devices are: %w", err)
	}
	now := s.dependencies.Now()
	crews := s.crewsWithoutHub(rows, now)
	outages, err := s.outagesAmong(ctx, crews)
	if err != nil {
		return nil, err
	}
	var due []string
	for _, row := range rows {
		deviceID := row.Device.ID
		if _, isOut := outages[placeOf(row)]; isOut || row.Device.Online || !held.waits(deviceID) {
			continue
		}
		mayFollow := false
		if now.Sub(held[deviceID].HeldAt) < outageDoubt {
			if mayFollow, err = s.mayGoOffline(ctx, crews[placeOf(row)], now); err != nil {
				return nil, err
			}
		}
		if !mayFollow {
			due = append(due, deviceID)
		}
	}
	return due, nil
}

func (s *Service) mayGoOffline(ctx context.Context, there crew, now time.Time) (bool, error) {
	linked := s.dependencies.Nodes.NodeIDs()
	isProven := slices.ContainsFunc(there, func(row store.ListDevicesRow) bool { return slices.Contains(linked, row.Device.ID) })
	if isProven || !there.isOnline() {
		return false, nil
	}
	steady, err := s.steadyIn(ctx, slices.DeleteFunc(slices.Clone(there), func(row store.ListDevicesRow) bool {
		return !row.Device.Online && now.Sub(*row.Device.LastSeenAt) > outageWindow
	}))
	return len(steady) > 0, err
}
