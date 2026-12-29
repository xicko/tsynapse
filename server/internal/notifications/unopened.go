package notifications

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/notifications/store"
	"github.com/xicko/tsynapse/server/internal/notifications/summary"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	lookBack       = 30 * 24 * time.Hour
	oftenEnough    = 5
	mostUnopened   = 20
	textsOfOneKind = 200
	longestExample = 200
)

var neverOffered = []string{"call", "missed_call", "voicemail", "alarm", "reminder", "event", "msg"}

type UnopenedKind struct {
	Platform    string   `json:"platform" enum:"android,windows,macos,linux"`
	AppID       string   `json:"appId"`
	AppName     string   `json:"appName,omitempty"`
	IconURL     string   `json:"iconUrl,omitempty" format:"uri"`
	ChannelID   string   `json:"channelId,omitempty" doc:"What Android calls the channel. Absent when the whole app is meant"`
	ChannelName string   `json:"channelName,omitempty"`
	WithText    string   `json:"withText,omitempty" doc:"Only the messages with this text are meant, because others of this kind were opened"`
	DeviceIDs   []string `json:"deviceIds" nullable:"false" doc:"The devices that showed it"`
	Came        int64    `json:"came" doc:"How many messages there were. The same one on several devices counts once"`
	Rang        int64    `json:"rang" doc:"How many of them made a sound, or were shown on other devices"`
	Swiped      int64    `json:"swiped" doc:"How many were swiped away"`
	Taken       int64    `json:"taken" doc:"How many their app removed before anybody opened them"`
	Example     string   `json:"example,omitempty" doc:"The newest one in a line"`
}

type UnopenedKindList struct {
	Days  int            `json:"days" doc:"How many days were counted"`
	Items []UnopenedKind `json:"items" nullable:"false" doc:"Those that disturbed most come first, at most 20"`
}

type KeepKindInput struct {
	Body struct {
		Platform  string `json:"platform" enum:"android,windows,macos,linux"`
		AppID     string `json:"appId" minLength:"1" maxLength:"255"`
		ChannelID string `json:"channelId,omitempty" maxLength:"255"`
		WithText  string `json:"withText,omitempty" maxLength:"200" doc:"Only the messages with this text. Absent when the whole kind is meant"`
		Offered   bool   `json:"offered,omitempty" doc:"True takes this back, so that the list may offer it again"`
	}
}

func (s *Service) registerUnopened(api huma.API) {
	huma.Register(api, core.Operation("list-unopened-notification-kinds", http.MethodGet, "/unopened-notification-kinds", tag, "List the kinds of notifications that come often and were never opened, and words that come often in messages nobody opened, without codes, calls, alarms, chats and money", http.StatusOK), s.listUnopened)
	huma.Register(api, core.Operation("keep-notification-kind", http.MethodPut, "/unopened-notification-kinds/kept", tag, "Take a kind of notification out of this list for good, or offer it again", http.StatusNoContent), s.keepKind)
}

func (s *Service) listUnopened(ctx context.Context, _ *core.Empty) (*core.Output[UnopenedKindList], error) {
	period := min(lookBack, s.retention)
	since := s.now().Add(-period)
	aliases, err := json.Marshal(s.aliases)
	if err != nil {
		return nil, fmt.Errorf("encode the app aliases: %w", err)
	}
	rows, err := s.queries.ListUnopenedKinds(ctx, store.ListUnopenedKindsParams{
		Aliases: aliases, NeverOffered: neverOffered, Since: since, Often: oftenEnough,
	})
	if err != nil {
		return nil, fmt.Errorf("list what is never opened: %w", err)
	}
	rules, err := s.allRules(ctx)
	if err != nil {
		return nil, err
	}
	list := UnopenedKindList{Days: max(1, int(period/(24*time.Hour))), Items: []UnopenedKind{}}
	var partlyOpened []store.ListUnopenedKindsRow
	for _, row := range rows {
		if len(list.Items) == mostUnopened && len(partlyOpened) >= mostKindsWithWord {
			break
		}
		if s.hasRule(rules, row) || !s.mayOffer(row) {
			continue
		}
		if row.Opened > 0 {
			if mayHoldWords(row) {
				partlyOpened = append(partlyOpened, row)
			}
			continue
		}
		if len(list.Items) == mostUnopened {
			continue
		}
		texts, err := s.queries.ListTextsOfKind(ctx, store.ListTextsOfKindParams{SourceIds: row.SourceIds, Since: since, RowLimit: textsOfOneKind})
		if err != nil {
			return nil, fmt.Errorf("read the texts of a kind: %w", err)
		}
		if !slices.ContainsFunc(texts, func(text store.ListTextsOfKindRow) bool { return isTooImportant(row, text) }) {
			list.Items = append(list.Items, toUnopened(row, texts))
		}
	}
	words, err := s.wordsOfKinds(ctx, partlyOpened, rules, since)
	if err != nil {
		return nil, err
	}
	list.Items = append(list.Items, words...)
	slices.SortStableFunc(list.Items, func(a, b UnopenedKind) int {
		return cmp.Or(cmp.Compare(b.Rang, a.Rang), cmp.Compare(b.Came, a.Came))
	})
	list.Items = list.Items[:min(len(list.Items), mostUnopened)]
	return &core.Output[UnopenedKindList]{Body: list}, nil
}

func (s *Service) allRules(ctx context.Context) (blockRules, error) {
	rows, err := s.queries.ListAllRules(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the block rules: %w", err)
	}
	rules := make(blockRules, len(rows))
	for index, row := range rows {
		rules[index] = store.ListRulesForDeviceRow(row)
	}
	return rules, nil
}

func (s *Service) hasRule(rules blockRules, kind store.ListUnopenedKindsRow) bool {
	return slices.ContainsFunc(rules, func(rule store.ListRulesForDeviceRow) bool {
		return rule.WithText == "" && s.isOfKind(rule, kind.Platform, kind.AppID, kind.ChannelID)
	})
}

func (s *Service) mayOffer(kind store.ListUnopenedKindsRow) bool {
	if kind.RecheckAt == nil || kind.RecheckAt.Before(s.now()) {
		s.apps.refresh(kind.Platform, kind.AppID)
	}
	reason := appOf(kind).LeftOutFor()
	return reason != summary.Money && reason != summary.Unchecked
}

func appOf(kind store.ListUnopenedKindsRow) summary.App {
	return summary.App{Platform: kind.Platform, ID: kind.AppID, Name: kind.AppName, Category: kind.Category, Publisher: kind.Publisher}
}

func isTooImportant(kind store.ListUnopenedKindsRow, text store.ListTextsOfKindRow) bool {
	return summary.Text{App: appOf(kind), Title: text.Title, Conversation: text.Conversation, Body: text.Body}.IsPrivate()
}

func toUnopened(row store.ListUnopenedKindsRow, texts []store.ListTextsOfKindRow) UnopenedKind {
	made := UnopenedKind{
		Platform: row.Platform, AppID: row.AppID, AppName: row.AppName, ChannelID: row.ChannelID, ChannelName: row.ChannelName,
		DeviceIDs: row.DeviceIds, Came: row.Came, Rang: row.Rang, Swiped: row.Swiped, Taken: row.Taken,
	}
	if row.IconUrl != nil {
		made.IconURL = *row.IconUrl
	}
	if len(texts) > 0 {
		words := strings.Fields(texts[0].Title + " " + texts[0].Body)
		made.Example = shorten.To(strings.Join(words, " "), longestExample)
	}
	return made
}

func (s *Service) keepKind(ctx context.Context, input *KeepKindInput) (*core.Empty, error) {
	appID := strings.ToLower(s.aliases.appOf(input.Body.Platform, storable(input.Body.AppID)))
	withText := folded(strings.TrimSpace(storable(input.Body.WithText)))
	if input.Body.Offered {
		if err := s.queries.OfferKindAgain(ctx, store.OfferKindAgainParams{Platform: input.Body.Platform, AppID: appID, ChannelID: storable(input.Body.ChannelID), WithText: withText}); err != nil {
			return nil, fmt.Errorf("offer a kind of notification again: %w", err)
		}
		return nil, nil
	}
	err := s.queries.KeepKind(ctx, store.KeepKindParams{
		Platform: input.Body.Platform, AppID: appID, ChannelID: storable(input.Body.ChannelID), WithText: withText, KeptAt: s.now(),
	})
	if err != nil {
		return nil, fmt.Errorf("keep a kind of notification: %w", err)
	}
	return nil, nil
}

func (s *Service) MarkOpened(ctx context.Context, messageKeys []string) error {
	var ids []uuid.UUID
	for _, key := range messageKeys {
		if name, isNotification := strings.CutPrefix(key, "notification:"); isNotification {
			if id, err := uuid.Parse(name); err == nil {
				ids = append(ids, id)
			}
		}
	}
	if len(ids) == 0 {
		return nil
	}
	if err := s.queries.MarkOpened(ctx, ids); err != nil {
		return fmt.Errorf("note which notifications were opened: %w", err)
	}
	return nil
}
