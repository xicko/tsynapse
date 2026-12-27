package push

import (
	"net/http"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/until"
	"github.com/xicko/tsynapse/server/internal/wording"
)

func speaksMongolian(deviceIDs ...string) *coretest.Devices {
	devices := &coretest.Devices{}
	for _, deviceID := range deviceIDs {
		devices.Items = append(devices.Items, core.Device{ID: deviceID, Language: wording.Mongolian})
	}
	return devices
}

func TestEveryDeviceGetsAMessageInItsLanguage(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.useNtfy()
	running.UseDevices(speaksMongolian("n1"))
	running.register(t, map[string]string{"n1": "phone", "n2": "tablet"})
	running.start(t)
	running.push(t, core.Message{Title: wording.AsIs("The hub is back"), Body: wording.Say("New file from %s", "laptop"), Key: "file:1"})
	until.True(t, "the message on every device", func() bool { return len(running.fcm.sent()) == 2 && len(running.ntfy.sent()) == 1 })
	running.finish(t)
	said := map[string]fcmNotification{}
	for _, sent := range running.fcm.sent() {
		said[sent.Token] = *sent.Notification
	}
	for token, want := range map[string]string{"phone": "laptop төхөөрөмжөөс шинэ файл", "tablet": "New file from laptop"} {
		if got := said[token]; got.Body != want || got.Title != "The hub is back" {
			t.Errorf("the %s shows %+v, want %q", token, got, want)
		}
	}
	if sent := running.ntfy.sent()[0]; sent.Message != "New file from laptop" {
		t.Errorf("ntfy shows %q", sent.Message)
	}
}

func TestAMessageThatWaitedOverARestartKeepsItsLanguages(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.UseDevices(speaksMongolian("n1"))
	running.register(t, map[string]string{"n1": "phone"})
	running.keep(t.Context(), []leftMessage{{message: message{id: "0190a000-0000-7000-8000-000000000001", Message: core.Message{
		Title: wording.Say("The hub is back"), Key: "hub", ExpiresAt: running.dependencies.Now().Add(usefulFor),
	}}, reason: errStopped}})
	var before struct{ Title string }
	if err := running.dependencies.Database.QueryRow(t.Context(), "SELECT content FROM push_kept").Scan(&before); err != nil || before.Title != "The hub is back" {
		t.Errorf("the version before reads %q, %v", before.Title, err)
	}
	running.start(t)
	until.True(t, "the kept message", func() bool { return len(running.fcm.sent()) == 1 })
	running.finish(t)
	if got := running.fcm.sent()[0].Notification.Title; got != "Хаб эргэн ажиллаж байна" {
		t.Errorf("the phone shows %q", got)
	}
}

func TestAComputerFindsAnnouncementsInItsLanguage(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.UseDevices(speaksMongolian("n9"))
	english := coretest.Serve(t, running.Service, coretest.Caller)
	mongolian := coretest.Serve(t, running.Service, identity.Caller{DeviceID: "n9", DeviceName: "printer.example.ts.net"})
	running.mustSend(t, core.Message{Title: wording.AsIs("laptop"), Body: wording.Say("Now offline"), Key: "device:n1", OnlyPushed: true})
	wantAnnounced(t, english, "Now offline")
	wantAnnounced(t, mongolian, "Холболтгүй боллоо")

	if _, err := running.dependencies.Database.Exec(t.Context(), "UPDATE push_announced SET texts = '{}'"); err != nil {
		t.Fatal(err)
	}
	wantAnnounced(t, mongolian, "Now offline")
}

func TestATestMessageIsInTheLanguageOfTheDevice(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.UseDevices(speaksMongolian(coretest.Caller.DeviceID))
	running.register(t, map[string]string{coretest.Caller.DeviceID: "phone"})
	running.start(t)
	until.True(t, "the start", func() bool { return running.Service.fcm.Load() != nil })
	response := coretest.Serve(t, running.Service, coretest.Caller).Post("/devices/" + coretest.Caller.DeviceID + "/push-tests")
	coretest.WantStatus(t, response.Code, http.StatusNoContent)
	if got := running.fcm.sent()[0].Notification.Title; got != "Туршилтын мессеж" {
		t.Errorf("the phone shows %q", got)
	}
}
