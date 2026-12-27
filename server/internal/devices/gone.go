package devices

import (
	"context"
	"fmt"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/devices/store"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	goneKind  = "computer-gone"
	goneAfter = 10 * time.Minute

	alwaysOnYes       = "yes"
	alwaysOnNo        = "no"
	alwaysOnAutomatic = "automatic"
)

type Habits interface {
	WasAlwaysOn(ctx context.Context, deviceID string, until time.Time) (bool, error)
}

func (s *Service) UseHabits(habits Habits) {
	s.habits = habits
}

func shownAlwaysOn(chosen *bool) string {
	switch {
	case chosen == nil:
		return alwaysOnAutomatic
	case *chosen:
		return alwaysOnYes
	}
	return alwaysOnNo
}

func storedAlwaysOn(text string) *bool {
	if text == alwaysOnAutomatic {
		return nil
	}
	return new(text == alwaysOnYes)
}

func (s *Service) shouldBeOn(ctx context.Context, row store.ListDevicesRow) (bool, error) {
	if row.AlwaysOn != nil {
		return *row.AlwaysOn, nil
	}
	if s.habits == nil || !row.AlertsEnabled || row.Device.LastSeenAt == nil {
		return false, nil
	}
	wasOn, err := s.habits.WasAlwaysOn(ctx, row.Device.ID, *row.Device.LastSeenAt)
	if err != nil {
		return false, fmt.Errorf("find out if a computer is always on: %w", err)
	}
	return wasOn, nil
}

func (s *Service) IsAlwaysOn(ctx context.Context, deviceID string) (bool, error) {
	row, err := s.queries.GetDevice(ctx, deviceID)
	if err != nil {
		return false, fmt.Errorf("read whether a computer is always on: %w", err)
	}
	row.AlertsEnabled = true
	return s.shouldBeOn(ctx, store.ListDevicesRow(row))
}

func (s *Service) lookAtGone(ctx context.Context) ([]core.Finding, error) {
	if s.hubDevice.Load() == nil || s.hasJustReconnected() {
		return nil, core.ErrTooEarly
	}
	rows, err := s.queries.ListDevices(ctx)
	if err != nil {
		return nil, fmt.Errorf("read which computers are gone: %w", err)
	}
	now := s.dependencies.Now()
	held, err := s.heldAlerts(ctx)
	if err != nil {
		return nil, err
	}
	var findings []core.Finding
	for _, row := range rows {
		device := row.Device
		if shownAlwaysOn(row.AlwaysOn) == alwaysOnNo || device.LastSeenAt == nil || isForgotten(device, now) {
			continue
		}
		if !device.Online && (device.KeyExpired || s.power.excuses(s.power.latest(device.ID), now)) {
			continue
		}
		name := toCoreDevice(store.GetDeviceRow(row)).DisplayName()
		finding := core.Finding{DeviceID: device.ID, Over: wording.Say("%s is on again.", name)}
		if !device.Online {
			finding.Keeps = 1
			isExpected, err := s.shouldBeOn(ctx, row)
			if err != nil {
				return nil, err
			}
			if isExpected && now.Sub(*device.LastSeenAt) >= goneAfter && !held.wentWithPlace(device.ID, goneAfter, now) {
				finding = aboutGone(finding, name)
			}
		}
		findings = append(findings, finding)
	}
	return findings, nil
}

func aboutGone(finding core.Finding, name string) core.Finding {
	finding.Level, finding.Sure = 1, true
	finding.Title = wording.Say("%s should be on, but is offline", name)
	finding.Detail = wording.Say("It has been offline for more than 10 minutes, and nobody turned it off with tsynapse.")
	finding.Action = wording.Say("Check whether it has power and a network. If it may be off, say so in its settings under Always on.")
	return finding
}

func (s *Service) isExpected(ctx context.Context, deviceID string) bool {
	row, err := s.queries.GetDevice(ctx, deviceID)
	if err != nil {
		s.dependencies.Logger.Warn("read a computer that went off", "device", deviceID, "error", err)
		return false
	}
	isExpected, err := s.shouldBeOn(ctx, store.ListDevicesRow(row))
	if err != nil {
		s.dependencies.Logger.Warn("read a computer that went off", "device", deviceID, "error", err)
	}
	return isExpected
}
