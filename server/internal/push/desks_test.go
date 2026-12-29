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
	wantRings(true, "somebody waits for it on any device", func(message *core.Message) { message.RingsAnyway = true })
	wantRings(true, "computers do not show it", func(message *core.Message) { message.OnComputers = false })
	announced := func(isUrgent bool, category core.Category) func(*core.Message) {
		return func(message *core.Message) {
			message.OnComputers, message.OnlyPushed, message.Urgent, message.Category = false, true, isUrgent, category
		}
	}
	wantRings(false, "that computer shows an announcement that can wait", announced(false, core.CategoryAgents))
	wantRings(true, "it is for one phone alone", func(message *core.Message) { message.OnlyDeviceID = "phone" })
	wantRings(false, "it is for that computer alone", func(message *core.Message) { message.OnlyDeviceID = desk })
	wantRings(true, "an alert cannot wait", announced(true, core.CategoryDevices))
	wantRings(true, "it comes from that computer", func(message *core.Message) { message.ExcludeDeviceID = desk })
	wantRings(false, "that computer shows it itself", func(message *core.Message) {
		message.ExcludeDeviceID, message.AlreadyShownOn = desk, []string{desk}
	})
	wantRings(false, "that computer shows all of what is summed up", func(message *core.Message) {
		message.ExcludeDeviceID, message.AlreadyShownOn, message.OnComputers = desk, []string{desk}, false
	})
	running.push(t, core.Message{Title: wording.AsIs("The disk is full"), Category: core.CategoryProblems, OnlyPushed: true})
	if problem, found := running.next(); !found || problem.Quiet {
		t.Errorf("a problem is not heard: %+v", problem)
	}
	if _, err := running.dependencies.Database.Exec(t.Context(), "ALTER TABLE push_announced RENAME TO push_announced_away"); err != nil {
		t.Fatal(err)
	}
	for _, one := range []core.Message{
		{Title: wording.AsIs("Dinner"), Category: core.CategoryBroadcast, OnlyPushed: true},
		{Title: wording.AsIs("make is done"), Category: core.CategoryCommands, OnlyPushed: true},
	} {
		running.push(t, one)
		if sent, found := running.next(); !found || sent.Quiet {
			t.Errorf("no computer got the announcement, and the phones stay quiet: %+v", sent)
		}
	}
	wantRings(false, "that computer finds it in a list", nil)
	settings.Values.QuietWhileInUse = false
	wantRings(true, "it is switched off", nil)
}
