package audit

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/audit/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
)

const (
	systemActor    = "system"
	retention      = 180 * 24 * time.Hour
	expiryInterval = time.Hour
	recordTimeout  = 5 * time.Second
)

type Service struct {
	queries *store.Queries
	logger  *slog.Logger
	now     func() time.Time
}

func New(dependencies core.Dependencies) *Service {
	return &Service{
		queries: store.New(dependencies.Database),
		logger:  dependencies.Logger,
		now:     dependencies.Now,
	}
}

func (s *Service) Run(ctx context.Context) error {
	s.expireEvery(ctx, expiryInterval)
	return nil
}

func (s *Service) Record(ctx context.Context, action, target string, outcome core.Outcome) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), recordTimeout)
	defer cancel()
	login, deviceID := actor(ctx)
	err := s.queries.InsertAuditEntry(ctx, store.InsertAuditEntryParams{
		At:            s.now(),
		ActorLogin:    login,
		ActorDeviceID: deviceID,
		Action:        storable(action),
		Target:        storable(target),
		Outcome:       string(outcome),
	})
	if err != nil {
		return fmt.Errorf("record an audit entry: %w", err)
	}
	return nil
}

func actor(ctx context.Context) (login, deviceID string) {
	caller, found := identity.FromContext(ctx)
	if !found {
		return systemActor, ""
	}
	if len(caller.Tags) > 0 {
		return strings.Join(caller.Tags, ","), caller.DeviceID
	}
	return caller.Login, caller.DeviceID
}

func storable(text string) string {
	return strings.ToValidUTF8(strings.ReplaceAll(text, "\x00", "\uFFFD"), "\uFFFD")
}

func (s *Service) expireEvery(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		if err := s.expire(ctx); err != nil && ctx.Err() == nil {
			s.logger.Error("delete old audit entries", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (s *Service) expire(ctx context.Context) error {
	deleted, err := s.queries.ExpireAuditEntries(ctx, s.now().Add(-retention))
	if err != nil {
		return fmt.Errorf("delete audit entries past their retention: %w", err)
	}
	if deleted > 0 {
		s.logger.Info("deleted old audit entries", "count", deleted)
	}
	return nil
}
