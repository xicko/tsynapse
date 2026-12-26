package security

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/security/store"
)

const (
	joinedWithin   = 24 * time.Hour
	retention      = 180 * 24 * time.Hour
	expiryInterval = time.Hour
	noteTimeout    = 5 * time.Second
)

type Service struct {
	dependencies core.Dependencies
	queries      *store.Queries
	noting       sync.Mutex
}

func New(dependencies core.Dependencies) *Service {
	return &Service{dependencies: dependencies, queries: store.New(dependencies.Database)}
}

func (s *Service) Run(ctx context.Context) error {
	ticker := time.NewTicker(expiryInterval)
	defer ticker.Stop()
	for {
		if err := s.expire(ctx); err != nil && ctx.Err() == nil {
			s.dependencies.Logger.Error("delete old security events", "error", err)
		}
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

func (s *Service) Note(ctx context.Context, happened ...core.SecurityEvent) {
	if len(happened) == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), noteTimeout)
	defer cancel()
	if err := s.note(ctx, happened); err != nil {
		s.dependencies.Logger.Error("note a security event", "kind", happened[0].Kind, "device", happened[0].DeviceID, "error", err)
	}
}

func (s *Service) note(ctx context.Context, happened []core.SecurityEvent) error {
	choices, err := s.choices(ctx)
	if err != nil {
		return err
	}
	s.noting.Lock()
	defer s.noting.Unlock()
	var isStored bool
	var untold []store.SecurityEvent
	for _, one := range happened {
		choice := choices[one.Kind]
		if choice == off {
			continue
		}
		stored, err := s.store(ctx, one)
		if err != nil {
			return err
		}
		isStored = true
		if choice == withMessage && stored.ToldAt == nil {
			untold = append(untold, stored)
		}
	}
	if isStored {
		s.publish()
	}
	return s.tell(ctx, untold)
}

func (s *Service) store(ctx context.Context, happened core.SecurityEvent) (store.SecurityEvent, error) {
	now := s.dependencies.Now()
	joined, err := s.queries.JoinEvent(ctx, store.JoinEventParams{
		At:            now,
		Kind:          string(happened.Kind),
		DeviceID:      happened.DeviceID,
		OtherDeviceID: happened.OtherDeviceID,
		FirstAfter:    now.Add(-joinedWithin),
	})
	if err == nil {
		return joined, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return store.SecurityEvent{}, fmt.Errorf("count a security event: %w", err)
	}
	stored, err := s.queries.InsertEvent(ctx, store.InsertEventParams{
		Kind:          string(happened.Kind),
		DeviceID:      happened.DeviceID,
		DeviceName:    happened.DeviceName,
		OtherDeviceID: happened.OtherDeviceID,
		OtherName:     happened.OtherName,
		At:            now,
	})
	if err != nil {
		return store.SecurityEvent{}, fmt.Errorf("store a security event: %w", err)
	}
	return stored, nil
}

func (s *Service) tell(ctx context.Context, untold []store.SecurityEvent) error {
	if len(untold) == 0 {
		return nil
	}
	now := s.dependencies.Now()
	message := messageAbout(untold)
	message.ExpiresAt = now.Add(usefulFor)
	if err := s.dependencies.Push.Send(ctx, message); err != nil {
		return fmt.Errorf("tell the owner about a security event: %w", err)
	}
	ids := make([]uuid.UUID, 0, len(untold))
	for _, event := range untold {
		ids = append(ids, event.ID)
	}
	if err := s.queries.MarkTold(ctx, store.MarkToldParams{ToldAt: now, Ids: ids}); err != nil {
		return fmt.Errorf("remember that the owner knows about a security event: %w", err)
	}
	return nil
}

func (s *Service) publish() {
	s.dependencies.Events.Publish(events.SecurityUpdated, nil)
}
