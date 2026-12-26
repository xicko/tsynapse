package push

import (
	"net/http"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
)

func TestPhonesStayQuietWhileAComputerShowsTheMessage(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	now := time.Now()
	running.dependencies.Now = func() time.Time { return now }
	settings := &coretest.Settings{Values: core.SettingsValues{QuietWhileInUse: true}}
	running.dependencies.Settings = settings
	api := coretest.Serve(t, running.Service, coretest.Caller)
	desk := coretest.Caller.DeviceID
	say := func(inUse bool) {
		t.Helper()
		coretest.WantStatus(t, api.Put("/devices/"+desk+"/activity", map[string]any{"inUse": inUse}).Code, http.StatusNoContent)
	}
	wantRings := func(rings bool, why string, change func(*core.Message)) {
		t.Helper()
		message := core.Message{Title: "Hello", Urgent: true, OnComputers: true, ExcludeDeviceID: "phone"}
		if change != nil {
			change(&message)
		}
		running.push(t, message)
		if sent, found := running.next(); !found || sent.Urgent != rings || sent.Quiet == rings {
			t.Errorf("%s: sent %+v", why, sent)
		}
	}
	coretest.WantStatus(t, api.Put("/devices/phone/activity", map[string]any{"inUse": true}).Code, http.StatusForbidden)

	wantRings(true, "nobody is there", nil)
	say(true)
	wantRings(false, "somebody is there", nil)
	wantRings(true, "computers do not show it", func(message *core.Message) { message.OnComputers = false })
	wantRings(true, "it comes from that computer", func(message *core.Message) { message.ExcludeDeviceID = desk })
	wantRings(false, "that computer shows it itself", func(message *core.Message) {
		message.ExcludeDeviceID, message.AlreadyShownOn = desk, []string{desk}
	})
	wantRings(false, "that computer shows all of what is summed up", func(message *core.Message) {
		message.ExcludeDeviceID, message.AlreadyShownOn, message.OnComputers = desk, []string{desk}, false
	})
	settings.Values.QuietWhileInUse = false
	wantRings(true, "it is switched off", nil)
	settings.Values.QuietWhileInUse = true

	now = now.Add(inUseFor - time.Second)
	wantRings(false, "it was said a moment ago", nil)
	now = now.Add(time.Second)
	wantRings(true, "the computer went silent", nil)
	say(true)
	say(false)
	wantRings(true, "the owner went away", nil)
}
