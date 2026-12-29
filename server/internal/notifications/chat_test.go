package notifications

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
)

func (h *harness) chatOf(t *testing.T, notificationID string) []string {
	t.Helper()
	response := h.serve(t, tablet).Get("/notifications/" + notificationID + "/chat")
	coretest.WantStatus(t, response.Code, http.StatusOK)
	lines := []string{}
	for _, line := range coretest.Decode[Chat](t, response.Body.Bytes()).Items {
		lines = append(lines, line.Sender+": "+line.Body)
	}
	return lines
}

func TestTheChatOfANotificationHasItsLastLines(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	var items []map[string]any
	for sequence := 1; sequence <= mostLines+2; sequence++ {
		name := fmt.Sprintf("Family (%d messages)", sequence)
		items = append(items, h.chat(sequence, name+": Ann", fmt.Sprintf("line %d", sequence), map[string]any{"conversation": name}))
		h.clock.advance(1)
	}
	items = append(items,
		h.chat(20, "Friends: Ann", "in another chat of the same entry", map[string]any{"conversation": "Friends"}),
		h.chat(21, "Family: Ann", "in another entry", map[string]any{"conversation": "Family", "shownAs": "another"}),
		item(22, map[string]any{"body": "alone"}),
	)
	results := h.mirrorBatch(t, h.serve(t, phone), phone, h.batch(nil, items...)).Results
	h.mirrorBatch(t, h.serve(t, tablet), tablet, h.batch(nil, h.chat(1, "Family: Ann", "on another device", map[string]any{"conversation": "Family"})))

	want := []string{"Ann: line 3", "Ann: line 4", "Ann: line 5", "Ann: line 6", "Ann: line 7", "Ann: line 8"}
	if got := h.chatOf(t, results[0].NotificationID); !slices.Equal(got, want) {
		t.Errorf("the chat is %q, want %q", got, want)
	}
	if got := h.chatOf(t, results[len(results)-1].NotificationID); len(got) != 0 {
		t.Errorf("a notification of no chat has %q", got)
	}
}

func TestTwoPeopleInOneEntryAreTwoChats(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	alone := map[string]any{"conversation": ""}
	results := h.mirrorBatch(t, h.serve(t, phone), phone, h.batch(nil,
		h.chat(1, "Ann", "from Ann", alone), h.chat(2, "Ben", "from Ben", alone), h.chat(3, "Ann", "from Ann again", alone),
	)).Results
	if got, want := h.chatOf(t, results[0].NotificationID), []string{"Ann: from Ann", "Ann: from Ann again"}; !slices.Equal(got, want) {
		t.Errorf("the chat is %q, want %q", got, want)
	}
}

func TestTheLinesOfOneEntryShareAnIDUntilTheyAreRead(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	h.mirrorBatch(t, api, phone, h.batch(nil,
		h.chat(1, "Ann", "first", nil), h.chat(2, "Ann", "second", nil),
		h.chat(3, "Ann", "in another entry", map[string]any{"shownAs": "another"}),
		h.chat(4, "Mail", "3 new mails", map[string]any{"shownAs": "mail", "distinct": false}),
	))
	h.mirrorBatch(t, h.serve(t, tablet), tablet, h.batch(nil, h.chat(1, "Ann", "on another device", nil)))
	h.mirrorBatch(t, api, phone, h.batch(nil, h.chat(5, "Ann", "third", nil)))
	h.removedAt(t, api, phone, 0, familyChat)
	h.clock.advance(1)
	h.mirrorBatch(t, api, phone, h.batch(nil, h.chat(6, "Ann", "after it was read", nil)))

	chats := map[string][]string{}
	for _, item := range list(t, api, nil).Items {
		if strings.Contains(item.ChatID, familyChat) {
			t.Errorf("the id %q shows the name of the entry", item.ChatID)
		}
		chats[item.ChatID] = append(chats[item.ChatID], item.Body)
	}
	got := []string{}
	for _, lines := range chats {
		slices.Sort(lines)
		got = append(got, strings.Join(lines, ","))
	}
	slices.Sort(got)
	want := []string{"3 new mails", "after it was read", "first,second,third", "in another entry", "on another device"}
	if !slices.Equal(got, want) || !slices.Equal(chats[""], []string{"3 new mails"}) {
		t.Errorf("the chats are %q, want %q", got, want)
	}
}
