package push

import (
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/until"
	"github.com/xicko/tsynapse/server/internal/wording"
)

func TestAMessageRingsOnlyOnThePhoneInUse(t *testing.T) {
	t.Parallel()
	const both = "hand and pocket"
	inHand := func(devices *coretest.Devices) { devices.UsePhones("n1") }
	for name, one := range map[string]struct {
		use     func(*coretest.Devices)
		change  func(*core.Message)
		isOff   bool
		ringing string
	}{
		"one is in use":                  {use: inHand, ringing: "hand"},
		"nobody chose it":                {use: inHand, isOff: true, ringing: both},
		"none is in use":                 {use: func(*coretest.Devices) {}, ringing: both},
		"both are in use":                {use: func(devices *coretest.Devices) { devices.UsePhones("n1", "n2") }, ringing: both},
		"a computer is in use":           {use: func(devices *coretest.Devices) { devices.Use("n3") }, ringing: both},
		"it is urgent":                   {use: inHand, change: func(message *core.Message) { message.Urgent = true }, ringing: both},
		"the phone in use has its own":   {use: inHand, change: func(message *core.Message) { message.AlreadyShownOn = []string{"n1"} }, ringing: ""},
		"the phone in use never gets it": {use: inHand, change: func(message *core.Message) { message.ExcludeDeviceID = "n1" }, ringing: "pocket"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			running := newHarness(t)
			devices := &coretest.Devices{}
			one.use(devices)
			running.dependencies.Devices = devices
			running.dependencies.Settings = &coretest.Settings{Values: core.SettingsValues{RingsOnPhoneInUse: !one.isOff}}
			running.registerDrawing(t, map[string]string{"n1": "hand", "n2": "pocket"})
			running.start(t)
			message := core.Message{Title: wording.AsIs("Hello"), Key: "hello"}
			if one.change != nil {
				one.change(&message)
			}
			expected := 2 - len(message.AlreadyShownOn)
			if message.ExcludeDeviceID != "" {
				expected--
			}
			running.push(t, message)
			until.True(t, "every phone", func() bool { return len(running.shown()) == expected })
			running.finish(t)
			rings := map[string]bool{}
			for _, sent := range running.shown() {
				rings[sent.Token] = sent.Data[channelKey] != channelQuiet
			}
			for _, phone := range []string{"hand", "pocket"} {
				wanted := one.ringing == both || one.ringing == phone
				if rings[phone] != wanted {
					t.Errorf("%s rings = %v, want %v", phone, rings[phone], wanted)
				}
			}
		})
	}
}
