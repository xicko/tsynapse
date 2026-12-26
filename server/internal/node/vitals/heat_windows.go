package vitals

import (
	"context"
	"fmt"

	"github.com/yusufpapurcu/wmi"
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

func temperatures(context.Context) ([]stat, error) {
	var found []thermalZone
	if err := wmi.Query(askForZones, &found); err != nil {
		return nil, fmt.Errorf("ask Windows for its thermal zones: %w", err)
	}
	stats := make([]stat, 0, len(found))
	for _, zone := range found {
		stats = append(stats, stat{SensorKey: zone.Name, Temperature: float64(zone.HighPrecisionTemperature)/tenthsInOne - freezesAt})
	}
	return stats, nil
}
