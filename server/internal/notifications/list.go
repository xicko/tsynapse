package notifications

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/notifications/store"
)

func (s *Service) list(ctx context.Context, input *ListInput) (*core.Output[core.Page[Notification]], error) {
	before, err := core.DecodeCursor(input.Cursor)
	if err != nil {
		return nil, err
	}
	filters := store.ListNotificationsParams{
		Before:      before,
		DeviceIds:   make([]string, 0, len(input.DeviceIDs)),
		Platform:    input.Platform,
		AppIds:      appFilter(strings.TrimSpace(storable(input.AppID))),
		Since:       optionalTime(input.Since),
		Until:       optionalTime(input.Until),
		Search:      literalPattern.Replace(strings.TrimSpace(storable(input.Search))),
		NamedAppIds: []string{},
		RowLimit:    int64(input.Limit) + 1,
	}
	for _, deviceID := range input.DeviceIDs {
		filters.DeviceIds = append(filters.DeviceIds, storable(deviceID))
	}
	if filters.Search != "" {
		if filters.NamedAppIds, err = s.queries.FindAppsByName(ctx, filters.Search); err != nil {
			return nil, fmt.Errorf("find apps by name: %w", err)
		}
	}
	rows, err := s.searches.ListNotifications(ctx, filters)
	if err != nil {
		return nil, fmt.Errorf("list notifications: %w", err)
	}
	for _, row := range rows {
		if row.RecheckAt == nil || row.RecheckAt.Before(s.now()) {
			s.apps.refresh(row.Platform, row.AppID)
		}
	}
	page := core.NewPage(rows, input.Limit, toNotification, func(row store.ListNotificationsRow) uuid.UUID { return row.ID })
	return &core.Output[core.Page[Notification]]{Body: page}, nil
}

func (s *Service) delete(ctx context.Context, input *PathInput) (*core.Empty, error) {
	id, err := uuid.Parse(input.NotificationID)
	if err != nil {
		return nil, huma.Error404NotFound("the notification does not exist")
	}
	deleted, err := s.queries.DeleteNotification(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("delete a notification: %w", err)
	}
	if deleted == 0 {
		return nil, huma.Error404NotFound("the notification does not exist")
	}
	return nil, nil
}

func appFilter(appID string) []string {
	if appID == "" {
		return []string{}
	}
	return []string{appID, baseAppID(platformAndroid, appID)}
}

func optionalTime(value time.Time) *time.Time {
	if value.IsZero() {
		return nil
	}
	return &value
}

func toNotification(row store.ListNotificationsRow) Notification {
	notification := Notification{
		NotificationContent: NotificationContent{
			Platform:     row.Platform,
			AppID:        row.AppID,
			AppName:      row.AppName,
			Title:        row.Title,
			Body:         row.Body,
			Conversation: row.Conversation,
			PostedAt:     row.PostedAt,
		},
		ID:       row.ID.String(),
		DeviceID: row.DeviceID,
	}
	if notification.AppName == "" && row.KnownAppName != nil {
		notification.AppName = *row.KnownAppName
	}
	if row.IconUrl != nil {
		notification.IconURL = *row.IconUrl
	}
	return notification
}
