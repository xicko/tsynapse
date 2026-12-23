package terminals

import (
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestModesAreThoseThatAProgramSetLast(t *testing.T) {
	t.Parallel()
	const vim = "\x1b[?1049h\x1b[?1h\x1b=\x1b[?2004h\x1b[?1004h\x1b[?1002h\x1b[?1006h"
	for name, testCase := range map[string]struct{ output, want string }{
		"nothing":                  {"plain \x1b[1mtext\x1b[0m\r\n", ""},
		"a full-screen program":    {vim, "\x1b[?1049h\x1b[?1h\x1b=\x1b[?1002h\x1b[?1006h\x1b[?1004h\x1b[?2004h"},
		"after its end":            {vim + "\x1b[?1006l\x1b[?1002l\x1b[?1004l\x1b[?2004l\x1b[?1l\x1b>\x1b[?1049l", ""},
		"several at once":          {"\x1b[?1;2004;1049h\x1b[?1;1049l", "\x1b[?2004h"},
		"on by themselves":         {"\x1b[?7l\x1b[?25l", "\x1b[?7l\x1b[?25l"},
		"on again":                 {"\x1b[?7;25l\x1b[?7;25h", ""},
		"the mouse, more and more": {"\x1b[?1000h\x1b[?1003h", "\x1b[?1003h"},
		"the mouse, any off":       {"\x1b[?1003h\x1b[?1000l", ""},
		"an older screen":          {"\x1b[?47h", "\x1b[?47h"},
		"unknown":                  {"\x1b[?2026h\x1b[?99999999999999999999h\x1b[?h\x1b[?1:2h\x1b[4h\x1b[>1h", ""},
		"a reset":                  {vim + "\x1bc\x1b[?1h", "\x1b[?1h"},
		"a soft reset":             {vim + "\x1b[!p", "\x1b[?1049h\x1b[?1002h\x1b[?1006h"},
		"cut short by another":     {"\x1b[?1049\x1b[?1h", "\x1b[?1h"},
		"cancelled":                {"\x1b[?1049\x18h\x1b[?2004\x1ah", ""},
		"with a newline inside":    {"\x1b[?10\n49h", "\x1b[?1049h"},
		"without an end":           {"\x1b[?" + strings.Repeat("1;", 4096) + "1h", ""},
		"inside a title":           {"\x1b]0;[?1049h\x07\x1b(0", ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var whole, split modes
			whole.follow([]byte(testCase.output))
			for index := range len(testCase.output) {
				split.follow([]byte(testCase.output[index : index+1]))
			}
			if got := whole.String(); got != testCase.want {
				t.Errorf("the modes are %q, want %q", got, testCase.want)
			}
			if got := split.String(); got != testCase.want {
				t.Errorf("byte by byte the modes are %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestARewindNamesTheModesBeforeTheCut(t *testing.T) {
	t.Parallel()
	const start = "\x1b[?1049h\x1b[?1h"
	for cut := range len(start) + 1 {
		var kept history
		kept.append([]byte(start))
		kept.append([]byte(strings.Repeat("x", replaySize-len(start)+cut)))
		kept.advance(kept.unseen())
		told := kept.rewind()
		shown := make([]byte, kept.unseen())
		kept.peek(shown)
		var after modes
		after.follow([]byte(told.Modes))
		after.follow(shown)
		if got := after.String(); got != start {
			t.Fatalf("cut after %d bytes the modes are %q, want %q", cut, got, start)
		}
		if told.Complete != (cut == 0) || told.Bytes != len(shown) {
			t.Fatalf("cut after %d bytes the hub tells of %+v and sends %d bytes", cut, told, len(shown))
		}
	}
}

func TestTheModesAreKnownLongAfterTheyWereSet(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	opened, shell := rig.open()
	first, _ := rig.joinWithWindow(opened.ID, largestWindow)
	shell.mustPrint(t, "\x1b[?1049h\x1b[?2004h")
	drawn := strings.Repeat("\x1b[1;1Hx", nodelink.TerminalFrameSize/7)
	for range 5 * replaySize / len(drawn) {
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
