package push

import (
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/wording"
)

func TestPhonesStayQuietWhileAComputerShowsTheMessage(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	desk, devices := coretest.Caller.DeviceID, &coretest.Devices{}
	running.dependencies.Devices = devices
	settings := &coretest.Settings{Values: core.SettingsValues{QuietWhileInUse: true}}
	running.dependencies.Settings = settings
	wantRings := func(rings bool, why string, change func(*core.Message)) {
		t.Helper()
		message := core.Message{Title: wording.AsIs("Hello"), Urgent: true, OnComputers: true, ExcludeDeviceID: "phone"}
		if change != nil {
			change(&message)
		}
		running.push(t, message)
		if sent, found := running.next(); !found || sent.Urgent != rings || sent.Quiet == rings {
			t.Errorf("%s: sent %+v", why, sent)
		}
	}

	wantRings(true, "nobody is there", nil)
	devices.Use(desk)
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
}
