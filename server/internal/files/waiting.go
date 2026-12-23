package files

import (
	"context"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/files/store"
	"github.com/xicko/tsynapse/server/internal/identity"
)

func (s *Service) listWaitingFiles(ctx context.Context, input *core.PageInput) (*core.Output[core.Page[File]], error) {
	caller, found := identity.FromContext(ctx)
	if !found {
		return nil, errUnknown
	}
	after := uuid.Nil
	if input.Cursor != "" {
		var err error
		if after, err = core.DecodeCursor(input.Cursor); err != nil {
			return nil, err
		}
	}
	rows, err := s.listWaiting(ctx, caller.DeviceID, after, int64(input.Limit)+1)
	if err != nil {
		return nil, err
	}
	page := core.NewPage(rows, input.Limit, fileFrom, func(row store.File) uuid.UUID { return row.ID })
	return &core.Output[core.Page[File]]{Body: page}, nil
}

func (s *Service) putDelivery(ctx context.Context, input *ReportDeliveryInput) (*core.Empty, error) {
	caller, found := identity.FromContext(ctx)
	if !found {
		return nil, errUnknown
	}
	id, err := uuid.Parse(input.FileID)
	if err != nil {
		return nil, errNoFile
	}
	if !storable(input.Body.Problem) {
		return nil, invalid("body.problem", "must be plain text", nil)
	}
	changed, err := s.noteDelivery(ctx, caller.DeviceID, id, input.Body.Problem)
	if err != nil || changed {
		return nil, err
	}
	file, err := s.find(ctx, id)
	if err != nil {
		return nil, err
	}
	if file.RecipientID == nil || *file.RecipientID != caller.DeviceID {
		return nil, errNotForCaller
	}
	return nil, nil
}
