package terminal

import (
	"testing"
	"time"
)

func TestHowLongATerminalStaysAlone(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	ago := func(hours float64) time.Time { return now.Add(-time.Duration(hours * float64(time.Hour))) }
	for name, testCase := range map[string]struct {
		left, active time.Time
		hasProgram   bool
		want         bool
	}{
		"just left at a prompt":              {ago(0.1), ago(5), false, false},
		"an hour at a prompt":                {ago(1), ago(5), false, true},
		"a program that ended just now":      {ago(20), ago(0.5), false, false},
		"a program that ended an hour ago":   {ago(20), ago(1), false, true},
		"a program for most of a day":        {ago(23.9), now, true, false},
		"a program for a day":                {ago(24), now, true, true},
		"a prompt with output for a day":     {ago(24), now, false, true},
		"a clock that was set back at night": {now.Add(time.Hour), now.Add(time.Hour), false, false},
	} {
		if got := defaultLimits.isOver(now, testCase.left, testCase.active, testCase.hasProgram); got != testCase.want {
			t.Errorf("%s: over = %t, want %t", name, got, testCase.want)
		}
	}
}
