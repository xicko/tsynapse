package push

import (
	"github.com/xicko/tsynapse/server/internal/poke"
)

func (s *Service) Clear(deviceID string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.stopped {
		return
	}
	s.cleared = append(s.cleared, deviceID)
	poke.Send(s.arrived)
}

func (s *Service) takeCleared() []string {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	taken := s.cleared
	s.cleared = nil
	return taken
}

func (c *courier) clear(deviceIDs []string) {
	for _, deviceID := range deviceIDs {
		for holder, keys := range c.withdrawals.ledger.clear(deviceID) {
			c.takeOff(holder, keys)
		}
	}
}

func (l *ledger) clear(deviceID string) map[target][]string {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	held := map[target][]string{}
	for key, one := range l.sent {
		for holder := range one.holders {
			if holder.deviceID == deviceID {
				held[holder] = append(held[holder], key)
				delete(one.holders, holder)
			}
		}
	}
	return held
}
