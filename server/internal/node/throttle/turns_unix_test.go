//go:build darwin || linux

package throttle

import (
	"testing"
	"time"
)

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
	taken := throttle.ways[0].(*turns)
	began := time.Now()
	for areTaken(taken) {
		if time.Since(began) > busyPatience {
			t.Fatal("turns are taken without a limit")
		}
		time.Sleep(turnLength / 10)
	}
	waitForWork(t, 200*time.Millisecond, one)
	if areTaken(taken) {
		t.Error("turns are taken again without a limit")
	}
}

func areTaken(all *turns) bool {
	all.mutex.Lock()
	defer all.mutex.Unlock()
	return all.running
}
