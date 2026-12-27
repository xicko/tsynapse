package push

import (
	"net/http"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/core"
)

func (h *harness) nudgedTokens() []string {
	tokens := []string{}
	for _, one := range h.fcm.sent() {
		if one.Data[nudgeKey] != "" {
			tokens = append(tokens, one.Token)
		}
	}
	return tokens
}

func TestANudgeWakesOnePhoneAndShowsNothing(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.useNtfy()
	running.registerDrawing(t, map[string]string{"n1": "phone", "n2": "tablet"})
	running.register(t, map[string]string{"n3": "older app"})
	running.start(t)
	for _, deviceID := range []string{"n1", "n3", "n4", ""} {
		running.Nudge(deviceID, core.NudgeFiles)
	}
	until.True(t, "the nudge", func() bool { return len(running.nudgedTokens()) == 1 })
	running.finish(t)

	sent := running.fcm.sent()
	if len(sent) != 1 || sent[0].Token != "phone" {
		t.Fatalf("sent %+v", sent)
	}
	one := sent[0]
	if one.Android.Priority != "HIGH" || one.Android.CollapseKey == "" || one.Notification != nil || one.Android.Notification != nil || len(one.Data) != 1 || one.Data[nudgeKey] != string(core.NudgeFiles) {
		t.Fatalf("a phone would not wake or would show %+v", one)
	}
	if shown := running.ntfy.sent(); len(shown) != 0 {
		t.Fatalf("ntfy got %+v", shown)
	}
}

func TestACopyIsToldWithoutHurryAndNotForLong(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.registerDrawing(t, map[string]string{"n1": "phone"})
	running.start(t)
	running.Nudge("n1", core.NudgeClipboard)
	running.Nudge("n1", core.NudgeFiles)
	until.True(t, "both nudges", func() bool { return len(running.nudgedTokens()) == 2 })
	running.finish(t)

	sent := running.fcm.sent()
	at := slices.IndexFunc(sent, func(one fcmMessage) bool { return one.Data[nudgeKey] == string(core.NudgeClipboard) })
	if at < 0 {
		t.Fatalf("sent %+v", sent)
	}
	one := sent[at]
	life, err := time.ParseDuration(one.Android.TimeToLive)
	if err != nil || life > 10*time.Minute || life < 9*time.Minute {
		t.Fatalf("it is useful for %q", one.Android.TimeToLive)
	}
	if one.Android.Priority != "NORMAL" || one.Android.CollapseKey != "" || one.Notification != nil || len(one.Data) != 1 {
		t.Fatalf("a phone would get %+v", one)
	}
}

func TestManyCopiesLeaveRoomForMessages(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.registerDrawing(t, map[string]string{"n1": "phone"})
	running.start(t)
	for range shelfForCopies + 2 {
		before := len(running.nudgedTokens())
		running.Nudge("n1", core.NudgeClipboard)
		until.True(t, "the next nudge", func() bool { return len(running.nudgedTokens()) == before+1 })
	}
	running.finish(t)
	for index, one := range running.fcm.sent() {
		if isKept := one.Android.TimeToLive != nowOrNever; isKept != (index < shelfForCopies) {
			t.Fatalf("nudge %d lives for %q", index, one.Android.TimeToLive)
		}
	}
}

func TestAnAnswerOrAnOfferWakesAPhoneBesideFilesThatWait(t *testing.T) {
	t.Parallel()
	for about, longest := range map[core.NudgeAbout]time.Duration{core.NudgeAnswers: 20 * time.Second, core.NudgeOffers: 5 * time.Minute} {
		t.Run(string(about), func(t *testing.T) {
			t.Parallel()
			running := newHarness(t)
			running.registerDrawing(t, map[string]string{"n1": "phone"})
			running.start(t)
			running.Nudge("n1", about)
			until.True(t, "the nudge", func() bool { return len(running.nudgedTokens()) == 1 })
			running.finish(t)

			one := running.fcm.sent()[0]
			life, err := time.ParseDuration(one.Android.TimeToLive)
			if err != nil || life > longest || one.Android.Priority != "HIGH" || one.Android.CollapseKey != "" || one.Data[nudgeKey] != string(about) || len(one.Data) != 1 {
				t.Fatalf("a phone would get %+v, %v", one, err)
			}
		})
	}
}

func TestANudgeThatFailedIsTriedAgain(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.registerDrawing(t, map[string]string{"n1": "phone"})
	running.fcm.answer = func(_ fcmMessage, attempt int) reply {
		if attempt == 1 {
			return reply{status: http.StatusServiceUnavailable}
		}
		return reply{status: http.StatusOK, body: `{"name":"sent"}`}
	}
	running.start(t)
	running.Nudge("n1", core.NudgeFiles)
	until.True(t, "the second try", func() bool { return len(running.nudgedTokens()) == 2 })
	running.finish(t)
}

func TestManyFilesInARowMakeFewNudges(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		started := time.Now()
		var sentAfter []time.Duration
		pacing := newNudges(core.NudgeFiles, defaultPace.nudges, time.Now, func(string, message) {
			sentAfter = append(sentAfter, time.Since(started))
		})
		for range 40 {
			pacing.to("n1")
			until.StillAfter(time.Second)
		}
		until.StillAfter(time.Minute)
		pacing.to("n1")
		synctest.Wait()
		pacing.gatherer.End()
		want := []time.Duration{0, 15 * time.Second, 30 * time.Second, 45 * time.Second, 100 * time.Second}
		if !slices.Equal(sentAfter, want) {
			t.Fatalf("nudged after %v, want %v", sentAfter, want)
		}
	})
}
