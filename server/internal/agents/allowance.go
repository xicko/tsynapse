package agents

import (
	"sync"
	"time"
)

const (
	pushBurst    = 30
	pushInterval = 2 * time.Second
)

type pushSource struct {
	nodeID string
	urgent bool
}

type allowance struct {
	left    int
	counted time.Time
	spent   bool
}

type allowances struct {
	mutex   sync.Mutex
	sources map[pushSource]*allowance
}

func newAllowances() *allowances {
	return &allowances{sources: map[pushSource]*allowance{}}
}

func (a *allowances) take(source pushSource, now time.Time) (allowed, firstRefusal bool) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	entry := a.sources[source]
	if entry == nil {
		entry = &allowance{left: pushBurst, counted: now}
		a.sources[source] = entry
	}
	if gained := int(now.Sub(entry.counted) / pushInterval); gained > 0 {
		entry.left = min(entry.left+gained, pushBurst)
		entry.counted = entry.counted.Add(time.Duration(gained) * pushInterval)
	}
	if entry.left > 0 {
		entry.left--
		entry.spent = false
		return true, false
	}
	firstRefusal = !entry.spent
	entry.spent = true
	return false, firstRefusal
}
