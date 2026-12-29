package notifications

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func senders(t *testing.T, api humatest.TestAPI) []NotificationSender {
	t.Helper()
	response := api.Get("/notification-senders")
	coretest.WantStatus(t, response.Code, http.StatusOK)
	return coretest.Decode[NotificationSenderList](t, response.Body.Bytes()).Items
}

func onlySender(t *testing.T, api humatest.TestAPI) NotificationSender {
	t.Helper()
	listed := senders(t, api)
	if len(listed) != 1 {
		t.Fatalf("listed %+v", listed)
	}
	return listed[0]
}

func (h *harness) report(t *testing.T, api humatest.TestAPI, changes map[string]any) {
	t.Helper()
	h.mirrorBatch(t, api, phone, h.batch(changes))
}

func (h *harness) changes() int {
	count := 0
	for _, kind := range h.Events.Published() {
		if kind == events.DeviceUpdated {
			count++
		}
	}
	return count
}

func newSenderHarness(t *testing.T) (*harness, humatest.TestAPI) {
	t.Helper()
	h := newHarness(t)
	h.Devices.Items = []core.Device{{ID: phone.DeviceID, Name: phone.DeviceName, AlertsEnabled: true, Online: true}}
	return h, h.serve(t, phone)
}

func TestASenderSaysHowItIs(t *testing.T) {
	t.Parallel()
	h, api := newSenderHarness(t)
	if listed := senders(t, api); len(listed) != 0 {
		t.Fatalf("listed %+v", listed)
	}
	since := h.clock.now().Add(-3 * time.Hour)
	h.mirrorBatch(t, api, phone, h.batch(map[string]any{"remaining": 12, "waitingSince": since, "state": "ok"}, item(1, nil)))
	got := onlySender(t, api)
	if got.DeviceID != phone.DeviceID || got.State != "ok" || got.Waiting != 12 || !got.WaitingSince.Equal(since) || got.LeftOut != 0 {
		t.Fatalf("listed %+v", got)
	}
	if want := time.Date(2030, 5, 1, 11, 59, 58, 0, time.UTC); got.LastShownAt == nil || !got.LastShownAt.Equal(want) {
		t.Fatalf("the last one was shown at %v, want %v", got.LastShownAt, want)
	}

	h.clock.advance(time.Hour)
	h.report(t, api, map[string]any{"state": "no-access"})
	got = onlySender(t, api)
	if got.State != "no-access" || !got.StateSince.Equal(h.clock.now()) || got.Waiting != 0 || got.WaitingSince != nil || got.LastShownAt == nil {
		t.Fatalf("listed %+v", got)
	}
	h.clock.advance(time.Minute)
	h.report(t, api, map[string]any{"state": "no-access"})
	if again := onlySender(t, api); !again.StateSince.Equal(got.StateSince) || !again.LastHeardAt.Equal(h.clock.now()) {
		t.Fatalf("listed %+v", again)
	}
	if h.changes() != 2 {
		t.Fatalf("told the apps %d times, want 2", h.changes())
	}
}

func TestASenderSaysThatItsCodesAreHidden(t *testing.T) {
	t.Parallel()
	h, api := newSenderHarness(t)
	h.mirrorBatch(t, api, phone, h.batch(map[string]any{"state": "ok"}, item(1, nil)))
	since := onlySender(t, api).StateSince
	for _, isHidden := range []bool{true, true, false} {
		h.clock.advance(time.Minute)
		h.report(t, api, map[string]any{"state": "ok", "codesHidden": isHidden})
		if got := onlySender(t, api); got.CodesHidden != isHidden || got.State != "ok" || !got.StateSince.Equal(since) {
			t.Fatalf("after %t it says %+v", isHidden, got)
		}
	}
	if h.changes() != 3 {
		t.Fatalf("told the apps %d times, want 3", h.changes())
	}
	h.report(t, api, map[string]any{"state": "no-access", "codesHidden": true})
	if onlySender(t, api).CodesHidden {
		t.Fatal("a phone that sends nothing speaks of codes")
	}
}

func TestADeviceThatNeverSentIsNotMissed(t *testing.T) {
	t.Parallel()
	h, api := newSenderHarness(t)
	h.report(t, api, map[string]any{"state": "no-access"})
	h.clock.advance(time.Hour)
	if err := h.service.tellAboutSilentSenders(t.Context()); err != nil {
		t.Fatal(err)
	}
	if listed := senders(t, api); len(listed) != 0 || len(h.Push.Sent()) != 0 {
		t.Fatalf("listed %+v, pushed %+v", listed, h.Push.Sent())
	}
	h.mirrorBatch(t, api, phone, h.batch(map[string]any{"state": "no-access"}, item(1, nil)))
	if got := onlySender(t, api); got.State != "no-access" || got.LastShownAt == nil {
		t.Fatalf("a device that did send is listed as %+v", got)
	}
}

func TestLeftOutNotificationsAreCountedOnce(t *testing.T) {
	t.Parallel()
	h, api := newSenderHarness(t)
	first := h.clock.now()
	for _, step := range []struct {
		queue   string
		leftOut int
		want    int64
	}{
		{queue, 40, 40},
		{queue, 40, 40},
		{queue, 42, 42},
		{strings.Replace(queue, "1", "2", 1), 5, 47},
		{queue, 42, 47},
	} {
		h.report(t, api, map[string]any{"queueId": step.queue, "leftOut": step.leftOut})
		if got := onlySender(t, api); got.LeftOut != step.want || !got.LeftOutSince.Equal(first) {
			t.Fatalf("after %+v listed %+v", step, got)
		}
		h.clock.advance(time.Minute)
	}
	if h.changes() != 3 {
		t.Fatalf("told the apps %d times, want 3", h.changes())
	}

	h.clock.advance(rememberLeftOutFor)
	if got := onlySender(t, api); got.LeftOut != 0 || got.LeftOutSince != nil {
		t.Fatalf("an old loss is still listed: %+v", got)
	}
	h.report(t, api, map[string]any{"leftOut": 43})
	if got := onlySender(t, api); got.LeftOut != 1 || !got.LeftOutSince.Equal(h.clock.now()) {
		t.Fatalf("listed %+v", got)
	}
}

func TestTheOwnerIsToldOnceThatADeviceStoppedSending(t *testing.T) {
	t.Parallel()
	h, api := newSenderHarness(t)
	check := func(advance time.Duration, want int) {
		t.Helper()
		h.clock.advance(advance)
		if err := h.service.tellAboutSilentSenders(t.Context()); err != nil {
			t.Fatal(err)
		}
		if got := len(h.Push.Sent()); got != want {
			t.Fatalf("pushed %d, want %d: %+v", got, want, h.Push.Sent())
		}
	}
	h.report(t, api, nil)
	h.report(t, api, map[string]any{"state": "no-access"})
	check(tellAfter-time.Second, 0)
	h.report(t, api, map[string]any{"state": "ok"})
	check(time.Hour, 0)

	h.report(t, api, map[string]any{"state": "no-access"})
	check(tellAfter, 1)
	check(48*time.Hour, 1)
	h.service = h.newService()
	check(time.Hour, 1)
	message := h.Push.Sent()[0]
	if message.Title.String() != "phone" || !strings.Contains(message.Body.String(), "access is off") || message.Urgent || message.Data["deviceId"] != phone.DeviceID {
		t.Fatalf("pushed %+v", message)
	}

	h.report(t, api, map[string]any{"state": "ok"})
	h.report(t, api, map[string]any{"state": "no-access"})
	check(tellAfter, 2)
}

func TestNobodyIsToldWhenAlertsAreOff(t *testing.T) {
	t.Parallel()
	for name, mute := range map[string]func(h *harness){
		"for all devices": func(h *harness) { h.Settings.Values.AlertsEnabled = false },
		"for this device": func(h *harness) { h.Devices.Items[0].AlertsEnabled = false },
		"device removed":  func(h *harness) { h.Devices.Items = nil },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			h, api := newSenderHarness(t)
			mute(h)
			h.report(t, api, nil)
			h.report(t, api, map[string]any{"state": "no-access"})
			h.clock.advance(time.Hour)
			if err := h.service.tellAboutSilentSenders(t.Context()); err != nil || len(h.Push.Sent()) != 0 {
				t.Fatalf("pushed %+v, %v", h.Push.Sent(), err)
			}
		})
	}
}

func TestAComputerThatWasSwitchedOffIsNotMissed(t *testing.T) {
	t.Parallel()
	h := newComputerHarness(t)
	h.Devices.Items = []core.Device{{ID: laptop.DeviceID, Name: laptop.DeviceName, AlertsEnabled: true, Online: true}}
	api := h.serve(t, laptop)
	if _, err := h.sendBatch(t, laptop.DeviceID, h.computerBatch(1)); err != nil {
		t.Fatal(err)
	}
	pushed := len(h.Push.Sent())
	failed := h.computerBatch()
	failed.MirrorReport = nodelink.MirrorReport{State: "reader-failed", LeftOut: 3}
	if _, err := h.sendBatch(t, laptop.DeviceID, failed); err != nil {
		t.Fatal(err)
	}
	h.clock.advance(time.Hour)
	if err := h.service.tellAboutSilentSenders(t.Context()); err != nil {
		t.Fatal(err)
	}
	if got := onlySender(t, api); got.State != "off" || got.LeftOut != 3 || len(h.Push.Sent()) != pushed {
		t.Fatalf("listed %+v, pushed %+v", got, h.Push.Sent())
	}

	h.Nodes.Capable = map[nodelink.Capability][]string{nodelink.CapabilityNotifications: {laptop.DeviceID}}
	if err := h.service.tellAboutSilentSenders(t.Context()); err != nil {
		t.Fatal(err)
	}
	if got := onlySender(t, api); got.State != "reader-failed" || len(h.Push.Sent()) != pushed+1 {
		t.Fatalf("listed %+v, pushed %+v", got, h.Push.Sent())
	}
}
