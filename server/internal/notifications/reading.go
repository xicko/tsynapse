package notifications

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/notifications/store"
	"github.com/xicko/tsynapse/server/internal/notifications/summary"
)

const mostLookedThrough = 1000

func (s *Service) ReadForAgent(ctx context.Context, search core.NotificationSearch) (core.NotificationsRead, error) {
	rows, err := s.rowsForAgent(ctx, search)
	if err != nil {
		return core.NotificationsRead{}, err
	}
	choices, err := choicesOf(ctx, s.queries)
	if err != nil {
		return core.NotificationsRead{}, err
	}
	isSecret := map[uuid.UUID]bool{}
	for _, row := range rows {
		if row.RecheckAt == nil || row.RecheckAt.Before(s.now()) {
			s.apps.refresh(row.Platform, s.aliases.appOf(row.Platform, row.AppID))
		}
		text := readable(row)
		if isSent, _ := choices.about(text.App, s.aliases); !isSent || text.HoldsSecret() {
			isSecret[row.FirstID] = true
		}
	}
	var read core.NotificationsRead
	isSeen := map[uuid.UUID]bool{}
	for index, row := range rows {
		if index == mostLookedThrough {
			read.GoesOnFrom = rows[index-1].PostedAt
			break
		}
		if isSeen[row.FirstID] {
			continue
		}
		isSeen[row.FirstID] = true
		if isSecret[row.FirstID] {
			read.LeftOut++
			continue
		}
		shown, isUseful := readable(row).Reading()
		if !isUseful || !shown.Has(search.Words) {
			continue
		}
		if len(read.Items) == search.Most {
			read.GoesOnFrom = rows[max(index-1, 0)].PostedAt
			break
		}
		read.Items = append(read.Items, core.NotificationRead{
			DeviceID: row.DeviceID, App: shown.App, From: shown.From, Chat: shown.Chat, Text: shown.Text, PostedAt: row.PostedAt,
		})
	}
	return read, nil
}

func (s *Service) rowsForAgent(ctx context.Context, search core.NotificationSearch) ([]store.ListNotificationsForAgentRow, error) {
	aliases, err := json.Marshal(s.aliases)
	if err != nil {
		return nil, fmt.Errorf("encode the app aliases: %w", err)
	}
	filters := store.ListNotificationsForAgentParams{
		Aliases:       aliases,
		DeviceIds:     search.DeviceIDs,
		Since:         search.Since,
		Before:        clock.Known(search.Before),
		App:           literalPattern.Replace(strings.TrimSpace(storable(search.App))),
		NamedPackages: []string{},
		RowLimit:      mostLookedThrough + 1,
	}
	if filters.App != "" {
		if filters.NamedPackages, err = s.packagesNamed(ctx, filters.App); err != nil {
			return nil, err
		}
	}
	rows, err := s.searches.ListNotificationsForAgent(ctx, filters)
	if err != nil {
		return nil, fmt.Errorf("list notifications for an agent: %w", err)
	}
	return rows, nil
}

func readable(row store.ListNotificationsForAgentRow) summary.Text {
	return summary.Text{
		App:   summary.App{Platform: row.Platform, ID: row.AppID, Name: row.AppName, Category: row.Category, Publisher: row.Publisher},
		Title: row.Title, Conversation: row.Conversation, Body: row.Body, PostedAt: row.PostedAt,
	}
}
