package push

import (
	"slices"

	"github.com/xicko/tsynapse/server/internal/poke"
)

type needlessCopy struct {
	deviceID string
	key      string
}

func (s *Service) WithdrawFrom(deviceID, key string) {
	if deviceID == "" || len(usable([]string{key})) == 0 || !s.configured() {
		return
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.stopped {
		return
	}
	s.needless = append(s.needless, needlessCopy{deviceID: deviceID, key: key})
	poke.Send(s.arrived)
}

func (s *Service) takeNeedless() []needlessCopy {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	taken := s.needless
	s.needless = nil
	return taken
}

func (c *courier) withdrawFrom(copies []needlessCopy) {
	if c.fcm == nil {
		return
	}
	for _, one := range copies {
		if c.withdrawals.ledger.spare(one.deviceID, one.key) {
			c.withdrawals.from(one.deviceID, []string{one.key})
			c.beforeUnlock.tookBack(one.deviceID)
		}
	}
}

func (m message) on(deviceID string) message {
	if !m.RingsAnyway && slices.Contains(m.QuietOn, deviceID) {
		m.Quiet, m.Urgent = true, false
	}
	return m
}
