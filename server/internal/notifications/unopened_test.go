package notifications

import (
	"fmt"
	"maps"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
)

func (h *harness) knownApp(t *testing.T, appID, category string) {
	t.Helper()
	h.execute(t, "INSERT INTO app_icons (app_id, app_name, category, publisher, recheck_at) VALUES ($1, '', $2, 'Sample', $3)", appID, category, h.clock.now().Add(time.Hour))
}

func (h *harness) comes(t *testing.T, api humatest.TestAPI, times int, ending string, changes map[string]any) MirrorBatchResult {
	t.Helper()
	var items []map[string]any
	for number := range times {
		made := forecast(number+1, map[string]any{"body": fmt.Sprintf("%d° %v", number, changes["channelId"]), "shownAs": fmt.Sprintf("%v %v %d", changes["appId"], changes["channelId"], number)})
		maps.Copy(made, changes)
		items = append(items, made)
	}
	sent := h.mirrorBatch(t, api, phone, h.batch(map[string]any{"queueId": uuid.NewString()}, items...))
	for _, one := range items {
		h.endedAs(t, api, phone, 0, one["shownAs"].(string), ending)
	}
	return sent
}

func unopened(t *testing.T, api humatest.TestAPI) UnopenedKindList {
	t.Helper()
	response := api.Get("/unopened-notification-kinds")
	coretest.WantStatus(t, response.Code, http.StatusOK)
	return coretest.Decode[UnopenedKindList](t, response.Body.Bytes())
}

func namesOf(list UnopenedKindList) []string {
	names := []string{}
	for _, item := range list.Items {
		names = append(names, item.AppID+"/"+item.ChannelID)
	}
	return names
}

func TestWhatDisturbsMostAndIsNeverOpenedComesFirst(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.knownApp(t, "com.example.weather", "WEATHER")
	api := h.serve(t, phone)
	h.comes(t, api, 9, "swiped", map[string]any{"channelId": "quiet", "silent": true})
	h.comes(t, api, 6, "swiped", nil)
	h.comes(t, api, 8, "by-app", map[string]any{"channelId": "offers"})
	h.comes(t, api, 4, "swiped", map[string]any{"channelId": "rare"})
	h.comes(t, api, 7, "", map[string]any{"channelId": "unknown"})
	read := h.comes(t, api, 7, "swiped", map[string]any{"channelId": "read"})
	if err := h.service.MarkOpened(t.Context(), []string{"note:1", "notification:" + read.Results[3].NotificationID}); err != nil {
		t.Fatal(err)
	}

	list := unopened(t, api)
	want := []string{"com.example.weather/offers", "com.example.weather/daily", "com.example.weather/quiet"}
	if got := namesOf(list); !slices.Equal(got, want) || list.Days != 30 {
		t.Fatalf("listed %v of %d days, want %v", got, list.Days, want)
	}
	first := list.Items[0]
	if first.Came != 8 || first.Rang != 8 || first.Taken != 8 || first.Swiped != 0 || first.ChannelName != "Every morning" || first.Example != "Sampletown 7° offers" {
		t.Errorf("the first is %+v", first)
	}
	if quiet := list.Items[2]; quiet.Rang != 0 || quiet.Swiped != 9 {
		t.Errorf("the quiet one is %+v", quiet)
	}

	blockChannel(t, api, map[string]any{"channelId": "offers"})
	kept := map[string]any{"platform": "android", "appId": "COM.example.weather", "channelId": "daily"}
	for range 2 {
		coretest.WantStatus(t, api.Put("/unopened-notification-kinds/kept", kept).Code, http.StatusNoContent)
	}
	if got := namesOf(unopened(t, api)); !slices.Equal(got, want[2:]) {
		t.Fatalf("listed %v after one was blocked and one kept, want %v", got, want[2:])
	}
	kept["offered"] = true
	coretest.WantStatus(t, api.Put("/unopened-notification-kinds/kept", kept).Code, http.StatusNoContent)
	if got := namesOf(unopened(t, api)); !slices.Equal(got, want[1:]) {
		t.Fatalf("listed %v after it was offered again, want %v", got, want[1:])
	}
}

func TestWhatMattersIsNeverOffered(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	for appID, category := range map[string]string{"com.example.weather": "WEATHER", "com.example.savings": "FINANCE", "com.example.shop": "SHOPPING"} {
		h.knownApp(t, appID, category)
	}
	api := h.serve(t, phone)
	for name, changes := range map[string]map[string]any{
		"call":          {"category": "missed_call"},
		"alarm":         {"category": "alarm"},
		"message":       {"category": "msg"},
		"chat":          {"distinct": true, "shownAs": familyChat},
		"bank":          {"appId": "com.example.savings"},
		"code":          {"appId": "com.example.shop", "body": "Your verification code is 482913"},
		"app not known": {"appId": "com.example.new"},
	} {
		changes["channelId"] = name
		h.comes(t, api, 6, "swiped", changes)
	}
	h.comes(t, api, 6, "swiped", map[string]any{"channelId": "weather"})
	if got := namesOf(unopened(t, api)); !slices.Equal(got, []string{"com.example.weather/weather"}) {
		t.Fatalf("offered %v", got)
	}
}

func TestAnAppWithChannelsIsNeverOfferedAsAWhole(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.knownApp(t, "com.example.weather", "WEATHER")
	api := h.serve(t, phone)
	h.comes(t, api, 6, "swiped", map[string]any{"channelId": "", "channelName": ""})
	if got := namesOf(unopened(t, api)); !slices.Equal(got, []string{"com.example.weather/"}) {
		t.Fatalf("an app without channels gives %v", got)
	}
	h.comes(t, api, 1, "opened", map[string]any{"channelId": "warnings"})
	if got := namesOf(unopened(t, api)); len(got) != 0 {
		t.Fatalf("offered %v, although another channel of the app was opened", got)
	}
}

func TestTheSameMessageOnTwoPhonesCountsOnce(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.knownApp(t, "com.example.weather", "WEATHER")
	api := h.serve(t, phone)
	h.comes(t, api, 6, "swiped", nil)
	h.execute(t, `WITH other AS (
			INSERT INTO notification_sources (id, device_id, platform, app_id, app_name, channel_id, channel_name)
			SELECT notification_source_id('tablet', platform, app_id, app_name, channel_id), 'tablet', platform, app_id, app_name, channel_id, channel_name
			FROM notification_sources RETURNING id
		) INSERT INTO notifications (source_id, title, body, conversation, posted_at, created_at, shown_as, silent, copy_of)
		SELECT other.id, title, body, conversation, posted_at, created_at, '', false, notifications.id FROM notifications, other`)
	list := unopened(t, api)
	if len(list.Items) != 1 || list.Items[0].Came != 6 || len(list.Items[0].DeviceIDs) != 2 {
		t.Fatalf("listed %+v", list.Items)
	}
}
