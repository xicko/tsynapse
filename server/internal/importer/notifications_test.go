package importer

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/importer/tsync"
	"github.com/xicko/tsynapse/server/internal/notifications"
)

func (w *world) executeWithSource(deviceID, appID, statement string, arguments ...any) {
	w.t.Helper()
	var sourceID int64
	err := w.fixture.Dependencies.Database.QueryRow(w.t.Context(), `INSERT INTO notification_sources (id, device_id, platform, app_id, app_name)
		VALUES (notification_source_id($1, 'android', $2, ''), $1, 'android', $2, '') RETURNING id`, deviceID, appID).Scan(&sourceID)
	if err != nil {
		w.t.Fatal(err)
	}
	w.execute(statement, append([]any{sourceID}, arguments...)...)
}

func TestImportedNotificationsAreListedWhereTheyBelong(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	now := time.Now().UTC().Truncate(time.Millisecond)
	w.executeWithSource(phoneID, "org.example.mail", `INSERT INTO notifications (source_id, id, title, posted_at, created_at) VALUES ($1, $2, 'between', $3, $3)`,
		core.IDAt(now.Add(-90*time.Minute)), now.Add(-90*time.Minute))
	full := notification(now.Add(-2*time.Hour), " ", "short")
	full["android"].(bson.M)["titleBig"], full["android"].(bson.M)["bigText"], full["android"].(bson.M)["conversationTitle"] = "older", "the whole text", "family"
	w.insert(tsync.Notifications, notification(now.Add(-time.Hour), "newer", "text"), full)
	w.run()
	api := coretest.Serve(t, notifications.New(w.fixture.Dependencies), coretest.Caller)
	listed := coretest.Decode[struct {
		Items []notifications.Notification `json:"items"`
	}](t, api.Get("/notifications").Body.Bytes())
	titles := []string{}
	for _, item := range listed.Items {
		titles = append(titles, item.Title)
	}
	if strings.Join(titles, ",") != "newer,between,older" {
		t.Fatalf("the hub lists %v", titles)
	}
	oldest := listed.Items[2]
	if oldest.Body != "the whole text" || oldest.Conversation != "family" || oldest.DeviceID != phoneID || !oldest.PostedAt.Equal(now.Add(-2*time.Hour)) {
		t.Errorf("a notification became %+v", oldest)
	}
	if sent := w.fixture.Push.Sent(); len(sent) != 0 {
		t.Errorf("the import pushed %d messages", len(sent))
	}
}

func TestANotificationThatBothSystemsHaveIsNotDoubled(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	posted := time.Now().Add(-time.Hour).UTC().Truncate(time.Millisecond)
	long := strings.Repeat("é", 300)
	w.executeWithSource(phoneID, "Org.Example.Chat", `INSERT INTO notifications (source_id, title, body, posted_at) VALUES ($1, 'both', $2, $3)`, long, posted)
	w.insert(tsync.Notifications,
		notification(posted, "both", long),
		notification(posted, "only tsync", long),
		notification(posted, "only tsync", long),
		notification(posted.Add(time.Millisecond), "both", long),
	)
	want := counts{found: 4, imported: 2, present: 2}
	for _, world := range []*world{w.dry(), w} {
		if got := countsOf(world.run())[kindNotifications]; got != want {
			t.Errorf("counted %+v, want %+v", got, want)
		}
	}
	if got := w.count("SELECT count(*) FROM notifications"); got != 3 {
		t.Errorf("there are %d notifications, want 3", got)
	}
}

func TestAnImpossibleTimeDoesNotBreakTheList(t *testing.T) {
	own := time.Local
	defer func() { time.Local = own }()
	time.Local = time.FixedZone("west", -8*60*60)
	w := newWorld(t)
	at := time.Now().Add(-time.Hour).Truncate(time.Millisecond)
	const afterTheYear9999 = 253402300801000
	for _, moment := range []any{int64(afterTheYear9999), "9999-12-31T23:59:59-08:00"} {
		odd := notification(at, "a title", "a text")
		odd["android"].(bson.M)["timestamp"] = moment
		w.insert(tsync.Notifications, odd)
	}
	w.run()
	response := coretest.Serve(t, notifications.New(w.fixture.Dependencies), coretest.Caller).Get("/notifications")
	coretest.WantStatus(t, response.Code, http.StatusOK)
	if w.count("SELECT count(*) FROM notifications WHERE posted_at = $1", at) != 1 {
		t.Error("the time at which tsync received it was not used")
	}
}

func TestUntidyNotifications(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	at := time.Now().Add(-time.Hour).UTC().Truncate(time.Millisecond)
	with := func(id string, changes bson.M) bson.M {
		document := notification(at, "title "+id, "text")
		document["_id"] = id
		return changed(document, changes)
	}
	content := func(fields bson.M) bson.M {
		return bson.M{"android": fields}
	}
	w.insert(tsync.Notifications,
		with("bytes", content(bson.M{"packageName": "org.example.a", "title": "a\x00b", "text": strings.Repeat("ü", 20000)})),
		with("only text", content(bson.M{"packageName": "org.example.b", "text": bson.M{"odd": true}, "timestamp": "never"})),
		with("future", bson.M{"createdAt": at.Add(1000 * time.Hour)}),
		with("text time", bson.M{"createdAt": at.Format("2006-01-02 15:04:05"), "tailscaleId": stranger}),
		with("nobody", bson.M{"tailscaleId": nil}),
		with("long app", content(bson.M{"packageName": strings.Repeat("a", 400)})),
		with("no app", content(bson.M{"title": "x"})),
		with("no content", bson.M{"android": nil}),
		with("windows", bson.M{"type": "windows"}),
		with("no time", bson.M{"createdAt": nil, "timestamp": nil, "android": bson.M{"packageName": "org.example.c"}}),
	)
	planned, report := w.dry().run(), w.run()
	want := counts{found: 10, imported: 6, skipped: 4}
	if countsOf(planned)[kindNotifications] != want || countsOf(report)[kindNotifications] != want {
		t.Fatalf("planned %+v, counted %+v, want %+v", countsOf(planned)[kindNotifications], countsOf(report)[kindNotifications], want)
	}
	for id, reason := range map[string]string{
		"no app": "which app", "no content": "which app", "windows": "no such kind", "no time": "no time",
	} {
		w.wantSkipped(report, kindNotifications, id, reason)
	}
	stored := "SELECT count(*) FROM notifications JOIN notification_sources AS source ON source.id = notifications.source_id WHERE "
	target := " AND notifications.id::text = (SELECT target_id FROM tsync_imports WHERE source_id = $1)"
	for query, id := range map[string]string{
		"title = 'ab' AND char_length(body) = 10000":                          "bytes",
		"title = '' AND body = '' AND posted_at > now() - interval '2 hours'": "only text",
		"created_at <= now()":            "future",
		"device_id = '" + stranger + "'": "text time",
		"device_id = 'unknown'":          "nobody",
		"char_length(app_id) = 255":      "long app",
	} {
		if w.count(stored+query+target, id) != 1 {
			t.Errorf("%s was not imported as expected", id)
		}
	}
}
