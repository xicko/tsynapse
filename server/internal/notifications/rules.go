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
	texts := foldedTexts(content)
	return slices.ContainsFunc(rules, func(rule store.ListRulesForDeviceRow) bool {
		return rule.OnlyCollects == onlyCollects && s.covers(rule, content, texts)
	})
}

func foldedTexts(content NotificationContent) []string {
	return []string{folded(content.Title), folded(content.Body), folded(content.Conversation)}
}

func (s *Service) covers(rule store.ListRulesForDeviceRow, content NotificationContent, texts []string) bool {
	wanted := rule.Pattern
	if rule.Kind != textRule {
		if !s.isOfKind(rule, content.Platform, content.AppID, content.ChannelID) {
			return false
		}
		wanted = rule.WithText
	}
	return holds(texts, folded(wanted))
}

func (s *Service) isOfKind(rule store.ListRulesForDeviceRow, platform, appID, channelID string) bool {
	isOfApp := strings.EqualFold(s.aliases.appOf(platform, rule.Pattern), s.aliases.appOf(platform, appID))
	return isOfApp && (rule.Kind == appRule || rule.Kind == channelRule && rule.ChannelID == channelID)
}

func holds(texts []string, wanted string) bool {
	return slices.ContainsFunc(texts, func(text string) bool { return strings.Contains(text, wanted) })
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
	named := func(row store.EveryNotificationRule) NotificationRule { return toRule(row, names) }
	page := core.NewPage(rows, input.Limit, named, func(row store.EveryNotificationRule) uuid.UUID { return row.ID })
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
	withText := strings.TrimSpace(storable(input.Body.WithText))
	if input.Body.Kind == textRule && withText != "" {
		return nil, huma.Error422UnprocessableEntity("a rule for a text has its text in the pattern",
			&huma.ErrorDetail{Location: "body.withText", Message: "expected no withText for a rule of the kind text"})
	}
	deviceID, err := s.ruleDevice(ctx, input.Body.DeviceID)
	if err != nil {
		return nil, err
	}
	row, err := s.keepRule(ctx, store.CreateLimitedRuleParams{
		Kind:         input.Body.Kind,
		Pattern:      pattern,
		ChannelID:    channelID,
		ChannelName:  strings.TrimSpace(storable(input.Body.ChannelName)),
		DeviceID:     deviceID,
		OnlyCollects: input.Body.OnlyCollects,
		WithText:     withText,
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

func (s *Service) keepRule(ctx context.Context, wanted store.CreateLimitedRuleParams) (store.EveryNotificationRule, error) {
	if wanted.OnlyCollects || wanted.WithText != "" {
		row, err := s.queries.CreateLimitedRule(ctx, wanted)
		return store.EveryNotificationRule(row), err
	}
	row, err := s.queries.CreateFullRule(ctx, store.CreateFullRuleParams{
		Kind: wanted.Kind, Pattern: wanted.Pattern, ChannelID: wanted.ChannelID, ChannelName: wanted.ChannelName, DeviceID: wanted.DeviceID,
	})
	return store.EveryNotificationRule(row), err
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

func (s *Service) appsOfRules(ctx context.Context, rules ...store.EveryNotificationRule) (map[string]string, error) {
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

func toRule(row store.EveryNotificationRule, names map[string]string) NotificationRule {
	rule := NotificationRule{ID: row.ID.String(), Kind: row.Kind, Pattern: row.Pattern, ChannelID: row.ChannelID, ChannelName: row.ChannelName, WithText: row.WithText, OnlyCollects: row.OnlyCollects, CreatedAt: row.CreatedAt}
	if row.Kind != textRule {
		rule.AppName = names[row.Pattern]
	}
	if row.DeviceID != nil {
		rule.DeviceID = *row.DeviceID
	}
	return rule
}
