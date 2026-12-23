package battery

import (
	"errors"
	"testing"
)

func TestPowerSaysIfTheBatteryIsInUse(t *testing.T) {
	t.Parallel()
	busy := errors.New("the battery is busy")
	for name, test := range map[string]struct {
		current   reading
		err       error
		level     int
		onBattery bool
	}{
		"on the battery":     {current: reading{Level: 40}, level: 40, onBattery: true},
		"on a cable":         {current: reading{Level: 40, Charging: true}, level: 40},
		"without a battery":  {err: errNoBattery},
		"without any answer": {err: busy, onBattery: true},
	} {
		level, onBattery, err := powerOf(test.current, test.err)
		if level != test.level || onBattery != test.onBattery || errors.Is(err, busy) != errors.Is(test.err, busy) {
			t.Errorf("%s: powerOf() = %d, %t, %v", name, level, onBattery, err)
		}
	}
}
