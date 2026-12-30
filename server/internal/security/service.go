package security

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"golang.org/x/sync/semaphore"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/security/store"
)

const (
	joinedWithin  = 24 * time.Hour
	retention     = 180 * 24 * time.Hour
	tidyInterval  = 5 * time.Minute
	noteTimeout   = 5 * time.Second
	mostAddresses = 20

	furtherAddresses = "*"
)

type Service struct {
	dependencies core.Dependencies
	queries      *store.Queries
	changing     *semaphore.Weighted
	reporting    sync.Map

	seeing  sync.Mutex
	sights  map[string]nodelink.LoginSight
	keys    map[string]heardKeys
	screens screenSight

	mutex    sync.Mutex
	noting   sync.WaitGroup
	isEnding bool
}

func New(dependencies core.Dependencies) *Service {
	return &Service{
		dependencies: dependencies,
		queries:      store.New(dependencies.Database),
		changing:     semaphore.NewWeighted(1),
		sights:       map[string]nodelink.LoginSight{},
		keys:         map[string]heardKeys{},
	}
}

func (s *Service) UseDevices(devices core.Devices, places core.Places) {
	s.dependencies.Devices, s.dependencies.Places = devices, places
}

type screenSight interface {
	Sees(nodeID string) (sees, isKnown bool)
}

func (s *Service) UseScreenSight(screens screenSight) { s.screens = screens }

func (s *Service) Run(ctx context.Context) error {
	defer s.finishNoting()
	ticker := time.NewTicker(tidyInterval)
	defer ticker.Stop()
	for {
		if err := s.expire(ctx); err != nil && ctx.Err() == nil {
			s.dependencies.Logger.Error("delete old security events", "error", err)
		}
		s.tellOwed(ctx)
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}

func (s *Service) expire(ctx context.Context) error {
	now := s.dependencies.Now()
	if _, err := s.queries.ExpireEvents(ctx, now.Add(-retention)); err != nil {
		return fmt.Errorf("delete security events past their retention: %w", err)
	}
	if err := s.queries.ExpireLogins(ctx, now.Add(-loginsKnownFor)); err != nil {
		return fmt.Errorf("forget old logins: %w", err)
	}
	if err := s.queries.ExpireLoginKeys(ctx, now.Add(-retention)); err != nil {
		return fmt.Errorf("forget the keys of computers that are gone: %w", err)
	}
	return nil
}

func (s *Service) Note(ctx context.Context, happened ...core.SecurityEvent) (isStored bool) {
	if len(happened) == 0 {
		return true
	}
	return s.noteWithin(ctx, noteTimeout, happened...)
}

func (s *Service) noteWithin(ctx context.Context, limit time.Duration, happened ...core.SecurityEvent) (isStored bool) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), limit)
	defer cancel()
	isOwed, err := s.keep(ctx, happened, nil)
	if err != nil {
		s.dependencies.Logger.Error("note a security event", "kind", happened[0].Kind, "device", happened[0].DeviceID, "error", err)
		return false
	}
	if isOwed {
		s.tellOwed(ctx)
	}
	return true
}

func (s *Service) waitForTurn(ctx context.Context) error {
	if err := s.changing.Acquire(ctx, 1); err != nil {
		return fmt.Errorf("wait until nobody else changes the security events: %w", err)
	}
	return nil
}

func (s *Service) keep(ctx context.Context, happened []core.SecurityEvent, remember func(*store.Queries) error) (hasOwed bool, err error) {
	if err := s.waitForTurn(ctx); err != nil {
		return false, err
	}
	defer s.changing.Release(1)
	choices, err := s.choices(ctx)
	if err != nil {
		return false, err
	}
	isOwed := func(one core.SecurityEvent) bool { return choices[one.Kind] == withMessage && !one.Quiet }
	happened = slices.DeleteFunc(slices.Clone(happened), func(one core.SecurityEvent) bool { return choices[one.Kind] == off })
	err = pgx.BeginFunc(ctx, s.dependencies.Database, func(transaction pgx.Tx) error {
		queries := s.queries.WithTx(transaction)
		if remember != nil {
			if err := remember(queries); err != nil {
				return err
			}
		}
		for _, one := range happened {
			if err := s.store(ctx, queries, one, isOwed(one)); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return false, err
	}
	if len(happened) > 0 {
		s.publish()
	}
	return slices.ContainsFunc(happened, isOwed), nil
}

func (s *Service) store(ctx context.Context, queries *store.Queries, happened core.SecurityEvent, isOwed bool) error {
	at := happened.At
	if now := s.dependencies.Now(); at.IsZero() || at.After(now) {
		at = now
	}
	about, _ := find(string(happened.Kind))
	count, firstAt := max(happened.Count, 1), at
	if !happened.FirstAt.IsZero() && happened.FirstAt.Before(at) {
		firstAt = happened.FirstAt
	}
	dayBefore, dayAfter := at.Add(-joinedWithin), at.Add(joinedWithin)
	joined, err := queries.FindEventNear(ctx, store.FindEventNearParams{
		Kind:          string(happened.Kind),
		DeviceID:      happened.DeviceID,
		OtherDeviceID: happened.OtherDeviceID,
		Service:       happened.Service,
		Address:       happened.Address,
		TurnedOff:     string(happened.TurnedOff),
		DayBefore:     dayBefore,
		DayAfter:      dayAfter,
		AnySource:     about.countsAll,
	})
	if err == nil {
		err := queries.CountAgain(ctx, store.CountAgainParams{
			ID:            joined,
			OtherDeviceID: happened.OtherDeviceID,
			Address:       happened.Address,
			Added:         count,
			FirstAt:       firstAt,
			At:            at,
			IsOwed:        isOwed,
			MoreThan:      about.moreThan,
		})
		if err != nil {
			return fmt.Errorf("count a security event: %w", err)
		}
		return nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("find the security event of its kind on that day: %w", err)
	}
	if happened.Address != "" && happened.Address != furtherAddresses {
		listed, err := queries.CountAddressesNear(ctx, store.CountAddressesNearParams{
			Kind:      string(happened.Kind),
			DeviceID:  happened.DeviceID,
			Besides:   furtherAddresses,
			DayBefore: dayBefore,
			DayAfter:  dayAfter,
			Most:      mostAddresses,
		})
		if err != nil {
			return fmt.Errorf("count the addresses of that day: %w", err)
		}
		if listed == mostAddresses {
			happened.Address = furtherAddresses
			return s.store(ctx, queries, happened, isOwed)
		}
	}
	if happened, err = s.named(ctx, happened); err != nil {
		return err
	}
	err = queries.InsertEvent(ctx, store.InsertEventParams{
		Kind:          string(happened.Kind),
		DeviceID:      happened.DeviceID,
		DeviceName:    happened.DeviceName,
		OtherDeviceID: happened.OtherDeviceID,
		OtherName:     happened.OtherName,
		Service:       happened.Service,
		Address:       happened.Address,
		Count:         count,
		FirstAt:       firstAt,
		At:            at,
		IsOwed:        isOwed && count > about.moreThan,
		TurnedOff:     string(happened.TurnedOff),
	})
	if err != nil {
		return fmt.Errorf("store a security event: %w", err)
	}
	return nil
}

func (s *Service) named(ctx context.Context, happened core.SecurityEvent) (core.SecurityEvent, error) {
	if happened.DeviceName != "" {
		return happened, nil
	}
	var err error
	if happened.DeviceName, err = s.nameOf(ctx, happened.DeviceID); err != nil {
		return happened, err
	}
	happened.OtherName, err = s.nameOf(ctx, happened.OtherDeviceID)
	return happened, err
}

func (s *Service) nameOf(ctx context.Context, deviceID string) (string, error) {
	if deviceID == "" {
		return "", nil
	}
	device, err := s.dependencies.Devices.Find(ctx, deviceID)
	if errors.Is(err, core.ErrNotFound) {
		return deviceID, nil
	}
	if err != nil {
		return "", fmt.Errorf("read the name of a device of a security event: %w", err)
	}
	return fullName(device), nil
}

func fullName(device core.Device) string {
	shown, inTailnet := device.DisplayName(), core.ShortName(device.Name)
	if strings.EqualFold(shown, inTailnet) {
		return shown
	}
	return fmt.Sprintf("%s (%s)", shown, inTailnet)
}

func (s *Service) publish() {
	s.dependencies.Events.Publish(events.SecurityUpdated, nil)
}
