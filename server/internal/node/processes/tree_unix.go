//go:build darwin || linux

package processes

import (
	"maps"
	"os"
	"os/exec"
	"sync"
	"syscall"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
)

const (
	killTimeout  = 5 * time.Second
	killInterval = 20 * time.Millisecond
)

type member struct {
	id      int
	parent  int
	group   int
	session int
	started int64
	mark    string
	spent   time.Duration
	reaped  time.Duration
	memory  int64
}

type family struct {
	processes map[int]int64
	groups    map[int]int64
	sessions  map[int]int64
}

type Tree struct {
	leader int
	mark   string
	watch  *watch

	mutex   sync.Mutex
	known   family
	orphans orphans
	seenAt  time.Time
	bill    bill
}

func Prepare(command *exec.Cmd) {
	command.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
}

func Follow(command *exec.Cmd, name string, remember func(processes map[int]int64)) (*Tree, error) {
	id := command.Process.Pid
	seen, err := listNow(false)
	if err != nil {
		return nil, err
	}
	opened := &Tree{mark: name, seenAt: seen.at}
	for _, process := range seen.processes {
		if process.id == id {
			opened.leader, opened.orphans.since = id, process.started
			opened.known = family{}.with([]member{process})
		}
	}
	opened.watch, err = watchTree(opened, remember)
	if err != nil {
		return nil, err
	}
	return opened, nil
}

func (t *Tree) Close() {
	t.watch.close()
}

func (t *Tree) Terminate() {
	if t.leader > 0 {
		_ = syscall.Kill(-t.leader, syscall.SIGTERM)
	}
}

func (t *Tree) Kill() {
	deadline := time.Now().Add(killTimeout)
	for {
		found := t.search(true)
		if len(found) == 0 || clock.AwakeUntil(deadline) < 0 {
			return
		}
		for _, process := range found {
			_ = syscall.Kill(process.id, syscall.SIGKILL)
		}
		time.Sleep(killInterval)
	}
}

func (t *Tree) Look() {
	t.search(true)
}

func (t *Tree) search(withMarks bool) []member {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	seen, err := listNow(withMarks)
	if err != nil {
		return nil
	}
	return t.sort(seen)
}

func (t *Tree) sort(seen Snapshot) []member {
	if seen.at.Before(t.seenAt) {
		if again, err := Look(); err == nil {
			seen = again
		}
	}
	known := t.known.and(t.orphans.of(t.mark, seen.processes))
	found := related(seen.processes, known, t.mark, os.Getpid())
	if !seen.at.Before(t.seenAt) {
		t.known, t.seenAt = t.known.with(found), seen.at
	}
	return found
}

func (f family) has(process member) bool {
	started, known := f.processes[process.id]
	return known && started == process.started
}

func (f family) with(found []member) family {
	next := family{
		processes: map[int]int64{},
		groups:    ledIn(found, f.groups, member.ofGroup),
		sessions:  ledIn(found, f.sessions, member.ofSession),
	}
	for _, process := range found {
		next.processes[process.id] = process.started
	}
	return next
}

func (f family) and(found []member) family {
	if len(found) == 0 {
		return f
	}
	processes := map[int]int64{}
	maps.Copy(processes, f.processes)
	for _, process := range found {
		processes[process.id] = process.started
	}
	return family{processes: processes, groups: f.groups, sessions: f.sessions}
}

func (m member) ofGroup() int { return m.group }

func (m member) ofSession() int { return m.session }

func ledIn(found []member, before map[int]int64, leaderOf func(member) int) map[int]int64 {
	leaders := map[int]int64{}
	for _, process := range found {
		if leaderStarted, known := before[leaderOf(process)]; known {
			leaders[leaderOf(process)] = leaderStarted
		}
	}
	for _, process := range found {
		if process.id == leaderOf(process) {
			leaders[process.id] = process.started
		}
	}
	return leaders
}

func related(processes []member, known family, mark string, self int) []member {
	started := map[int]int64{}
	for _, process := range processes {
		started[process.id] = process.started
	}
	isLed := func(leader int, leaders map[int]int64) bool {
		knownStart, isKnown := leaders[leader]
		start, isRunning := started[leader]
		return isKnown && (!isRunning || start == knownStart)
	}
	belongs := map[int]bool{}
	for _, process := range processes {
		isMarked := mark != "" && process.mark == mark
		stayed := isLed(process.group, known.groups) || isLed(process.session, known.sessions)
		if process.id != self && (isMarked || stayed || known.has(process)) {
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

func KillLeftovers(name string, processes map[int]int64) {
	leftover := &Tree{mark: name, known: family{processes: processes}}
	leftover.Kill()
}
