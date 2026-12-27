package nodes

import (
	"net/http"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestAComputerThatLeftIsNamedAndRemoved(t *testing.T) {
	t.Parallel()
	h := newTrustHarness(t)
	linked := h.link(laptop, everything...)
	h.wantChange(phone, http.MethodPut, laptop.DeviceID, "terminal", http.StatusNoContent)
	h.link(server, nodelink.CapabilityWake)
	h.wantAnswer(phone, http.MethodDelete, laptop.DeviceID, http.StatusConflict, "is connected")

	h.fixture.Devices.Items = slices.DeleteFunc(h.fixture.Devices.Items, func(device core.Device) bool { return device.ID == laptop.DeviceID })
	if h.node(laptop).LeftTailnet {
		t.Fatal("a computer that is connected left the tailnet")
	}
	linked.unlink()
	until.True(h.t, "the laptop is gone", func() bool { return h.node(laptop).LeftTailnet })
	if h.node(server).LeftTailnet {
		t.Fatal("a computer on the tailnet left it")
	}

	h.wantAnswer(runner, http.MethodDelete, laptop.DeviceID, http.StatusForbidden, "no login")
	h.wantAnswer(server, http.MethodDelete, laptop.DeviceID, http.StatusNoContent)
	if listed := h.list(); len(listed) != 1 || listed[0].ID != server.DeviceID {
		t.Fatalf("the list has %+v", listed)
	}
	h.wantAnswer(phone, http.MethodDelete, laptop.DeviceID, http.StatusNotFound)
	h.wantChange(phone, http.MethodPut, laptop.DeviceID, "terminal", http.StatusNotFound)

	h.link(laptop, everything...)
	h.wantUsed(laptop, "battery", "files", "wake")
	removed := coretest.AuditEntry{Action: removeAction, Target: laptop.DeviceID, Outcome: core.Succeeded}
	if entries := h.fixture.Audit.Entries(); !slices.Contains(entries, removed) {
		t.Fatalf("audit = %+v", entries)
	}
}

func TestNobodyLeftWhileTheTailnetIsNotKnown(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.link(laptop, everything...).unlink()
	until.True(h.t, "the laptop is off", func() bool { return !h.node(laptop).Connected })
	if h.node(laptop).LeftTailnet {
		t.Fatal("a hub without devices says that a computer left")
	}
}

func TestARemovedNodeStillMayNotAllow(t *testing.T) {
	t.Parallel()
	h := newTrustHarness(t)
	h.link(laptop, everything...)
	h.link(phone, nodelink.CapabilityBattery).unlink()
	until.True(h.t, "the phone is off", func() bool {
		status, _ := h.ask(phone, http.MethodDelete, phone.DeviceID)
		return status == http.StatusNoContent
	})
	h.wantChange(phone, http.MethodPut, laptop.DeviceID, "terminal", http.StatusForbidden, "is a computer of this hub itself")
}

func TestARemovedNameKeepsItsFirstOwner(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.trust("terminal:" + laptop.DeviceName)
	h.link(laptop, everything...).unlink()
	until.True(h.t, "the laptop is off", func() bool {
		status, _ := h.ask(phone, http.MethodDelete, laptop.DeviceID)
		return status == http.StatusNoContent
	})
	namesake := identity.Caller{Login: laptop.Login, DeviceID: "nOTHER9CNTRL", DeviceName: laptop.DeviceName}
	h.link(namesake, everything...)
	h.wantUsed(namesake, "battery", "files", "wake")
}
