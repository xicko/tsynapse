package audit

import (
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
)

const tag = "audit"

type AuditEntry struct {
	ID         string    `json:"id" format:"uuid"`
	At         time.Time `json:"at"`
	ActorLogin string    `json:"actorLogin"`
	DeviceID   string    `json:"deviceId"`
	Action     string    `json:"action"`
	Target     string    `json:"target"`
	Outcome    string    `json:"outcome" enum:"succeeded,failed,refused"`
}

func (s *Service) Register(api huma.API, _ chi.Router) {
	huma.Register(api, core.Operation("list-audit-entries", http.MethodGet, "/audit-entries", tag, "List what was done and by whom, newest first", http.StatusOK), core.NotImplemented[core.PageInput, core.Output[core.Page[AuditEntry]]])
}
