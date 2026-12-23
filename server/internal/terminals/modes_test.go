package terminals

import (
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/scrollback"
)

func TestTheModesAreKnownLongAfterTheyWereSet(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	opened, shell := rig.open()
	first, _ := rig.joinWithWindow(opened.ID, largestWindow)
	shell.mustPrint(t, "\x1b[?1049h\x1b[?2004h")
	drawn := strings.Repeat("\x1b[1;1Hx", nodelink.TerminalFrameSize/7)
	for range 5 * scrollback.Size / len(drawn) {
		shell.mustPrint(t, drawn)
		before := first.shown.Len()
		first.waitForBytes(before + len(drawn))
		first.acknowledge(first.shown.Len() - before)
	}
	first.drop()
	rig.waitUntilAlone(opened.ID)
	for range 2 {
		second, told := rig.joinWithWindow(opened.ID, largestWindow)
		if want := "\x1b[?1049h\x1b[?2004h"; told.Complete || told.Modes != want {
			t.Fatalf("the hub told of %+v, want the modes %q", told, want)
		}
		second.drop()
		rig.waitUntilAlone(opened.ID)
	}
}
