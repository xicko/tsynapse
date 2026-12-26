package trial

import (
	"slices"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
)

const (
	shortWait = 5 * time.Millisecond
	mostWaits = 100
)

type lateness struct {
	mutex sync.Mutex
	waits []time.Duration
	stop  chan struct{}
}

func watchLateness() *lateness {
	opened := &lateness{stop: make(chan struct{})}
	go opened.watch()
	return opened
}

func (l *lateness) watch() {
	for {
		began := time.Now()
		select {
		case <-l.stop:
			return
		case <-time.After(shortWait):
		}
		l.mutex.Lock()
		l.waits = append(l.waits, clock.AwakeSince(began)-shortWait)
		l.mutex.Unlock()
	}
}

func (l *lateness) take() time.Duration {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	waits := l.waits
	l.waits = nil
	if len(waits) == 0 {
		return 0
	}
	slices.Sort(waits)
	return waits[len(waits)*(mostWaits-1)/mostWaits]
}

func (l *lateness) close() { close(l.stop) }
