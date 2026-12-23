package notifications

import (
	"bytes"
	"context"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
)

const (
	pushTextLimit = 500
	pushCategory  = "notification"
)

type arrival struct {
	id        uuid.UUID
	content   NotificationContent
	dismissed bool
}

type arrivals struct {
	sender    identity.Caller
	sentAt    time.Time
	remaining int
	items     []arrival
}

func (s *Service) announce(ctx context.Context, arrived arrivals) {
	if len(arrived.items) > 0 {
		newest := slices.MaxFunc(arrived.items, func(one, other arrival) int { return bytes.Compare(one.id[:], other.id[:]) })
		s.events.Publish(events.NotificationCreated, events.NotificationData{
			NotificationID: newest.id.String(),
			DeviceID:       arrived.sender.DeviceID,
		})
	}
	for _, item := range arrived.items {
		s.apps.refresh(item.content.Platform, s.aliases.appOf(item.content.Platform, item.content.AppID))
	}
	s.pushArrivals(ctx, arrived)
}

func (s *Service) pushArrivals(ctx context.Context, arrived arrivals) {
	for _, item := range arrived.items {
		if item.dismissed {
			continue
		}
		message := pushMessage(arrived.sender, item.id, s.aliases.appOf(item.content.Platform, item.content.AppID), item.content)
		s.echoes.remember(message)
		if err := s.push.Send(ctx, message); err != nil {
			s.logger.Error("a mirrored notification was not pushed", "notification", item.id, "error", err)
		}
	}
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
