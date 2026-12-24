package notifications

import (
	"fmt"
	"strings"
	"testing"
)

func TestANotificationTakesLittleMoreRoomThanItsText(t *testing.T) {
	t.Parallel()
	const (
		stored    = 3000
		apps      = 40
		mostBytes = 700
	)
	h := newHarness(t)
	api := h.serve(t, phone)
	for first := 1; first <= stored; first += mostInBatch {
		var items []map[string]any
		for sequence := first; sequence < first+mostInBatch; sequence++ {
			items = append(items, item(sequence, map[string]any{
				"appId":   fmt.Sprintf("com.example.app%d", sequence%apps),
				"appName": fmt.Sprintf("App %d", sequence%apps),
				"shownAs": fmt.Sprintf("key %d", sequence),
				"body":    fmt.Sprintf("message %d %s", sequence, strings.Repeat("some words ", sequence%16)),
			}))
		}
		h.mirrorBatch(t, api, phone, h.batch(nil, items...))
	}
	h.execute(t, "UPDATE notifications SET dismissed_at = $1 WHERE abs(hashtext(id::text)) % 10 < 7", h.clock.now())
	h.execute(t, "VACUUM notifications")
	var size int64
	err := h.database.QueryRow(t.Context(),
		"SELECT pg_total_relation_size('notifications') + pg_total_relation_size('notification_sources')").Scan(&size)
	if err != nil {
		t.Fatal(err)
	}
	each := size / stored
	t.Logf("%d notifications take %d bytes with their indexes, %d each", stored, size, each)
	if got := h.count(t); got != stored || each > mostBytes {
		t.Fatalf("%d notifications take %d bytes each, want %d with at most %d", got, each, stored, mostBytes)
	}
}
