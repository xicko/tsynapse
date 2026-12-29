package nodes

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/diskspace"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/nodes/store"
)

const gigabyte = 1_000_000_000

func diskWith(free int64, fullIn time.Duration) nodelink.Disk {
	return nodelink.Disk{Role: nodelink.DiskHome, FreeBytes: free * gigabyte, TotalBytes: 932 * gigabyte, FullInSeconds: int64(fullIn / time.Second)}
}

func driveOfWindows(free int64, fullIn time.Duration) nodelink.Disk {
	drive := diskWith(free, fullIn)
	drive.Name, drive.Role = "C:", nodelink.DiskHost
	return drive
}

func (n *testNode) has(disks ...nodelink.Disk) {
	n.h.t.Helper()
	if err := n.tells(disks...); err != nil {
		n.h.t.Fatal(err)
	}
}

func (n *testNode) tells(disks ...nodelink.Disk) error {
	return n.peer.Call(n.h.t.Context(), nodelink.MethodDisks, nodelink.Disks{Disks: disks}, nil)
}

func (h *harness) disksOf(deviceID string) map[string]core.Finding {
	h.t.Helper()
	found := map[string]core.Finding{}
	for _, finding := range h.findings(diskKind) {
		found[strings.TrimPrefix(finding.Subject, deviceID)] = finding
	}
	return found
}

func TestAComputerWhoseDiskIsNearlyFullIsFound(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	now := time.Now()
	h.fixture.Dependencies.Now = func() time.Time { return now }
	h.restart()
	online := core.Device{ID: laptop.DeviceID, Name: laptop.DeviceName, OwnName: "Laptop", Online: true}
	h.fixture.Devices.Items = []core.Device{online}
	if err := h.dial(laptop).tells(diskWith(1, 0)); !nodelink.HasCode(err, nodelink.CodeInvalid) {
		t.Fatalf("before the hello the hub answers %v", err)
	}
	node := h.link(laptop)
	if found := h.disksOf(laptop.DeviceID); len(found) != 0 {
		t.Fatalf("before a word about the disk there is %+v", found)
	}

	node.has(diskWith(613, 0), driveOfWindows(120, 21*time.Hour))
	found := h.disksOf(laptop.DeviceID)
	if home := found[""]; len(found) != 2 || home.Level != 0 || home.DeviceID != laptop.DeviceID {
		t.Fatalf("it found %+v", found)
	}
	drive := found["C:"]
	if drive.Level != diskspace.Low || drive.Title.String() != "C: of Laptop fills up in about 21 hours" || drive.DeviceID != laptop.DeviceID ||
		!strings.HasPrefix(drive.Detail.String(), "It loses about 5.7 GB an hour, and 120 GB are left. It holds the disk file of Linux.") {
		t.Fatalf("a drive that fills up gives %+v", drive)
	}
	node.has(diskWith(12, 0), driveOfWindows(1, 0))
	found = h.disksOf(laptop.DeviceID)
	if found[""].Level != diskspace.Low || found[""].Title.String() != "Only 12 GB free on Laptop" || found["C:"].Level != diskspace.AlmostOut || found["C:"].Title.String() != "Only 1.0 GB free on C: of Laptop" {
		t.Fatalf("two disks that are low give %+v", found)
	}

	grown := diskWith(12, 0)
	grown.HasGrown = true
	node.has(grown, driveOfWindows(1, 0))
	if action := h.disksOf(laptop.DeviceID)[""].Action.String(); action != "Open its page to see which folder grew." {
		t.Errorf("with a folder that grew the message says %q", action)
	}

	listed := h.node(laptop)
	want := []NodeDisk{{FreeBytes: 12 * gigabyte, TotalBytes: 932 * gigabyte, HasGrown: true}, {Name: "C:", HoldsLinux: true, FreeBytes: gigabyte, TotalBytes: 932 * gigabyte}}
	if !slices.Equal(listed.Disks, want) || listed.DisksAt == nil || !listed.DisksAt.Equal(now.Truncate(time.Microsecond)) {
		t.Fatalf("the list shows %+v from %v", listed.Disks, listed.DisksAt)
	}

	node.unlink()
	until.True(h.t, "the end of the link", func() bool { return len(h.registry.NodeIDs()) == 0 })
	online.Online = false
	h.fixture.Devices.Items = []core.Device{online}
	h.restart()
	if found = h.disksOf(laptop.DeviceID); len(found) != 2 || found["C:"].Level != 0 || found["C:"].Keeps != diskspace.AlmostOut {
		t.Fatalf("a computer that its full disk stopped gives %+v", found)
	}
	now = now.Add(remembersDisksFor)
	if found = h.disksOf(laptop.DeviceID); len(found) != 0 {
		t.Fatalf("a computer that is off for days gives %+v", found)
	}
}

func TestOnlyRoomThatCanBeIsTaken(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	node := h.link(laptop)
	negative, tooMuch, longName := diskWith(-1, 0), diskWith(933, 0), diskWith(1, 0)
	longName.Name = "C: of somebody else"
	for name, disks := range map[string][]nodelink.Disk{
		"less than nothing":      {negative},
		"more than there is":     {tooMuch},
		"a name with words":      {longName},
		"the same one twice":     {diskWith(1, 0), diskWith(2, 0)},
		"a time that is too far": {diskWith(1, 90*24*time.Hour)},
	} {
		if err := node.tells(disks...); !nodelink.HasCode(err, nodelink.CodeInvalid) {
			t.Errorf("%s is answered with %v", name, err)
		}
	}
}

func TestTheHubWarnsAboutItsOwnDiskOnlyOnce(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.fixture.Devices.Items = []core.Device{{ID: laptop.DeviceID, Name: laptop.DeviceName, Online: true}}
	h.link(laptop)
	own, below := diskWith(1, 0), driveOfWindows(1, 0)
	content, err := json.Marshal([]keptDisk{{Disk: own, OfHub: true}, {Disk: below}})
	if err != nil {
		t.Fatal(err)
	}
	err = h.service.queries.StoreDisks(t.Context(), store.StoreDisksParams{ID: laptop.DeviceID, Disks: content, DisksAt: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	if found := h.disksOf(laptop.DeviceID); len(found) != 1 || found["C:"].Level != diskspace.AlmostOut {
		t.Fatalf("it found %+v", found)
	}
	if listed := h.node(laptop).Disks; len(listed) != 2 {
		t.Fatalf("the list shows %+v", listed)
	}
}
