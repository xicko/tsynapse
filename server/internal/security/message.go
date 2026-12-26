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
)

const (
	category   = "devices"
	keyPrefix  = "security"
	usefulFor  = 3 * 24 * time.Hour
	toldOnceIn = 24 * time.Hour
	mostLines  = 10
)

type matter struct {
	key    string
	about  kind
	events []store.SecurityEvent
}

func mattersOf(owed []store.SecurityEvent) []matter {
	var found []matter
	for _, event := range owed {
		about, _ := find(event.Kind)
		parts := []string{keyPrefix, event.Kind, event.DeviceID}
		if about.sayAll == nil && event.OtherDeviceID != "" {
			parts = append(parts, event.OtherDeviceID)
		}
		key := strings.Join(parts, ":")
		index := slices.IndexFunc(found, func(one matter) bool { return about.sayAll != nil && one.key == key })
		if index < 0 {
			index = len(found)
			found = append(found, matter{key: key, about: about})
		}
		found[index].events = append(found[index].events, event)
	}
	return found
}

func (m matter) say() (title, detail string) {
	if len(m.events) == 1 {
		return say(m.events[0])
	}
	return m.about.sayAll(m.events)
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
	message := core.Message{Category: category, Key: keyPrefix, Urgent: true, OnlyPushed: true}
	if len(matters) == 1 {
		only := matters[0]
		message.Title, message.Body = only.say()
		message.Key = only.key
		message.Data = map[string]string{"deviceId": only.events[0].DeviceID}
		message.ExcludeDeviceID = only.source()
		return message
	}
	titles := make([]string, 0, len(matters))
	for _, one := range matters {
		title, _ := one.say()
		titles = append(titles, title)
	}
	slices.Sort(titles)
	if further := len(titles) - mostLines; further > 0 {
		titles = append(titles[:mostLines], fmt.Sprintf("and %d more", further))
	}
	message.Title = fmt.Sprintf("%d security events", len(matters))
	message.Body = strings.Join(titles, "\n")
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
	due, err := s.dueAmong(ctx, mattersOf(owed), now)
	if err != nil || len(due) == 0 {
		return err
	}
	message := messageAbout(due)
	message.ExpiresAt = now.Add(usefulFor)
	if err := s.dependencies.Push.Send(ctx, message); err != nil {
		return fmt.Errorf("hand over the message: %w", err)
	}
	var ids []uuid.UUID
	for _, one := range due {
		for _, event := range one.events {
			ids = append(ids, event.ID)
		}
	}
	if err := s.queries.MarkTold(ctx, store.MarkToldParams{ToldAt: now, Ids: ids}); err != nil {
		return fmt.Errorf("remember that the owner knows: %w", err)
	}
	return nil
}

func (s *Service) dueAmong(ctx context.Context, matters []matter, now time.Time) ([]matter, error) {
	due := make([]matter, 0, len(matters))
	for _, one := range matters {
		if one.about.sayAll != nil {
			event := one.events[0]
			wasTold, err := s.queries.WasToldSince(ctx, store.WasToldSinceParams{DeviceID: event.DeviceID, Kind: event.Kind, Since: now.Add(-toldOnceIn)})
			if err != nil {
				return nil, fmt.Errorf("read when the owner was told last: %w", err)
			}
			if wasTold {
				continue
			}
		}
		due = append(due, one)
	}
	return due, nil
}
