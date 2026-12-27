package nodes

import (
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/core"
)

func (h *harness) findings(kind string) []core.Finding {
	h.t.Helper()
	checks := h.service.Checks()
	index := slices.IndexFunc(checks, func(check core.Check) bool { return check.Kind == kind })
	findings, err := checks[index].Look(h.t.Context())
	if err != nil {
		h.t.Fatal(err)
	}
	return findings
}

func (h *harness) looked() map[string]core.Finding {
	h.t.Helper()
	found := map[string]core.Finding{}
	for _, finding := range h.findings(unlinkedKind) {
		found[finding.DeviceID] = finding
	}
	return found
}

func TestAComputerThatIsOnWithoutItsNodeIsFound(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	now := time.Now()
	h.fixture.Dependencies.Now = func() time.Time { return now }
	h.restart()
	h.fixture.Devices.Items = []core.Device{{ID: laptop.DeviceID, Name: laptop.DeviceName, Online: true}}
	node := h.link(laptop)
	if finding := h.looked()[laptop.DeviceID]; finding.Level != 0 || finding.Keeps != 0 {
		t.Fatalf("a linked computer gives %+v", finding)
	}

	node.unlink()
	until.True(h.t, "the end of the link", func() bool { return len(h.registry.NodeIDs()) == 0 })
	if finding := h.looked()[laptop.DeviceID]; finding.Level != 0 || finding.Keeps != 1 {
		t.Fatalf("just after the end it gives %+v", finding)
	}
	now = now.Add(unlinkedAfter)
	if finding := h.looked()[laptop.DeviceID]; finding.Level != 1 || finding.Title.String() != "laptop is on, but tsynapse does not run there" {
		t.Fatalf("after a while it gives %+v", finding)
	}
}

func TestAComputerThatIsOffIsNoProblem(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	now := time.Now()
	h.fixture.Dependencies.Now = func() time.Time { return now }
	h.restart()
	h.fixture.Devices.Items = []core.Device{{ID: laptop.DeviceID, Name: laptop.DeviceName}}
	h.link(laptop).unlink()
	until.True(h.t, "the end of the link", func() bool { return len(h.registry.NodeIDs()) == 0 })
	h.looked()
	now = now.Add(48 * time.Hour)
	if found := h.looked(); len(found) != 0 {
		t.Fatalf("found %v", found)
	}
}
