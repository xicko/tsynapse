//go:build darwin || linux

package throttle

import "testing"

func TestTurnsKeepALimit(t *testing.T) {
	t.Parallel()
	checkLimit(t, InTurns(quiet()))
}

func TestTurnsAreShared(t *testing.T) {
	t.Parallel()
	checkSharing(t, InTurns(quiet()))
}

func TestTurnsPause(t *testing.T) {
	t.Parallel()
	checkPause(t, InTurns(quiet()))
}

func TestNobodyWaitsWithoutALimit(t *testing.T) {
	t.Parallel()
	throttle := InTurns(quiet())
	one := work(t, throttle, "shop", "one", busyLoop)
	percent, _ := percentFor(0.3)
	throttle.Set(t.Context(), percent)
	throttle.Set(t.Context(), Unlimited)
	if got := processorsOf(turnLength*10, one)[0]; got < 0.3 {
		t.Errorf("without a limit an agent took %.2f processors", got)
	}
	throttle.ways[0].(*turns).mutex.Lock()
	defer throttle.ways[0].(*turns).mutex.Unlock()
	if throttle.ways[0].(*turns).running {
		t.Error("turns are taken without a limit")
	}
}
