package clock_test

import (
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
)

func TestTakesTheLaterOfTwoTimes(t *testing.T) {
	t.Parallel()
	early := time.Date(2026, time.December, 27, 8, 0, 0, 0, time.UTC)
	late := early.Add(time.Nanosecond)
	if got := clock.Later(early, late); !got.Equal(late) {
		t.Errorf("Later() = %v, want the second", got)
	}
	if got := clock.Later(late, early); !got.Equal(late) {
		t.Errorf("Later() = %v, want the first", got)
	}
}

func TestATimeThatNobodyKnowsIsNothing(t *testing.T) {
	t.Parallel()
	now := clock.Now()
	if got := clock.Known(time.Time{}); got != nil {
		t.Errorf("Known() = %v, want nothing", got)
	}
	if got := clock.Known(now); got == nil || !got.Equal(now) {
		t.Errorf("Known() = %v, want %v", got, now)
	}
}
