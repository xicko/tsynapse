package notifications

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/notifications/store"
)

type copied struct {
	id       uuid.UUID
	original uuid.UUID
}

type storedSighting struct {
	deviceID string
	id       uuid.UUID
	copyOf   uuid.UUID
	silent   bool
	content  NotificationContent
}

type recollection struct {
	sightings []storedSighting
	sharers   []sharer
}

type memory interface {
	recall(ctx context.Context, now time.Time) (recollection, error)
	keep(ctx context.Context, copies []copied, learned []sharer, now time.Time) error
}

type noMemory struct{}

func (noMemory) recall(context.Context, time.Time) (recollection, error) { return recollection{}, nil }

func (noMemory) keep(context.Context, []copied, []sharer, time.Time) error { return nil }

type databaseMemory struct {
	queries *store.Queries
}

func (m databaseMemory) recall(ctx context.Context, now time.Time) (recollection, error) {
	rows, err := m.queries.ListRecentSightings(ctx, store.ListRecentSightingsParams{StoredSince: now.Add(-rememberEventFor), RowLimit: mostEvents})
	if err != nil {
		return recollection{}, fmt.Errorf("read what was shown last: %w", err)
	}
	sharers, err := m.queries.ListSharers(ctx, now.Add(-rememberSharedFor))
	if err != nil {
		return recollection{}, fmt.Errorf("read which devices show the same: %w", err)
	}
	var known recollection
	for _, row := range slices.Backward(rows) {
		one := storedSighting{deviceID: row.DeviceID, id: row.ID, silent: row.Silent, content: NotificationContent{
			Platform: row.Platform, AppID: row.AppID, Title: row.Title, Body: row.Body, PostedAt: row.PostedAt,
		}}
		if row.CopyOf != nil {
			one.copyOf = *row.CopyOf
		}
		known.sightings = append(known.sightings, one)
	}
	for _, row := range sharers {
		known.sharers = append(known.sharers, sharer{app: row.App, deviceID: row.DeviceID, at: row.LastSharedAt})
	}
	return known, nil
}

func (m databaseMemory) keep(ctx context.Context, copies []copied, learned []sharer, now time.Time) error {
	var problems []error
	if len(copies) > 0 {
		var wanted store.MarkCopiesParams
		for _, one := range copies {
			wanted.Copies = append(wanted.Copies, one.id)
			wanted.Originals = append(wanted.Originals, one.original)
		}
		if err := m.queries.MarkCopies(ctx, wanted); err != nil {
			problems = append(problems, fmt.Errorf("mark the copies of a notification: %w", err))
		}
	}
	if len(learned) > 0 {
		wanted := store.SaveSharersParams{LastSharedAt: now}
		for _, one := range learned {
			wanted.Apps = append(wanted.Apps, one.app)
			wanted.DeviceIds = append(wanted.DeviceIds, one.deviceID)
		}
		if err := m.queries.SaveSharers(ctx, wanted); err != nil {
			problems = append(problems, fmt.Errorf("keep which devices show the same: %w", err))
		}
	}
	return errors.Join(problems...)
}
