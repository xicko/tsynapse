package push

import (
	"context"
	"errors"
	"maps"
	"sync/atomic"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"
	"github.com/xicko/tsynapse/server/internal/wording"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/push/store"
)

type onePhone struct {
	coretest.Devices
	online  atomic.Bool
	problem atomic.Pointer[error]
}

func (o *onePhone) Find(_ context.Context, deviceID string) (core.Device, error) {
	if problem := o.problem.Load(); problem != nil {
		return core.Device{}, *problem
	}
	return core.Device{ID: deviceID, Online: o.online.Load()}, nil
}

func (h *harness) wordsBeforeUnlock() []string {
	words := []string{}
	for _, one := range h.fcm.sent() {
		if one.Data[beforeUnlockKey] != "" {
			words = append(words, one.Data[beforeUnlockKey]+" "+one.Android.Priority)
		}
	}
	return words
}

func TestAPhoneThatIsAwayHearsThatSomethingWaitsAndNothingElse(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.useNtfy()
	running.UseDevices(&onePhone{})
	running.registerDrawing(t, map[string]string{"n1": "phone"})
	running.register(t, map[string]string{"n2": "older app"})
	running.start(t)
	hears := func(want ...string) {
		t.Helper()
		until.True(t, want[len(want)-1], func() bool { return len(running.wordsBeforeUnlock()) == len(want) })
		wantTokens(t, running.wordsBeforeUnlock(), want...)
	}
	running.push(t, core.Message{Title: wording.AsIs("Chat"), Body: wording.AsIs("Lunch?"), Key: "notification:1", Quiet: true, GivesWay: true})
	hears("quietly NORMAL")
	running.push(t, core.Message{Title: wording.AsIs("Fix the tests"), Body: wording.AsIs("waits for your answer"), Key: "approval:1", Urgent: true})
	hears("quietly NORMAL", "aloud HIGH")
	running.Withdraw("approval:1", "notification:1")
	hears("quietly NORMAL", "aloud HIGH", "nothing NORMAL")
	running.finish(t)

	for _, one := range running.fcm.sent() {
		isSignal := one.Data[beforeUnlockKey] != ""
		if one.Android.DirectBootOK != isSignal {
			t.Fatalf("a text would reach a locked phone: %+v", one)
		}
		if isSignal && (one.Token != "phone" || len(one.Data) != 1 || one.Notification != nil || one.Android.Notification != nil || one.Android.CollapseKey == "") {
			t.Fatalf("the signal says more than that something waits: %+v", one)
		}
	}
	if shown := running.ntfy.sent(); len(shown) != 2 {
		t.Fatalf("ntfy got %+v", shown)
	}
}

func TestAPhoneThatRestartsStillLooksOnlineForAWhile(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	phone := &onePhone{}
	phone.online.Store(true)
	running.UseDevices(phone)
	running.pace.untilAway = time.Second
	running.registerDrawing(t, map[string]string{"n1": "phone"})
	running.start(t)
	running.push(t, core.Message{Title: wording.AsIs("Reminder"), Key: "job:1", Urgent: true})
	until.True(t, "the message", func() bool { return len(running.shown()) == 1 })
	time.Sleep(200 * time.Millisecond)
	phone.online.Store(false)
	until.True(t, "the second look", func() bool { return len(running.wordsBeforeUnlock()) == 1 })
	wantTokens(t, running.wordsBeforeUnlock(), "aloud HIGH")
	running.finish(t)
}

func TestAnOnlinePhoneHearsNothingAndIsForgotten(t *testing.T) {
	t.Parallel()
	looks := make(chan string, 8)
	watch := newBeforeUnlock(quickPace, time.Now, func(deviceID string, _ message) { looks <- deviceID })
	watch.sent("n1", message{})
	for range 2 {
		watch.isOnline(until.Received(t, looks))
	}
	if left := maps.Clone(watch.phones); len(left) != 0 {
		t.Fatalf("still watches %v", left)
	}
	watch.tookBack("n1")
	watch.sent("n1", message{Message: core.Message{Category: core.CategoryRing}})
	if word := watch.wordFor("n1", true); word != "" {
		t.Fatalf("says %q about a phone that somebody looks for", word)
	}
}

func TestTheSameWordIsNotRepeatedForAWhile(t *testing.T) {
	t.Parallel()
	now := time.Now()
	watch := newBeforeUnlock(quickPace, func() time.Time { return now }, func(string, message) {})
	quiet, loud := message{Message: core.Message{Quiet: true}}, message{}
	steps := []struct {
		name  string
		sent  *message
		waits bool
		later time.Duration
		want  string
	}{
		{"a quiet one", &quiet, true, 0, waitsQuietly},
		{"another quiet one", &quiet, true, time.Minute, ""},
		{"one that rings", &loud, true, time.Minute, waitsAloud},
		{"a quiet one after it", &quiet, true, time.Minute, ""},
		{"one that rings, much later", &loud, true, time.Hour, waitsAloud},
		{"all are read", nil, false, time.Minute, nothingWaits},
		{"nothing new", nil, false, time.Hour, ""},
		{"a quiet one after all were read", &quiet, true, time.Minute, waitsQuietly},
	}
	for _, step := range steps {
		now = now.Add(step.later)
		if step.sent != nil {
			watch.sent("n1", *step.sent)
		}
		word := watch.wordFor("n1", step.waits)
		if word != step.want {
			t.Fatalf("%s: says %q, want %q", step.name, word, step.want)
		}
		if word != "" {
			watch.told("n1", word)
		}
	}
}

func TestManyRequestsThatAreAnsweredSoonWakeAPhoneOnce(t *testing.T) {
	t.Parallel()
	now := time.Now()
	watch := newBeforeUnlock(quickPace, func() time.Time { return now }, func(string, message) {})
	words := map[string]int{}
	tell := func(waits bool) {
		if word := watch.wordFor("n1", waits); word != "" {
			watch.told("n1", word)
			words[word]++
		}
	}
	for range 12 {
		watch.sent("n1", message{})
		tell(true)
		now = now.Add(time.Minute)
		tell(false)
	}
	if words[waitsAloud] != 1 || words[waitsQuietly] != 11 {
		t.Fatalf("12 requests within 12 minutes gave %v", words)
	}
	now = now.Add(sameWordAgainAfter)
	watch.sent("n1", message{})
	tell(true)
	if words[waitsAloud] != 2 {
		t.Fatalf("one that rings much later gave %v", words)
	}
}

func TestAPhoneThatCannotBeLookedUpIsLookedUpAgain(t *testing.T) {
	t.Parallel()
	watch := newBeforeUnlock(quickPace, time.Now, func(string, message) {})
	phone := &onePhone{}
	sending := &courier{devices: phone, beforeUnlock: watch, now: time.Now}
	watch.sent("n1", message{})

	broken := errors.New("the database is away")
	phone.problem.Store(&broken)
	var failed *failure
	if err := sending.tellBeforeUnlock(t.Context(), store.ListPushTokensRow{DeviceID: "n1", Token: "token"}, message{}); !errors.As(err, &failed) || !failed.temporary() || !errors.Is(failed.cause, broken) {
		t.Fatalf("a failed look gave %v", err)
	}
	if known := watch.phones["n1"]; known == nil || !known.looksAgain {
		t.Fatalf("a failed look counts as online: %+v", known)
	}
	phone.problem.Store(&core.ErrNotFound)
	if err := sending.tellBeforeUnlock(t.Context(), store.ListPushTokensRow{DeviceID: "n1", Token: "token"}, message{}); err != nil {
		t.Fatalf("a phone that is gone gave %v", err)
	}
	if left := maps.Clone(watch.phones); len(left) != 0 {
		t.Fatalf("still watches %v", left)
	}
}

func TestACopiedTextIsNothingThatWaits(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.UseDevices(&onePhone{})
	running.registerDrawing(t, map[string]string{"n1": "phone"})
	running.start(t)
	running.push(t, core.Message{Title: wording.AsIs("Chat"), Key: "notification:1", Quiet: true, GivesWay: true})
	until.True(t, "the first word", func() bool { return len(running.wordsBeforeUnlock()) == 1 })
	running.Nudge("n1", core.NudgeClipboard)
	until.True(t, "the nudge", func() bool { return len(running.nudgedTokens()) == 1 })
	time.Sleep(200 * time.Millisecond)
	wantTokens(t, running.wordsBeforeUnlock(), "quietly NORMAL")
	running.finish(t)
}
