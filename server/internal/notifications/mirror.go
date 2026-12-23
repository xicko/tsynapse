package notifications

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/notifications/store"
)

const (
	outcomeStored    = "stored"
	outcomeDuplicate = "duplicate"
	outcomeBlocked   = "blocked"

	repeatWindow  = 30 * time.Second
	resendWindow  = 25 * time.Hour
	finishTimeout = 10 * time.Second
	pushTextLimit = 500
	pushCategory  = "notification"
)

func (s *Service) mirror(ctx context.Context, input *MirrorInput) (*core.Output[MirrorResult], error) {
	caller, err := core.RequireSelf(ctx, input.DeviceID)
	if err != nil {
		return nil, err
	}
	result, err := s.accept(ctx, caller, input.Body)
	if err != nil {
		return nil, err
	}
	return &core.Output[MirrorResult]{Body: result}, nil
}

func (s *Service) accept(ctx context.Context, sender identity.Caller, content NotificationContent) (MirrorResult, error) {
	content, err := normalized(content)
	if err != nil {
		return MirrorResult{}, err
	}
	blocked, err := s.isBlocked(ctx, sender.DeviceID, content)
	if err != nil {
		return MirrorResult{}, err
	}
	if blocked {
		return MirrorResult{Outcome: outcomeBlocked}, nil
	}
	if s.echoes.contains(content) {
		return MirrorResult{Outcome: outcomeDuplicate}, nil
	}

	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), finishTimeout)
	defer cancel()
	id, err := s.store(ctx, sender.DeviceID, content)
	if errors.Is(err, pgx.ErrNoRows) {
		return MirrorResult{Outcome: outcomeDuplicate}, nil
	}
	if err != nil {
		return MirrorResult{}, fmt.Errorf("store a notification: %w", err)
	}
	s.announce(ctx, sender, id, content)
	return MirrorResult{Outcome: outcomeStored, NotificationID: id.String()}, nil
}

func normalized(content NotificationContent) (NotificationContent, error) {
	content.AppID = strings.TrimSpace(storable(content.AppID))
	if content.AppID == "" {
		return NotificationContent{}, huma.Error422UnprocessableEntity("the notification has no app",
			&huma.ErrorDetail{Location: "body.appId", Message: "expected a name that is not blank"})
	}
	if year := content.PostedAt.UTC().Year(); year < 0 || year > 9999 {
		return NotificationContent{}, huma.Error422UnprocessableEntity("the notification has an impossible time",
			&huma.ErrorDetail{Location: "body.postedAt", Message: "expected a time between the years 0 and 9999 in UTC"})
	}
	content.AppName = strings.TrimSpace(storable(content.AppName))
	content.Title = storable(content.Title)
	content.Body = storable(content.Body)
	content.Conversation = storable(content.Conversation)
	return content, nil
}

func (s *Service) store(ctx context.Context, deviceID string, content NotificationContent) (uuid.UUID, error) {
	return s.queries.InsertNotification(ctx, store.InsertNotificationParams{
		Fingerprint:   fingerprint(deviceID, s.aliases.appOf(content.Platform, content.AppID), content),
		RepeatsAfter:  content.PostedAt.Add(-repeatWindow),
		RepeatsBefore: content.PostedAt.Add(repeatWindow),
		DeviceID:      deviceID,
		Platform:      content.Platform,
		AppID:         content.AppID,
		AppName:       content.AppName,
		Title:         content.Title,
		Body:          content.Body,
		Conversation:  content.Conversation,
		PostedAt:      content.PostedAt,
		CreatedAt:     s.now(),
	})
}

func (s *Service) announce(ctx context.Context, caller identity.Caller, id uuid.UUID, content NotificationContent) {
	appID := s.aliases.appOf(content.Platform, content.AppID)
	s.events.Publish(events.NotificationCreated, events.NotificationData{NotificationID: id.String(), DeviceID: caller.DeviceID})
	message := pushMessage(caller, id, appID, content)
	s.echoes.remember(message)
	if err := s.push.Send(ctx, message); err != nil {
		s.logger.Error("a mirrored notification was not pushed", "notification", id, "error", err)
	}
	s.apps.refresh(content.Platform, appID)
}

func pushMessage(caller identity.Caller, id uuid.UUID, appID string, content NotificationContent) core.Message {
	app := content.AppName
	if app == "" {
		app = appID
	}
	return core.Message{
		Title:           core.ShortName(caller.DeviceName) + ": " + app,
		Body:            shortened(strings.TrimSpace(content.Title+"\n"+content.Body), pushTextLimit),
		Category:        pushCategory,
		Urgent:          true,
		Data:            map[string]string{"notificationId": id.String(), "deviceId": caller.DeviceID},
		ExcludeDeviceID: caller.DeviceID,
	}
}

func fingerprint(deviceID, appID string, content NotificationContent) []byte {
	digest := sha256.Sum256(fmt.Appendf(nil, "%q", []string{
		deviceID,
		content.Platform,
		appID,
		strings.TrimSpace(content.Title),
		strings.TrimSpace(content.Body),
		strings.TrimSpace(content.Conversation),
	}))
	return digest[:]
}
