//go:build darwin || linux

package agent

import (
	"os"
	"os/exec"
	"sync"
	"syscall"
	"time"
)

type member struct {
	id      int
	parent  int
	group   int
	started int64
	marked  bool
}

type family struct {
	processes map[int]int64
	groups    map[int]int64
}

type tree struct {
	leader int
	marker string
	watch  *watch

	mutex sync.Mutex
	known family
}

func prepareTree(command *exec.Cmd) {
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

func openTree(command *exec.Cmd, marker string, remember func(processes map[int]int64)) (*tree, error) {
	id := command.Process.Pid
	processes, err := listProcesses(marker)
	if err != nil {
		return nil, err
	}
	opened := &tree{marker: marker}
	for _, process := range processes {
		if process.id == id {
			opened.leader = id
			opened.known = family{}.with([]member{process})
		}
	}
	opened.watch, err = watchTree(opened, remember)
	if err != nil {
		return nil, err
	}
	return opened, nil
}

func (t *tree) close() {
	t.watch.close()
}

func (t *tree) terminate() {
	if t.leader > 0 {
		_ = syscall.Kill(-t.leader, syscall.SIGTERM)
	}
}

func (t *tree) kill() {
	deadline := time.Now().Add(killTimeout)
	for {
		found := t.look()
		if len(found) == 0 || time.Now().After(deadline) {
			return
		}
		for _, process := range found {
			_ = syscall.Kill(process.id, syscall.SIGKILL)
		}
		time.Sleep(killInterval)
	}
}

func (t *tree) look() []member {
	found, _ := t.search(t.marker)
	return found
}

func (t *tree) search(marker string) (found, fresh []member) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	processes, err := listProcesses(marker)
	if err != nil {
		return nil, nil
	}
	found = related(processes, t.known, os.Getpid())
	for _, process := range found {
		if !t.known.has(process) {
			fresh = append(fresh, process)
		}
	}
	t.known = t.known.with(found)
	return found, fresh
}

func (f family) has(process member) bool {
	started, known := f.processes[process.id]
	return known && started == process.started
}

func (f family) with(found []member) family {
	next := family{processes: map[int]int64{}, groups: map[int]int64{}}
	for _, process := range found {
		next.processes[process.id] = process.started
		if leaderStarted, known := f.groups[process.group]; known {
			next.groups[process.group] = leaderStarted
		}
	}
	for _, process := range found {
		if process.id == process.group {
			next.groups[process.group] = process.started
		}
	}
	return next
}

func related(processes []member, known family, self int) []member {
	started := map[int]int64{}
	for _, process := range processes {
		started[process.id] = process.started
	}
	belongs := map[int]bool{}
	for _, process := range processes {
		groupStarted, inGroup := known.groups[process.group]
		if leaderStarted, running := started[process.group]; running && leaderStarted != groupStarted {
			inGroup = false
		}
		if process.id != self && (process.marked || inGroup || known.has(process)) {
			belongs[process.id] = true
		}
	}
	for grown := true; grown; {
		grown = false
		for _, process := range processes {
			if process.id != self && !belongs[process.id] && belongs[process.parent] {
				belongs[process.id] = true
				grown = true
			}
		}
	}
	var found []member
	for _, process := range processes {
		if belongs[process.id] {
			found = append(found, process)
		}
	}
	return found
}

func killLeftovers(sessionID string, processes map[int]int64) {
	leftover := &tree{marker: marker(sessionID), known: family{processes: processes}}
	leftover.kill()
}
