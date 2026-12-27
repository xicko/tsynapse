package devices

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/devices/store"
)

type holder struct {
	deviceID string
	isOnline bool
	seenAt   time.Time
}

func (h holder) had(at time.Time) bool {
	return h.isOnline || !h.seenAt.Before(at)
}

type internet struct {
	holders atomic.Pointer[map[netip.Addr]holder]
	sharing atomic.Pointer[map[netip.Addr][]holder]
	looked  chan struct{}
	once    sync.Once
}

func (i *internet) haveLooked() {
	i.once.Do(func() { close(i.looked) })
}

func (i *internet) keep(rows []store.ListDevicesRow, told map[string]toldEndpoints) {
	holders, sharing := map[netip.Addr]holder{}, map[netip.Addr][]holder{}
	for _, row := range rows {
		current := holder{deviceID: row.Device.ID, isOnline: row.Device.Online}
		if row.Device.LastSeenAt != nil {
			current.seenAt = *row.Device.LastSeenAt
		}
		for _, endpoint := range told[row.Device.ID].endpoints {
			address := endpoint.Addr().Unmap()
			if isPublicIPv4(address) {
				sharing[address] = append(sharing[address], current)
			}
			if before, isTaken := holders[address]; publicIPv6.Contains(address) && (!isTaken || !before.isOnline) {
				holders[address] = current
			}
		}
	}
	i.holders.Store(&holders)
	i.sharing.Store(&sharing)
	i.haveLooked()
}

func (i *internet) wait(ctx context.Context) error {
	select {
	case <-i.looked:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("wait for the addresses of the devices on the internet: %w", ctx.Err())
	}
}

func (i *internet) deviceAt(ctx context.Context, address netip.Addr, at time.Time) (string, error) {
	if err := i.wait(ctx); err != nil {
		return "", err
	}
	if holders := i.holders.Load(); holders != nil {
		if found, isKnown := (*holders)[address]; isKnown && found.had(at) {
			return found.deviceID, nil
		}
	}
	return "", core.ErrNotFound
}

func (s *Service) DeviceAt(ctx context.Context, address netip.Addr, seenBy string, at time.Time) (string, error) {
	if address.IsLoopback() {
		return seenBy, nil
	}
	deviceID, err := s.queries.FindDeviceAt(ctx, store.FindDeviceAtParams{Address: address, SeenBy: seenBy, At: at})
	switch {
	case err == nil:
		return deviceID, nil
	case !errors.Is(err, pgx.ErrNoRows):
		return "", fmt.Errorf("find the device of an address: %w", err)
	case publicIPv6.Contains(address):
		return s.internet.deviceAt(ctx, address, at)
	default:
		return "", core.ErrNotFound
	}
}

func (s *Service) ReachesFrom(ctx context.Context, deviceID string, address netip.Addr, at time.Time) (bool, error) {
	if !isPublicIPv4(address) {
		return false, nil
	}
	if err := s.internet.wait(ctx); err != nil {
		return false, err
	}
	sharing := s.internet.sharing.Load()
	return sharing != nil && slices.ContainsFunc((*sharing)[address], func(one holder) bool { return one.deviceID == deviceID && one.had(at) }), nil
}
