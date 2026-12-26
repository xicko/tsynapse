//go:build darwin || linux

package processes

import (
	"cmp"
	"slices"
	"time"
)

type Snapshot struct {
	at        time.Time
	processes []member
}

func Look() (Snapshot, error) { return listNow(!hasWatch) }

func listNow(withMarks bool) (Snapshot, error) {
	began := time.Now()
	processes, err := listProcesses(withMarks)
	return Snapshot{at: began, processes: processes}, err
}

func (m Member) IsStopped() bool { return isStopped(m.ID) }

func (t *Tree) Members(seen Snapshot) []Member {
	t.mutex.Lock()
	found := t.sort(seen)
	t.mutex.Unlock()
	parents := make(map[int]int, len(found))
	for _, process := range found {
		parents[process.id] = process.parent
	}
	depth := func(process member) (steps int) {
		for parent, isInside := parents[process.id]; isInside && steps < len(found); parent, isInside = parents[parent] {
			steps++
		}
		return steps
	}
	slices.SortStableFunc(found, func(a, b member) int { return cmp.Compare(depth(a), depth(b)) })
	members := make([]Member, 0, len(found))
	for _, process := range found {
		members = append(members, Member{ID: process.id, Started: process.started})
	}
	return members
}

func (t *Tree) Measure(seen Snapshot) Use {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	found := t.sort(seen)
	now := make(map[int]member, len(found))
	var used Use
	for _, process := range found {
		if weighed, isKnown := weigh(process); isKnown {
			now[process.id] = weighed
			used.Memory += weighed.memory
			used.Processes++
		}
	}
	t.bill.take(now)
	used.Processor = t.bill.total
	return used
}
