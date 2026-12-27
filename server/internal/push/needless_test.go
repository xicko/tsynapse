package push

import (
	"testing"

	"github.com/xicko/tsynapse/server/internal/until"
	"github.com/xicko/tsynapse/server/internal/wording"

	"github.com/xicko/tsynapse/server/internal/core"
)

func TestACopyLeavesOnlyThePhoneThatShowsTheOriginal(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.registerDrawing(t, map[string]string{"n1": "sleeper", "n2": "other"})
	running.start(t)
	running.push(t, core.Message{Title: wording.AsIs("Ann"), Key: "notification:1", GivesWay: true, Urgent: true, QuietOn: []string{"n1"}})
	until.True(t, "both copies", func() bool { return len(running.shown()) == 2 })
	for _, one := range running.shown() {
		wanted := map[string][2]string{"sleeper": {"NORMAL", channelQuiet}, "other": {"HIGH", channelUrgent}}[one.Token]
		if got := [2]string{one.Android.Priority, one.Data[channelKey]}; got != wanted {
			t.Errorf("%s gets it as %v, want %v", one.Token, got, wanted)
		}
	}
	running.WithdrawFrom("n1", "notification:1")
	running.WithdrawFrom("n1", "notification:1")
	until.True(t, "taking one back", func() bool { return running.takenBack()["sleeper"] == "notification:1" })
	running.finish(t)
	if got := running.takenBack(); len(got) != 1 {
		t.Fatalf("taken back: %v", got)
	}
}

func TestACopyThatWaitsIsNotSentToAPhoneThatShowsTheOriginal(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.registerDrawing(t, map[string]string{"n1": "sleeper", "n2": "other"})
	running.push(t, core.Message{Title: wording.AsIs("Ann"), Key: "notification:1", GivesWay: true, Urgent: true})
	running.WithdrawFrom("n1", "notification:1")
	running.start(t)
	until.True(t, "the other phone", func() bool { return len(running.shown()) == 1 })
	running.finish(t)
	if sent := running.shown(); len(sent) != 1 || sent[0].Token != "other" || len(running.takenBack()) != 0 {
		t.Fatalf("sent %+v", sent)
	}
}
