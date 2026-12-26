package nodes

import (
	"net/http"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/diskspace"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const gigabyte = 1_000_000_000

func (n *testNode) hasFree(free, total int64) error {
	return n.peer.Call(n.h.t.Context(), nodelink.MethodDisk, nodelink.Disk{FreeBytes: free * gigabyte, TotalBytes: total * gigabyte}, nil)
}

func TestAComputerWhoseDiskIsNearlyFullIsFound(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	online := core.Device{ID: laptop.DeviceID, Name: laptop.DeviceName, OwnName: "Laptop", Online: true}
	h.fixture.Devices.Items = []core.Device{online}
	early := h.dial(laptop)
	if err := early.hasFree(1, 500); !nodelink.HasCode(err, nodelink.CodeInvalid) {
		t.Fatalf("before the hello the hub answers %v", err)
	}
	node := h.link(laptop)
	if found := h.lookedFor(diskKind); len(found) != 0 {
		t.Fatalf("before a word about the disk there is %+v", found)
	}

	for _, test := range []struct {
		free         int64
		level, keeps int32
		title        string
	}{
		{300, 0, 0, "Only 300 GB free on Laptop"},
		{12, diskspace.Low, diskspace.Low, "Only 12 GB free on Laptop"},
		{1, diskspace.AlmostOut, diskspace.AlmostOut, "Only 1.0 GB free on Laptop"},
	} {
		if err := node.hasFree(test.free, 500); err != nil {
			t.Fatal(err)
		}
		finding := h.lookedFor(diskKind)[laptop.DeviceID]
		if finding.Level != test.level || finding.Keeps != test.keeps || finding.Title != test.title || finding.Urgent {
			t.Fatalf("with %d GB it found %+v", test.free, finding)
		}
	}
	for _, wrong := range [][2]int64{{-1, 500}, {501, 500}, {0, 0}} {
		if err := node.hasFree(wrong[0], wrong[1]); !nodelink.HasCode(err, nodelink.CodeInvalid) {
			t.Errorf("%d GB of %d are answered with %v", wrong[0], wrong[1], err)
		}
	}

	node.unlink()
	h.eventually("the end of the link", func() bool { return len(h.registry.NodeIDs()) == 0 })
	if finding := h.lookedFor(diskKind)[laptop.DeviceID]; finding.Level != 0 || finding.Keeps != diskspace.AlmostOut {
		t.Fatalf("a computer that is on without a link gives %+v", finding)
	}
	online.Online = false
	h.fixture.Devices.Items = []core.Device{online}
	if found := h.lookedFor(diskKind); len(found) != 0 {
		t.Fatalf("a computer that is off gives %+v", found)
	}

	h.wantAnswer(phone, http.MethodDelete, laptop.DeviceID, http.StatusNoContent)
	if _, isKnown := h.service.disks.of(laptop.DeviceID); isKnown {
		t.Fatal("the disk of a removed computer is still known")
	}
}
