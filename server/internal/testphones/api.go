package testphones

import (
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
)

const tag = "test-phones"

type TestPhone struct {
	DeviceID   string     `json:"deviceId"`
	AllowedAt  time.Time  `json:"allowedAt"`
	AllowedBy  string     `json:"allowedBy" doc:"The name of the device on which somebody marked it"`
	RestsUntil *time.Time `json:"restsUntil,omitempty" doc:"Until then no agent gets the phone, because the owner took it back"`
	Use        *PhoneUse  `json:"use,omitempty" doc:"Missing while no agent uses the phone"`
}

type PhoneUse struct {
	SessionID string    `json:"sessionId" format:"uuid"`
	NodeID    string    `json:"nodeId" doc:"The computer on which the session runs"`
	Title     string    `json:"title" doc:"The title of the session"`
	Since     time.Time `json:"since"`
	UsedAt    time.Time `json:"usedAt" doc:"When the agent did the last thing on the phone"`
}

type TestPhoneList struct {
	Items     []TestPhone `json:"items" nullable:"false" doc:"The phones that agents may use for tests"`
	Simulated []PhoneUse  `json:"simulated,omitempty" nullable:"false" doc:"The sessions that use a simulated phone on their computer now. Missing when none does"`
	Refusal   string      `json:"refusal,omitempty" doc:"Why the calling device cannot mark a phone. Missing when it can" translate:"yes"`
}

type SimulatedInput struct {
	SessionID uuid.UUID `path:"sessionId"`
}

type PathInput struct {
	DeviceID string `path:"deviceId" maxLength:"200"`
}

func (s *Service) Register(api huma.API, _ chi.Router) {
	huma.Register(api, core.Operation("list-test-phones", http.MethodGet, "/test-phones", tag, "List the phones that agents may use for tests, and which session uses one now", http.StatusOK), s.list)
	huma.Register(api, core.Operation("allow-test-phone", http.MethodPut, "/test-phones/{deviceId}", tag, "Let agents use a phone for tests, also before its rest is over", http.StatusNoContent), s.allow)
	huma.Register(api, core.Operation("forbid-test-phone", http.MethodDelete, "/test-phones/{deviceId}", tag, "Let no agent use a phone any more, and end the use of it at once", http.StatusNoContent), s.forbid)
	huma.Register(api, core.Operation("take-back-test-phone", http.MethodDelete, "/test-phones/{deviceId}/use", tag, "Take a phone back from the agent that uses it. For 10 minutes no agent gets it", http.StatusNoContent), s.takeBack)
	huma.Register(api, core.Operation("stop-simulated-phone", http.MethodDelete, "/simulated-phones/{sessionId}", tag, "End the simulated phone of a session. The session gets no phone again before the owner writes to it", http.StatusNoContent), s.stopSimulated)
}
