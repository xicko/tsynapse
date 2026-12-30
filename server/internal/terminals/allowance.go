package terminals

import (
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
)

const (
	leastAhead   = 64 << 10
	reportedLate = 32 << 10
	longestWait  = time.Second
	shortWait    = longestWait / 2
)

type allowance struct {
	window int

	mutex       sync.Mutex
	outstanding int
	ahead       int
	probe       probe
}

type probe struct {
	isOut  bool
	filled bool
	size   int
	left   int
	sent   time.Time
}

func newAllowance(window int) allowance {
	return allowance{window: window, ahead: min(window, leastAhead)}
}

func (a *allowance) limited() bool {
	return a.window > 0
}

func (a *allowance) most() int {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	return a.ahead
}

func (a *allowance) left(wanted int) int {
	if !a.limited() {
		return wanted
	}
	a.mutex.Lock()
	defer a.mutex.Unlock()
	return max(0, min(wanted, a.ahead-a.outstanding))
}

func (a *allowance) spend(count int) {
	if !a.limited() {
		return
	}
	a.mutex.Lock()
	defer a.mutex.Unlock()
	a.outstanding += count
	if size := a.outstanding - reportedLate; !a.probe.isOut && size > 0 {
		a.probe = probe{isOut: true, size: size, left: size, sent: time.Now()}
	}
	a.probe.filled = a.probe.filled || a.outstanding >= a.ahead
}

func (a *allowance) restore(count int) bool {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	if count < 1 || count > a.outstanding {
		return false
	}
	a.outstanding -= count
	a.probe.left -= count
	if a.probe.isOut && a.probe.left <= 0 {
		a.probe.isOut = false
		a.follow(a.probe, clock.AwakeSince(a.probe.sent))
	}
	return true
}

func (a *allowance) follow(shown probe, took time.Duration) {
	switch {
	case took < shortWait && shown.filled:
		a.ahead = min(a.window, 2*a.ahead)
	case took > longestWait:
		inTime := int(float64(shown.size) * float64(longestWait) / float64(took))
		a.ahead = min(a.window, max(leastAhead, inTime))
	}
}
