package notifications

import (
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
)

const familyChat = "0f1e2d3c"

func (h *harness) ago(age time.Duration) string {
	return h.clock.now().Add(-age).Format(time.RFC3339Nano)
}

func (h *harness) chat(sequence int, sender, body string, changes map[string]any) map[string]any {
	made := item(sequence, map[string]any{"title": sender, "body": body, "shownAs": familyChat, "distinct": true, "postedAt": h.ago(0)})
	maps.Copy(made, changes)
	return made
}

func (h *harness) removedAt(t *testing.T, api humatest.TestAPI, caller identity.Caller, ago time.Duration, names ...string) {
	t.Helper()
	items := []map[string]any{}
	for _, name := range names {
		items = append(items, map[string]any{"shownAs": name, "removedAt": h.ago(ago)})
	}
	response := api.Post("/devices/"+caller.DeviceID+"/notification-removals", map[string]any{"sentAt": h.ago(0), "items": items})
	coretest.WantStatus(t, response.Code, http.StatusNoContent)
}

func keyOf(result MirrorBatchResult, index int) string {
	return pushKey(uuid.MustParse(result.Results[index].NotificationID))
}

func TestAChatIsOneMessageUntilItIsRead(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	first := h.mirrorBatch(t, api, phone, h.batch(nil, h.chat(1, "Ann", "Hi", nil)))
	h.clock.advance(10 * time.Second)
	h.mirrorBatch(t, api, phone, h.batch(nil, h.chat(2, "Ann", "Are you there?", nil), h.chat(3, "Ben", "He sleeps", nil)))

	sent := h.Push.Sent()
	if len(sent) != 3 || sent[2].Body.String() != "Ann\nHi\nAre you there?\nBen\nHe sleeps" {
		t.Fatalf("pushed %+v", sent)
	}
	for _, one := range sent {
		if one.Key != keyOf(first, 0) {
			t.Errorf("%q does not replace the earlier message", one.Body)
		}
	}

	h.clock.advance(time.Minute)
	h.removedAt(t, h.serve(t, tablet), tablet, 0, familyChat)
	if page := list(t, api, url.Values{"open": {"true"}}); len(page.Items) != 3 || len(h.Push.Withdrawn()) != 0 {
		t.Fatal("another device can remove what is shown on the phone")
	}
	h.removedAt(t, api, phone, time.Second, familyChat, "something else")
	h.removedAt(t, api, phone, time.Second, familyChat)
	if taken := h.Push.Withdrawn(); len(taken) != 3 || taken[0] != keyOf(first, 0) || !slices.Equal(taken, h.Push.Sent()[2].Shows) {
		t.Fatalf("took back %v", taken)
	}
	if published := h.Events.Published(); published[len(published)-1] != events.NotificationDismissed || len(published)-h.changes() != 3 {
		t.Fatalf("published %v", published)
	}
	if page := list(t, api, url.Values{"open": {"true"}}); len(page.Items) != 0 {
		t.Fatalf("still open: %+v", page.Items)
	}
	if page := list(t, api, nil); len(page.Items) != 3 || page.Items[0].DismissedAt == nil || !page.Items[0].DismissedAt.Equal(h.clock.now().Add(-time.Second)) {
		t.Fatalf("listed %+v", page.Items)
	}

	h.mirrorBatch(t, api, phone, h.batch(nil, h.chat(4, "Ann", "Good morning", nil)))
	sent = h.Push.Sent()
	if last := sent[len(sent)-1]; last.Key == sent[0].Key || last.Body.String() != "Ann\nGood morning" {
		t.Fatalf("the next message repeats what was read: %+v", last)
	}
}

func TestAMessageAfterTheRemovalStays(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	h.mirrorBatch(t, api, phone, h.batch(nil, h.chat(1, "Ann", "Before", nil)))
	h.clock.advance(time.Minute)
	h.mirrorBatch(t, api, phone, h.batch(nil, h.chat(2, "Ann", "After", nil)))
	h.clock.advance(time.Second)
	h.removedAt(t, api, phone, 30*time.Second, familyChat)
	if open := bodies(list(t, api, url.Values{"open": {"true"}})); open != "After" {
		t.Fatalf("still open: %q", open)
	}
}

func TestTheClockOfThePhoneMayBeWrong(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	wrong := func(ago time.Duration) string { return h.clock.now().Add(-3*time.Hour - ago).Format(time.RFC3339Nano) }
	h.mirrorBatch(t, api, phone, h.batch(map[string]any{"sentAt": wrong(0)}, h.chat(1, "Ann", "Hi", map[string]any{"postedAt": wrong(5 * time.Second)})))
	h.clock.advance(time.Minute)
	body := map[string]any{"sentAt": wrong(0), "items": []map[string]any{{"shownAs": familyChat, "removedAt": wrong(time.Minute + 6*time.Second)}}}
	coretest.WantStatus(t, api.Post("/devices/"+phone.DeviceID+"/notification-removals", body).Code, http.StatusNoContent)
	if open := bodies(list(t, api, url.Values{"open": {"true"}})); open != "" {
		t.Fatalf("still open: %q", open)
	}
}

func TestWhatMadeNoSoundIsOnlyStored(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	silent := map[string]any{"silent": true, "shownAs": "weather"}
	result := h.mirrorBatch(t, api, phone, h.batch(nil, item(1, silent)))
	if outcomes(result) != outcomeStored || h.count(t) != 1 || len(h.Events.Published())-h.changes() != 1 {
		t.Fatalf("answered %+v", result)
	}
	h.mirrorBatch(t, api, phone, h.batch(nil, item(2, map[string]any{"body": "Hello"})))
	for _, listed := range list(t, api, nil).Items {
		if listed.Silent != (listed.Body == "message 1") {
			t.Fatalf("a computer cannot tell which one made no sound: %+v", listed)
		}
	}
	pushed := len(h.Push.Sent())
	h.removedAt(t, api, phone, 0, "weather")
	if pushed != 1 || len(h.Push.Sent()) != pushed || len(h.Push.Withdrawn()) != 0 {
		t.Fatal("the other phones heard of it")
	}
}

func TestAnUpdateChangesWhatIsShown(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	delivery := func(sequence int, body string, isUpdate bool) map[string]any {
		return item(sequence, map[string]any{"body": body, "shownAs": "delivery", "update": isUpdate, "postedAt": h.ago(0)})
	}
	first := h.mirrorBatch(t, api, phone, h.batch(nil, delivery(1, "6 stops away", false), item(2, map[string]any{"body": "other"})))
	h.clock.advance(time.Minute)
	later := h.mirrorBatch(t, api, phone, h.batch(nil, delivery(3, "5 stops away", true), delivery(4, "4 stops away", true)))
	if later.Results[1].NotificationID != first.Results[0].NotificationID || len(h.Push.Sent()) != 2 {
		t.Fatalf("answered %+v and pushed %d", later, len(h.Push.Sent()))
	}
	if stored := bodies(list(t, api, nil)); strings.Count(stored, "stops") != 1 || !strings.Contains(stored, "4 stops away") {
		t.Fatalf("listed %q", stored)
	}
	h.removedAt(t, api, phone, 0, "delivery")
	h.clock.advance(time.Minute)
	h.mirrorBatch(t, api, phone, h.batch(nil, delivery(5, "Delivered", true)))
	if h.count(t) != 3 {
		t.Fatal("an update of something that is gone is lost")
	}
}

func TestADifferentTextInTheSamePlaceReplacesTheMessage(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	for sequence, body := range []string{"Door opened", "Door closed"} {
		h.mirrorBatch(t, api, phone, h.batch(nil, item(sequence+1, map[string]any{"title": "Home", "body": body, "shownAs": "door", "postedAt": h.ago(0)})))
		h.clock.advance(10 * time.Second)
	}
	if sent := h.Push.Sent(); len(sent) != 2 || sent[0].Key != sent[1].Key || sent[1].Body.String() != "Home\nDoor closed" || h.count(t) != 2 {
		t.Fatalf("pushed %+v", sent)
	}
}

func TestALongChatKeepsItsNewestLines(t *testing.T) {
	t.Parallel()
	now := time.Now()
	chats := newConversations(func() time.Time { return now })
	add := func(body string) (key, text string) {
		key, text, _ = chats.add("phone", arrival{id: uuid.New(), appearance: appearance{shownAs: familyChat, distinct: true}, content: NotificationContent{Title: "Ann", Body: body}})
		return key, text
	}
	first, _ := add("one")
	for _, body := range []string{"two", "three", "four", "five", "six"} {
		add(body)
	}
	if key, text := add("seven"); key != first || text != "Ann\ntwo\nthree\nfour\nfive\nsix\nseven" {
		t.Fatalf("shown as %q with %q", key, text)
	}
	if _, text := add(strings.Repeat("long ", 99)); !strings.HasPrefix(text, "Ann\nlong") {
		t.Fatalf("shows %q", text)
	}
	now = now.Add(copyUsefulFor + time.Second)
	if key, text := add("later"); key == first || text != "Ann\nlater" {
		t.Fatalf("shown as %q with %q", key, text)
	}
	for number := range mostConversations + 10 {
		now = now.Add(time.Second)
		chats.add("phone", arrival{id: uuid.New(), appearance: appearance{shownAs: strings.Repeat("x", number+1)}})
	}
	if len(chats.open) != mostConversations {
		t.Fatalf("remembers %d chats", len(chats.open))
	}
}
