package push

import (
	"maps"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
)

const workCategory = "agents-at-work"

func (s *Service) ShowWork(data map[string]string, until time.Time) {
	id, err := uuid.NewV7()
	if err != nil || s.dependencies.Config.FCMCredentialsFile == "" {
		return
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.stopped {
		return
	}
	pushedOut, _ := s.waiting.add(message{id: id.String(), Message: core.Message{
		Category:  workCategory,
		Key:       workCategory,
		GivesWay:  true,
		ExpiresAt: until,
		EndsAt:    until,
		Data:      maps.Clone(data),
	}})
	for _, left := range pushedOut {
		logDropped(s.dependencies.Logger, target{}, left, errPushedOut)
	}
	signal(s.arrived)
}
