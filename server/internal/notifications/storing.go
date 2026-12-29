package notifications

import (
	"context"
	"crypto/sha256"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/text/unicode/norm"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/notifications/store"
)

const (
	clockTolerance    = 30 * time.Second
	lateAfter         = time.Minute
	longestBelievable = 30 * 24 * time.Hour
)

type appearance struct {
	shownAs   string
	distinct  bool
	dismissed bool
	silent    bool
	collected bool
	isUpdate  bool
	offer     NotificationOffer
	category  string
}

type incoming struct {
	appearance
	id       *uuid.UUID
	content  NotificationContent
	postedAt time.Time
}

func (a appearance) isLoud() bool {
	return !a.dismissed && !a.silent && !a.isUpdate && !a.collected
}

func (a appearance) dismissedAt(now time.Time) *time.Time {
	if !a.dismissed {
		return nil
	}
	return &now
}

func (s *Service) judge(rules blockRules, content NotificationContent) string {
	switch {
	case s.isBlocked(rules, content):
		return outcomeBlocked
	case s.echoes.contains(content):
		return outcomeDuplicate
	default:
		return outcomeStored
	}
}

func (s *Service) insert(ctx context.Context, queries *store.Queries, deviceID string, now time.Time, items []incoming, report func(index int, id uuid.UUID, err error)) {
	if len(items) == 0 {
		return
	}
	rows := make([]store.InsertNotificationsParams, 0, len(items))
	for _, item := range items {
		buttons, err := storedButtons(item.offer.Buttons)
		if err != nil {
			s.logger.Error("store the buttons of a notification", "error", err)
		}
		rows = append(rows, store.InsertNotificationsParams{
			ID:            item.id,
			DeviceID:      deviceID,
			Platform:      item.content.Platform,
			AppID:         item.content.AppID,
			AppName:       item.content.AppName,
			ChannelID:     item.content.ChannelID,
			ChannelName:   item.content.ChannelName,
			Title:         norm.NFC.String(item.content.Title),
			Body:          norm.NFC.String(item.content.Body),
			Conversation:  norm.NFC.String(item.content.Conversation),
			ShownAt:       item.content.PostedAt,
			CreatedAt:     now,
			Fingerprint:   item.fingerprint(deviceID, s.aliases.appOf(item.content.Platform, item.content.AppID)),
			PostedAt:      item.postedAt,
			RepeatsAfter:  item.postedAt.Add(-repeatWindow),
			RepeatsBefore: item.postedAt.Add(repeatWindow),
			ShownAs:       item.shownAs,
			Silent:        item.collected || item.silent && freshCodeIn(item.content, now) == "",
			IsUpdate:      item.isUpdate,
			DismissedAt:   item.dismissedAt(now),
			Answerable:    item.offer.Answerable,
			Buttons:       buttons,
			Category:      item.category,
			IsChatLine:    item.distinct && item.shownAs != "",
		})
	}
	queries.InsertNotifications(ctx, rows).QueryRow(report)
}

func (i incoming) fingerprint(deviceID, appID string) []byte {
	if i.distinct {
		return fingerprint(deviceID, appID, i.content, i.postedAt.UTC().Format(time.RFC3339Nano))
	}
	return fingerprint(deviceID, appID, i.content)
}

func fingerprint(deviceID, appID string, content NotificationContent, more ...string) []byte {
	digest := sha256.Sum256(fmt.Appendf(nil, "%q", append([]string{
		deviceID,
		content.Platform,
		appID,
		strings.TrimSpace(content.Title),
		strings.TrimSpace(content.Body),
		strings.TrimSpace(content.Conversation),
	}, more...)))
	return digest[:]
}

func idOfLate(postedAt, now time.Time) *uuid.UUID {
	if age := now.Sub(postedAt); age <= lateAfter || age > longestBelievable {
		return nil
	}
	id := core.IDAt(postedAt)
	return &id
}

func hubTime(postedAt, sentAt, now time.Time) time.Time {
	if ahead := now.Sub(sentAt); ahead.Abs() > clockTolerance {
		postedAt = postedAt.Add(ahead)
	}
	if postedAt.After(now) || now.Sub(postedAt) > longestBelievable {
		return now
	}
	return postedAt
}
