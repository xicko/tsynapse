package vitals

import (
	"context"
	"fmt"

	"github.com/xicko/tsynapse/server/internal/node/management"
)

const (
	askForZones = "SELECT Name, HighPrecisionTemperature FROM Win32_PerfFormattedData_Counters_ThermalZoneInformation"

	tenthsInOne = 10
	freezesAt   = 273.15
)

type thermalZone struct {
	Name                     string
	HighPrecisionTemperature uint32
}

func thermometer() func(ctx context.Context) ([]stat, error) {
	windows := &management.Service{}
	return func(context.Context) ([]stat, error) { return zonesOf(windows) }
}

func zonesOf(windows *management.Service) ([]stat, error) {
	var found []thermalZone
	if err := windows.Ask(askForZones, &found); err != nil {
		return nil, fmt.Errorf("read the thermal zones: %w", err)
	}
	stats := make([]stat, 0, len(found))
	for _, zone := range found {
		stats = append(stats, stat{SensorKey: zone.Name, Temperature: float64(zone.HighPrecisionTemperature)/tenthsInOne - freezesAt})
	}
	return stats, nil
}
