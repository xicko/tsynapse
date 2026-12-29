package notifications

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/notifications/store"
)

const inaccurateClock = 2 * time.Second

var endingsOfDevice = []string{"opened", "swiped", "by-app"}

type NotificationRemoval struct {
	_         struct{}  `json:"-" additionalProperties:"true"`
	ShownAs   string    `json:"shownAs" minLength:"1" maxLength:"64" doc:"What the device called it when it sent it"`
	RemovedAt time.Time `json:"removedAt" doc:"By the clock of the device"`
	Ending    string    `json:"ending,omitempty" doc:"How it went away: opened, swiped or by-app. Absent when the device cannot say it"`
}

type RemovalsInput struct {
	DeviceID string `path:"deviceId" maxLength:"64"`
	Body     struct {
		SentAt time.Time             `json:"sentAt" doc:"The time of this request, by the clock of the device"`
		Items  []NotificationRemoval `json:"items" nullable:"false" minItems:"1" maxItems:"100"`
	}
}

func (s *Service) remove(ctx context.Context, input *RemovalsInput) (*core.Empty, error) {
	caller, err := core.RequireSelf(ctx, input.DeviceID)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), finishTimeout)
	defer cancel()
	now := s.now()
	wanted := store.DismissNotificationsParams{DeviceID: caller.DeviceID}
	for _, item := range input.Body.Items {
		wanted.ShownAs = append(wanted.ShownAs, item.ShownAs)
		wanted.Endings = append(wanted.Endings, item.ending())
		wanted.RemovedAt = append(wanted.RemovedAt, removalTime(item.RemovedAt, input.Body.SentAt, now))
	}
	dismissed, err := s.queries.DismissNotifications(ctx, wanted)
	if err != nil {
		return nil, fmt.Errorf("mark notifications as removed on their device: %w", err)
	}
	if len(dismissed) == 0 {
		return nil, nil
	}
	s.events.Publish(events.NotificationDismissed, events.DeviceData{DeviceID: caller.DeviceID})
	s.push.Withdraw(s.copiesOf(caller.DeviceID, dismissed)...)
	return nil, nil
}

func (r NotificationRemoval) ending() string {
	if slices.Contains(endingsOfDevice, r.Ending) {
		return r.Ending
	}
	return ""
}

func (s *Service) copiesOf(deviceID string, dismissed []store.DismissNotificationsRow) []string {
	groups := map[string][]uuid.UUID{}
	var places, keys []string
	for _, row := range dismissed {
		if row.Silent {
			continue
		}
		if groups[row.ShownAs] == nil {
			places = append(places, row.ShownAs)
		}
		groups[row.ShownAs] = append(groups[row.ShownAs], row.ID)
	}
	for _, shownAs := range places {
		shown := s.announcer.chats.end(deviceID, shownAs, groups[shownAs])
		if oldest := pushKey(groups[shownAs][0]); !slices.Contains(shown, oldest) {
			keys = append(keys, oldest)
		}
		keys = append(keys, shown...)
	}
	return keys
}

func removalTime(removedAt, sentAt, now time.Time) time.Time {
	converted := hubTime(removedAt, sentAt, now)
	if now.Sub(sentAt).Abs() > clockTolerance {
		converted = converted.Add(inaccurateClock)
	}
	return converted
}
