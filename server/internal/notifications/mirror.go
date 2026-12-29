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
	if err := s.announcer.recall(ctx); err != nil {
		return MirrorResult{}, err
	}
	rules, err := s.rulesFor(ctx, sender.DeviceID)
	if err != nil {
		return MirrorResult{}, err
	}
	outcome := s.judge(rules, content)
	if outcome == outcomeBlocked {
		s.announcer.recognise(ctx, arrivals{sender: sender, blocked: []NotificationContent{content}})
	}
	if outcome != outcomeStored {
		return MirrorResult{Outcome: outcome}, nil
	}

	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), finishTimeout)
	defer cancel()
	now := s.now()
	var id uuid.UUID
	var problem error
	collected := appearance{collected: s.isOnlyCollected(rules, content)}
	sent := []incoming{{appearance: collected, id: idOfLate(content.PostedAt, now), content: content, postedAt: content.PostedAt}}
	s.insert(ctx, s.queries, sender.DeviceID, now, sent, func(_ int, stored uuid.UUID, err error) { id, problem = stored, err })
	if errors.Is(problem, pgx.ErrNoRows) {
		return MirrorResult{Outcome: outcomeDuplicate}, nil
	}
	if problem != nil {
		return MirrorResult{}, fmt.Errorf("store a notification: %w", problem)
	}
	s.announce(ctx, arrivals{sender: sender, sentAt: now, items: []arrival{{appearance: collected, id: id, content: content}}})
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
	content.ChannelID = storable(content.ChannelID)
	content.ChannelName = strings.TrimSpace(storable(content.ChannelName))
	return content, nil
}
