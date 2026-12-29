package notifications

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/notifications/store"
)

func (s *Service) list(ctx context.Context, input *ListInput) (*core.Output[NotificationPage], error) {
	before, err := core.DecodeCursor(input.Cursor)
	if err != nil {
		return nil, err
	}
	aliases, err := json.Marshal(s.aliases)
	if err != nil {
		return nil, fmt.Errorf("encode the app aliases: %w", err)
	}
	appID := strings.TrimSpace(storable(input.AppID))
	filters := store.ListNotificationsParams{
		Aliases:       aliases,
		Before:        before,
		DeviceIds:     make([]string, 0, len(input.DeviceIDs)),
		Platform:      input.Platform,
		AppID:         appID,
		Packages:      s.aliases.packagesOf(appID),
		Since:         clock.Known(input.Since),
		Until:         clock.Known(input.Until),
		OnlyOpen:      input.Open,
		Search:        literalPattern.Replace(strings.TrimSpace(storable(input.Search))),
		NamedPackages: []string{},
		RowLimit:      int64(input.Limit) + 1,
	}
	for _, deviceID := range input.DeviceIDs {
		filters.DeviceIds = append(filters.DeviceIds, storable(deviceID))
	}
	if filters.Search != "" {
		if filters.NamedPackages, err = s.packagesNamed(ctx, filters.Search); err != nil {
			return nil, err
		}
	}
	rows, err := s.searches.ListNotifications(ctx, filters)
	if err != nil {
		return nil, fmt.Errorf("list notifications: %w", err)
	}
	for _, row := range rows {
		s.refreshApp(row)
	}
	page := NotificationPage{Page: core.NewPage(rows, input.Limit, toNotification, func(row store.ListNotificationsRow) uuid.UUID { return row.ID })}
	for index := range page.Items {
		if err := page.Items[index].addFrom(rows[index]); err != nil {
			return nil, err
		}
	}
	if err := page.leaveOut(input.Known); err != nil {
		return nil, err
	}
	return &core.Output[NotificationPage]{Body: page}, nil
}

func (s *Service) get(ctx context.Context, input *PathInput) (*core.Output[Notification], error) {
	id, err := uuid.Parse(input.NotificationID)
	if err != nil {
		return nil, huma.Error404NotFound("the notification does not exist")
	}
	aliases, err := json.Marshal(s.aliases)
	if err != nil {
		return nil, fmt.Errorf("encode the app aliases: %w", err)
	}
	found, err := s.queries.GetNotification(ctx, store.GetNotificationParams{Aliases: aliases, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, huma.Error404NotFound("the notification does not exist")
	}
	if err != nil {
		return nil, fmt.Errorf("read a notification: %w", err)
	}
	row := store.ListNotificationsRow(found)
	s.refreshApp(row)
	notification := toNotification(row)
	if err := notification.addFrom(row); err != nil {
		return nil, err
	}
	return &core.Output[Notification]{Body: notification}, nil
}

func (s *Service) refreshApp(row store.ListNotificationsRow) {
	if row.RecheckAt == nil || row.RecheckAt.Before(s.now()) {
		s.apps.refresh(row.Platform, s.aliases.appOf(row.Platform, row.AppID))
	}
}

func (s *Service) packagesNamed(ctx context.Context, search string) ([]string, error) {
	appIDs, err := s.queries.FindAppsByName(ctx, search)
	if err != nil {
		return nil, fmt.Errorf("find apps by name: %w", err)
	}
	packages := []string{}
	for _, appID := range appIDs {
		if s.aliases.appOf(platformAndroid, appID) == appID {
			packages = append(packages, s.aliases.packagesOf(appID)...)
		}
	}
	return packages, nil
}

func (s *Service) delete(ctx context.Context, input *PathInput) (*core.Empty, error) {
	id, err := uuid.Parse(input.NotificationID)
	if err != nil {
		return nil, huma.Error404NotFound("the notification does not exist")
	}
	deleted, err := s.deleteAll(ctx, []uuid.UUID{id})
	if err == nil && deleted == 0 {
		return nil, huma.Error404NotFound("the notification does not exist")
	}
	return nil, err
}

func (s *Service) deleteTogether(ctx context.Context, input *NotificationDeletionInput) (*core.Empty, error) {
	ids, err := core.ParseIDs("body.notificationIds", input.Body.NotificationIDs)
	if err != nil {
		return nil, err
	}
	_, err = s.deleteAll(ctx, ids)
	return nil, err
}

func (s *Service) deleteAll(ctx context.Context, ids []uuid.UUID) (int, error) {
	deleted, err := s.queries.DeleteNotifications(ctx, ids)
	if err != nil {
		return 0, fmt.Errorf("delete notifications: %w", err)
	}
	if len(deleted) == 0 {
		return 0, nil
	}
	keys := make([]string, 0, len(deleted))
	for _, id := range deleted {
		s.events.Publish(events.NotificationDeleted, events.NotificationData{NotificationID: id.String()})
		keys = append(keys, pushKey(id))
	}
	s.push.Withdraw(keys...)
	return len(deleted), nil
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
			ChannelID:    row.ChannelID,
			ChannelName:  row.ChannelName,
			PostedAt:     row.PostedAt,
		},
		ID:          row.ID.String(),
		DeviceID:    row.DeviceID,
		DismissedAt: row.DismissedAt,
		Silent:      row.Silent,
		Code:        loginCodeIn(row.Title, row.Body),
	}
	if notification.AppName == "" && row.KnownAppName != nil {
		notification.AppName = *row.KnownAppName
	}
	if row.IconUrl != nil {
		notification.IconURL = *row.IconUrl
	}
	if row.ChatID != nil {
		notification.ChatID = row.ChatID.String()
	}
	if row.CopyOf != nil {
		notification.CopyOf = row.CopyOf.String()
	}
	return notification
}

func (n *Notification) addFrom(row store.ListNotificationsRow) (err error) {
	if n.AlsoOn, err = copiesIn(row.AlsoOn); err != nil {
		return err
	}
	n.NotificationOffer, err = offerFrom(row.Answerable, row.Buttons)
	return err
}

func copiesIn(listed []byte) ([]NotificationCopy, error) {
	var copies []NotificationCopy
	if err := json.Unmarshal(listed, &copies); err != nil {
		return nil, fmt.Errorf("read the copies of a notification: %w", err)
	}
	return copies, nil
}
