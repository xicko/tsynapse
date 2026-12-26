package security

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/security/store"
)

const (
	joinedWithin = 24 * time.Hour
	retention    = 180 * 24 * time.Hour
	tidyInterval = 5 * time.Minute
	noteTimeout  = 5 * time.Second
)

type Service struct {
	dependencies core.Dependencies
	queries      *store.Queries
	changing     sync.Mutex
}

func New(dependencies core.Dependencies) *Service {
	return &Service{dependencies: dependencies, queries: store.New(dependencies.Database)}
}

func (s *Service) UseDevices(devices core.Devices, places core.Places) {
	s.dependencies.Devices, s.dependencies.Places = devices, places
}

func (s *Service) Run(ctx context.Context) error {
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
	if _, err := s.queries.ExpireEvents(ctx, s.dependencies.Now().Add(-retention)); err != nil {
		return fmt.Errorf("delete security events past their retention: %w", err)
	}
	return nil
}

func (s *Service) Note(ctx context.Context, happened ...core.SecurityEvent) (isStored bool) {
	if len(happened) == 0 {
		return true
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), noteTimeout)
	defer cancel()
	isOwed, err := s.note(ctx, happened)
	if err != nil {
		s.dependencies.Logger.Error("note a security event", "kind", happened[0].Kind, "device", happened[0].DeviceID, "error", err)
		return false
	}
	if isOwed {
		s.tellOwed(ctx)
	}
	return true
}

func (s *Service) note(ctx context.Context, happened []core.SecurityEvent) (isOwed bool, err error) {
	choices, err := s.choices(ctx)
	if err != nil {
		return false, err
	}
	happened = slices.DeleteFunc(slices.Clone(happened), func(one core.SecurityEvent) bool { return choices[one.Kind] == off })
	if len(happened) == 0 {
		return false, nil
	}
	s.changing.Lock()
	defer s.changing.Unlock()
	var isNews bool
	err = pgx.BeginFunc(ctx, s.dependencies.Database, func(transaction pgx.Tx) error {
		queries := s.queries.WithTx(transaction)
		for _, one := range happened {
			isNewOne, err := s.store(ctx, queries, one, choices[one.Kind] == withMessage)
			if err != nil {
				return err
			}
			isNews = isNews || isNewOne
		}
		return nil
	})
	if err != nil {
		return false, err
	}
	if isNews {
		s.publish()
	}
	return nil
}

func (s *Service) store(ctx context.Context, queries *store.Queries, happened core.SecurityEvent, isOwed bool) (isNews bool, err error) {
	at, isReported := happened.At, !happened.At.IsZero()
	if now := s.dependencies.Now(); !isReported || at.After(now) {
		at = now
	}
	last, err := queries.FindLastEvent(ctx, store.FindLastEventParams{
		Kind:          string(happened.Kind),
		DeviceID:      happened.DeviceID,
		OtherDeviceID: happened.OtherDeviceID,
		Service:       happened.Service,
		Address:       happened.Address,
	})
	switch {
	case errors.Is(err, pgx.ErrNoRows):
	case err != nil:
		return false, fmt.Errorf("find the last security event of its kind: %w", err)
	case isReported && !at.After(last.LastAt):
		return false, nil
	case at.Sub(last.FirstAt) < joinedWithin:
		if err := queries.CountAgain(ctx, store.CountAgainParams{ID: last.ID, At: at, IsOwed: isOwed}); err != nil {
			return false, fmt.Errorf("count a security event: %w", err)
		}
		return true, nil
	}
	if happened, err = s.named(ctx, happened); err != nil {
		return false, err
	}
	err = queries.InsertEvent(ctx, store.InsertEventParams{
		Kind:          string(happened.Kind),
		DeviceID:      happened.DeviceID,
		DeviceName:    happened.DeviceName,
		OtherDeviceID: happened.OtherDeviceID,
		OtherName:     happened.OtherName,
		Service:       happened.Service,
		Address:       happened.Address,
		At:            at,
		IsOwed:        isOwed,
		TurnedOff:     string(happened.TurnedOff),
	})
	if err != nil {
		return false, fmt.Errorf("store a security event: %w", err)
	}
	return true, nil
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

func (s *Service) tellOwed(ctx context.Context) {
	if err := s.tell(ctx); err != nil && ctx.Err() == nil {
		s.dependencies.Logger.Error("tell the owner about security events", "error", err)
	}
}

func (s *Service) tell(ctx context.Context) error {
	s.changing.Lock()
	defer s.changing.Unlock()
	owed, err := s.queries.ListOwed(ctx)
	if err != nil {
		return fmt.Errorf("list the security events that nobody was told about: %w", err)
	}
	if len(owed) == 0 {
		return nil
	}
	now := s.dependencies.Now()
	message := messageAbout(owed)
	message.ExpiresAt = now.Add(usefulFor)
	if err := s.dependencies.Push.Send(ctx, message); err != nil {
		return fmt.Errorf("hand over the message: %w", err)
	}
	ids := make([]uuid.UUID, 0, len(owed))
	for _, event := range owed {
		ids = append(ids, event.ID)
	}
	if err := s.queries.MarkTold(ctx, store.MarkToldParams{ToldAt: now, Ids: ids}); err != nil {
		return fmt.Errorf("remember that the owner knows: %w", err)
	}
	return nil
}

func (s *Service) publish() {
	s.dependencies.Events.Publish(events.SecurityUpdated, nil)
}
