package devices

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"tailscale.com/ipn/ipnstate"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/devices/store"
)

func TestPresence(t *testing.T) {
	t.Parallel()
	const absent, down, up = "absent", "down", "up"
	tests := map[string]struct {
		states []string
		want   []string
	}{
		"first sync":                {states: []string{up, up}},
		"first sync offline":        {states: []string{down, down, down}},
		"goes offline":              {states: []string{up, down, down, down}, want: []string{"2 Now offline"}},
		"comes online":              {states: []string{down, up, up, up}, want: []string{"2 Now online"}},
		"flap down":                 {states: []string{up, down, up, up}},
		"flap up":                   {states: []string{down, up, down, down}},
		"flaps forever":             {states: []string{up, down, up, down, up, down}},
		"down and up again":         {states: []string{up, down, down, up, up}, want: []string{"2 Now offline", "4 Now online"}},
		"added":                     {states: []string{absent, up, up}},
		"added offline":             {states: []string{absent, down, down, up, up}, want: []string{"4 Now online"}},
		"missing for one sync":      {states: []string{up, absent, up, up}},
		"leaves and returns":        {states: []string{up, absent, absent, up, up}},
		"leaves":                    {states: []string{up, absent, absent, absent}},
		"offline around a gap":      {states: []string{up, down, absent, down}, want: []string{"3 Now offline"}},
		"offline first after a gap": {states: []string{up, absent, down, down}, want: []string{"3 Now offline"}},
		"leaves twice for one sync": {states: []string{up, absent, up, absent, up}},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var tracker presence
			var got []string
			for index, state := range test.states {
				var observed []store.Device
				if state != absent {
					observed = append(observed, store.Device{ID: phoneID, Online: state == up})
				}
				for _, sent := range tracker.next(observed, &powerChanges{}, time.Time{}) {
					got = append(got, string(rune('0'+index))+" "+sent.body.String())
				}
			}
			if !slices.Equal(got, test.want) {
				t.Fatalf("alerts = %q, want %q", got, test.want)
			}
		})
	}
}

func TestAlertsAreSent(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone())
	bench.wantAlerts()

	bench.sync(offline(phone()), server())
	bench.sync(offline(phone()), server())
	bench.sync(phone(), server())
	bench.sync(phone(), server())
	bench.wantAlerts("phone: Now offline", "phone: Now online")

	got := bench.Push.Sent()[0]
	if got.ExcludeDeviceID != phoneID || got.Data["deviceId"] != phoneID || got.Category != "devices" || !got.Urgent {
		t.Fatalf("message = %+v", got)
	}
	if back := bench.Push.Sent()[1]; got.Key != "device:"+phoneID || back.Key != got.Key {
		t.Errorf("the keys %q and %q leave an old state beside the new one", got.Key, back.Key)
	}
	if left := got.ExpiresAt.Sub(bench.clock.read()); left <= 0 || left > alertUsefulFor {
		t.Errorf("an alert is useful for another %v", left)
	}
}

func TestDevicesThatChangeTogetherGiveOneMessage(t *testing.T) {
	t.Parallel()
	tablet := peerOf("n4", "tablet", "android", "100.64.0.4")
	bench := newBench(t, phone(), server(), tablet)
	for range 2 {
		bench.sync(offline(phone()), offline(server()), offline(peerOf("n4", "tablet", "android", "100.64.0.4")))
	}
	for range 2 {
		bench.sync(phone(), server(), offline(peerOf("n4", "tablet", "android", "100.64.0.4")), peerOf("n5", "desk", "linux", "100.64.0.5"))
	}
	bench.wantAlerts(
		"3 devices: Now offline: phone, server, tablet",
		"2 devices: Now online: phone, server",
	)
	sent := bench.Push.Sent()
	if sent[0].Key != "devices" || sent[1].Key != "devices" || sent[0].ExcludeDeviceID != "" || !sent[0].Urgent {
		t.Errorf("messages = %+v", sent)
	}
	mixed := alertMessage([]toldAlert{
		{alert: alert{body: onlineBody}, name: "phone"}, {alert: alert{body: offlineBody}, name: "server"}, {alert: alert{body: onlineBody}, name: "tablet"},
	})
	if mixed.Title.String() != "3 devices" || mixed.Body.String() != "Now offline: server\nNow online: phone, tablet" {
		t.Errorf("mixed changes read %q: %q", mixed.Title, mixed.Body)
	}
}

func TestAnAlertNamesTheCharacterOfItsDevice(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone(), server())
	worn := bench.device(phoneID).Config.Character
	bench.change(serverID, map[string]any{"character": noCharacter})
	for range 2 {
		bench.sync(offline(phone()), server())
	}
	for range 2 {
		bench.sync(phone(), offline(server()))
	}
	for range 2 {
		bench.sync(phone(), server())
	}
	var got []map[string]string
	for _, message := range bench.Push.Sent() {
		if len(message.Data) > 0 {
			got = append(got, message.Data)
		}
	}
	want := []map[string]string{
		{"deviceId": phoneID, "online": "false", "character": worn},
		{"deviceId": serverID, "online": "true"},
	}
	if worn == "" || !reflect.DeepEqual(got, want) {
		t.Fatalf("data = %v, want %v", got, want)
	}
}

func TestAlertsRespectTheGlobalSetting(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone())
	bench.Settings.Values.AlertsEnabled = false
	bench.sync(offline(phone()), server())
	bench.sync(offline(phone()), server())
	bench.wantAlerts()

	bench.Settings.Values.AlertsEnabled = true
	bench.sync(offline(phone()), server())
	bench.wantAlerts()
}

func TestAlertsRespectTheDeviceConfig(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone(), server())
	bench.change(phoneID, map[string]any{"alertsEnabled": false})
	bench.sync(offline(phone()), offline(server()))
	bench.sync(offline(phone()), offline(server()))
	bench.wantAlerts("server: Now offline")

	bench.sync(offline(server()))
	bench.sync(offline(server()))
	bench.sync(phone(), offline(server()))
	bench.wantAlerts("server: Now offline")
}

func TestNoAlertsForAHubRestart(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone())
	bench.start()
	bench.sync(offline(phone()), server())
	bench.wantEvents(synced(), updated(phoneID))
	bench.sync(offline(phone()), server())
	bench.wantAlerts()

	bench.sync(phone(), server())
	bench.sync(phone(), server())
	bench.wantAlerts("phone: Now online")
}

type brokenPush struct{ calls int }

func (b *brokenPush) Send(context.Context, core.Message) error {
	b.calls++
	return errors.New("the queue is full")
}

func (*brokenPush) Withdraw(...string) {}

func (*brokenPush) WithdrawItems(...string) {}

func (*brokenPush) WithdrawFrom(string, string) {}

func (*brokenPush) Nudge(string, core.NudgeAbout) {}

func (*brokenPush) ShowWork(map[string]string, time.Time) {}

type brokenSettings struct{}

func (brokenSettings) Current(context.Context) (core.SettingsValues, error) {
	return core.SettingsValues{AlertsEnabled: true}, errors.New("the database is gone")
}

func TestAFailedAlertDoesNotStopTheSync(t *testing.T) {
	t.Parallel()
	tablet := func() *ipnstate.PeerStatus { return peerOf("n4", "tablet", "android", "100.64.0.4") }
	bench := newBench(t, server(), tablet())
	push := &brokenPush{}
	bench.service.dependencies.Push = push
	for range 2 {
		bench.sync(offline(server()), offline(tablet()))
	}
	if push.calls != 1 {
		t.Fatalf("tried %d messages, want 1 for both devices", push.calls)
	}

	bench.service.dependencies.Settings = brokenSettings{}
	for range 2 {
		bench.sync(server(), tablet())
	}
	if push.calls != 1 {
		t.Fatal("an alert was sent without knowing whether alerts are on")
	}
}
