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
	AgentHistoryDays   int32     `json:"agentHistoryDays" required:"false" doc:"How long the output of agents is kept, 0 for ever"`
	AgentsGoOn         bool      `json:"agentsGoOn" required:"false" doc:"An agent that was interrupted by a restart of its computer, or that waits for a usage limit, goes on by itself"`
	MorningAt          string    `json:"morningAt" required:"false" doc:"When one message tells what agents did by themselves since the evening before, in the time zone of the owner. Empty means never"`
	TimeZone           string    `json:"timeZone" required:"false" doc:"The IANA time zone of the owner. The app on the phone keeps it up to date, and it is empty until an app said it"`
	ClipboardShared    bool      `json:"clipboardShared" required:"false" doc:"What is copied on one device can be pasted on the others. The hub keeps it in memory for a day"`
	ClipboardPictures  bool      `json:"clipboardPictures" required:"false" doc:"Copied pictures go along, too, while clipboardShared is on. The hub keeps the last 5 in memory for an hour"`
	UpdatedAt          time.Time `json:"updatedAt"`
	SumUpNotifications bool      `json:"sumUpNotifications" required:"false" doc:"When a device was away, an agent on a computer of the owner may read the texts of its notifications to sum them up. They go to Anthropic or OpenAI for that"`

	ClipboardPicturesByThemselves bool `json:"clipboardPicturesByThemselves" required:"false" doc:"While clipboardPictures is on, too, a device sends a copied picture by itself and puts the newest one of another device into its clipboard. Without it a picture leaves and arrives only by hand"`

	AgentsReadNotifications bool `json:"agentsReadNotifications" required:"false" doc:"An agent may read notifications when the owner asks it to. Their texts go to Anthropic or OpenAI for that. Codes, secrets and banks are left out, and a session that never asks before it does something cannot read any"`

	RingsOnPhoneInUse   bool `json:"ringsOnPhoneInUse" required:"false" doc:"While a phone is in use, a message that it shows reaches the other phones without a sound. An urgent message rings on all of them"`
	RemoveDoneWorktrees bool `json:"removeDoneWorktrees" required:"false" doc:"Once a day each computer removes the Git worktrees that are surely done. They can be brought back for 30 days"`

	ComputersApprove bool `json:"computersApprove" required:"false" doc:"A computer may approve what agents ask for, and what gives them or a computer more, like a phone. Then an agent on that computer can approve it, too"`

	AgentsSuggestMessages bool `json:"agentsSuggestMessages" required:"false" doc:"After an answer an agent suggests the next message. Its program asks the model once more for that, which counts toward the usage limits"`

	AgentPolicies         map[string]AgentPolicy `json:"agentPolicies" required:"false" doc:"The approval policy of a new agent session for which nobody chose one, by the name of the agent. An agent that is missing asks"`
	AgentPolicyExceptions map[string]AgentPolicy `json:"agentPolicyExceptions" required:"false" doc:"The same for all agents of a single computer, by the id of its node. It goes before agentPolicies"`
}

type UpdateSettingsInput struct {
	Body struct {
		AlertsEnabled      *bool   `json:"alertsEnabled,omitempty"`
		WakeEnabled        *bool   `json:"wakeEnabled,omitempty"`
		AgentAnswerMinutes *int32  `json:"agentAnswerMinutes,omitempty" minimum:"10" maximum:"1440"`
		QuietWhileInUse    *bool   `json:"quietWhileInUse,omitempty"`
		AgentHistoryDays   *int32  `json:"agentHistoryDays,omitempty" minimum:"0" maximum:"3650"`
		AgentsGoOn         *bool   `json:"agentsGoOn,omitempty"`
		MorningAt          *string `json:"morningAt,omitempty" pattern:"^(([01][0-9]|2[0-3]):[0-5][0-9])?$"`
		TimeZone           *string `json:"timeZone,omitempty" minLength:"1" maxLength:"64"`
		ClipboardShared    *bool   `json:"clipboardShared,omitempty"`
		ClipboardPictures  *bool   `json:"clipboardPictures,omitempty"`
		SumUpNotifications *bool   `json:"sumUpNotifications,omitempty"`

		ClipboardPicturesByThemselves *bool `json:"clipboardPicturesByThemselves,omitempty"`

		AgentsReadNotifications *bool `json:"agentsReadNotifications,omitempty" doc:"Only a device that may trust computers can turn this on, usually a phone"`

		RingsOnPhoneInUse   *bool `json:"ringsOnPhoneInUse,omitempty"`
		RemoveDoneWorktrees *bool `json:"removeDoneWorktrees,omitempty"`

		AgentsSuggestMessages *bool `json:"agentsSuggestMessages,omitempty"`

		ComputersApprove *bool `json:"computersApprove,omitempty" doc:"Only a phone or tablet that may approve can turn this on. Every device can turn it off"`

		AgentPolicies         map[string]WantedPolicy `json:"agentPolicies,omitempty" maxProperties:"20" doc:"Changes only the agents that it names. default takes the choice back"`
		AgentPolicyExceptions map[string]WantedPolicy `json:"agentPolicyExceptions,omitempty" maxProperties:"100" doc:"Changes only the nodes that it names. default takes the exception back"`
	}
}

func (s *Service) Register(parent huma.API, _ chi.Router) {
	api := core.ChangedByAPerson(parent, "only a person can change the settings, and this device has no owner")
	huma.Register(api, core.Operation("get-settings", http.MethodGet, "/settings", tag, "Read the settings", http.StatusOK), s.get)
	huma.Register(api, core.Operation("update-settings", http.MethodPatch, "/settings", tag, "Change the settings", http.StatusOK), s.update)
}

func (s *Service) get(ctx context.Context, _ *core.Empty) (*core.Output[Settings], error) {
	row, err := s.queries.GetSettings(ctx)
	if err != nil {
		return nil, err
	}
	shown, err := toSettings(row)
	if err != nil {
		return nil, err
	}
	return &core.Output[Settings]{Body: shown}, nil
}

func (s *Service) update(ctx context.Context, input *UpdateSettingsInput) (*core.Output[Settings], error) {
	if zone := input.Body.TimeZone; zone != nil && !isTimeZone(*zone) {
		return nil, huma.Error422UnprocessableEntity("this time zone is not known")
	}
	if err := s.mayTurnOn(ctx, summariesAction, input.Body.SumUpNotifications); err != nil {
		return nil, err
	}
	if err := s.mayTurnOn(ctx, readingAction, input.Body.AgentsReadNotifications); err != nil {
		return nil, err
	}
	if err := s.mayTurnOn(ctx, approvingAction, input.Body.ComputersApprove); err != nil {
		return nil, err
	}
	byAgent, err := changeOf(input.Body.AgentPolicies)
	if err != nil {
		return nil, err
	}
	byNode, err := changeOf(input.Body.AgentPolicyExceptions)
	if err != nil {
		return nil, err
	}
	if err := s.needPhoneForPolicies(ctx, input.Body.AgentPolicies, input.Body.AgentPolicyExceptions); err != nil {
		return nil, err
	}
	updated, err := s.change(ctx, store.UpdateSettingsParams{
		AlertsEnabled:      input.Body.AlertsEnabled,
		WakeEnabled:        input.Body.WakeEnabled,
		AgentAnswerMinutes: input.Body.AgentAnswerMinutes,
		QuietWhileInUse:    input.Body.QuietWhileInUse,
		AgentHistoryDays:   input.Body.AgentHistoryDays,
		AgentsGoOn:         input.Body.AgentsGoOn,
		MorningAt:          input.Body.MorningAt,
		TimeZone:           input.Body.TimeZone,
		ClipboardShared:    input.Body.ClipboardShared,
		ClipboardPictures:  input.Body.ClipboardPictures,
		SumUpNotifications: input.Body.SumUpNotifications,

		ClipboardPicturesByThemselves: input.Body.ClipboardPicturesByThemselves,

		AgentsReadNotifications: input.Body.AgentsReadNotifications,
		RingsOnPhoneInUse:       input.Body.RingsOnPhoneInUse,

		RemoveDoneWorktrees: input.Body.RemoveDoneWorktrees,
		ComputersApprove:    input.Body.ComputersApprove,

		AgentsSuggestMessages: input.Body.AgentsSuggestMessages,

		AgentPolicies:         byAgent,
		AgentPolicyExceptions: byNode,
	})
	if err != nil {
		return nil, err
	}
	s.recordPolicies(ctx, input.Body.AgentPolicies, input.Body.AgentPolicyExceptions)
	s.recordSwitch(ctx, summariesAction, input.Body.SumUpNotifications, core.Succeeded)
	s.recordSwitch(ctx, readingAction, input.Body.AgentsReadNotifications, core.Succeeded)
	s.recordSwitch(ctx, approvingAction, input.Body.ComputersApprove, core.Succeeded)
	return &core.Output[Settings]{Body: updated}, nil
}

func isTimeZone(name string) bool {
	_, err := time.LoadLocation(name)
	return err == nil && name != "Local"
}
