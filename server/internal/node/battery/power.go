package battery

import (
	"context"
	"errors"
)

func Power(ctx context.Context) (level int, onBattery bool, err error) {
	return powerOf(readBattery(ctx))
}

func powerOf(current reading, err error) (level int, onBattery bool, _ error) {
	if errors.Is(err, errNoBattery) {
		return 0, false, nil
	}
	return current.Level, err != nil || !current.Charging, err
}
