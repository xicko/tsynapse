package files

import (
	"bytes"
	"context"
	"slices"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/files/store"
	"github.com/xicko/tsynapse/server/internal/identity"
)

type waitingRow struct {
	id   uuid.UUID
	file WaitingFile
}

func (s *Service) listWaitingFiles(ctx context.Context, input *ListWaitingInput) (*core.Output[core.Page[WaitingFile]], error) {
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
	groups, err := groupNames(ctx, s.queries, rows)
	if err != nil {
		return nil, err
	}
	waiting := make([]waitingRow, 0, len(rows))
	for _, row := range rows {
		waiting = append(waiting, waitingRow{id: row.ID, file: waitingFrom(row, groups)})
	}
	if input.Offered {
		offered, err := s.listOffers(ctx, caller.DeviceID, after, int64(input.Limit)+1)
		if err != nil {
			return nil, err
		}
		waiting = append(waiting, offered...)
		slices.SortFunc(waiting, func(one, other waitingRow) int { return bytes.Compare(one.id[:], other.id[:]) })
	}
	page := core.NewPage(waiting, input.Limit, func(row waitingRow) WaitingFile { return row.file }, func(row waitingRow) uuid.UUID { return row.id })
	return &core.Output[core.Page[WaitingFile]]{Body: page}, nil
}

func waitingFrom(row store.File, groups map[uuid.UUID]store.ListGroupNamesRow) WaitingFile {
	waiting := WaitingFile{File: fileFrom(row)}
	if row.GroupID != nil {
		group := groups[*row.GroupID]
		waiting.GroupKey, waiting.GroupName, waiting.GroupCount = group.Key, group.Name, group.ExpectedCount
	}
	return waiting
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
