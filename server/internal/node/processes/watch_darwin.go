package processes

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"sync"
	"time"

	"golang.org/x/sys/unix"

	"github.com/xicko/tsynapse/server/internal/clock"
)

const (
	hasWatch = true

	watchInterval = time.Second
	calmInterval  = 10 * time.Second
	watchPause    = 5 * time.Millisecond
	watchShare    = 10
	watchBurst    = 100 * time.Millisecond
)

type effort struct {
	spent   time.Duration
	counted time.Time
}

func (e *effort) isTooMuch(began, ended time.Time) bool {
	e.spent = max(e.spent-began.Sub(e.counted)/watchShare, 0) + ended.Sub(began)
	e.counted = began
	return e.spent > watchBurst
}

type watch struct {
	tree     *Tree
	queue    int
	remember func(processes map[int]int64)
	stopping chan struct{}
	stopped  chan struct{}
	once     sync.Once

	watched      family
	remembered   map[int]int64
	rememberedAt time.Time
}

func watchTree(tree *Tree, remember func(processes map[int]int64)) (*watch, error) {
	queue, err := unix.Kqueue()
	if err != nil {
		return nil, fmt.Errorf("watch processes: %w", err)
	}
	opened := &watch{tree: tree, queue: queue, remember: remember, stopping: make(chan struct{}), stopped: make(chan struct{})}
	if err := opened.register(0, unix.EVFILT_USER, 0); err != nil {
		return nil, errors.Join(fmt.Errorf("watch processes: %w", err), unix.Close(queue))
	}
	if tree.leader > 0 {
		_ = opened.register(tree.leader, unix.EVFILT_PROC, unix.NOTE_FORK)
	}
	go opened.run()
	return opened, nil
}

func (w *watch) register(id, filter int, notes uint32) error {
	var change unix.Kevent_t
	unix.SetKevent(&change, id, filter, unix.EV_ADD|unix.EV_CLEAR)
	change.Fflags = notes
	_, err := unix.Kevent(w.queue, []unix.Kevent_t{change}, nil, nil)
	return err
}

func (w *watch) run() {
	defer close(w.stopped)
	patience := watchInterval
	happened := make([]unix.Kevent_t, 32)
	used := effort{counted: time.Now()}
	for {
		began := time.Now()
		isWrittenDown := w.follow()
		if used.isTooMuch(began, time.Now()) {
			time.Sleep(watchPause)
		}
		wait := unix.NsecToTimespec(int64(patience))
		count, err := unix.Kevent(w.queue, nil, happened, &wait)
		patience = patienceAfter(patience, isWrittenDown && count == 0 && err == nil)
		select {
		case <-w.stopping:
			return
		default:
		}
	}
}

func patienceAfter(before time.Duration, isCalm bool) time.Duration {
	if !isCalm {
		return watchInterval
	}
	return min(2*before, calmInterval)
}

func (w *watch) newcomers() []member {
	found := w.tree.search(false)
	before := w.watched
	w.watched = before.with(found)
	return slices.DeleteFunc(found, before.has)
}

func (w *watch) follow() (isWrittenDown bool) {
	for {
		fresh := w.newcomers()
		for _, process := range fresh {
			_ = w.register(process.id, unix.EVFILT_PROC, unix.NOTE_FORK)
		}
		if len(fresh) == 0 {
			break
		}
	}
	w.tree.mutex.Lock()
	current := w.tree.known.processes
	w.tree.mutex.Unlock()
	if maps.Equal(current, w.remembered) {
		return true
	}
	if clock.Since(w.rememberedAt) < watchInterval {
		return false
	}
	w.remember(current)
	w.remembered, w.rememberedAt = current, time.Now()
	return true
}

func (w *watch) close() {
	w.once.Do(func() {
		close(w.stopping)
		var wake unix.Kevent_t
		unix.SetKevent(&wake, 0, unix.EVFILT_USER, 0)
		wake.Fflags = unix.NOTE_TRIGGER
		_, _ = unix.Kevent(w.queue, []unix.Kevent_t{wake}, nil, nil)
		<-w.stopped
		_ = unix.Close(w.queue)
		w.remember(nil)
	})
	<-w.stopped
}
