package devices

import (
	"slices"
	"sync"
	"time"

	"tailscale.com/ipn/ipnstate"

	"github.com/xicko/tsynapse/server/internal/core"
)

const lostLineAfter = 5 * time.Minute

type isOnline func(peer *ipnstate.PeerStatus) bool

func (s *Service) isOnlineNow() isOnline {
	linked := s.dependencies.Nodes.NodeIDs()
	return func(peer *ipnstate.PeerStatus) bool {
		deviceID := string(peer.ID)
		if _, answers := s.phones.lostBy(deviceID); answers {
			return true
		}
		return peer.Online || slices.Contains(linked, deviceID) && !s.power.isLeaving(deviceID)
	}
}

type lostLines struct {
	mutex   sync.Mutex
	lasting core.Lasting
	long    map[string]bool
}

func (l *lostLines) see(deviceID string, isLost bool, now time.Time) (isNews bool) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	isLong := l.lasting.For(deviceID, isLost, now) > lostLineAfter
	if isLong == l.long[deviceID] {
		return false
	}
	if !isLong {
		delete(l.long, deviceID)
		return true
	}
	if l.long == nil {
		l.long = map[string]bool{}
	}
	l.long[deviceID] = true
	return true
}

func (l *lostLines) has(deviceID string) bool {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	return l.long[deviceID]
}

func (s *Service) noteLostLines(status *ipnstate.Status, online isOnline) {
	now := s.dependencies.Now()
	for _, peer := range status.Peer {
		deviceID := string(peer.ID)
		if s.lostLines.see(deviceID, online(peer) && !peer.Online, now) {
			s.publishUpdate(deviceID)
		}
	}
}
