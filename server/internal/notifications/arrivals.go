package notifications

import (
	"bytes"
	"context"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
)

type arrival struct {
	appearance
	id      uuid.UUID
	content NotificationContent
	event   *occurrence
}

func (a arrival) bringsCode() bool {
	return !a.dismissed && !a.collected && loginCodeIn(a.content.Title, a.content.Body) != ""
}

type arrivals struct {
	sender    identity.Caller
	sentAt    time.Time
	remaining int
	items     []arrival
	blocked   []NotificationContent
}

func (s *Service) announce(ctx context.Context, arrived arrivals) {
	news, originals := s.announcer.recognise(ctx, arrived)
	s.tellMoments(arrived.sender.DeviceID, originals)
	if len(arrived.items) > 0 {
		newest := slices.MaxFunc(arrived.items, func(one, other arrival) int { return bytes.Compare(one.id[:], other.id[:]) })
		s.events.Publish(events.NotificationCreated, events.NotificationData{
			NotificationID: newest.id.String(),
			DeviceID:       arrived.sender.DeviceID,
			HoldsCode:      arrived.holdsCode(),
		})
	}
	for _, item := range arrived.items {
		s.apps.refresh(item.content.Platform, s.aliases.appOf(item.content.Platform, item.content.AppID))
	}
	s.announcer.tell(ctx, arrived, news)
}
