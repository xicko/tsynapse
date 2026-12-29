package devices

import (
	"context"
	"net/netip"
	"slices"
	"sync"
	"time"

	"tailscale.com/ipn/ipnstate"
	"tailscale.com/tailcfg"

	"github.com/xicko/tsynapse/server/internal/devices/store"
)

const (
	askPhoneAgain   = 5 * time.Minute
	askPhoneTimeout = 3 * time.Second
	askPhoneFor     = 24 * time.Hour
)

type askedPhone struct {
	at       time.Time
	lostAt   time.Time
	answered bool
}

type askedPhones struct {
	mutex sync.Mutex
	known map[string]askedPhone
}

func (a *askedPhones) keep(current map[string]askedPhone) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	a.known = current
}

func (a *askedPhones) of(deviceID string) (askedPhone, bool) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	asked, isKnown := a.known[deviceID]
	return asked, isKnown
}

func (a *askedPhones) lostBy(deviceID string) (lostAt time.Time, answers bool) {
	asked, _ := a.of(deviceID)
	return asked.lostAt, asked.answered
}

func (s *Service) askLostPhones(ctx context.Context, status *ipnstate.Status) {
	now := s.dependencies.Now()
	current := map[string]askedPhone{}
	var mutex sync.Mutex
	var asking sync.WaitGroup
	for _, peer := range status.Peer {
		deviceID, address := string(peer.ID), mainAddress(peer.TailscaleIPs)
		if peer.Online || peer.Expired || !isPhone(peer.OS) || !address.IsValid() || s.isOfOther(status, peer) {
			continue
		}
		asked, isKnown := s.phones.of(deviceID)
		if !isKnown {
			asked.lostAt = now
			if !peer.LastSeen.IsZero() {
				asked.lostAt = peer.LastSeen
			}
		}
		if !asked.answered && now.Sub(asked.lostAt) > askPhoneFor {
			continue
		}
		asking.Go(func() {
			if !isKnown || now.Sub(asked.at).Abs() >= askPhoneAgain {
				asked.at, asked.answered = now, s.reaches(ctx, address)
			}
			mutex.Lock()
			defer mutex.Unlock()
			current[deviceID] = asked
		})
	}
	asking.Wait()
	s.phones.keep(current)
}

func (s *Service) isOfOther(status *ipnstate.Status, peer *ipnstate.PeerStatus) bool {
	return !peer.IsTagged() && s.dependencies.BelongsToOther(status.User[peer.UserID].LoginName)
}

func (s *Service) reaches(ctx context.Context, address netip.Addr) bool {
	ctx, cancel := context.WithTimeout(ctx, askPhoneTimeout)
	defer cancel()
	answer, err := s.dependencies.Tailnet.Ping(ctx, address, tailcfg.PingDisco)
	return err == nil && answer.Err == ""
}

func (s *Service) asLastPlaced(rows []store.ListDevicesRow) []store.ListDevicesRow {
	placed := slices.Clone(rows)
	for index := range placed {
		device := &placed[index].Device
		if lostAt, answers := s.phones.lostBy(device.ID); answers {
			device.Online, device.LastSeenAt = false, storedTime(lostAt)
		}
	}
	return placed
}

func (s *Service) asLastSeen(rows []store.ListWhereaboutsRow) []store.ListWhereaboutsRow {
	seen := slices.Clone(rows)
	for index := range seen {
		if lostAt, answers := s.phones.lostBy(seen[index].DeviceID); answers {
			seen[index].Online, seen[index].LastSeenAt = false, storedTime(lostAt)
		}
	}
	return seen
}
