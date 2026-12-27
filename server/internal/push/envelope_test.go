package push

import (
	"encoding/json"
	"maps"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/wording"
)

func TestAShortMessageStillReachesAPhoneThatWasAway(t *testing.T) {
	t.Parallel()
	now := time.Now()
	service := New(coretest.New(nil).Dependencies)
	service.dependencies.Config.NtfyURL, service.dependencies.Config.NtfyTopic = "http://127.0.0.1", "test"
	for name, test := range map[string]struct {
		expires, ends, want time.Time
	}{
		"ends":                    {time.Time{}, now.Add(time.Minute), now.Add(time.Minute)},
		"ends after a day":        {time.Time{}, now.Add(48 * time.Hour), now.Add(usefulFor)},
		"ends soon after it came": {now.Add(8 * time.Hour), now.Add(time.Minute), now.Add(8 * time.Hour)},
	} {
		if err := service.Send(t.Context(), core.Message{Title: wording.AsIs("desk"), ExpiresAt: test.expires, EndsAt: test.ends}); err != nil {
			t.Fatal(err)
		}
		queued, _ := service.next()
		if off := queued.ExpiresAt.Sub(test.want).Abs(); off > time.Minute/2 {
			t.Errorf("%s: it expires at %s, want %s", name, queued.ExpiresAt, test.want)
		}
	}
}

func TestAnAppThatDrawsItselfGetsData(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	api := coretest.Serve(t, running.Service, coretest.Caller)
	coretest.WantStatus(t, api.Put("/devices/n1/push-tokens/fcm", map[string]any{"token": "new", "accepts": "data"}).Code, http.StatusNoContent)
	running.register(t, map[string]string{"n2": "old"})
	now := time.Now()
	happened := now.Add(-time.Minute)
	running.push(t, core.Message{
		Title: wording.AsIs("desk"), Body: wording.AsIs("waits for you"), Category: "agents", Key: "approval:a1", Urgent: true, HappenedAt: happened,
		EndsAt: now.Add(10 * time.Minute), Data: map[string]string{"approvalId": "a1", titleKey: "forged"},
	})
	running.push(t, core.Message{Title: wording.AsIs("phone"), Category: "notification", Key: "catch-up:n3", Quiet: true, GivesWay: true})
	running.start(t)
	running.finish(t)

	sent := map[string][]fcmMessage{}
	for _, message := range running.fcm.sent() {
		sent[message.Token] = append(sent[message.Token], message)
	}
	if len(sent["new"]) != 2 || len(sent["old"]) != 2 {
		t.Fatalf("sent %d and %d messages", len(sent["new"]), len(sent["old"]))
	}
	urgent, quiet := sent["new"][0], sent["new"][1]
	encoded, err := json.Marshal(urgent)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]any
	if err := json.Unmarshal(encoded, &fields); err != nil {
		t.Fatal(err)
	}
	if names := slices.Sorted(maps.Keys(fields)); !slices.Equal(names, []string{"android", "data", "token"}) {
		t.Errorf("a message with %v is one that Google collapses", names)
	}
	want := map[string]string{
		"title": "desk", "body": "waits for you", "category": "agents", "key": "approval:a1", "channel": "urgent", "approvalId": "a1",
		"happenedAt": wantMillis(happened), "id": urgent.Data["id"], "endsIn": urgent.Data["endsIn"],
	}
	if !maps.Equal(urgent.Data, want) || urgent.Data["id"] == "" {
		t.Errorf("data = %v, want %v", urgent.Data, want)
	}
	if left, err := time.ParseDuration(urgent.Data["endsIn"] + "ms"); err != nil || left > 10*time.Minute || left < 9*time.Minute {
		t.Errorf("it ends in %v, %v", left, err)
	}
	if life, err := time.ParseDuration(urgent.Android.TimeToLive); err != nil || life > 10*time.Minute || life < 9*time.Minute || urgent.Android.Priority != "HIGH" {
		t.Errorf("sent as %+v", urgent.Android)
	}
	if quiet.Data["channel"] != "quiet" || quiet.Data["givesWay"] != "true" || quiet.Android.Priority != "NORMAL" || quiet.Data["endsIn"] != "" {
		t.Errorf("a quiet message is sent as %+v", quiet)
	}
	for _, message := range sent["old"] {
		if message.Notification == nil || message.Android.Notification == nil || message.Data["title"] == "phone" {
			t.Errorf("an older app gets %+v, which it cannot show", message)
		}
	}
	if channel := sent["old"][1].Android.Notification.ChannelID; channel != channelQuiet {
		t.Errorf("a quiet message for an older app uses the channel %q", channel)
	}
}

func wantMillis(moment time.Time) string {
	encoded, _ := json.Marshal(moment.UnixMilli())
	return string(encoded)
}

func TestAnOlderAppOnTheSameDeviceGetsNotificationsAgain(t *testing.T) {
	t.Parallel()
	service := newTokenService(t)
	api := coretest.Serve(t, service, coretest.Caller)
	accepts := func() string {
		var found string
		if err := service.dependencies.Database.QueryRow(t.Context(), "SELECT accepts FROM push_tokens WHERE device_id = 'n1'").Scan(&found); err != nil {
			t.Fatal(err)
		}
		return found
	}
	for _, step := range []struct {
		body map[string]any
		want string
	}{
		{map[string]any{"token": "a", "accepts": "data"}, acceptsData},
		{map[string]any{"token": "a"}, acceptsNotification},
		{map[string]any{"token": "a", "accepts": "notification"}, acceptsNotification},
	} {
		coretest.WantStatus(t, api.Put("/devices/n1/push-tokens/fcm", step.body).Code, http.StatusNoContent)
		if got := accepts(); got != step.want {
			t.Fatalf("after %v the hub sends %s", step.body, got)
		}
	}
	coretest.WantStatus(t, api.Put("/devices/n1/push-tokens/fcm", map[string]any{"token": "a", "accepts": "pigeons"}).Code, http.StatusUnprocessableEntity)
}
