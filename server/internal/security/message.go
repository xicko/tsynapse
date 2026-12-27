package security

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/security/store"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	keyPrefix = "security"
	usefulFor = 3 * 24 * time.Hour
	mostLines = 10
)

var lastToday = wording.Say("Further ones today are only in the list.")

type matter struct {
	about  kind
	events []store.SecurityEvent
	isLast bool
}

func mattersOf(owed []store.SecurityEvent) []matter {
	var found []matter
	for _, event := range owed {
		about, _ := find(event.Kind)
		index := slices.IndexFunc(found, func(one matter) bool {
			return about.aDay > 0 && one.events[0].Kind == event.Kind && one.events[0].DeviceID == event.DeviceID
		})
		if index < 0 {
			index = len(found)
			found = append(found, matter{about: about})
		}
		found[index].events = append(found[index].events, event)
	}
	return found
}

func (m matter) key() string {
	first := m.events[0]
	parts := []string{keyPrefix, first.Kind, first.DeviceID}
	if source := first.OtherDeviceID + first.Address; len(m.events) == 1 && source != "" {
		parts = append(parts, source)
	}
	return strings.Join(parts, ":")
}

func (m matter) ids() []uuid.UUID {
	ids := make([]uuid.UUID, 0, len(m.events))
	for _, event := range m.events {
		ids = append(ids, event.ID)
	}
	return ids
}

func (m matter) say() (title, detail wording.Text) {
	if len(m.events) == 1 {
		title, detail = say(m.events[0])
	} else {
		title, detail = m.about.sayAll(m.events)
	}
	if m.isLast {
		detail = sentences(detail, lastToday)
	}
	return title, detail
}

func (m matter) source() string {
	if m.about.leaves == nil {
		return ""
	}
	source := m.about.leaves(m.events[0])
	if slices.ContainsFunc(m.events, func(event store.SecurityEvent) bool { return m.about.leaves(event) != source }) {
		return ""
	}
	return source
}

func messageAbout(matters []matter) core.Message {
	message := core.Message{Category: core.CategoryDevices, Key: keyPrefix, Urgent: true, OnlyPushed: true, Data: map[string]string{"shows": core.ShowsSecurity}}
	if len(matters) == 1 {
		only := matters[0]
		message.Title, message.Body = only.say()
		message.Key = only.key()
		message.Data["deviceId"] = only.events[0].DeviceID
		message.ExcludeDeviceID = only.source()
		return message
	}
	titles := make([]wording.Text, 0, len(matters))
	for _, one := range matters {
		title, _ := one.say()
		if one.isLast {
			title = wording.Join([]wording.Text{title, lastToday}, ". ")
		}
		titles = append(titles, title)
	}
	slices.SortFunc(titles, func(one, other wording.Text) int { return strings.Compare(one.String(), other.String()) })
	if further := len(titles) - mostLines; further > 0 {
		titles = append(titles[:mostLines], wording.Say("and %d more", further))
	}
	message.Title = wording.Say("%d security events", len(matters))
	message.Body = wording.Join(titles, "\n")
	return message
}

func (s *Service) tellOwed(ctx context.Context) {
	limited, cancel := context.WithTimeout(ctx, noteTimeout)
	defer cancel()
	if err := s.tell(limited); err != nil && ctx.Err() == nil {
		s.dependencies.Logger.Error("tell the owner about security events", "error", err)
	}
}

func (s *Service) tell(ctx context.Context) error {
	if err := s.waitForTurn(ctx); err != nil {
		return err
	}
	defer s.changing.Release(1)
	owed, err := s.queries.ListOwed(ctx)
	if err != nil {
		return fmt.Errorf("list the security events that nobody was told about: %w", err)
	}
	now := s.dependencies.Now()
	due, tooMany, err := s.dueAmong(ctx, mattersOf(owed), now)
	if err != nil {
		return err
	}
	if len(tooMany) > 0 {
		if err := s.queries.LeaveUntold(ctx, tooMany); err != nil {
			return fmt.Errorf("leave security events in the list only: %w", err)
		}
	}
	if len(due) == 0 {
		return nil
	}
	message := messageAbout(due)
	message.ExpiresAt = now.Add(usefulFor)
	if err := s.dependencies.Push.Send(ctx, message); err != nil {
		return fmt.Errorf("hand over the message: %w", err)
	}
	var told []uuid.UUID
	for _, one := range due {
		told = append(told, one.ids()...)
	}
	if err := s.queries.MarkTold(ctx, store.MarkToldParams{ToldAt: now, Ids: told}); err != nil {
		return fmt.Errorf("remember that the owner knows: %w", err)
	}
	return nil
}

func (s *Service) dueAmong(ctx context.Context, matters []matter, now time.Time) (due []matter, tooMany []uuid.UUID, err error) {
	for _, one := range matters {
		if one.about.aDay == 0 {
			due = append(due, one)
			continue
		}
		first := one.events[0]
		messages, err := s.queries.CountMessagesSince(ctx, store.CountMessagesSinceParams{DeviceID: first.DeviceID, Kind: first.Kind, Since: now.Add(-joinedWithin)})
		if err != nil {
			return nil, nil, fmt.Errorf("count the messages of the last day: %w", err)
		}
		left := one.about.aDay - int(messages)
		if left <= 0 {
			tooMany = append(tooMany, one.ids()...)
			continue
		}
		one.isLast = left == 1 && one.about.aDay > 1
		due = append(due, one)
	}
	return due, tooMany, nil
}
