package screens

import (
	"testing"

	"github.com/coder/websocket"

	"github.com/xicko/tsynapse/server/internal/core"
)

func TestADeviceThatJoinsAScreenOfAnotherOneIsNoted(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	from := func(deviceID string) core.SecurityEvent {
		return core.SecurityEvent{Kind: core.PhoneControlled, DeviceID: phoneID, OtherDeviceID: deviceID}
	}
	touch := func(opened Screen, phone *shownPhone, with string) {
		rig.join(opened.ID).send(websocket.MessageBinary, with)
		for string(phone.hears().Control) != with {
			continue
		}
	}
	rig.device = "laptop"
	opened, phone := rig.open()
	touch(opened, phone, "one")
	rig.fixture.Security.WantNoted(t, from("laptop"))
	if hands, _ := rig.fixture.Devices.Hands(phoneID); hands != 1 {
		t.Errorf("%d control the phone while its screen is open", hands)
	}

	rig.device = "stolen-phone"
	touch(opened, phone, "two")
	rig.fixture.Security.WantNoted(t, from("stolen-phone"))
	rig.wantAudit("adb.screen phone succeeded", "adb.screen.join phone succeeded")
}
