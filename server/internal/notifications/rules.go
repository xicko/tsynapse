package notifications

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/httpx"
	"github.com/xicko/tsynapse/server/internal/notifications/store"
)

const (
	appRule     = "app"
	textRule    = "text"
	channelRule = "channel"
)

type blockRules []store.ListRulesForDeviceRow

func (s *Service) rulesFor(ctx context.Context, deviceID string) (blockRules, error) {
	rules, err := s.queries.ListRulesForDevice(ctx, deviceID)
	if err != nil {
		return nil, fmt.Errorf("read the block rules: %w", err)
	}
	return rules, nil
}

func (s *Service) isBlocked(rules blockRules, content NotificationContent) bool {
	return s.isCovered(rules, content, false)
}

func (s *Service) isOnlyCollected(rules blockRules, content NotificationContent) bool {
	return s.isCovered(rules, content, true)
}

func (s *Service) isCovered(rules blockRules, content NotificationContent, onlyCollects bool) bool {
	texts := []string{folded(content.Title), folded(content.Body), folded(content.Conversation)}
	appID := s.aliases.appOf(content.Platform, content.AppID)
	return slices.ContainsFunc(rules, func(rule store.ListRulesForDeviceRow) bool {
		if rule.OnlyCollects != onlyCollects {
			return false
		}
		if rule.Kind != textRule {
			isOfApp := strings.EqualFold(s.aliases.appOf(content.Platform, rule.Pattern), appID)
			return isOfApp && (rule.Kind == appRule || rule.ChannelID == content.ChannelID)
		}
		pattern := folded(rule.Pattern)
		return slices.ContainsFunc(texts, func(text string) bool { return strings.Contains(text, pattern) })
	})
}

func (s *Service) listRules(ctx context.Context, input *core.PageInput) (*core.Output[core.Page[NotificationRule]], error) {
	before, err := core.DecodeCursor(input.Cursor)
	if err != nil {
		return nil, err
	}
	rows, err := s.queries.ListNotificationRules(ctx, store.ListNotificationRulesParams{
		Before:   before,
		RowLimit: int64(input.Limit) + 1,
	})
	if err != nil {
		return nil, fmt.Errorf("list the block rules: %w", err)
	}
	names, err := s.appsOfRules(ctx, rows...)
	if err != nil {
		return nil, err
	}
	named := func(row store.NotificationRule) NotificationRule { return toRule(row, names) }
	page := core.NewPage(rows, input.Limit, named, func(row store.NotificationRule) uuid.UUID { return row.ID })
	return &core.Output[core.Page[NotificationRule]]{Body: page}, nil
}

func (s *Service) createRule(ctx context.Context, input *CreateNotificationRuleInput) (*core.Created[NotificationRule], error) {
	pattern := strings.TrimSpace(storable(input.Body.Pattern))
	if pattern == "" {
		return nil, huma.Error422UnprocessableEntity("the rule has no pattern",
			&huma.ErrorDetail{Location: "body.pattern", Message: "expected text that is not blank"})
	}
	channelID := storable(input.Body.ChannelID)
	if (input.Body.Kind == channelRule) != (channelID != "") {
		return nil, huma.Error422UnprocessableEntity("a rule for a channel needs its id, and no other rule has one",
			&huma.ErrorDetail{Location: "body.channelId", Message: "expected the channelId of a notification for a rule of the kind channel"})
	}
	deviceID, err := s.ruleDevice(ctx, input.Body.DeviceID)
	if err != nil {
		return nil, err
	}
	row, err := s.queries.CreateNotificationRule(ctx, store.CreateNotificationRuleParams{
		Kind:         input.Body.Kind,
		Pattern:      pattern,
		ChannelID:    channelID,
		ChannelName:  strings.TrimSpace(storable(input.Body.ChannelName)),
		DeviceID:     deviceID,
		OnlyCollects: input.Body.OnlyCollects,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, huma.Error409Conflict("this rule already exists")
	}
	if err != nil {
		return nil, fmt.Errorf("create a block rule: %w", err)
	}
	names, err := s.appsOfRules(ctx, row)
	if err != nil {
		return nil, err
	}
	return &core.Created[NotificationRule]{
		Location: httpx.BasePath + "/notification-rules/" + row.ID.String(),
		Body:     toRule(row, names),
	}, nil
}

func (s *Service) ruleDevice(ctx context.Context, deviceID string) (*string, error) {
	if deviceID == "" {
		return nil, nil
	}
	device, err := s.devices.Find(ctx, storable(deviceID))
	if errors.Is(err, core.ErrNotFound) {
		return nil, huma.Error422UnprocessableEntity("the rule names an unknown device",
			&huma.ErrorDetail{Location: "body.deviceId", Message: "expected the id of a device on this tailnet"})
	}
	if err != nil {
		return nil, fmt.Errorf("find the device of a block rule: %w", err)
	}
	return &device.ID, nil
}

func (s *Service) deleteRule(ctx context.Context, input *RulePathInput) (*core.Empty, error) {
	id, err := uuid.Parse(input.RuleID)
	if err != nil {
		return nil, huma.Error404NotFound("the rule does not exist")
	}
	deleted, err := s.queries.DeleteNotificationRule(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("delete a block rule: %w", err)
	}
	if deleted == 0 {
		return nil, huma.Error404NotFound("the rule does not exist")
	}
	return nil, nil
}

func (s *Service) appsOfRules(ctx context.Context, rules ...store.NotificationRule) (map[string]string, error) {
	var appIDs []string
	for _, rule := range rules {
		if rule.Kind != textRule {
			appIDs = append(appIDs, rule.Pattern)
		}
	}
	if len(appIDs) == 0 {
		return nil, nil
	}
	return s.NamesOf(ctx, appIDs)
}

func toRule(row store.NotificationRule, names map[string]string) NotificationRule {
	rule := NotificationRule{ID: row.ID.String(), Kind: row.Kind, Pattern: row.Pattern, ChannelID: row.ChannelID, ChannelName: row.ChannelName, OnlyCollects: row.OnlyCollects, CreatedAt: row.CreatedAt}
	if row.Kind != textRule {
		rule.AppName = names[row.Pattern]
	}
	if row.DeviceID != nil {
		rule.DeviceID = *row.DeviceID
	}
	return rule
}
