//go:build darwin || linux

package processes

import "time"

type bill struct {
	total time.Duration
	last  map[int]member
}

func (b *bill) take(now map[int]member) {
	vanished := map[int]time.Duration{}
	for id, before := range b.last {
		current, isAlive := now[id]
		if isAlive && current.started == before.started {
			b.total += current.spent - before.spent + current.reaped - before.reaped
			continue
		}
		vanished[b.survivor(before, now)] += before.spent + before.reaped
	}
	for id, lost := range vanished {
		if heir, isAlive := now[id]; isAlive {
			b.total -= min(lost, heir.reaped-b.last[id].reaped)
		}
	}
	for id, current := range now {
		if before, isKnown := b.last[id]; !isKnown || before.started != current.started {
			b.total += current.spent + current.reaped
		}
	}
	b.last = now
}

func (b *bill) survivor(gone member, now map[int]member) int {
	for range len(b.last) {
		parent, isKnown := b.last[gone.parent]
		if !isKnown {
			return 0
		}
		if current, isAlive := now[parent.id]; isAlive && current.started == parent.started {
			return parent.id
		}
		gone = parent
	}
	return 0
}
