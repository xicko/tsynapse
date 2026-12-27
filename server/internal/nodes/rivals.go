package nodes

import (
	"slices"
	"sync"
	"time"
)

const (
	rivalWindow    = 10 * time.Minute
	rivalTakeovers = 3

	rivalsProblem = "tsynapse runs twice on this computer, and both take the connection from each other, so terminals and agents end again and again. Stop one of them, or update both, then only one works."
)

type rivals struct {
	mutex     sync.Mutex
	takeovers map[string][]time.Time
}

func newRivals() *rivals {
	return &rivals{takeovers: map[string][]time.Time{}}
}

func (r *rivals) add(nodeID string, now time.Time) (startsFight bool) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	recent := append(r.recent(nodeID, now), now)
	r.takeovers[nodeID] = recent
	return len(recent) == rivalTakeovers
}

func (r *rivals) fight(nodeID string, now time.Time) bool {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	return len(r.recent(nodeID, now)) >= rivalTakeovers
}

func (r *rivals) recent(nodeID string, now time.Time) []time.Time {
	recent := slices.DeleteFunc(r.takeovers[nodeID], func(at time.Time) bool { return now.Sub(at) > rivalWindow })
	if len(recent) == 0 {
		delete(r.takeovers, nodeID)
		return nil
	}
	r.takeovers[nodeID] = recent
	return recent
}
