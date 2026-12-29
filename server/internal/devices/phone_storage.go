package devices

import (
	"context"
	"fmt"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/devices/store"
	"github.com/xicko/tsynapse/server/internal/diskspace"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	storageKind = "phone-storage"

	shareOfStorage   = 20
	mostLowStorage   = 5e9
	storageIsNews    = 3 * time.Hour
	storageCountsFor = 3 * day
)

func (s *Service) lookAtStorage(ctx context.Context) ([]core.Finding, error) {
	rows, err := s.queries.ListDevices(ctx)
	if err != nil {
		return nil, fmt.Errorf("read which phones are nearly full: %w", err)
	}
	now := s.dependencies.Now()
	var findings []core.Finding
	for _, row := range rows {
		device := store.GetDeviceRow(row)
		state := toPhoneState(device)
		if state == nil || now.Sub(state.MeasuredAt) > storageCountsFor {
			continue
		}
		findings = append(findings, aboutStorage(*state, row.Device.ID, toCoreDevice(device).DisplayName(), now))
	}
	return findings, nil
}

func aboutStorage(state PhoneState, deviceID, name string, now time.Time) core.Finding {
	free := diskspace.InGigabytes(state.FreeBytes)
	low := min(state.TotalBytes/shareOfStorage, mostLowStorage)
	finding := core.Finding{
		DeviceID: deviceID,
		Title:    wording.Say("Only %s free on %s", free, name),
		Detail:   wording.Say("When nothing is left, it takes no more photos, messages and updates."),
		Action:   wording.Say("Delete what you do not need any more there, such as videos and downloads."),
		Over:     wording.Say("%s has space again, %s are free.", name, free),
	}
	if state.FreeBytes < low+low/2 {
		finding.Keeps = 1
	}
	if state.FreeBytes < low && now.Sub(state.MeasuredAt) <= storageIsNews {
		finding.Level = 1
	}
	return finding
}
