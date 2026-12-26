package vitals

import (
	"context"

	"github.com/shirou/gopsutil/v4/sensors"
)

func thermometer() func(ctx context.Context) ([]stat, error) {
	return sensors.TemperaturesWithContext
}
