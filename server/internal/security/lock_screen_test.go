package security

import (
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/security/store"
)

func TestEverySecurityMessageFitsALockScreen(t *testing.T) {
	t.Parallel()
	const computer = "studio-mac"
	for _, known := range kinds {
		event := store.SecurityEvent{Kind: string(known.id), DeviceID: "n2", DeviceName: computer, Service: string(nodelink.LoginSSH), Count: harmlessFailures + 1}
		laptop, stranger, further := event, event, event
		laptop.OtherDeviceID, laptop.OtherName = "n1", "my-old-laptop"
		stranger.Address = "203.0.113.207"
		further.Address = furtherAddresses
		for _, one := range []store.SecurityEvent{event, laptop, stranger, further} {
			title, body := say(one)
			coretest.WantOnALockScreen(t, known.label, title, body)
		}
		if known.sayAll != nil {
			title, body := known.sayAll([]store.SecurityEvent{laptop, stranger, further})
			coretest.WantOnALockScreen(t, known.label, title, body)
		}
		for _, change := range []core.SecurityKind{core.KindTurnedOff, core.KindMuted} {
			title, body := say(store.SecurityEvent{Kind: string(change), TurnedOff: string(known.id), DeviceName: computer})
			coretest.WantOnALockScreen(t, known.label, title, body)
		}
	}
}
