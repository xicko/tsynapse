//go:build darwin || linux

package processes

type Snapshot struct {
	processes []member
}

func Look() (Snapshot, error) {
	processes, err := listProcesses(!hasWatch)
	return Snapshot{processes: processes}, err
}

func (t *Tree) Measure(seen Snapshot) Use {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	found, _ := t.sort(seen.processes)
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
