//go:build darwin || linux

package throttle

import (
	"syscall"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/processes"
	"github.com/xicko/tsynapse/server/internal/until"
)

func (s *turnSeat) reaches(processes.Member) bool { return s.tree != nil }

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

func TestTurnsLeaveWhatSomebodyElseHolds(t *testing.T) {
	t.Parallel()
	throttle := InTurns(quiet())
	agent := work(t, throttle, "shop", "one", busyLoop+" & "+busyLoop+" & wait")
	until.True(t, "both children work", func() bool { return len(childrenOf(t, agent)) == 2 })
	children := childrenOf(t, agent)
	other, held := children[0], children[1]
	if err := syscall.Kill(held.ID, syscall.SIGSTOP); err != nil {
		t.Fatal(err)
	}
	until.Equal(t, "somebody stops one child", true, held.IsStopped)
	throttle.Set(t.Context(), Paused)
	until.Equal(t, "the pause stops the other one", true, other.IsStopped)
	throttle.Set(t.Context(), Unlimited)
	until.Equal(t, "the other one goes on after the pause", false, other.IsStopped)
	until.Equal(t, "the first one still stands", true, held.IsStopped)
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
