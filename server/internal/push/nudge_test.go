package push

import (
	"net/http"
	"slices"
	"testing"
	"testing/synctest"
	"time"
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
		running.Nudge(deviceID)
	}
	eventually(t, "the nudge", func() bool { return len(running.nudgedTokens()) == 1 })
	running.finish(t)

	sent := running.fcm.sent()
	if len(sent) != 1 || sent[0].Token != "phone" {
		t.Fatalf("sent %+v", sent)
	}
	one := sent[0]
	if one.Android.Priority != "HIGH" || one.Android.CollapseKey == "" || one.Notification != nil || one.Android.Notification != nil || len(one.Data) != 1 || one.Data[nudgeKey] != aboutFiles {
		t.Fatalf("a phone would not wake or would show %+v", one)
	}
	if shown := running.ntfy.sent(); len(shown) != 0 {
		t.Fatalf("ntfy got %+v", shown)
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
	running.Nudge("n1")
	eventually(t, "the second try", func() bool { return len(running.nudgedTokens()) == 2 })
	running.finish(t)
}

func TestManyFilesInARowMakeFewNudges(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		started := time.Now()
		var sentAfter []time.Duration
		pacing := newNudges(defaultPace.nudges, time.Now, func(string, message) {
			sentAfter = append(sentAfter, time.Since(started))
		})
		for range 40 {
			pacing.to("n1")
			time.Sleep(time.Second)
		}
		time.Sleep(time.Minute)
		pacing.to("n1")
		synctest.Wait()
		pacing.gatherer.End()
		want := []time.Duration{0, 15 * time.Second, 30 * time.Second, 45 * time.Second, 100 * time.Second}
		if !slices.Equal(sentAfter, want) {
			t.Fatalf("nudged after %v, want %v", sentAfter, want)
		}
	})
}
