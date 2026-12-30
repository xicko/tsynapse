package push

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"
	"github.com/xicko/tsynapse/server/internal/wording"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
)

func (h *harness) unreadOn(t *testing.T, deviceID string) UnreadMessages {
	t.Helper()
	response := coretest.Serve(t, h.Service, identity.Caller{DeviceID: deviceID}).Get("/devices/" + deviceID + "/unread-messages")
	coretest.WantStatus(t, response.Code, http.StatusOK)
	var unread UnreadMessages
	if err := json.Unmarshal(response.Body.Bytes(), &unread); err != nil {
		t.Fatal(err)
	}
	return unread
}

func unreadKeys(unread UnreadMessages) []string {
	keys := []string{}
	for _, one := range unread.Items {
		keys = append(keys, one.Data[keyKey])
	}
	return keys
}

func TestAPhoneCanAskForWhatItShouldShow(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.registerDrawing(t, map[string]string{"n1": "phone", "n2": "tablet"})
	running.start(t)
	sent := 0
	push := func(phones int, one core.Message) {
		running.push(t, one)
		sent += phones
		until.True(t, one.Title.String(), func() bool { return len(running.shown()) == sent })
	}
	push(2, core.Message{Title: wording.AsIs("Approve"), Key: "approval:1", EndsAt: time.Now().Add(time.Hour), Data: map[string]string{approvalData: "1"}, Urgent: true})
	push(2, core.Message{Title: wording.AsIs("Note"), Body: wording.AsIs("Buy milk"), Key: "note:1", Category: "note"})
	push(2, core.Message{Title: wording.AsIs("Read"), Key: "note:2"})
	push(2, core.Message{Title: wording.AsIs("Answered"), Key: "approval:2"})
	push(1, core.Message{Title: wording.AsIs("Only there"), Key: "note:3", OnlyDeviceID: "n2"})
	push(2, core.Message{Title: wording.AsIs("Its original is here"), Key: "notification:2", GivesWay: true})
	push(2, core.Message{Title: wording.AsIs("Ann"), Key: "notification:1", GivesWay: true, Urgent: true})
	push(2, core.Message{Title: wording.AsIs("Failed"), Key: "job:1"})
	push(2, core.Message{Title: wording.AsIs("Note"), Body: wording.AsIs("Buy bread"), Key: "note:1", Category: "note"})

	reads(t, coretest.Serve(t, running.Service, identity.Caller{DeviceID: "n2"}), "n2", "note:2")
	running.Withdraw("approval:2")
	running.WithdrawFrom("n1", "notification:2")
	until.True(t, "forgetting what was read", func() bool {
		return slices.Equal(unreadKeys(running.unreadOn(t, "n1")), []string{"approval:1", "note:1", "job:1", "notification:1"})
	})
	unread := running.unreadOn(t, "n1")
	note, received := unread.Items[1], running.shown()
	if !maps.Equal(note.Data, received[len(received)-1].Data) || time.Since(note.SentAt).Abs() > time.Minute || unread.KnownSince.After(note.SentAt) {
		t.Fatalf("%+v is not what Firebase carried, known since %s", note, unread.KnownSince)
	}
	if ends := unread.Items[0].Data[endsInKey]; ends == "" {
		t.Fatal("a request does not say when it ends")
	}
	other := coretest.Serve(t, running.Service, identity.Caller{DeviceID: "n2"})
	coretest.WantStatus(t, other.Get("/devices/n1/unread-messages").Code, http.StatusForbidden)
	running.finish(t)
}

func TestWhatIsOverIsNoLongerUnread(t *testing.T) {
	t.Parallel()
	now := time.Now()
	kept := newLedger(func() time.Time { return now })
	for index := range mostUnread + 5 {
		kept.begin(phone("n1"), message{Message: core.Message{Key: fmt.Sprint("notification:", index), GivesWay: true, ExpiresAt: now.Add(time.Hour)}})
	}
	kept.begin(phone("n1"), message{Message: core.Message{Key: "note:1", ExpiresAt: now.Add(2 * time.Hour)}})
	kept.begin(phone("n1"), message{Message: core.Message{Key: "ends", Body: wording.AsIs("secret"), ExpiresAt: now.Add(3 * time.Hour), EndsAt: now.Add(time.Hour)}})
	if unread := kept.unreadOn("n1"); len(unread) != mostUnread || unread[0].GivesWay || unread[1].GivesWay {
		t.Fatalf("%d are unread, first %+v", len(unread), unread[0])
	}
	now = now.Add(time.Hour)
	if unread := kept.unreadOn("n1"); len(unread) != 1 || unread[0].Key != "note:1" {
		t.Fatalf("after an hour %+v", unread)
	}
	kept.withdraw(nil)
	if held := kept.sent["ends"].holders[phone("n1")]; held.Body.String() != "" {
		t.Fatal("the text of a message that is over stays in memory")
	}
	kept.withdraw([]string{"ends"})
	if holders, _ := kept.holdersOf([]string{"ends"}); len(holders) != 1 {
		t.Fatal("a message that is over cannot be taken back any more")
	}
}

func TestOnlyAnOpenedMessageCountsAsOpened(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	var opened []string
	running.TellOpened(func(_ context.Context, keys []string) error {
		opened = append(opened, keys...)
		return nil
	})
	response := coretest.Serve(t, running.Service, identity.Caller{DeviceID: "n1"}).Post("/devices/n1/read-messages", map[string]any{"items": []map[string]any{
		{"key": "notification:1", "id": "", "withEarlier": true},
		{"key": "notification:2", "id": ""},
		{"key": "notification:3", "id": "m3", "withEarlier": true},
	}})
	coretest.WantStatus(t, response.Code, http.StatusNoContent)
	if !slices.Equal(opened, []string{"notification:1"}) {
		t.Fatalf("told that %v were opened", opened)
	}
}
