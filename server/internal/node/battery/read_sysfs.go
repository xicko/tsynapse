//go:build !darwin && !windows

package battery

import (
	"context"
	"os"
)

func readBattery(context.Context) (reading, error) {
	return parsePowerSupplies(os.DirFS("/sys/class/power_supply"))
}
