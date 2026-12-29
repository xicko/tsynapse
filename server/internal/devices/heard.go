package devices

import (
	"maps"
	"slices"
	"sync"
	"time"
)

type heard struct {
	mutex sync.Mutex
	last  map[string]time.Time
}

func (h *heard) note(deviceID string, at time.Time) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	if h.last == nil {
		h.last = map[string]time.Time{}
	}
	h.last[deviceID] = at
}

func (h *heard) from(deviceID string) time.Time {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	return h.last[deviceID]
}

func (h *heard) all() []string {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	return slices.Collect(maps.Keys(h.last))
}

func (s *Service) Heard(deviceID string) {
	s.heard.note(deviceID, s.dependencies.Now())
}
