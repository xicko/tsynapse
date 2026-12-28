package push

import (
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"
	"github.com/xicko/tsynapse/server/internal/wording"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/push/store"
)

func (h *harness) registerDrawing(t *testing.T, tokens map[string]string) {
	t.Helper()
	for deviceID, token := range tokens {
		saved := store.SavePushTokenParams{DeviceID: deviceID, Provider: providerFCM, Token: token, Accepts: acceptsData}
		if err := h.saveToken(t.Context(), saved); err != nil {
			t.Fatal(err)
		}
	}
}

func (h *harness) shown() []fcmMessage {
	return slices.DeleteFunc(h.fcm.sent(), func(one fcmMessage) bool { return one.Data[withdrawnKey] != "" })
}

func (h *harness) takenBack() map[string]string {
	found := map[string]string{}
	for _, one := range h.fcm.sent() {
		if keys := one.Data[withdrawnKey]; keys != "" {
			found[one.Token] = keys
		}
	}
	return found
}

func TestAnAnsweredMessageIsTakenFromTheDevicesThatGotIt(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.registerDrawing(t, map[string]string{"n1": "phone", "n2": "tablet", "n3": "author"})
	running.register(t, map[string]string{"n4": "older app"})
	running.start(t)
	running.push(t, core.Message{Title: wording.AsIs("First"), Key: "note:1", ExcludeDeviceID: "n3", Urgent: true})
	running.push(t, core.Message{Title: wording.AsIs("Second"), Key: "note:2", ExcludeDeviceID: "n3"})
	until.True(t, "both messages", func() bool { return len(running.shown()) == 6 })

	running.Withdraw("note:1")
	until.True(t, "taking one back", func() bool { return len(running.takenBack()) == 2 })
	running.Withdraw("note:2")
	until.True(t, "taking both back", func() bool { return running.takenBack()["phone"] == "note:1 note:2" })
	running.finish(t)

	if got := running.takenBack(); len(got) != 2 || got["tablet"] != "note:1 note:2" {
		t.Fatalf("taken back: %v", got)
	}
	for _, one := range running.fcm.sent() {
		if one.Data[withdrawnKey] == "" {
			continue
		}
		if one.Android.Priority != "NORMAL" || one.Android.CollapseKey == "" || one.Notification != nil || one.Android.Notification != nil || len(one.Data) != 2 {
			t.Errorf("a phone would show or be woken by %+v", one)
		}
		if life, err := time.ParseDuration(one.Android.TimeToLive); err != nil || life > withdrawalUsefulFor || life < withdrawalUsefulFor-time.Minute {
			t.Errorf("a phone that sleeps gets it for %s", one.Android.TimeToLive)
		}
	}
}

func TestAMessageThatStillWaitsIsNotSentAnyMore(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.registerDrawing(t, map[string]string{"n1": "phone"})
	running.push(t, core.Message{Title: wording.AsIs("Late"), Key: "approval:1"})
	running.push(t, core.Message{Title: wording.AsIs("Current"), Key: "approval:2"})
	running.Withdraw("approval:1")
	running.start(t)
	running.finish(t)
	if sent := running.fcm.sent(); len(sent) != 1 || sent[0].Data[titleKey] != "Current" {
		t.Fatalf("sent %+v", sent)
	}
}

func TestAMessageThatFailedIsNotTriedAgainOnceItIsAnswered(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.registerDrawing(t, map[string]string{"n1": "phone"})
	var tries atomic.Int32
	running.fcm.answer = func(sent fcmMessage, _ int) reply {
		if sent.Data[titleKey] == "Approve" {
			if tries.Add(1) == 1 {
				running.Withdraw("approval:1")
			}
			return reply{status: http.StatusServiceUnavailable}
		}
		return reply{status: http.StatusOK, body: `{"name":"sent"}`}
	}
	running.start(t)
	running.push(t, core.Message{Title: wording.AsIs("Approve"), Key: "approval:1"})
	until.True(t, "the withdrawal", func() bool { return running.takenBack()["phone"] == "approval:1" })
	running.finish(t)
	if tries.Load() != 1 {
		t.Fatalf("an answered request was sent %d times", tries.Load())
	}
}

func TestAKeyCanBeUsedAgain(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.registerDrawing(t, map[string]string{"n1": "phone"})
	running.start(t)
	running.push(t, core.Message{Title: wording.AsIs("Before"), Key: "again"})
	running.push(t, core.Message{Title: wording.AsIs("Other"), Key: "other"})
	until.True(t, "the first messages", func() bool { return len(running.shown()) == 2 })
	running.Withdraw("again", "other")
	until.True(t, "the withdrawal", func() bool { return running.takenBack()["phone"] == "again other" })
	running.push(t, core.Message{Title: wording.AsIs("After"), Key: "again"})
	running.push(t, core.Message{Title: wording.AsIs("Last"), Key: "last"})
	until.True(t, "the later messages", func() bool { return len(running.shown()) == 4 })
	running.Withdraw("last")
	until.True(t, "the next withdrawal", func() bool { return running.takenBack()["phone"] == "other last" })
	running.finish(t)
}

func TestMessagesFromBeforeARestartAreTakenFromEverybody(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.registerDrawing(t, map[string]string{"n1": "phone", "n2": "tablet"})
	running.register(t, map[string]string{"n3": "older app"})
	running.start(t)
	running.Withdraw("note:before", "", "two words")
	until.True(t, "the withdrawal", func() bool { return len(running.takenBack()) == 2 })
	running.finish(t)
	if got := running.takenBack(); got["phone"] != "note:before" || got["tablet"] != "note:before" {
		t.Fatalf("taken back: %v", got)
	}
}

func TestAnOldHubKnowsWhatItNeverSent(t *testing.T) {
	t.Parallel()
	now := time.Now()
	kept := newLedger(func() time.Time { return now })
	now = now.Add(rememberSentFor)
	kept.withdraw([]string{"never sent"})
	if holders, unknown := kept.holdersOf([]string{"never sent"}); len(holders) != 0 || len(unknown) != 0 {
		t.Fatalf("asks %v and everybody for %v", holders, unknown)
	}
}

func TestAPhoneThatWasAwayForDaysHearsWhatWasReadOnTheFirstDay(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var last message
		made := newWithdrawals(newLedger(time.Now), defaultPace.withdrawals, time.Now, func(_ string, outgoing message) { last = outgoing })
		made.from("phone", []string{"first"})
		until.StillAfter(47 * time.Hour)
		made.ledger.withdraw([]string{"second"})
		made.from("phone", []string{"second"})
		until.StillAfter(longestWithdrawal)
		if got := last.Data[withdrawnKey]; got != "first second" {
			t.Errorf("after two days the phone hears of %q", got)
		}
		if waits := time.Until(last.ExpiresAt); waits < 6*24*time.Hour {
			t.Errorf("Google keeps it for a phone that is away for %s", waits)
		}
		until.StillAfter(rememberSentFor)
		made.from("phone", []string{"third"})
		made.ledger.withdraw([]string{"third"})
		until.StillAfter(longestWithdrawal)
		if got := last.Data[withdrawnKey]; got != "third" {
			t.Errorf("a week later the phone still hears of %q", got)
		}
	})
}

func TestManyWithdrawalsStayBelowTheLimitOfGoogle(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		begun := time.Now()
		sent := make(chan message, 200)
		made := newWithdrawals(newLedger(time.Now), defaultPace.withdrawals, time.Now, func(_ string, outgoing message) { sent <- outgoing })
		for number := range 200 {
			made.from("phone", []string{fmt.Sprint(number)})
			until.StillAfter(5 * time.Second)
		}
		synctest.Wait()
		if most := withdrawalsAtOnce + 5; len(sent) > most || len(sent) < withdrawalsAtOnce {
			t.Fatalf("sent %d in 17 minutes, want at most %d", len(sent), most)
		}
		until.StillAfter(longestWithdrawal)
		close(sent)
		var last message
		for last = range sent {
			continue
		}
		keys := strings.Fields(last.Data[withdrawnKey])
		if len(keys) != mostWithdrawn || keys[0] != "140" || keys[mostWithdrawn-1] != "199" {
			t.Fatalf("the last one names %v", keys)
		}
		if since, err := strconv.ParseInt(last.Data[wholeSinceKey], 10, 64); err != nil || since != begun.Add(139*5*time.Second).UnixMilli() {
			t.Fatalf("it says that nothing is missing since %q", last.Data[wholeSinceKey])
		}
	})
}

func TestWhatIsReadOnOneDeviceLeavesTheOthers(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.registerDrawing(t, map[string]string{"n1": "phone", "n2": "tablet"})
	running.start(t)
	api := coretest.Serve(t, running.Service, identity.Caller{DeviceID: "n1"})
	read := func(deviceID, key, id string) int {
		items := []map[string]string{{"key": key, "id": id}}
		return api.Post("/devices/"+deviceID+"/read-messages", map[string]any{"items": items}).Code
	}
	idOf := func(title string) string {
		for _, one := range running.shown() {
			if one.Data[titleKey] == title {
				return one.Data[idKey]
			}
		}
		t.Fatalf("%s was not sent", title)
		return ""
	}

	running.push(t, core.Message{Title: wording.AsIs("One"), Key: "chat:1"})
	until.True(t, "the first message", func() bool { return len(running.shown()) == 2 })
	running.push(t, core.Message{Title: wording.AsIs("One and two"), Key: "chat:1"})
	running.push(t, core.Message{Title: wording.AsIs("Milk"), Key: "note:1"})
	until.True(t, "every message", func() bool { return len(running.shown()) == 6 })

	coretest.WantStatus(t, read("n2", "note:1", idOf("Milk")), http.StatusForbidden)
	coretest.WantStatus(t, read("n1", "chat:1", idOf("One")), http.StatusNoContent)
	coretest.WantStatus(t, read("n1", "note:1", idOf("Milk")), http.StatusNoContent)
	until.True(t, "taking back what was read", func() bool { return len(running.takenBack()) > 0 })
	running.finish(t)
	if got := running.takenBack(); len(got) != 1 || got["tablet"] != "note:1" {
		t.Fatalf("taken back: %v", got)
	}
}

func TestABetterTextDoesNotBringBackWhatWasRead(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.registerDrawing(t, map[string]string{"n1": "phone"})
	running.start(t)
	for _, key := range []string{"catch-up:1", "catch-up:2"} {
		running.push(t, core.Message{Title: wording.AsIs("Plain"), Key: key})
	}
	until.True(t, "both messages", func() bool { return len(running.shown()) == 2 })
	running.Withdraw("catch-up:1")
	for _, key := range []string{"catch-up:1", "catch-up:2"} {
		running.push(t, core.Message{Title: wording.AsIs("Better"), Key: key, OnlyIfUnread: true})
	}
	running.push(t, core.Message{Title: wording.AsIs("News"), Key: "catch-up:1"})
	running.push(t, core.Message{Title: wording.AsIs("Newer"), Key: "catch-up:1", OnlyIfUnread: true})
	running.finish(t)
	var titles []string
	for _, one := range running.shown()[2:] {
		titles = append(titles, one.Data[titleKey]+" "+one.Data["key"])
	}
	if slices.Contains(titles, "Better catch-up:1") || !slices.Contains(titles, "Better catch-up:2") || !slices.Contains(titles, "Newer catch-up:1") {
		t.Fatalf("sent %q", titles)
	}
}
