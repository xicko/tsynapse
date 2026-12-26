package terminals

import (
	"testing"

	"github.com/coder/websocket"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
)

func TestADeviceThatJoinsATerminalOfAnotherOneIsNoted(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	from := func(deviceID string) core.SecurityEvent {
		return core.SecurityEvent{Kind: core.TerminalOpened, DeviceID: nodeID, OtherDeviceID: deviceID}
	}
	rig.device = "laptop"
	opened, shell := rig.open()
	rig.join(opened.ID).send(websocket.MessageBinary, "one")
	if got := shell.input(t); string(got.Data) != "one" {
		t.Fatalf("the shell received %+v", got)
	}
	rig.fixture.Security.WantNoted(t, from("laptop"))

	rig.device = "stolen-phone"
	rig.join(opened.ID).send(websocket.MessageBinary, "two")
	if got := shell.input(t); string(got.Data) != "two" {
		t.Fatalf("the shell received %+v", got)
	}
	rig.fixture.Security.WantNoted(t, from("stolen-phone"))
	rig.wantAudit(audited(openAction, core.Succeeded), coretest.AuditEntry{Action: "terminal.join", Target: nodeID, Outcome: core.Succeeded})
}
