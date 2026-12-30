package notifications

import (
	"fmt"
	"io/fs"
	"maps"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/database"
)

func (h *harness) says(t *testing.T, api humatest.TestAPI, ending string, changes map[string]any, texts ...[2]string) {
	t.Helper()
	var items []map[string]any
	for number, text := range texts {
		made := map[string]any{"title": text[0], "body": text[1], "shownAs": uuid.NewString()}
		maps.Copy(made, changes)
		items = append(items, forecast(number+1, made))
	}
	h.mirrorBatch(t, api, phone, h.batch(map[string]any{"queueId": uuid.NewString()}, items...))
	for _, one := range items {
		h.endedAs(t, api, phone, 0, one["shownAs"].(string), ending)
	}
}

func daily(times int, title, body string) [][2]string {
	var texts [][2]string
	for number := range times {
		texts = append(texts, [2]string{title, fmt.Sprintf(body, number)})
	}
	return texts
}

func textsOffered(list UnopenedKindList) []string {
	texts := []string{}
	for _, item := range list.Items {
		texts = append(texts, item.WithText)
	}
	return texts
}

func TestAWordThatKeepsComingIsOfferedWhenTheKindIsOpenedToo(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.knownApp(t, "com.example.weather", "WEATHER")
	api := h.serve(t, phone)
	h.says(t, api, "opened", nil, daily(3, "Weather", "Hilltown: %d° and rain")...)
	h.says(t, api, "swiped", nil, daily(8, "Weather", "Sample-Upon-Sea: %d° and rain")...)
	h.says(t, api, "by-app", nil, daily(6, "Weather", "In Өвөрхотод now %d° and wind")...)
	h.says(t, api, "swiped", nil, daily(4, "Weather", "Seldomville: %d°")...)

	list := unopened(t, api)
	want := []string{"Sample-Upon-Sea", "Өвөрхотод"}
	if got := textsOffered(list); !slices.Equal(got, want) {
		t.Fatalf("offered %q, want %q", got, want)
	}
	if first := list.Items[0]; first.Came != 8 || first.Rang != 8 || first.Swiped != 8 || first.ChannelID != "daily" || first.Example != "Weather Sample-Upon-Sea: 7° and rain" {
		t.Errorf("the first is %+v", first)
	}

	rule, status := blockChannel(t, api, map[string]any{"withText": " sample-upon-sea "})
	if status != http.StatusCreated || rule.WithText != "sample-upon-sea" {
		t.Fatalf("answered %d with %+v", status, rule)
	}
	kept := map[string]any{"platform": "android", "appId": "com.example.weather", "channelId": "daily", "withText": "ӨВӨРХОТОД"}
	if got := textsOffered(unopened(t, api)); !slices.Equal(got, want[1:]) {
		t.Fatalf("offered %q after one was blocked", got)
	}
	coretest.WantStatus(t, api.Put("/unopened-notification-kinds/kept", kept).Code, http.StatusNoContent)
	if got := textsOffered(unopened(t, api)); len(got) != 0 {
		t.Fatalf("offered %q after the other was kept", got)
	}
	kept["offered"] = true
	coretest.WantStatus(t, api.Put("/unopened-notification-kinds/kept", kept).Code, http.StatusNoContent)
	if got := textsOffered(unopened(t, api)); !slices.Equal(got, want[1:]) {
		t.Fatalf("offered %q after it was offered again", got)
	}
}

func TestARuleWithATextBlocksOnlyThoseMessages(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	blockChannel(t, api, map[string]any{"withText": "Sampletown"})
	if _, status := blockChannel(t, api, map[string]any{"withText": "SAMPLETOWN"}); status != http.StatusConflict {
		t.Fatalf("the same rule again answered %d", status)
	}
	h.mirrorBatch(t, api, phone, h.batch(nil,
		forecast(1, map[string]any{"title": "Rain", "body": "In sampletown"}),
		forecast(2, map[string]any{"title": "Rain", "body": "In Hilltown"}),
		forecast(3, map[string]any{"title": "Storm", "body": "In Sampletown", "channelId": "warnings"}),
	))
	if h.count(t) != 2 {
		t.Fatalf("kept %d, want the other town and the other channel", h.count(t))
	}
	if _, status := blockChannel(t, api, nil); status != http.StatusCreated {
		t.Fatalf("a rule for the whole channel answered %d", status)
	}
	wrong := map[string]any{"kind": "text", "pattern": "Rain", "withText": "Hilltown"}
	coretest.WantStatus(t, api.Post("/notification-rules", wrong).Code, http.StatusUnprocessableEntity)
}

func TestNoWordOfAChatOrACodeIsOffered(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.knownApp(t, "com.example.weather", "WEATHER")
	h.knownApp(t, "com.example.chat", "COMMUNICATION")
	api := h.serve(t, phone)
	for name, changes := range map[string]map[string]any{
		"chat":     {"appId": "com.example.chat"},
		"category": {"category": "msg"},
		"code":     {},
	} {
		changes["channelId"] = name
		h.says(t, api, "opened", changes, [2]string{"News", "Something else"})
		h.says(t, api, "swiped", changes, daily(6, "Sampletown", "Number %d of the day")...)
	}
	h.says(t, api, "swiped", map[string]any{"channelId": "code"}, [2]string{"Hilltown", "Your verification code is 482913"})
	if got := textsOffered(unopened(t, api)); len(got) != 0 {
		t.Fatalf("offered %q", got)
	}
}

func TestTheWayBackNeverWidensARule(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	blockChannel(t, api, nil)
	blockChannel(t, api, map[string]any{"withText": "Sampletown"})
	blockChannel(t, api, map[string]any{"channelId": "warnings", "withText": "Sampletown"})
	kept := map[string]any{"platform": "android", "appId": "com.example.weather", "channelId": "daily", "withText": "Hilltown"}
	coretest.WantStatus(t, api.Put("/unopened-notification-kinds/kept", kept).Code, http.StatusNoContent)
	limitedDown, limitedUp := migrationOf(t, "20261230000005_notifications_limited_rules.sql")
	withTextDown, withTextUp := migrationOf(t, "20261229000013_notifications_with_text.sql")
	for _, statements := range []string{limitedDown, withTextDown, withTextUp, limitedUp} {
		h.apply(t, statements)
	}
	const left = "SELECT concat_ws(' ', (SELECT string_agg(channel_id, ',') FROM every_notification_rule), (SELECT count(*) FROM notification_kept_kinds))"
	if got := h.single(t, left); got != "daily 0" {
		t.Fatalf("the way back keeps %q", got)
	}
}

func migrationOf(t *testing.T, name string) (down, up string) {
	t.Helper()
	migrations, err := database.Migrations()
	if err != nil {
		t.Fatal(err)
	}
	content, err := fs.ReadFile(migrations, name)
	if err != nil {
		t.Fatal(err)
	}
	up, down, _ = strings.Cut(string(content), "-- +goose Down")
	return down, up
}

func TestAnOlderHubReadsNoLimitedRuleAsAFullOne(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	blockChannel(t, api, nil)
	blockChannel(t, api, map[string]any{"withText": "Sampletown"})
	blockChannel(t, api, map[string]any{"channelId": "warnings", "onlyCollects": true})
	const readByOlder = "SELECT string_agg(channel_id, ',') FROM notification_rules"
	if got := h.single(t, readByOlder); got != "daily" {
		t.Fatalf("an older hub blocks %q", got)
	}
	down, up := migrationOf(t, "20261230000005_notifications_limited_rules.sql")
	h.apply(t, down)
	h.apply(t, up)
	if got := h.single(t, readByOlder); got != "daily" {
		t.Fatalf("an older hub blocks %q after the migration", got)
	}
	const limits = "SELECT string_agg(concat_ws(' ', channel_id, only_collects, with_text), ', ' ORDER BY id) FROM every_notification_rule"
	if got, want := h.single(t, limits), "daily f , daily f Sampletown, warnings t "; got != want {
		t.Fatalf("the rules are %q, want %q", got, want)
	}
}
