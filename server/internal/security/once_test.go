package security

import (
	"net/http"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type sight map[string]bool

func (s sight) Sees(nodeID string) (sees, isKnown bool) {
	sees, isKnown = s[nodeID]
	return sees, isKnown
}

func TestWhoeverSeesAScreenIsNotedOnce(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	bench.Devices.Items = []core.Device{{ID: "n2", Name: "attic"}, {ID: "n3", Name: "laptop"}}
	began := core.SecurityEvent{Kind: core.ScreenWatched, DeviceID: "n2", OtherDeviceID: "n3", Service: string(nodelink.WayVNC), At: bench.now}
	for range 2 {
		if !bench.service.NoteOnce(t.Context(), began) {
			t.Fatal("it was not stored")
		}
	}
	items := bench.wantListed("Screen of attic")
	if items[0].Count != 1 || items[0].Detail != "Over VNC from laptop." {
		t.Errorf("the row is %+v", items[0])
	}
	bench.wantTold("Screen of attic")
	if sent := bench.Push.Sent(); sent[0].ExcludeDeviceID != "n3" {
		t.Errorf("the device that looks was told, too: %+v", sent[0])
	}

	bench.now = bench.now.Add(time.Hour)
	again := began
	again.At, again.Quiet = bench.now, true
	bench.service.NoteOnce(t.Context(), again)
	if items := bench.wantListed("Screen of attic"); items[0].Count != 2 {
		t.Errorf("the row is %+v", items[0])
	}
	bench.wantTold()

	stranger := core.SecurityEvent{Kind: core.ScreenWatched, DeviceID: "n2", Service: string(nodelink.WayScreenSharing), Address: "203.0.113.9", At: bench.now}
	bench.service.NoteOnce(t.Context(), stranger)
	if items := bench.page("").Items; items[0].Detail != "Over screen sharing from 203.0.113.9, which is none of your devices. If that was not you, end that session and change the password or the keys there." {
		t.Errorf("the row is %+v", items[0])
	}
}

func TestTheOwnerSeesWhichComputerCannotTellAboutItsScreen(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	bench.service.UseScreenSight(sight{"n2": true})
	bench.service.see("n2", nodelink.LoginSight{Logins: true})
	bench.service.see("n3", nodelink.LoginSight{})
	response := bench.api.Get("/security-watchers")
	coretest.WantStatus(t, response.Code, http.StatusOK)
	watchers := coretest.Decode[SecurityWatcherList](t, response.Body.Bytes()).Items
	if len(watchers) != 2 || !watchers[0].Screens || watchers[1].Screens {
		t.Errorf("the computers are %+v", watchers)
	}
}
