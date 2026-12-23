package settings

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/settings/store"
)

const tag = "settings"

type Settings struct {
	AlertsEnabled      bool      `json:"alertsEnabled" doc:"Send push alerts when devices come and go"`
	WakeEnabled        bool      `json:"wakeEnabled" doc:"Allow wake-on-LAN"`
	AgentAnswerMinutes int32     `json:"agentAnswerMinutes,omitempty" doc:"How long an agent waits for an answer before it stops. An agent that runs already keeps its own time until its next start, unless this one is shorter"`
	QuietWhileInUse    bool      `json:"quietWhileInUse" required:"false" doc:"While somebody works at a computer that shows a message too, it reaches the phones without a sound"`
	AgentHistoryDays   int32     `json:"agentHistoryDays" required:"false" doc:"How long the output of an agent session is kept after its last change, 0 for ever"`
	AgentsGoOn         bool      `json:"agentsGoOn" required:"false" doc:"An agent that was interrupted by a restart of its computer, or that waits for a usage limit, goes on by itself"`
	UpdatedAt          time.Time `json:"updatedAt"`
}

type UpdateSettingsInput struct {
	Body struct {
		AlertsEnabled      *bool  `json:"alertsEnabled,omitempty"`
		WakeEnabled        *bool  `json:"wakeEnabled,omitempty"`
		AgentAnswerMinutes *int32 `json:"agentAnswerMinutes,omitempty" minimum:"10" maximum:"1440"`
		QuietWhileInUse    *bool  `json:"quietWhileInUse,omitempty"`
		AgentHistoryDays   *int32 `json:"agentHistoryDays,omitempty" minimum:"0" maximum:"3650"`
		AgentsGoOn         *bool  `json:"agentsGoOn,omitempty"`
	}
}

func (s *Service) Register(api huma.API, _ chi.Router) {
	huma.Register(api, core.Operation("get-settings", http.MethodGet, "/settings", tag, "Read the settings", http.StatusOK), s.get)
	huma.Register(api, core.Operation("update-settings", http.MethodPatch, "/settings", tag, "Change the settings", http.StatusOK), s.update)
}

func (s *Service) get(ctx context.Context, _ *core.Empty) (*core.Output[Settings], error) {
	row, err := s.queries.GetSettings(ctx)
	if err != nil {
		return nil, err
	}
	return &core.Output[Settings]{Body: Settings(row)}, nil
}

func (s *Service) update(ctx context.Context, input *UpdateSettingsInput) (*core.Output[Settings], error) {
	updated, err := s.change(ctx, store.UpdateSettingsParams{
		AlertsEnabled:      input.Body.AlertsEnabled,
		WakeEnabled:        input.Body.WakeEnabled,
		AgentAnswerMinutes: input.Body.AgentAnswerMinutes,
		QuietWhileInUse:    input.Body.QuietWhileInUse,
		AgentHistoryDays:   input.Body.AgentHistoryDays,
		AgentsGoOn:         input.Body.AgentsGoOn,
	})
	if err != nil {
		return nil, err
	}
	return &core.Output[Settings]{Body: updated}, nil
}
