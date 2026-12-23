package adb

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/adb/store"
)

type grantStore interface {
	list(ctx context.Context, deviceID string) ([]string, error)
	allow(ctx context.Context, deviceID, nodeID string) error
	deny(ctx context.Context, deviceID, nodeID string) error
}

type storedGrants struct {
	queries *store.Queries
	now     func() time.Time
}

func (g storedGrants) list(ctx context.Context, deviceID string) ([]string, error) {
	nodeIDs, err := g.queries.ListGrants(ctx, deviceID)
	if err != nil {
		return nil, fmt.Errorf("read which computers a phone allows: %w", err)
	}
	return nodeIDs, nil
}

func (g storedGrants) allow(ctx context.Context, deviceID, nodeID string) error {
	err := g.queries.StoreGrant(ctx, store.StoreGrantParams{DeviceID: deviceID, NodeID: nodeID, AllowedAt: g.now()})
	if err != nil {
		return fmt.Errorf("remember that a phone allows a computer: %w", err)
	}
	return nil
}

func (g storedGrants) deny(ctx context.Context, deviceID, nodeID string) error {
	err := g.queries.RemoveGrant(ctx, store.RemoveGrantParams{DeviceID: deviceID, NodeID: nodeID})
	if err != nil {
		return fmt.Errorf("remember that a phone does not allow a computer: %w", err)
	}
	return nil
}

type permissions struct {
	store grantStore
	mutex sync.Mutex
	known map[string]bool
}

func newPermissions(store grantStore) *permissions {
	return &permissions{store: store, known: map[string]bool{}}
}

func (p *permissions) learn(ctx context.Context, deviceID, nodeID, state string) error {
	if state != stateReady && state != stateUnauthorized {
		return nil
	}
	key, allowed := deviceID+" "+nodeID, state == stateReady
	p.mutex.Lock()
	previous, known := p.known[key]
	p.mutex.Unlock()
	if known && previous == allowed {
		return nil
	}
	change := p.store.deny
	if allowed {
		change = p.store.allow
	}
	if err := change(context.WithoutCancel(ctx), deviceID, nodeID); err != nil {
		return err
	}
	p.mutex.Lock()
	defer p.mutex.Unlock()
	p.known[key] = allowed
	return nil
}

func (s *Service) learn(ctx context.Context, deviceID, nodeID, state string) {
	if err := s.permissions.learn(ctx, deviceID, nodeID, state); err != nil {
		s.dependencies.Logger.Error("remember an adb permission", "device", deviceID, "node", nodeID, "error", err)
	}
}

func (s *Service) allowedFirst(ctx context.Context, deviceID string, nodeIDs []string) (allowed, others []string) {
	granted, err := s.permissions.store.list(ctx, deviceID)
	if err != nil {
		s.dependencies.Logger.Error("order the computers for adb", "device", deviceID, "error", err)
	}
	for _, nodeID := range slices.Sorted(slices.Values(nodeIDs)) {
		if slices.Contains(granted, nodeID) {
			allowed = append(allowed, nodeID)
		} else {
			others = append(others, nodeID)
		}
	}
	return allowed, others
}
