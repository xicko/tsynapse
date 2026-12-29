package devices

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/devices/store"
	"github.com/xicko/tsynapse/server/internal/events"
)

const (
	syncInterval  = 30 * time.Second
	statusTimeout = 10 * time.Second
	outdatedAfter = 2 * time.Minute
)

type changes struct {
	added    []store.Device
	updated  []store.Device
	removed  []string
	newLooks int
	lastSync time.Time
}

func (s *Service) Run(ctx context.Context) error {
	var watching sync.WaitGroup
	defer watching.Wait()
	watching.Go(func() { s.followNeighbours(ctx) })
	watching.Go(func() { s.followPower(ctx) })
	problem, wasOutdated := "", false
	for ctx.Err() == nil {
		problem = s.logProblem(ctx, problem, s.sync(ctx))
		wasOutdated = s.announceAge(wasOutdated)
		s.endSilentUses()
		if problem == "" {
			if err := s.locate(ctx); err != nil && ctx.Err() == nil {
				s.dependencies.Logger.Warn("find out which devices are on the same network", "error", err)
			}
		}
		s.internet.haveLooked()
		if err := s.checkUsualPorts(ctx); err != nil && ctx.Err() == nil {
			s.dependencies.Logger.Warn("look for open adb ports", "error", err)
		}
		s.waitForSync(ctx)
	}
	return nil
}

func (s *Service) logProblem(ctx context.Context, previous string, err error) string {
	switch {
	case ctx.Err() != nil:
		return previous
	case err == nil && previous != "":
		s.dependencies.Logger.Info("the device sync works again")
	case err != nil && previous != err.Error():
		s.dependencies.Logger.Warn("sync the tailnet devices", "error", err)
	}
	if err == nil {
		return ""
	}
	return err.Error()
}

func (s *Service) hasJustReconnected() bool {
	at := s.reconnectedAt.Load()
	return at != nil && s.dependencies.Now().Sub(*at) < outageDoubt
}

func (s *Service) isOutdated(syncedAt time.Time) bool {
	return s.dependencies.Now().Sub(syncedAt) > outdatedAfter
}

func (s *Service) announceAge(wasOutdated bool) bool {
	last := s.lastSync()
	if last.IsZero() {
		last = s.startedAt
	}
	outdated := s.isOutdated(last)
	if outdated != wasOutdated {
		s.dependencies.Events.Publish(events.DevicesSynced, nil)
	}
	return outdated
}

func (s *Service) sync(ctx context.Context) error {
	observed, err := s.observe(ctx)
	if err != nil {
		return err
	}
	if err := s.keep(ctx, observed); err != nil {
		return err
	}
	if err := s.queries.MarkDevicesUsingHub(ctx, s.heard.all()); err != nil && ctx.Err() == nil {
		s.dependencies.Logger.Error("note which devices use the hub", "error", err)
	}
	if err := s.noteUnusual(ctx); err != nil && ctx.Err() == nil {
		s.dependencies.Logger.Error("look for new devices and names that moved", "error", err)
	}
	s.hubDevice.Store(&observed[0].ID)
	s.syncedAt.Store(new(s.dependencies.Now()))
	before := s.presence.sightings
	alerts := s.presence.next(observed, &s.power, s.dependencies.Now())
	s.tellAll(onAndOff(before, s.presence.sightings, observed))
	s.sendAlerts(ctx, s.withoutHeld(ctx, alerts))
	return nil
}

func (s *Service) keep(ctx context.Context, observed []store.Device) error {
	found, err := s.storeTailnet(ctx, observed)
	if err != nil {
		return err
	}
	if !found.lastSync.IsZero() && s.isOutdated(found.lastSync) {
		s.reconnectedAt.Store(new(s.dependencies.Now()))
	}
	if len(found.added) > 0 || len(found.removed) > 0 || found.newLooks > 0 {
		s.dependencies.Events.Publish(events.DevicesSynced, nil)
	}
	for _, device := range found.updated {
		s.publishUpdate(device.ID)
	}
	s.noteReturns(observed)
	return nil
}

func (s *Service) observe(ctx context.Context) ([]store.Device, error) {
	asking, cancel := context.WithTimeout(ctx, statusTimeout)
	defer cancel()
	status, err := s.dependencies.Tailnet.Status(asking)
	if err != nil {
		return nil, fmt.Errorf("ask tailscale for the devices: %w", err)
	}
	s.askLostPhones(ctx, status)
	online := s.isOnlineNow()
	devices, err := readTailnet(status, online, s.dependencies.Now())
	if err != nil {
		return nil, err
	}
	s.connections.Store(connectionsOf(status, online))
	s.noteLostLines(status, online)
	return devices, nil
}

func (s *Service) storeTailnet(ctx context.Context, observed []store.Device) (changes, error) {
	var found changes
	now := s.dependencies.Now()
	err := pgx.BeginFunc(ctx, s.dependencies.Database, func(transaction pgx.Tx) error {
		queries := s.queries.WithTx(transaction)
		stored, err := queries.ListSyncedDevices(ctx)
		if err != nil {
			return fmt.Errorf("read the known devices: %w", err)
		}
		found = compare(stored, observed)
		for _, devices := range [][]store.Device{found.added, found.updated} {
			for _, device := range devices {
				if err := queries.StoreDevice(ctx, storeParameters(device, now)); err != nil {
					return fmt.Errorf("store a device: %w", err)
				}
			}
		}
		if err := queries.RemoveDevices(ctx, store.RemoveDevicesParams{RemovedAt: now, Ids: found.removed}); err != nil {
			return fmt.Errorf("mark removed devices: %w", err)
		}
		if err := queries.MarkDevicesSynced(ctx, now); err != nil {
			return fmt.Errorf("mark synced devices: %w", err)
		}
		found.newLooks, err = giveCharacters(ctx, queries)
		return err
	})
	if err != nil {
		return changes{}, fmt.Errorf("store the tailnet: %w", err)
	}
	return found, nil
}

func (s *Service) publishUpdate(deviceID string) {
	s.dependencies.Events.Publish(events.DeviceUpdated, events.DeviceData{DeviceID: deviceID})
}

func compare(stored, observed []store.Device) changes {
	missing := make(map[string]store.Device, len(stored))
	found := changes{removed: []string{}}
	for _, device := range stored {
		missing[device.ID] = device
		found.lastSync = clock.Later(found.lastSync, device.SyncedAt)
	}
	for _, device := range observed {
		previous, known := missing[device.ID]
		delete(missing, device.ID)
		switch {
		case !known:
			found.added = append(found.added, device)
		case !sameDevice(previous, device):
			found.updated = append(found.updated, device)
		}
	}
	for deviceID := range missing {
		found.removed = append(found.removed, deviceID)
	}
	return found
}

func storeParameters(device store.Device, now time.Time) store.StoreDeviceParams {
	return store.StoreDeviceParams{
		ID:           device.ID,
		Name:         device.Name,
		Hostname:     device.Hostname,
		Os:           device.Os,
		OwnerLogin:   device.OwnerLogin,
		Addresses:    device.Addresses,
		Tags:         device.Tags,
		Online:       device.Online,
		LastSeenAt:   device.LastSeenAt,
		KeyExpiresAt: device.KeyExpiresAt,
		KeyExpired:   device.KeyExpired,
		JoinedAt:     device.JoinedAt,
		IsExitNode:   device.IsExitNode,
		SyncedAt:     now,

		OfferedNetworks: device.OfferedNetworks,
	}
}
