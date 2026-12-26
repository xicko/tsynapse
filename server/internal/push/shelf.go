package push

import (
	"slices"
	"sync"
	"time"
)

const (
	shelfForYielding = 50
	shelfForQuiet    = 70
	shelfForCopies   = 10
)

type shelf struct {
	forYielding int
	forQuiet    int

	mutex sync.Mutex
	kept  map[string][]time.Time
}

func newShelf(forYielding, forQuiet int) *shelf {
	return &shelf{forYielding: forYielding, forQuiet: forQuiet, kept: map[string][]time.Time{}}
}

func (s *shelf) hasRoom(deviceID string, outgoing message, now time.Time) bool {
	if !outgoing.GivesWay {
		return true
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.kept[deviceID] = slices.DeleteFunc(s.kept[deviceID], func(until time.Time) bool { return !until.After(now) })
	if outgoing.Quiet {
		return len(s.kept[deviceID]) < s.forQuiet
	}
	return len(s.kept[deviceID]) < s.forYielding
}

func (s *shelf) put(deviceID string, outgoing message) {
	if !outgoing.GivesWay {
		return
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.kept[deviceID] = append(s.kept[deviceID], outgoing.ExpiresAt)
}
