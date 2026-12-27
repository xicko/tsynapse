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

func TestAFullDiskIsUrgentAndSaysHowMuchIsLeft(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.setFree(1_200_000_000)
	finding := h.looked(diskKind)
	if finding.Level != diskspace.AlmostOut || !finding.Urgent || finding.Title.String() != "Only 1.2 GB free on the hub" {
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
