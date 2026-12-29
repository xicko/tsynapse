package settings

import (
	"context"
	"fmt"
	"log/slog"
	"time"
	_ "time/tzdata"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/settings/store"
)

type Service struct {
	queries   *store.Queries
	events    events.Publisher
	audit     core.Audit
	givers    core.Givers
	consents  core.Consents
	devices   core.Devices
	clipboard core.Clipboard
	suggested core.Suggestions
	logger    *slog.Logger
}

func New(dependencies core.Dependencies) *Service {
	return &Service{consents: dependencies.Consents, devices: dependencies.Devices, queries: store.New(dependencies.Database), events: dependencies.Events, audit: dependencies.Audit, logger: dependencies.Logger}
}

func (s *Service) UseGivers(givers core.Givers) {
	s.givers = givers
}

func (s *Service) UseConsents(consents core.Consents, devices core.Devices) {
	s.consents, s.devices = consents, devices
}

func (s *Service) UseClipboard(clipboard core.Clipboard) {
	s.clipboard = clipboard
}

func (s *Service) UseSuggestions(suggested core.Suggestions) {
	s.suggested = suggested
}

func (s *Service) Run(context.Context) error {
	return nil
}

func (s *Service) Current(ctx context.Context) (core.SettingsValues, error) {
	row, err := s.queries.GetSettings(ctx)
	if err != nil {
		return core.SettingsValues{}, fmt.Errorf("read settings: %w", err)
	}
	byAgent, byNode, err := readPolicies(row)
	if err != nil {
		return core.SettingsValues{}, err
	}
	return core.SettingsValues{
		AlertsEnabled:   row.AlertsEnabled,
		WakeEnabled:     row.WakeEnabled,
		AgentAnswer:     time.Duration(row.AgentAnswerMinutes) * time.Minute,
		QuietWhileInUse: row.QuietWhileInUse,
		AgentHistory:    time.Duration(row.AgentHistoryDays) * 24 * time.Hour,
		AgentsGoOn:      row.AgentsGoOn,
		MorningAt:       row.MorningAt,
		TimeZone:        row.TimeZone,
		ClipboardShared: row.ClipboardShared,

		ClipboardPictures:  row.ClipboardPictures,
		SumUpNotifications: row.SumUpNotifications,

		ClipboardPicturesByThemselves: row.ClipboardPicturesByThemselves,

		AgentsReadNotifications: row.AgentsReadNotifications,
		RingsOnPhoneInUse:       row.RingsOnPhoneInUse,

		RemoveDoneWorktrees: row.RemoveDoneWorktrees,
		ComputersApprove:    row.ComputersApprove,

		AgentsSuggestMessages: row.AgentsSuggestMessages,

		AgentPolicies:         plainPolicies(byAgent),
		AgentPolicyExceptions: plainPolicies(byNode),
	}, nil
}

func toSettings(row store.Setting) (Settings, error) {
	byAgent, byNode, err := readPolicies(row)
	if err != nil {
		return Settings{}, err
	}
	return Settings{
		AlertsEnabled:      row.AlertsEnabled,
		WakeEnabled:        row.WakeEnabled,
		AgentAnswerMinutes: row.AgentAnswerMinutes,
		QuietWhileInUse:    row.QuietWhileInUse,
		AgentHistoryDays:   row.AgentHistoryDays,
		AgentsGoOn:         row.AgentsGoOn,
		MorningAt:          row.MorningAt,
		TimeZone:           row.TimeZone,
		ClipboardShared:    row.ClipboardShared,
		ClipboardPictures:  row.ClipboardPictures,
		UpdatedAt:          row.UpdatedAt,
		SumUpNotifications: row.SumUpNotifications,

		ClipboardPicturesByThemselves: row.ClipboardPicturesByThemselves,

		AgentsReadNotifications: row.AgentsReadNotifications,
		RingsOnPhoneInUse:       row.RingsOnPhoneInUse,

		RemoveDoneWorktrees: row.RemoveDoneWorktrees,
		ComputersApprove:    row.ComputersApprove,

		AgentsSuggestMessages: row.AgentsSuggestMessages,

		AgentPolicies:         byAgent,
		AgentPolicyExceptions: byNode,
	}, nil
}

func (s *Service) change(ctx context.Context, wanted store.UpdateSettingsParams) (Settings, error) {
	row, err := s.queries.UpdateSettings(ctx, wanted)
	if err != nil {
		return Settings{}, fmt.Errorf("update settings: %w", err)
	}
	if shared := wanted.ClipboardShared; shared != nil && !*shared {
		s.clipboard.ForgetUnpinned()
	}
	if pictures := wanted.ClipboardPictures; pictures != nil && !*pictures {
		s.clipboard.ForgetPictures()
	}
	if suggests := wanted.AgentsSuggestMessages; suggests != nil {
		s.suggested.SuggestionsTurned(ctx, *suggests)
	}
	s.events.Publish(events.SettingsUpdated, nil)
	return toSettings(row)
}
