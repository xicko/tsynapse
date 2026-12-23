package core

import (
	"testing"
	"time"
)

func TestLastingCountsOnlyWithoutABreak(t *testing.T) {
	var lasting Lasting
	now := time.Date(2026, 5, 4, 12, 0, 0, 0, time.UTC)
	for minute, holds := range []bool{false, true, true, true, false, true, true} {
		want := []time.Duration{0, 0, time.Minute, 2 * time.Minute, 0, 0, time.Minute}[minute]
		if got := lasting.For("a", holds, now.Add(time.Duration(minute)*time.Minute)); got != want {
			t.Errorf("after minute %d it lasts %s, want %s", minute, got, want)
		}
	}
	if got := lasting.For("b", true, now); got != 0 {
		t.Errorf("another subject lasts %s", got)
	}
}
