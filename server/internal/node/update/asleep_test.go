package update

import (
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock/clocktest"
)

func TestAFailedUpdateDoesNotWaitLongerBecauseOfSleep(t *testing.T) {
	t.Parallel()
	next := record{To: Program{Release: "v2"}}
	waiting := &Updater{setback: setback{release: "v2", until: clocktest.BeforeNap(2 * time.Hour).Add(time.Hour)}}
	if err := waiting.mayTry(next); err != nil {
		t.Errorf("the hours of sleep did not count: %v", err)
	}
	waiting.setback.until = clocktest.BeforeNap(time.Hour).Add(2 * time.Hour)
	if err := waiting.mayTry(next); err == nil {
		t.Error("the wait ended too early")
	}
}
