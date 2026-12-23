package notifications

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
)

const (
	outcomeStored    = "stored"
	outcomeDuplicate = "duplicate"
	outcomeBlocked   = "blocked"
	outcomeRefused   = "refused"

	repeatWindow  = 30 * time.Second
	resendWindow  = 25 * time.Hour
	finishTimeout = 10 * time.Second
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
	rules, err := s.rulesFor(ctx, sender.DeviceID)
	if err != nil {
		return MirrorResult{}, err
	}
	if outcome := s.judge(rules, content); outcome != outcomeStored {
		return MirrorResult{Outcome: outcome}, nil
	}

	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), finishTimeout)
	defer cancel()
	now := s.now()
	var id uuid.UUID
	var problem error
	sent := []incoming{{id: idOfLate(content.PostedAt, now), content: content, postedAt: content.PostedAt}}
	s.insert(ctx, s.queries, sender.DeviceID, now, sent, func(_ int, stored uuid.UUID, err error) { id, problem = stored, err })
	if errors.Is(problem, pgx.ErrNoRows) {
		return MirrorResult{Outcome: outcomeDuplicate}, nil
	}
	if problem != nil {
		return MirrorResult{}, fmt.Errorf("store a notification: %w", problem)
	}
	s.announce(ctx, arrivals{sender: sender, sentAt: now, items: []arrival{{id: id, content: content}}})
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
	s.events.Publish(events.NotificationCreated, events.NotificationData{NotificationID: id.String(), DeviceID: caller.DeviceID})
	s.announcer.announce(ctx, arrivals{sender: caller, items: []arrival{{id: id, content: content}}})
	s.apps.refresh(content.Platform, s.aliases.appOf(content.Platform, content.AppID))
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
