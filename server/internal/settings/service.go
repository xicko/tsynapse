package settings

import (
	"context"
	"fmt"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/settings/store"
)

type Service struct {
	queries *store.Queries
	events  events.Publisher
}

func New(dependencies core.Dependencies) *Service {
	return &Service{queries: store.New(dependencies.Database), events: dependencies.Events}
}

func (s *Service) Run(context.Context) error {
	return nil
}

func (s *Service) Current(ctx context.Context) (core.SettingsValues, error) {
	row, err := s.queries.GetSettings(ctx)
	if err != nil {
		return core.SettingsValues{}, fmt.Errorf("read settings: %w", err)
	}
	return core.SettingsValues{
		AlertsEnabled:   row.AlertsEnabled,
		WakeEnabled:     row.WakeEnabled,
		AgentAnswer:     time.Duration(row.AgentAnswerMinutes) * time.Minute,
		QuietWhileInUse: row.QuietWhileInUse,
		AgentHistory:    time.Duration(row.AgentHistoryDays) * 24 * time.Hour,
		AgentsGoOn:      row.AgentsGoOn,
	}, nil
}

func (s *Service) change(ctx context.Context, wanted store.UpdateSettingsParams) (Settings, error) {
	row, err := s.queries.UpdateSettings(ctx, wanted)
	if err != nil {
		return Settings{}, fmt.Errorf("update settings: %w", err)
	}
	s.events.Publish(events.SettingsUpdated, nil)
	return Settings(row), nil
}
