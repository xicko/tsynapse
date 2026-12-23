package battery

import "errors"

const (
	lineOnline      = 1
	statusCharging  = 1 << 3
	statusNoBattery = 1 << 7
	statusUnknown   = 0xff
)

type powerStatus struct {
	ACLine              byte
	BatteryFlag         byte
	BatteryLifePercent  byte
	SystemStatusFlag    byte
	BatteryLifeTime     uint32
	BatteryFullLifeTime uint32
}

func parsePowerStatus(status powerStatus) (reading, error) {
	if status.BatteryFlag != statusUnknown && status.BatteryFlag&statusNoBattery != 0 {
		return reading{}, errNoBattery
	}
	if status.BatteryFlag == statusUnknown || status.BatteryLifePercent == statusUnknown {
		return reading{}, errors.New("windows does not know the battery state")
	}
	return reading{
		Level:    min(int(status.BatteryLifePercent), 100),
		Charging: status.ACLine == lineOnline || status.BatteryFlag&statusCharging != 0,
	}, nil
}
