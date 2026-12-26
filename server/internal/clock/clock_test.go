package clock_test

import (
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/clock/clocktest"
)

func TestANapCountsForAnAgeAndNotForWork(t *testing.T) {
	t.Parallel()
	const nap = 8 * time.Hour
	before := clocktest.BeforeNap(nap)
	if age := clock.Since(before); age < nap || age > nap+time.Minute {
		t.Errorf("Since() = %v, want %v", age, nap)
	}
	if left := clock.Until(before.Add(9 * time.Hour)); left > time.Hour || left < time.Hour-time.Minute {
		t.Errorf("Until() = %v, want an hour", left)
	}
	if took := clock.AwakeSince(before); took > time.Minute {
		t.Errorf("AwakeSince() = %v, want nearly nothing", took)
	}
	if left := clock.AwakeUntil(before.Add(time.Hour)); left < time.Hour-time.Minute {
		t.Errorf("AwakeUntil() = %v, want an hour", left)
	}
}

func TestNothingIsYoungerThanNow(t *testing.T) {
	t.Parallel()
	if age := clock.Since(clock.Now().Add(time.Hour)); age != 0 {
		t.Fatalf("a clock that was set back makes an age of %v", age)
	}
}
