//go:build darwin || linux

package throttle

import "testing"

func inTurns() *Throttle {
	return with(quiet(), func() (first, spare way) { return newTurns(quiet()), nil })
}

func TestTurnsKeepALimit(t *testing.T) {
	t.Parallel()
	checkLimit(t, inTurns())
}

func TestTurnsAreShared(t *testing.T) {
	t.Parallel()
	checkSharing(t, inTurns())
}

func TestTurnsPause(t *testing.T) {
	t.Parallel()
	checkPause(t, inTurns())
}

func TestNobodyWaitsWithoutALimit(t *testing.T) {
	t.Parallel()
	throttle := inTurns()
	one := work(t, throttle, "shop", "one", busyLoop)
	percent, _ := percentFor(0.3)
	throttle.Set(t.Context(), percent)
	throttle.Set(t.Context(), Unlimited)
	if got := processorsOf(turnLength*10, one)[0]; got < 0.3 {
		t.Errorf("without a limit an agent took %.2f processors", got)
	}
	throttle.first.(*turns).mutex.Lock()
	defer throttle.first.(*turns).mutex.Unlock()
	if throttle.first.(*turns).running {
		t.Error("turns are taken without a limit")
	}
}
