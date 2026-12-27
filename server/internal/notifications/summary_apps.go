package notifications

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/notifications/store"
	"github.com/xicko/tsynapse/server/internal/notifications/summary"
)

type summaryChoices map[string]bool

func choicesOf(ctx context.Context, queries *store.Queries) (summaryChoices, error) {
	rows, err := queries.ListSummaryChoices(ctx)
	if err != nil {
		return nil, fmt.Errorf("read which apps are summed up: %w", err)
	}
	choices := summaryChoices{}
	for _, row := range rows {
		choices[row.Platform+"/"+row.AppID] = row.IsSent
	}
	return choices, nil
}

func (c summaryChoices) about(app summary.App, aliases appAliases) (isSent bool, reason summary.Reason) {
	reason = app.LeftOutFor()
	if reason == summary.Money {
		return false, reason
	}
	if chosen, isChosen := c[aliases.keyOf(app.Platform, app.ID)]; isChosen {
		return chosen, reason
	}
	return reason == summary.Allowed, reason
}

func (s *Service) listSummaryApps(ctx context.Context, _ *core.Empty) (*core.Output[SummaryAppList], error) {
	aliases, err := json.Marshal(s.aliases)
	if err != nil {
		return nil, fmt.Errorf("encode the app aliases: %w", err)
	}
	rows, err := s.queries.ListAppsToSumUp(ctx, aliases)
	if err != nil {
		return nil, fmt.Errorf("list the apps that sent notifications: %w", err)
	}
	choices, err := choicesOf(ctx, s.queries)
	if err != nil {
		return nil, err
	}
	list := SummaryAppList{Items: []SummaryApp{}}
	places := map[string]int{}
	for _, row := range rows {
		appID := s.aliases.appOf(row.Platform, row.AppID)
		if row.RecheckAt == nil || row.RecheckAt.Before(s.now()) {
			s.apps.refresh(row.Platform, appID)
		}
		app := summary.App{Platform: row.Platform, ID: row.AppID, Name: row.AppName, Category: row.Category, Publisher: row.Publisher}
		isSent, reason := choices.about(app, s.aliases)
		item := SummaryApp{Platform: row.Platform, AppID: appID, AppName: row.AppName, Sent: isSent, LeftOutFor: string(reason)}
		if row.IconUrl != nil {
			item.IconURL = *row.IconUrl
		}
		key := s.aliases.keyOf(row.Platform, row.AppID)
		place, isKnown := places[key]
		switch {
		case !isKnown:
			places[key] = len(list.Items)
			list.Items = append(list.Items, item)
		case reason == summary.Money:
			list.Items[place] = item
		}
	}
	return &core.Output[SummaryAppList]{Body: list}, nil
}

func (s *Service) chooseSummaryApp(ctx context.Context, input *ChooseSummaryAppInput) (*core.Empty, error) {
	platform, appID := input.Body.Platform, s.aliases.appOf(input.Body.Platform, storable(input.Body.AppID))
	if input.Body.Sent {
		known, err := s.listSummaryApps(ctx, nil)
		if err != nil {
			return nil, err
		}
		for _, item := range known.Body.Items {
			if item.LeftOutFor == string(summary.Money) && s.aliases.keyOf(item.Platform, item.AppID) == s.aliases.keyOf(platform, appID) {
				return nil, huma.Error422UnprocessableEntity("notifications of banks and payments are never sent to an agent")
			}
		}
	}
	err := s.queries.ChooseForSummary(ctx, store.ChooseForSummaryParams{
		Platform: platform, AppID: strings.ToLower(appID), IsSent: input.Body.Sent, ChangedAt: s.now(),
	})
	if err != nil {
		return nil, fmt.Errorf("keep whether an app is summed up: %w", err)
	}
	s.events.Publish(events.SettingsUpdated, nil)
	return nil, nil
}
