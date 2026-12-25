package notifications

import (
	"io/fs"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/database"
)

func (h *harness) single(t *testing.T, query string) (value string) {
	t.Helper()
	if err := h.database.QueryRow(t.Context(), query).Scan(&value); err != nil {
		t.Fatal(err)
	}
	return value
}

func (h *harness) execute(t *testing.T, statement string, arguments ...any) {
	t.Helper()
	if _, err := h.database.Exec(t.Context(), statement, arguments...); err != nil {
		t.Fatal(err)
	}
}

func TestAnAppIsStoredOnceForEachDevice(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	fromPhone, fromTablet := h.serve(t, phone), h.serve(t, tablet)
	const sources = "SELECT coalesce(string_agg(concat_ws(' ', device_id, app_id, app_name), ', ' ORDER BY device_id, app_name), '') FROM notification_sources"
	mirror(t, fromPhone, phone, map[string]any{"body": "1", "appName": "Chat"})
	mirror(t, fromPhone, phone, map[string]any{"body": "2", "appName": "Chat"})
	renamed := mirror(t, fromPhone, phone, map[string]any{"body": "3", "appName": "New chat"})
	mirror(t, fromTablet, tablet, map[string]any{"body": "4", "appName": "Chat"})
	want := "phone1 com.example.chat Chat, phone1 com.example.chat New chat, tablet1 com.example.chat Chat"
	if got := h.single(t, sources); got != want {
		t.Fatalf("stored %q, want %q", got, want)
	}

	fromPhone.Delete("/notifications/" + renamed.NotificationID)
	if err := h.service.expire(t.Context()); err != nil {
		t.Fatal(err)
	}
	if got, want := h.single(t, sources), "phone1 com.example.chat Chat, tablet1 com.example.chat Chat"; got != want {
		t.Fatalf("kept %q, want %q", got, want)
	}

	h.clock.advance(h.service.retention + time.Hour)
	if err := h.service.expire(t.Context()); err != nil {
		t.Fatal(err)
	}
	if got := h.single(t, sources); got != "" || h.count(t) != 0 {
		t.Fatalf("%q and %d notifications are left", got, h.count(t))
	}
}

func TestWhichNotificationsWereImportedIsForgottenWithThem(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.execute(t, `INSERT INTO tsync_imports (kind, source_id, target_id, outcome, imported_at)
		VALUES ('notifications', 'old', '', 'imported', $1), ('notifications', 'new', '', 'imported', $2), ('files', 'old', '', 'imported', $1)`,
		h.clock.now().Add(-h.service.retention-time.Minute), h.clock.now().Add(-h.service.retention+time.Minute))
	if err := h.service.expire(t.Context()); err != nil {
		t.Fatal(err)
	}
	const kept = "SELECT string_agg(kind || ' ' || source_id, ', ' ORDER BY kind) FROM tsync_imports"
	if got := h.single(t, kept); got != "files old, notifications new" {
		t.Fatalf("kept %q", got)
	}
}

func (h *harness) apply(t *testing.T, statements string) {
	t.Helper()
	connection, err := h.database.Acquire(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Release()
	if _, err := connection.Conn().PgConn().Exec(t.Context(), "BEGIN;"+statements+"COMMIT;").ReadAll(); err != nil {
		t.Fatal(err)
	}
}

func TestStoredNotificationsSurviveTheMoveToSources(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	migrations, err := database.Migrations()
	if err != nil {
		t.Fatal(err)
	}
	read := func(name string) (up, down string) {
		content, err := fs.ReadFile(migrations, name)
		if err != nil {
			t.Fatal(err)
		}
		up, down, _ = strings.Cut(string(content), "-- +goose Down")
		return up, down
	}
	up, down := read("20261226000007_notifications_sources.sql")
	laterUp, laterDown := read("20261226000032_notifications_copies.sql")

	h.apply(t, laterDown)
	h.apply(t, down)
	h.execute(t, `INSERT INTO notifications (device_id, platform, app_id, app_name, title, body, conversation, posted_at, shown_as, silent, dismissed_at)
		SELECT 'phone' || number % 3, 'android', 'com.example.app' || number % 40, CASE WHEN number % 2 = 0 THEN 'App' ELSE '' END, 'Title ' || number,
			E'Caf\\u0065\\u0301 \\u2615 ' || number, 'Family', now() - make_interval(mins => number), CASE WHEN number % 5 = 0 THEN md5(number::text) ELSE '' END,
			number % 7 = 0, CASE WHEN number % 4 = 0 THEN now() END
		FROM generate_series(1, 2000) AS number`)
	const old = `SELECT md5(string_agg(concat_ws('|', id, device_id, platform, app_id, app_name, title, normalize(body, NFC), conversation, posted_at, created_at,
		shown_as, silent, dismissed_at), ',' ORDER BY id)) FROM notifications`
	before := h.single(t, old)

	h.apply(t, up)
	if got := h.single(t, "SELECT count(*)::text FROM notification_sources"); got != "120" {
		t.Fatalf("%s sources, want 120", got)
	}
	if got := h.single(t, strings.Replace(old, "FROM notifications", "FROM (SELECT * FROM notifications JOIN notification_sources AS source (source, device_id, platform, app_id, app_name) ON source.source = notifications.source_id)", 1)); got != before {
		t.Fatal("the update changed a notification")
	}
	h.apply(t, laterUp)
	if page := list(t, h.serve(t, phone), nil); len(page.Items) == 0 || page.Items[0].Title != "Title 2000" {
		t.Fatalf("listed %+v", page.Items)
	}

	h.apply(t, laterDown)
	h.apply(t, down)
	if got := h.single(t, old); got != before {
		t.Fatal("the way back changed a notification")
	}
	h.apply(t, up)
	if got := h.count(t); got != 2000 {
		t.Fatalf("%d notifications in the end", got)
	}
}
