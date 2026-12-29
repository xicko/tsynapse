package diskspace

import (
	"slices"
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

func hourly(times int) []step {
	return slices.Repeat([]step{{hours: 0.75}, {hours: 0.25, perHour: 12}}, times)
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
		"a night in which it goes on and off":         {free: 100, steps: []step{{hours: 2, perHour: 10}, {hours: 2, perHour: 1}, {hours: 2, perHour: 8}}, level: Low, fullIn: 10 * time.Hour},
		"a large download that is over":               {free: 200, steps: []step{{hours: 5}, {hours: 1, perHour: 60}, {hours: 1}}},
		"a large download that goes on":               {free: 200, steps: []step{{hours: 5}, {hours: 1, perHour: 60}}},
		"a program that writes without an end":        {free: 200, steps: []step{{hours: 1}, {hours: 1.75, perHour: 80}}, level: AlmostOut, fullIn: 45 * time.Minute},
		"builds that are cleaned up again and again":  {free: 38, steps: []step{{hours: 2.5, perHour: 4}, {hours: 0.5, perHour: -20}, {hours: 2.5, perHour: 4}, {hours: 0.5, perHour: -20}, {hours: 1, perHour: 4}}},
		"a log that grows for four hours":             {free: 60, steps: []step{{hours: 6}, {hours: 4.25, perHour: 3}}, level: Low, fullIn: 22 * time.Hour},
		"a job that writes once in an hour":           {free: 60, steps: hourly(7), level: Low, fullIn: 13 * time.Hour},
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

func TestABurstIsNoTrendAtAnyMoment(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		free  float64
		burst []step
	}{
		"an hour of builds":                    {free: 46, burst: []step{{hours: 1, perHour: 16}}},
		"builds and then their folder deleted": {free: 38, burst: []step{{hours: 1, perHour: 10}, {hours: 1, perHour: -10}}},
		"a download of two hours":              {free: 100, burst: []step{{hours: 2, perHour: 30}}},
	} {
		for quarters := range 6 * 4 {
			steps := append([]step{{hours: 6}}, test.burst...)
			outlook := new(Trend).after(test.free, append(steps, step{hours: float64(quarters) / 4})...)
			if outlook.FullIn != 0 {
				t.Errorf("%s, %d minutes later: full in %s", name, quarters*15, outlook.FullIn)
			}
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
