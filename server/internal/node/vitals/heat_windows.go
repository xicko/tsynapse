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

type management struct {
	services *wmi.SWbemServices
}

type thermalZone struct {
	Name                     string
	HighPrecisionTemperature uint32
}

func thermometer() func(ctx context.Context) ([]stat, error) {
	return (&management{}).zones
}

func (m *management) zones(context.Context) ([]stat, error) {
	if m.services == nil {
		services, err := wmi.InitializeSWbemServices(&wmi.Client{})
		if err != nil {
			return nil, fmt.Errorf("connect to the management of Windows: %w", err)
		}
		m.services = services
	}
	var found []thermalZone
	if err := m.services.Query(askForZones, &found); err != nil {
		return nil, fmt.Errorf("ask Windows for its thermal zones: %w", err)
	}
	stats := make([]stat, 0, len(found))
	for _, zone := range found {
		stats = append(stats, stat{SensorKey: zone.Name, Temperature: float64(zone.HighPrecisionTemperature)/tenthsInOne - freezesAt})
	}
	return stats, nil
}
