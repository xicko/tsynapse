package adb

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	betterPatience = time.Second
	changeTimeout  = 4 * time.Second
	changeRest     = 10 * time.Minute
)

type rank int

const (
	nearest rank = iota
	onHub
	besidePhone
	elsewhere
)

type nodeOrder struct {
	hub     string
	beside  []string
	granted []string
	near    bool
}

func (s *Service) orderFor(ctx context.Context, deviceID string) nodeOrder {
	order := nodeOrder{hub: s.dependencies.Places.HubDevice()}
	beside, err := s.dependencies.Places.Beside(ctx, deviceID)
	if err != nil {
		s.dependencies.Logger.Error("look for the computers beside a phone", "device", deviceID, "error", err)
	}
	granted, err := s.permissions.store.list(ctx, deviceID)
	if err != nil {
		s.dependencies.Logger.Error("order the computers for adb", "device", deviceID, "error", err)
	}
	order.beside, order.granted = beside, granted
	return order
}

func (o nodeOrder) rankOf(nodeID string) rank {
	switch {
	case o.near && slices.Contains(o.beside, nodeID):
		return nearest
	case nodeID == o.hub:
		return onHub
	case slices.Contains(o.beside, nodeID):
		return besidePhone
	default:
		return elsewhere
	}
}

func (o nodeOrder) isAllowed(nodeID string) bool {
	return slices.Contains(o.granted, nodeID)
}

func (o nodeOrder) isBetter(nodeID, other string) bool {
	return o.rankOf(nodeID) < o.rankOf(other)
}

func (o nodeOrder) isWorthMore(nodeID, other string) bool {
	return o.isAllowed(nodeID) && o.isBetter(nodeID, other)
}

func (o nodeOrder) sorted(nodeIDs []string) []string {
	return slices.SortedFunc(slices.Values(nodeIDs), func(first, second string) int {
		return cmp.Or(cmp.Compare(o.rankOf(first), o.rankOf(second)), cmp.Compare(first, second))
	})
}

func (o nodeOrder) allowedFirst(nodeIDs []string) (allowed, others []string) {
	for _, nodeID := range o.sorted(nodeIDs) {
		if o.isAllowed(nodeID) {
			allowed = append(allowed, nodeID)
		} else {
			others = append(others, nodeID)
		}
	}
	return allowed, others
}

type restingChanges struct {
	mutex sync.Mutex
	until map[string]time.Time
}

func newRestingChanges() *restingChanges {
	return &restingChanges{until: map[string]time.Time{}}
}

func (r *restingChanges) rest(key string, until time.Time) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.until[key] = until
}

func (r *restingChanges) isResting(key string, now time.Time) bool {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	if now.Before(r.until[key]) {
		return true
	}
	delete(r.until, key)
	return false
}

func (s *Service) changeOver(ctx context.Context, phone target, connected string, found standing) (attempt, bool) {
	if !phone.online {
		return attempt{}, false
	}
	for _, nodeID := range found.order.sorted(found.free) {
		key := nodeID + " " + phone.serial
		if !found.order.isWorthMore(nodeID, connected) || s.changes.isResting(key, time.Now()) {
			continue
		}
		device, err := s.connectWithin(ctx, changeTimeout, nodeID, phone.serial)
		if err == nil {
			s.learn(ctx, phone.deviceID, nodeID, device.State)
		}
		if err == nil && device.State == stateReady {
			return attempt{nodeID: nodeID, device: device}, true
		}
		if ctx.Err() == nil && !errors.Is(err, nodelink.ErrDisconnected) {
			s.changes.rest(key, time.Now().Add(changeRest))
		}
	}
	return attempt{}, false
}

func (s *Service) connectWithin(ctx context.Context, limit time.Duration, nodeID, serial string) (nodelink.ADBDevice, error) {
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	return s.connectOn(ctx, nodeID, serial)
}
