package diskspace

import (
	"testing"
	"time"
)

type step struct {
	hours, perHour float64
	isAway         bool
}

func (t *Trend) after(free float64, steps ...step) Outlook {
	const between = 5 * time.Minute
	at := time.Date(2026, 12, 25, 1, 0, 0, 0, time.UTC)
	look := func() Outlook {
		return t.Note(Space{Free: int64(free * gigabyte), Total: 932 * gigabyte}, at)
	}
	outlook := look()
	for _, step := range steps {
		for range int(step.hours * float64(time.Hour) / float64(between)) {
			at = at.Add(between)
			free = max(free-step.perHour*between.Hours(), 0)
			if !step.isAway {
				outlook = look()
			}
		}
	}
	return outlook
}

func TestADiskThatFillsUpIsSeenEarly(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		free   float64
		steps  []step
		level  int32
		fullIn time.Duration
	}{
		"nothing happens":                             {free: 300, steps: []step{{hours: 24}}},
		"a cache that grows by 140 GB in a day":       {free: 260, steps: []step{{hours: 22, perHour: 5.83}}, level: Low, fullIn: 22 * time.Hour},
		"the same with much room left":                {free: 700, steps: []step{{hours: 22, perHour: 5.83}}},
		"a night in which it goes on and off":         {free: 100, steps: []step{{hours: 2, perHour: 10}, {hours: 2, perHour: 1}, {hours: 2, perHour: 8}}, level: Low, fullIn: 8 * time.Hour},
		"a large download that is over":               {free: 200, steps: []step{{hours: 5}, {hours: 1, perHour: 60}, {hours: 1}}},
		"a large download that goes on":               {free: 200, steps: []step{{hours: 5}, {hours: 1, perHour: 60}}},
		"a program that writes without an end":        {free: 200, steps: []step{{hours: 1}, {hours: 1.25, perHour: 80}}, level: AlmostOut, fullIn: 75 * time.Minute},
		"it stopped two hours ago":                    {free: 100, steps: []step{{hours: 4, perHour: 10}, {hours: 2}}},
		"somebody made room":                          {free: 100, steps: []step{{hours: 5.5, perHour: 5}, {hours: 0.5, perHour: -200}}},
		"too little is known yet":                     {free: 60, steps: []step{{hours: 0.5, perHour: 30}}},
		"the computer slept and nothing is known yet": {free: 100, steps: []step{{hours: 1, perHour: 5}, {hours: 8, isAway: true}, {hours: 0.5, perHour: 5}}},
	} {
		outlook := new(Trend).after(test.free, test.steps...)
		if level, _ := outlook.Levels(); level != test.level || (outlook.FullIn-test.fullIn).Abs() > time.Hour {
			t.Errorf("%s: level %d, full in %s, want %d and %s", name, level, outlook.FullIn, test.level, test.fullIn)
		}
	}
}

func TestADiskOfAnotherSizeStartsAgain(t *testing.T) {
	t.Parallel()
	trend := new(Trend)
	if outlook := trend.after(100, step{hours: 6, perHour: 10}); outlook.FullIn == 0 {
		t.Fatal("a disk that fills up is not seen")
	}
	if outlook := trend.Note(Space{Free: 30 * gigabyte, Total: 100 * gigabyte}, time.Now()); outlook.FullIn != 0 || len(trend.samples) != 1 {
		t.Fatalf("a new disk gives %+v with %d samples", outlook, len(trend.samples))
	}
}
