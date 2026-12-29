package notifications

import (
	"io/fs"
	"maps"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/database"
)

func forecast(sequence int, changes map[string]any) map[string]any {
	made := map[string]any{"appId": "com.example.weather", "appName": "Weather", "title": "Sampletown", "channelId": "daily", "channelName": "Every morning"}
	maps.Copy(made, changes)
	return item(sequence, made)
}

func blockChannel(t *testing.T, api humatest.TestAPI, changes map[string]any) (NotificationRule, int) {
	t.Helper()
	body := map[string]any{"kind": "channel", "pattern": "com.example.weather", "channelId": "daily", "channelName": "Every morning"}
	maps.Copy(body, changes)
	response := api.Post("/notification-rules", body)
	if response.Code != http.StatusCreated {
		return NotificationRule{}, response.Code
	}
	return coretest.Decode[NotificationRule](t, response.Body.Bytes()), response.Code
}

func TestARuleForAChannelLeavesTheRestOfTheApp(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	h.mirrorBatch(t, api, phone, h.batch(nil, forecast(1, map[string]any{"body": "14° and rain"})))
	rule, _ := blockChannel(t, api, nil)
	if rule.ChannelID != "daily" || rule.ChannelName != "Every morning" || rule.AppName != "Weather" {
		t.Fatalf("created %+v", rule)
	}
	result := h.mirrorBatch(t, api, phone, h.batch(nil,
		forecast(2, map[string]any{"body": "9° and sun"}),
		forecast(3, map[string]any{"body": "A storm comes", "channelId": "warnings", "channelName": "Warnings"}),
		forecast(4, map[string]any{"body": "From an older app", "channelId": "", "channelName": ""}),
		forecast(5, map[string]any{"body": "Another app", "appId": "com.example.news"}),
	))
	if got, want := outcomes(result), "blocked,stored,stored,stored"; got != want {
		t.Fatalf("the outcomes are %s, want %s", got, want)
	}
	if _, status := blockChannel(t, api, map[string]any{"pattern": "COM.example.Weather"}); status != http.StatusConflict {
		t.Errorf("the same rule again answers %d", status)
	}
	if _, status := blockChannel(t, api, map[string]any{"channelId": "warnings"}); status != http.StatusCreated {
		t.Errorf("a rule for another channel answers %d", status)
	}
	for name, change := range map[string]map[string]any{
		"a channel without its id": {"channelId": ""},
		"an app with a channel":    {"kind": "app"},
	} {
		if _, status := blockChannel(t, api, change); status != http.StatusUnprocessableEntity {
			t.Errorf("%s answers %d", name, status)
		}
	}
}

func TestANotificationShowsItsChannelByItsNewestName(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	h.mirrorBatch(t, api, phone, h.batch(nil,
		forecast(1, map[string]any{"body": "one"}),
		forecast(2, map[string]any{"body": "two", "channelName": "Өглөө бүр"}),
		forecast(3, map[string]any{"body": "three", "channelName": ""}),
	))
	for _, shown := range list(t, api, nil).Items {
		if shown.ChannelID != "daily" || shown.ChannelName != "Өглөө бүр" {
			t.Errorf("%q is in the channel %q, %q", shown.Body, shown.ChannelID, shown.ChannelName)
		}
	}
}

func TestAChatThatChangesItsChannelStaysOneChat(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	results := h.mirrorBatch(t, h.serve(t, phone), phone, h.batch(nil,
		h.chat(1, "Ann", "with a sound", map[string]any{"channelId": "loud"}),
		h.chat(2, "Ann", "without one", map[string]any{"channelId": "quiet"}),
	)).Results
	if got, want := h.chatOf(t, results[0].NotificationID), []string{"Ann: with a sound", "Ann: without one"}; !slices.Equal(got, want) {
		t.Errorf("the chat is %q, want %q", got, want)
	}
}

func TestTheWayBackFromChannelsKeepsEveryNotification(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	h.mirrorBatch(t, api, phone, h.batch(nil,
		forecast(1, map[string]any{"body": "one"}),
		forecast(2, map[string]any{"body": "two", "channelId": "warnings"}),
		forecast(3, map[string]any{"body": "three", "channelId": ""}),
	))
	blockChannel(t, api, nil)
	block(t, api, "text", "sale", "")
	migrations, err := database.Migrations()
	if err != nil {
		t.Fatal(err)
	}
	content, err := fs.ReadFile(migrations, "20261229000004_notifications_channels.sql")
	if err != nil {
		t.Fatal(err)
	}
	up, down, _ := strings.Cut(string(content), "-- +goose Down")
	h.apply(t, down)
	const kept = "SELECT concat_ws(' ', (SELECT count(*) FROM notifications JOIN notification_sources AS source ON source.id = source_id), (SELECT count(*) FROM notification_sources), (SELECT string_agg(kind, ',') FROM notification_rules))"
	if got := h.single(t, kept); got != "3 1 text" {
		t.Fatalf("the way back keeps %q", got)
	}
	h.apply(t, up)
	if got := bodies(list(t, api, nil)); got != "three,two,one" {
		t.Fatalf("listed %q", got)
	}
}
