package notifications

import (
	"maps"
	"testing"
)

func TestTheNameOfAnAppComesFromItsNotificationsOrTheStore(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.store.answer(chatDetails, nil)
	api := h.serve(t, phone)
	wantNames := func(want map[string]string) {
		t.Helper()
		got, err := h.service.NamesOf(t.Context(), []string{"com.example.chat", "com.example.unknown"})
		if err != nil || !maps.Equal(got, want) {
			t.Fatalf("names = %v, %v, want %v", got, err, want)
		}
	}
	wantNames(map[string]string{})
	mirror(t, api, phone, nil)
	if err := h.service.apps.lookUp(t.Context(), "com.example.chat"); err != nil {
		t.Fatal(err)
	}
	wantNames(map[string]string{"com.example.chat": "Chat Messenger"})
	mirror(t, api, phone, map[string]any{"body": "Named", "appName": "My chat"})
	mirror(t, api, phone, map[string]any{"body": "Not named"})
	wantNames(map[string]string{"com.example.chat": "My chat"})
}
