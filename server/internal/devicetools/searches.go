package devicetools

import (
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"
)

const (
	mostSearches = 20
	searchesLast = time.Hour
)

type searches struct {
	mutex sync.Mutex
	made  map[uuid.UUID][]time.Time
}

func (s *searches) fit(sessionID uuid.UUID, count int, now time.Time) bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.haveRoom(sessionID, count, now)
}

func (s *searches) take(sessionID uuid.UUID, count int, now time.Time) bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if !s.haveRoom(sessionID, count, now) {
		return false
	}
	if count > 0 {
		s.made[sessionID] = append(s.made[sessionID], slices.Repeat([]time.Time{now}, count)...)
	}
	return true
}

func (s *searches) haveRoom(sessionID uuid.UUID, count int, now time.Time) bool {
	maps.DeleteFunc(s.made, func(id uuid.UUID, times []time.Time) bool {
		s.made[id] = slices.DeleteFunc(times, func(at time.Time) bool { return now.Sub(at) >= searchesLast })
		return len(s.made[id]) == 0
	})
	return count == 0 || len(s.made[sessionID])+count <= mostSearches
}
