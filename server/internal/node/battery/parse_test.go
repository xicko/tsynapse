package battery

import (
	"errors"
	"testing"
	"testing/fstest"
)

func TestParsePmset(t *testing.T) {
	t.Parallel()
	const onBattery, onPower = "Now drawing from 'Battery Power'\n", "Now drawing from 'AC Power'\n"
	const name = " -InternalBattery-0 (id=1234567)\t"
	tests := map[string]struct {
		output string
		want   reading
	}{
		"discharging":      {onBattery + name + "62%; discharging; 3:31 remaining present: true\n", reading{Level: 62}},
		"no estimate":      {onBattery + name + "7%; discharging; (no estimate) present: true\n", reading{Level: 7}},
		"charging":         {onPower + name + "54%; charging; 1:12 remaining present: true\n", reading{Level: 54, Charging: true}},
		"finishing charge": {onPower + name + "97%; finishing charge; 0:10 remaining present: true\n", reading{Level: 97, Charging: true}},
		"charged":          {onPower + name + "100%; charged; 0:00 remaining present: true\n", reading{Level: 100, Charging: true}},
		"held at a limit":  {onPower + name + "80%; AC attached; not charging present: true\n", reading{Level: 80, Charging: true}},
		"with a warning":   {onBattery + name + "4%; discharging; 0:09 remaining present: true\n\tBattery Warning: Early\n", reading{Level: 4}},
		"next to a UPS": {
			onPower + " -Back-UPS (id=7654321)\t100%; charging present: true\n" + name + "33%; charging; 2:00 remaining present: true\n",
			reading{Level: 33, Charging: true},
		},
	}
	for name, test := range tests {
		if got, err := parsePmset(test.output); err != nil || got != test.want {
			t.Errorf("%s: got %+v, %v, want %+v", name, got, err, test.want)
		}
	}

	without := map[string]string{
		"desktop":         onPower,
		"desktop and UPS": onPower + " -Back-UPS (id=7654321)\t100%; charging present: true\n",
		"removed":         onPower + name + "0%; discharging; (no estimate) present: false\n",
	}
	for name, output := range without {
		if got, err := parsePmset(output); !errors.Is(err, errNoBattery) {
			t.Errorf("%s: got %+v, %v", name, got, err)
		}
	}
	if _, err := parsePmset("pmset: unknown option\n"); err == nil || errors.Is(err, errNoBattery) {
		t.Errorf("unknown output gave %v", err)
	}
}

func TestParsePowerSupplies(t *testing.T) {
	t.Parallel()
	mains := map[string]string{"AC/type": "Mains", "AC/online": "1"}
	mouse := map[string]string{"hid-1/type": "Battery", "hid-1/scope": "Device", "hid-1/capacity": "15", "hid-1/status": "Discharging"}
	tests := map[string]struct {
		files []map[string]string
		want  reading
	}{
		"charging": {
			[]map[string]string{mains, mouse, {"BAT0/type": "Battery", "BAT0/present": "1", "BAT0/capacity": "41", "BAT0/status": "Charging"}},
			reading{Level: 41, Charging: true},
		},
		"held at a limit": {
			[]map[string]string{mains, {"BAT1/type": "Battery", "BAT1/capacity": "80", "BAT1/status": "Not charging"}},
			reading{Level: 80, Charging: true},
		},
		"over full": {
			[]map[string]string{{"BAT0/type": "Battery", "BAT0/capacity": "103", "BAT0/status": "Full"}},
			reading{Level: 100, Charging: true},
		},
		"two batteries by energy": {
			[]map[string]string{
				{"BAT0/type": "Battery", "BAT0/capacity": "100", "BAT0/status": "Unknown", "BAT0/energy_full": "20000000"},
				{"BAT1/type": "Battery", "BAT1/capacity": "20", "BAT1/status": "Charging", "BAT1/energy_full": "60000000"},
			},
			reading{Level: 40, Charging: true},
		},
		"two batteries by charge": {
			[]map[string]string{
				{"BAT0/type": "Battery", "BAT0/capacity": "90", "BAT0/status": "Discharging", "BAT0/charge_full": "3000000"},
				{"BAT1/type": "Battery", "BAT1/capacity": "50", "BAT1/status": "Discharging", "BAT1/charge_full": "1000000"},
			},
			reading{Level: 80},
		},
		"two batteries in different units": {
			[]map[string]string{
				{"BAT0/type": "Battery", "BAT0/capacity": "90", "BAT0/energy_full": "3000000"},
				{"BAT1/type": "Battery", "BAT1/capacity": "50", "BAT1/charge_full": "1000000"},
			},
			reading{Level: 70},
		},
		"an empty bay": {
			[]map[string]string{
				{"BAT0/type": "Battery", "BAT0/present": "0", "BAT0/capacity": "0"},
				{"BAT1/type": "Battery", "BAT1/present": "1", "BAT1/capacity": "66", "BAT1/status": "Discharging"},
			},
			reading{Level: 66},
		},
		"one unreadable battery": {
			[]map[string]string{
				{"BAT0/type": "Battery", "BAT0/status": "Unknown"},
				{"BAT1/type": "Battery", "BAT1/capacity": "12", "BAT1/status": "Discharging"},
			},
			reading{Level: 12},
		},
	}
	for name, test := range tests {
		if got, err := parsePowerSupplies(sysfs(test.files...)); err != nil || got != test.want {
			t.Errorf("%s: got %+v, %v, want %+v", name, got, err, test.want)
		}
	}

	without := map[string]fstest.MapFS{
		"desktop":   sysfs(mains, mouse),
		"container": sysfs(),
		"removed":   sysfs(map[string]string{"BAT0/type": "Battery", "BAT0/present": "0"}),
	}
	for name, files := range without {
		if got, err := parsePowerSupplies(files); !errors.Is(err, errNoBattery) {
			t.Errorf("%s: got %+v, %v", name, got, err)
		}
	}
	if got, err := parsePowerSupplies(sysfs(map[string]string{"BAT0/type": "Battery", "BAT0/capacity": "??"})); err == nil {
		t.Errorf("a broken capacity gave %+v", got)
	}
}

func sysfs(groups ...map[string]string) fstest.MapFS {
	files := fstest.MapFS{}
	for _, group := range groups {
		for path, content := range group {
			files[path] = &fstest.MapFile{Data: []byte(content + "\n")}
		}
	}
	return files
}

func TestParsePowerStatus(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		status powerStatus
		want   reading
	}{
		"high":            {powerStatus{ACLine: 0, BatteryFlag: 1, BatteryLifePercent: 88, BatteryLifeTime: 9000}, reading{Level: 88}},
		"between levels":  {powerStatus{ACLine: 0, BatteryFlag: 0, BatteryLifePercent: 50}, reading{Level: 50}},
		"charging":        {powerStatus{ACLine: 1, BatteryFlag: 8, BatteryLifePercent: 41}, reading{Level: 41, Charging: true}},
		"charging low":    {powerStatus{ACLine: 1, BatteryFlag: 10, BatteryLifePercent: 20}, reading{Level: 20, Charging: true}},
		"full on power":   {powerStatus{ACLine: 1, BatteryFlag: 1, BatteryLifePercent: 100}, reading{Level: 100, Charging: true}},
		"critical, saver": {powerStatus{BatteryFlag: 4, BatteryLifePercent: 3, SystemStatusFlag: 1}, reading{Level: 3}},
	}
	for name, test := range tests {
		if got, err := parsePowerStatus(test.status); err != nil || got != test.want {
			t.Errorf("%s: got %+v, %v, want %+v", name, got, err, test.want)
		}
	}
	if _, err := parsePowerStatus(powerStatus{ACLine: 1, BatteryFlag: 128, BatteryLifePercent: 255}); !errors.Is(err, errNoBattery) {
		t.Errorf("a desktop gave %v", err)
	}
	for _, status := range []powerStatus{{BatteryFlag: 255, BatteryLifePercent: 255}, {BatteryFlag: 1, BatteryLifePercent: 255}} {
		if _, err := parsePowerStatus(status); err == nil || errors.Is(err, errNoBattery) {
			t.Errorf("an unknown state gave %v", err)
		}
	}
}
