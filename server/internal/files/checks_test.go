package files

import (
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/diskspace"
)

func (h *harness) looked(kind string) core.Finding {
	h.t.Helper()
	for _, check := range h.service.Checks() {
		if check.Kind != kind {
			continue
		}
		findings, err := check.Look(h.t.Context())
		if err != nil || len(findings) != 1 {
			h.t.Fatalf("found %v, %v", findings, err)
		}
		return findings[0]
	}
	h.t.Fatalf("nobody looks for %s", kind)
	return core.Finding{}
}

func TestWhenADiskIsLow(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		total, free  int64
		level, keeps int32
	}{
		"a large disk with room":     {1000, 25, 0, 0},
		"a large disk near the end":  {1000, 23, 0, 1},
		"a large disk that is low":   {1000, 19, 1, 1},
		"a small server with room":   {40, 7, 0, 0},
		"a small server that is low": {40, 4, 1, 1},
		"almost nothing left":        {40, 1, 2, 2},
		"a little was deleted":       {40, 2, 1, 2},
		"a tiny disk":                {8, 3, 0, 0},
	} {
		level, keeps := diskLevels(diskspace.Space{Total: test.total * gibibyte, Free: test.free * gibibyte})
		if level != test.level || keeps != test.keeps {
			t.Errorf("%s gives level %d and keeps %d, want %d and %d", name, level, keeps, test.level, test.keeps)
		}
	}
}

func TestAFullDiskIsUrgentAndSaysHowMuchIsLeft(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.setFree(1.2 * gigabyte)
	finding := h.looked(diskKind)
	if finding.Level != outOfDiskSoon || !finding.Urgent || finding.Title != "Only 1.2 GB free on the hub" {
		t.Fatalf("found %+v", finding)
	}
}

func TestAMissingFolderIsFound(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.sweep()
	if finding := h.looked(folderKind); finding.Level != 0 {
		t.Fatalf("with the folder there it found %+v", finding)
	}
	comeBack := h.takeDiskAway()
	if finding := h.looked(folderKind); finding.Level != 1 {
		t.Fatalf("without the folder it found %+v", finding)
	}
	comeBack()
	if finding := h.looked(folderKind); finding.Level != 0 {
		t.Fatalf("with the folder back it found %+v", finding)
	}
}
