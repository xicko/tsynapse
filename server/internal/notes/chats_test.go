package notes

import (
	"context"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/until"
	"github.com/xicko/tsynapse/server/internal/wording"
)

var (
	desk = identity.Caller{Login: "me@example.com", DeviceID: "desk1", DeviceName: "desk.example.ts.net"}
	rack = identity.Caller{Login: "me@example.com", DeviceID: "rack1", DeviceName: "rack.example.ts.net"}
)

func sendTo(t *testing.T, api humatest.TestAPI, recipientID, body string) Note {
	t.Helper()
	response := api.Post("/notes", map[string]any{"body": body, "recipientId": recipientID})
	coretest.WantStatus(t, response.Code, http.StatusCreated)
	return coretest.Decode[Note](t, response.Body.Bytes())
}

func chatsOf(t *testing.T, api humatest.TestAPI) []DeviceChat {
	t.Helper()
	response := api.Get("/chats")
	coretest.WantStatus(t, response.Code, http.StatusOK)
	return coretest.Decode[DeviceChatList](t, response.Body.Bytes()).Items
}

func summary(chats []DeviceChat) string {
	lines := make([]string, 0, len(chats))
	for _, chat := range chats {
		line := chat.DeviceID
		if chat.Latest != nil {
			line += "=" + chat.Latest.Body
		}
		if !chat.TakesMessages {
			line += " (silent)"
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, ", ")
}

func TestAMessageForOneDeviceIsSeenByTheTwoAlone(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	fromPhone, fromTablet, fromDesk := h.serve(t, phone), h.serve(t, tablet), h.serve(t, desk)

	created := sendTo(t, fromPhone, "tablet1", " Milk ")
	want := Note{ID: created.ID, DeviceID: "phone1", DeviceName: "phone.example.ts.net", RecipientID: "tablet1", Body: " Milk ", CreatedAt: h.now}
	if created.ID == "" || created != want {
		t.Fatalf("created %+v, want %+v", created, want)
	}
	if got := bodies(list(t, fromPhone, "?with=tablet1")) + "|" + bodies(list(t, fromTablet, "?with=phone1")); got != " Milk | Milk " {
		t.Fatalf("the two see %q", got)
	}
	for _, api := range []humatest.TestAPI{fromPhone, fromTablet, fromDesk} {
		if items := list(t, api, "").Items; len(items) != 0 {
			t.Fatalf("the room shows %+v", items)
		}
	}
	for _, other := range []string{"phone1", "tablet1"} {
		if items := list(t, fromDesk, "?with="+other).Items; len(items) != 0 {
			t.Fatalf("a third device sees %+v", items)
		}
	}
	if got := summary(chatsOf(t, fromDesk)); got != "phone1, tablet1" {
		t.Fatalf("a third device has the chats %q", got)
	}

	about := events.NoteData{NoteID: created.ID, DeviceID: "phone1", RecipientID: "tablet1"}
	if published := h.events.all(); len(published) != 1 || published[0].Type != events.NoteCreated || published[0].Data != about {
		t.Fatalf("published %+v", published)
	}
	wantMessages := []core.Message{{
		Title:        wording.AsIs("phone"),
		Body:         wording.AsIs("Milk"),
		Category:     "note",
		Key:          "note:" + created.ID,
		Bundle:       "chat:phone1",
		Urgent:       true,
		OnlyPushed:   true,
		OnlyDeviceID: "tablet1",
		ExpiresAt:    created.CreatedAt.Add(7 * 24 * time.Hour),
		Data:         map[string]string{"noteId": created.ID, "deviceId": "phone1", "chatWith": "phone1"},
	}}
	if sent := h.push.Sent(); !reflect.DeepEqual(sent, wantMessages) {
		t.Fatalf("pushed %+v, want %+v", sent, wantMessages)
	}
}

func TestAChatListsPages(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	fromPhone, fromTablet := h.serve(t, phone), h.serve(t, tablet)
	sendTo(t, fromPhone, "tablet1", "1")
	sendTo(t, fromTablet, "phone1", "2")
	sendTo(t, fromPhone, "desk1", "elsewhere")
	sendTo(t, fromPhone, "tablet1", "3")
	first := list(t, fromTablet, "?with=phone1&limit=2")
	second := list(t, fromTablet, "?with=phone1&limit=2&cursor="+first.NextCursor)
	if got := bodies(first) + "|" + bodies(second); got != "3,2|1" || second.NextCursor != "" {
		t.Fatalf("paged %s, then cursor %q", got, second.NextCursor)
	}
}

func TestOnlyTheTwoDeleteAMessageOfTheirChat(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	fromPhone, fromTablet := h.serve(t, phone), h.serve(t, tablet)
	first, second := sendTo(t, fromPhone, "tablet1", "first"), sendTo(t, fromPhone, "tablet1", "second")

	refused := h.serve(t, desk).Delete("/notes/" + first.ID)
	missing := h.serve(t, desk).Delete("/notes/" + unknownNote)
	if refused.Code != http.StatusNotFound || refused.Body.String() != missing.Body.String() {
		t.Fatalf("a third device hears %d %s, and %s for one that does not exist", refused.Code, refused.Body, missing.Body)
	}
	coretest.WantStatus(t, fromPhone.Delete("/notes/"+first.ID).Code, http.StatusNoContent)
	coretest.WantStatus(t, fromTablet.Delete("/notes/"+second.ID).Code, http.StatusNoContent)
	if items := list(t, fromPhone, "?with=tablet1").Items; len(items) != 0 {
		t.Fatalf("still there: %+v", items)
	}
	if taken := h.push.Withdrawn(); !slices.Equal(taken, []string{"note:" + first.ID, "note:" + second.ID}) {
		t.Fatalf("the devices forget %v", taken)
	}
	published := h.events.all()
	want := events.NoteData{NoteID: second.ID, DeviceID: "phone1", RecipientID: "tablet1"}
	if last := published[len(published)-1]; last.Type != events.NoteDeleted || last.Data != want {
		t.Fatalf("published %+v last", last)
	}
}

func TestWhoTakesMessages(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	fromPhone := h.serve(t, phone)
	for recipientID, want := range map[string]int{
		"tablet1": http.StatusCreated,
		"desk1":   http.StatusCreated,
		"rack1":   http.StatusConflict,
		"phone1":  http.StatusUnprocessableEntity,
		"nobody":  http.StatusUnprocessableEntity,
	} {
		if response := fromPhone.Post("/notes", map[string]any{"body": "Milk", "recipientId": recipientID}); response.Code != want {
			t.Errorf("%s answered %d %s, want %d", recipientID, response.Code, response.Body, want)
		}
	}
	if sent := h.push.Sent(); len(sent) != 2 {
		t.Fatalf("pushed %d messages, want 2", len(sent))
	}
	sendTo(t, h.serve(t, rack), "phone1", "I can write")
	sendTo(t, fromPhone, "rack1", "and you hear me")
	coretest.WantStatus(t, h.serve(t, desk).Post("/notes", map[string]any{"body": "Milk", "recipientId": "rack1"}).Code, http.StatusConflict)
	coretest.WantStatus(t, fromPhone.Get("/notes?with=phone1").Code, http.StatusUnprocessableEntity)
}

func TestTheSameMessageAgainIsAnsweredBeforeTheRecipientIsAsked(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	fromPhone := h.serve(t, phone)
	milk := map[string]any{"body": "Milk", "recipientId": "tablet1"}
	first := coretest.Decode[Note](t, fromPhone.Post("/notes", key, milk).Body.Bytes())
	h.devices.Items = nil

	again := fromPhone.Post("/notes", key, milk)
	coretest.WantStatus(t, again.Code, http.StatusCreated)
	if repeated := coretest.Decode[Note](t, again.Body.Bytes()); repeated != first {
		t.Fatalf("answered %+v, want %+v", repeated, first)
	}
	for _, other := range []map[string]any{
		{"body": "Eggs", "recipientId": "tablet1"},
		{"body": "Milk", "recipientId": "desk1"},
	} {
		coretest.WantStatus(t, fromPhone.Post("/notes", key, other).Code, http.StatusConflict)
	}
	if sent := h.push.Sent(); len(sent) != 1 {
		t.Fatalf("pushed %d messages, want 1", len(sent))
	}
}

func TestChatsStandInTheOrderOfTheirLastMessage(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	fromPhone := h.serve(t, phone)
	if got := summary(chatsOf(t, fromPhone)); got != "desk1, tablet1" {
		t.Fatalf("listed %q before the first message", got)
	}
	sendTo(t, fromPhone, "desk1", "to the desk")
	sendTo(t, h.serve(t, tablet), "phone1", "from the tablet")
	if got := summary(chatsOf(t, fromPhone)); got != "tablet1=from the tablet, desk1=to the desk" {
		t.Fatalf("listed %q", got)
	}
	h.devices.Items = slices.DeleteFunc(h.devices.Items, func(device core.Device) bool { return device.ID == "tablet1" })
	chats := chatsOf(t, fromPhone)
	if got := summary(chats); got != "tablet1=from the tablet (silent), desk1=to the desk" || chats[0].DeviceName != "tablet.example.ts.net" {
		t.Fatalf("listed %q after the tablet left, as %s", got, chats[0].DeviceName)
	}
}

func TestOnlyTheRecipientSaysWhatArrived(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	fromPhone, fromTablet := h.serve(t, phone), h.serve(t, tablet)
	lost, arrived := sendTo(t, fromPhone, "tablet1", "lost"), sendTo(t, fromPhone, "tablet1", "arrived")
	h.now = h.now.Add(time.Minute)
	tell := func(api humatest.TestAPI, other string, ids ...string) {
		t.Helper()
		coretest.WantStatus(t, api.Put("/chats/"+other+"/received", map[string]any{"noteIds": ids}).Code, http.StatusNoContent)
	}
	before := len(h.events.all())
	tell(fromPhone, "tablet1", arrived.ID)
	tell(h.serve(t, desk), "phone1", arrived.ID)
	if published := h.events.all(); len(published) != before {
		t.Fatalf("others said that it arrived: %+v", published[before:])
	}
	tell(fromTablet, "phone1", arrived.ID, unknownNote)
	h.now = h.now.Add(time.Minute)
	tell(fromTablet, "phone1", arrived.ID)

	items := list(t, fromPhone, "?with=tablet1").Items
	if at := items[0].DeliveredAt; at == nil || !at.Equal(h.now.Add(-time.Minute)) {
		t.Fatalf("it arrived at %v", at)
	}
	if items[1].ID != lost.ID || items[1].DeliveredAt != nil {
		t.Fatalf("the lost one counts as delivered: %+v", items[1])
	}
	want := events.NoteData{NoteID: arrived.ID, DeviceID: "phone1", RecipientID: "tablet1"}
	if published := h.events.all()[before:]; len(published) != 1 || published[0].Type != events.NoteDelivered || published[0].Data != want {
		t.Fatalf("published %+v", published)
	}
	for _, wrong := range []any{[]string{}, []string{"no id"}, slices.Repeat([]string{unknownNote}, 101)} {
		coretest.WantStatus(t, fromTablet.Put("/chats/phone1/received", map[string]any{"noteIds": wrong}).Code, http.StatusUnprocessableEntity)
	}
}

const (
	hour = time.Hour
	blip = 10 * time.Millisecond
)

func TestAHubThatStartsWaitsBeforeItCleans(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	fromPhone := h.serve(t, phone)
	sendTo(t, fromPhone, "tablet1", "from before a long time off")
	h.now = h.now.Add(2 * abandonedAfter)
	runFor := func(first time.Duration, isDone func() bool) {
		t.Helper()
		ctx, stop := context.WithCancel(t.Context())
		ended := make(chan struct{})
		go func() {
			defer close(ended)
			h.service.cleanEvery(ctx, first, hour)
		}()
		until.True(t, "the cleaning", isDone)
		stop()
		until.Received(t, ended)
	}
	left := func() int { return len(list(t, fromPhone, "?with=tablet1").Items) }

	since := time.Now()
	runFor(tailnetIsKnown, func() bool { return time.Since(since) > 10*blip })
	if left() != 1 {
		t.Fatal("a hub that has just started deleted a chat")
	}
	runFor(blip, func() bool { return left() == 0 })
}

func TestIdsThatNoDatabaseTakesAreNobody(t *testing.T) {
	t.Parallel()
	fromPhone := newHarness(t).serve(t, phone)
	coretest.WantStatus(t, fromPhone.Get("/notes?with=a%00b").Code, http.StatusOK)
	coretest.WantStatus(t, fromPhone.Post("/notes", map[string]any{"body": "Milk", "recipientId": "a\x00b"}).Code, http.StatusUnprocessableEntity)
	coretest.WantStatus(t, fromPhone.Put("/chats/a%00b/received", map[string]any{"noteIds": []string{unknownNote}}).Code, http.StatusNoContent)
}

func TestAChatLeavesWhenBothDevicesAreLongGone(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	const devices = `INSERT INTO devices (id, name, hostname, os, owner_login, addresses, online, removed_at) VALUES
		('phone1', 'phone', 'phone', 'android', 'me@example.com', '{}', false, $1),
		('tablet1', 'tablet', 'tablet', 'android', 'me@example.com', '{}', false, $1),
		('desk1', 'desk', 'desk', 'linux', 'me@example.com', '{}', true, NULL)`
	if _, err := h.database.Exec(t.Context(), devices, h.now); err != nil {
		t.Fatal(err)
	}
	fromPhone := h.serve(t, phone)
	sendTo(t, fromPhone, "tablet1", "both are gone")
	sendTo(t, fromPhone, "desk1", "one is there")
	gone := h.now
	left := func(after time.Duration) string {
		t.Helper()
		h.now = gone.Add(after)
		if err := h.service.clean(t.Context()); err != nil {
			t.Fatal(err)
		}
		return bodies(list(t, fromPhone, "?with=tablet1")) + "|" + bodies(list(t, fromPhone, "?with=desk1"))
	}
	if got := left(abandonedAfter); got != "both are gone|one is there" {
		t.Fatalf("after 90 days %q is left", got)
	}
	if got := left(abandonedAfter + time.Second); got != "|one is there" {
		t.Fatalf("later %q is left", got)
	}
}
