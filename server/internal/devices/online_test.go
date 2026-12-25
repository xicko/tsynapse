package devices

import (
	"net/http"
	"testing"
)

func TestAConnectedNodeCountsAsOnline(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone(), server())
	bench.Nodes.Linked = []string{serverID}
	for range 4 {
		bench.sync(phone(), offline(server()))
	}
	device := bench.device(serverID)
	if !device.Online || device.LostLine || device.LastSeenAt == nil || device.Connection == nil {
		t.Fatalf("a computer with a connected node = %+v", device)
	}
	if found, err := bench.service.Find(t.Context(), serverID); err != nil || !found.Online {
		t.Fatalf("the other modules see %+v, %v", found, err)
	}
	bench.wantAlerts()
	bench.wantEvents()

	bench.clock.advance(lostLineAfter)
	bench.sync(phone(), offline(server()))
	bench.wantEvents(updated(serverID))
	if device := bench.device(serverID); !device.Online || !device.LostLine {
		t.Fatalf("a computer that Tailscale has not seen for minutes = %+v", device)
	}
	bench.sync(phone(), offline(server()))
	bench.wantEvents()

	bench.sync(phone(), server())
	bench.wantEvents(updated(serverID))
	if device := bench.device(serverID); !device.Online || device.LostLine {
		t.Fatalf("a computer that Tailscale sees again = %+v", device)
	}
	bench.sync(phone(), server())
	bench.wantAlerts()
}

func TestWithoutItsNodeTailscaleDecides(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone(), server())
	bench.Nodes.Linked = []string{serverID}
	bench.sync(phone(), offline(server()))
	bench.clock.advance(lostLineAfter)
	bench.sync(phone(), offline(server()))
	bench.Nodes.Linked = nil
	bench.sync(phone(), offline(server()))
	if device := bench.device(serverID); device.Online || device.LostLine {
		t.Fatalf("a computer that nobody sees = %+v", device)
	}
	bench.wantAlerts()
	bench.sync(phone(), offline(server()))
	bench.wantAlerts("server: Now offline")
}

func TestAComputerThatSaidItLeavesIsOffAlsoWhileItsNodeLooksConnected(t *testing.T) {
	t.Parallel()
	bench := newPowerBench(t)
	bench.change(http.StatusAccepted, "sleep")
	bench.wantState(powerLeaving)
	bench.sync(phone(), offline(server()))
	if bench.device(serverID).Online {
		t.Fatal("a computer that went to sleep still counts as online")
	}
	bench.link(false)
	bench.polls(surelyGone, powerCheckInterval)
	bench.wantState(powerGone)
	bench.seen(3, false)
	bench.wantAlerts()
}
