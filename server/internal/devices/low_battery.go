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
	batteryKind      = "battery"
	lowBattery       = 15
	chargedAgain     = 20
	lowBatteryIsNews = 2 * time.Hour
	lowBatteryLasts  = day
)

func (s *Service) lookAtBatteries(ctx context.Context) ([]core.Finding, error) {
	rows, err := s.queries.ListDevices(ctx)
	if err != nil {
		return nil, fmt.Errorf("read which batteries are low: %w", err)
	}
	now := s.dependencies.Now()
	var findings []core.Finding
	for _, row := range rows {
		device := store.GetDeviceRow(row)
		battery := toBattery(device)
		if battery == nil || !row.AlertsEnabled || !row.BatterySyncEnabled || now.Sub(battery.MeasuredAt) > lowBatteryLasts {
			continue
		}
		findings = append(findings, aboutBattery(*battery, row.Device.ID, toCoreDevice(device).DisplayName(), now))
	}
	return findings, nil
}

func aboutBattery(battery Battery, deviceID, name string, now time.Time) core.Finding {
	finding := core.Finding{
		DeviceID: deviceID,
		Title:    wording.Say("%s: battery nearly empty", name),
		Detail:   wording.Say("%d%% or less is left, and it is not connected to power.", lowBattery),
		Action:   wording.Say("Connect it to power."),
	}
	if battery.Level > chargedAgain {
		return finding
	}
	finding.Keeps = 1
	if battery.Level <= lowBattery && !battery.Charging && now.Sub(battery.MeasuredAt) <= lowBatteryIsNews {
		finding.Level = 1
	}
	return finding
}
