//go:build linux || darwin

package vitals

import (
	"context"

	"github.com/shirou/gopsutil/v4/sensors"
)

func temperatures(ctx context.Context) ([]stat, error) {
	return sensors.TemperaturesWithContext(ctx)
}
