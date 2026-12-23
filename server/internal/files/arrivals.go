package files

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/files/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	arrivalLifetime = 30 * 24 * time.Hour
	longestID       = 255
	longestName     = 255
	largestFile     = 64 << 30
	wayDirect       = "direct"
	wayHub          = "hub"
)

func (s *Service) listArrivals(ctx context.Context, input *core.PageInput) (*core.Output[core.Page[FileArrival]], error) {
	before, err := core.DecodeCursor(input.Cursor)
	if err != nil {
		return nil, err
	}
	rows, err := s.queries.ListArrivals(ctx, store.ListArrivalsParams{Before: before, RowLimit: int64(input.Limit) + 1})
	if err != nil {
		return nil, fmt.Errorf("list the files that arrived: %w", err)
	}
	page := core.NewPage(rows, input.Limit, arrivalFrom, func(row store.ListArrivalsRow) uuid.UUID { return row.FileArrival.ID })
	return &core.Output[core.Page[FileArrival]]{Body: page}, nil
}

func arrivalFrom(row store.ListArrivalsRow) FileArrival {
	stored := row.FileArrival
	arrival := FileArrival{
		ID:          stored.ID.String(),
		SenderID:    stored.SenderID,
		RecipientID: stored.RecipientID,
		Name:        stored.Name,
		SizeBytes:   stored.SizeBytes,
		Way:         stored.Way,
		ArrivedAt:   stored.ArrivedAt,
	}
	if stored.GroupKey != nil && stored.GroupName != nil && stored.GroupCount != nil {
		arrival.Group = &ArrivedGroup{Key: *stored.GroupKey, Name: *stored.GroupName, Count: *stored.GroupCount, Arrived: row.ArrivedInGroup}
	}
	return arrival
}

func (s *Service) clearArrivals(ctx context.Context, _ *struct{}) (*core.Empty, error) {
	cleared, err := s.queries.DeleteArrivals(ctx, s.dependencies.Now())
	if err != nil {
		return nil, fmt.Errorf("clear the history of files: %w", err)
	}
	if cleared > 0 {
		s.dependencies.Events.Publish(events.FileArrivalsCleared, nil)
	}
	return nil, nil
}

func (s *Service) forgetArrivals(ctx context.Context, now time.Time) error {
	if _, err := s.queries.DeleteArrivals(ctx, now.Add(-arrivalLifetime)); err != nil {
		return fmt.Errorf("shorten the history of files: %w", err)
	}
	return nil
}

func (s *Service) recordReceived(ctx context.Context, recipientID string, body json.RawMessage) error {
	var received nodelink.FileReceived
	if err := json.Unmarshal(body, &received); err != nil || !isReceived(received) {
		return nodelink.Errorf(nodelink.CodeInvalid, "the report is not valid")
	}
	ago := min(max(time.Duration(received.SecondsAgo), 0), arrivalLifetime/time.Second) * time.Second
	arrival := store.RecordArrivalParams{
		RecipientID: recipientID,
		SenderID:    received.SenderID,
		TransferKey: received.Key,
		Name:        received.Name,
		SizeBytes:   received.SizeBytes,
		Way:         wayDirect,
		ArrivedAt:   s.dependencies.Now().Add(-ago),
	}
	if group := received.Group; group != nil {
		arrival.GroupKey, arrival.GroupName, arrival.GroupCount = &group.Key, &group.Name, &group.Count
	}
	recorded, err := recordArrival(ctx, s.queries, arrival)
	if err != nil {
		return err
	}
	if recorded {
		s.publishArrived(recipientID)
	}
	return nil
}

func isReceived(received nodelink.FileReceived) bool {
	texts := map[string]int{received.SenderID: longestID, received.Key: longestID, received.Name: longestName}
	if received.Group != nil {
		texts[received.Group.Key], texts[received.Group.Name] = longestID, longestName
	}
	for text, longest := range texts {
		if text == "" || len([]rune(text)) > longest || !storable(text) {
			return false
		}
	}
	return received.SizeBytes >= 0 && received.SizeBytes <= largestFile
}

func recordArrival(ctx context.Context, queries *store.Queries, arrival store.RecordArrivalParams) (bool, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return false, fmt.Errorf("name an arrival: %w", err)
	}
	arrival.ID = id
	recorded, err := queries.RecordArrival(ctx, arrival)
	if err != nil {
		return false, fmt.Errorf("record that a file arrived: %w", err)
	}
	return recorded > 0, nil
}

func (s *Service) storeDelivery(ctx context.Context, report store.ReportDeliveryParams) (changed, arrived bool, err error) {
	err = pgx.BeginFunc(ctx, s.dependencies.Database, func(transaction pgx.Tx) error {
		queries := store.New(transaction)
		files, err := queries.ReportDelivery(ctx, report)
		if err != nil {
			return err
		}
		for _, file := range files {
			changed = true
			if file.DeliveredAt == nil {
				continue
			}
			arrival := store.RecordArrivalParams{
				RecipientID: report.RecipientID,
				SenderID:    file.DeviceID,
				TransferKey: transferKeyOf(file),
				Name:        file.Name,
				SizeBytes:   file.SizeBytes,
				Way:         wayHub,
				ArrivedAt:   report.Now,
			}
			groups, err := groupNames(ctx, queries, []store.File{file})
			if err != nil {
				return err
			}
			for _, group := range groups {
				arrival.GroupKey, arrival.GroupName, arrival.GroupCount = &group.Key, &group.Name, &group.ExpectedCount
			}
			if arrived, err = recordArrival(ctx, queries, arrival); err != nil {
				return err
			}
		}
		return nil
	})
	return changed, arrived, err
}

func transferKeyOf(file store.File) string {
	if file.IdempotencyKey != nil {
		return *file.IdempotencyKey
	}
	return file.ID.String()
}

func (s *Service) publishArrived(recipientID string) {
	s.dependencies.Events.Publish(events.FileArrived, events.DeviceData{DeviceID: recipientID})
}
