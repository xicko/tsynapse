package terminal

import (
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
)

type usage struct {
	mutex   sync.Mutex
	count   int
	fragile int
	last    time.Time
}

func (u *usage) open(isFragile bool) (closed func()) {
	fragile := 0
	if isFragile {
		fragile = 1
	}
	u.mutex.Lock()
	defer u.mutex.Unlock()
	u.count++
	u.fragile += fragile
	u.last = time.Now()
	return func() {
		u.mutex.Lock()
		defer u.mutex.Unlock()
		u.count--
		u.fragile -= fragile
	}
}

func (u *usage) mark() {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	u.last = time.Now()
}

func (u *usage) isWithin(limit time.Duration) bool {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	return u.count > 0 && clock.AwakeSince(u.last) < limit
}

func (u *usage) needsNode() bool {
	return u.endWithNode() > 0
}

func (u *usage) endWithNode() int {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	return u.fragile
}
