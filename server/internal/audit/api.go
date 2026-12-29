package audit

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/audit/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const tag = "audit"

type AuditEntry struct {
	ID         string    `json:"id" format:"uuid"`
	At         time.Time `json:"at"`
	ActorLogin string    `json:"actorLogin"`
	DeviceID   string    `json:"deviceId"`
	Action     string    `json:"action"`
	Title      string    `json:"title" doc:"What the action is, for a person to read"`
	Target     string    `json:"target"`
	Outcome    string    `json:"outcome" enum:"succeeded,failed,refused,unanswered" doc:"unanswered: the computer did not say what became of it, so it may have been done"`
}

func (s *Service) Register(api huma.API, _ chi.Router) {
	huma.Register(api, core.Operation("list-audit-entries", http.MethodGet, "/audit-entries", tag, "List what was done and by whom, newest first", http.StatusOK), s.list)
}

func (s *Service) list(ctx context.Context, input *core.PageInput) (*core.Output[core.Page[AuditEntry]], error) {
	before, err := core.DecodeCursor(input.Cursor)
	if err != nil {
		return nil, err
	}
	rows, err := s.queries.ListAuditEntries(ctx, store.ListAuditEntriesParams{
		Before:   before,
		RowLimit: int64(input.Limit) + 1,
	})
	if err != nil {
		return nil, fmt.Errorf("list audit entries: %w", err)
	}
	page := core.NewPage(rows, input.Limit, entryFor(wording.OfReader(ctx)), func(row store.AuditEntry) uuid.UUID { return row.ID })
	return &core.Output[core.Page[AuditEntry]]{Body: page}, nil
}

func entryFor(spoken wording.Language) func(store.AuditEntry) AuditEntry {
	return func(row store.AuditEntry) AuditEntry {
		return AuditEntry{
			ID:         row.ID.String(),
			At:         row.At,
			ActorLogin: row.ActorLogin,
			DeviceID:   row.ActorDeviceID,
			Action:     row.Action,
			Title:      titleOf(row.Action).In(spoken),
			Target:     row.Target,
			Outcome:    row.Outcome,
		}
	}
}
