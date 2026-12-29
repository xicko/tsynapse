package notifications

import (
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
)

func TestListPagesWhileNotificationsArrive(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	for _, body := range []string{"1", "2", "3", "4", "5"} {
		mirror(t, api, phone, map[string]any{"body": body})
	}

	first := list(t, api, url.Values{"limit": {"2"}})
	mirror(t, api, phone, map[string]any{"body": "6"})
	second := list(t, api, url.Values{"limit": {"2"}, "cursor": {first.NextCursor}})
	last := list(t, api, url.Values{"limit": {"2"}, "cursor": {second.NextCursor}})
	if got := bodies(first) + "|" + bodies(second) + "|" + bodies(last); got != "5,4|3,2|1" || last.NextCursor != "" {
		t.Fatalf("paged %s, then cursor %q", got, last.NextCursor)
	}
	if got := bodies(list(t, api, nil)); got != "6,5,4,3,2,1" {
		t.Fatalf("listed %s", got)
	}
}

func TestListFilters(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	fromPhone, fromTablet := h.serve(t, phone), h.serve(t, tablet)
	mirror(t, fromPhone, phone, map[string]any{"body": "1", "postedAt": "2030-05-01T08:00:00Z"})
	mirror(t, fromPhone, phone, map[string]any{"body": "2", "postedAt": "2030-05-01T09:00:00Z", "appId": "com.example.mail"})
	mirror(t, fromTablet, tablet, map[string]any{"body": "3", "postedAt": "2030-05-01T19:00:00+09:00", "platform": "linux", "appId": "mail"})

	for query, want := range map[string]string{
		"":                                  "3,2,1",
		"deviceId=phone1":                   "2,1",
		"deviceId=phone1&deviceId=tablet1":  "3,2,1",
		"deviceId=unknown":                  "",
		"platform=linux":                    "3",
		"platform=macos":                    "",
		"appId=com.example.mail":            "2",
		"appId=COM.Example.Mail":            "2",
		"appId=com.example":                 "",
		"since=2030-05-01T09:00:00Z":        "3,2",
		"until=2030-05-01T09:00:00Z":        "2,1",
		"since=2030-05-01T17:30:00%2B08:00": "3",
		"since=2030-05-02T00:00:00Z":        "",
		"deviceId=phone1&until=2030-05-01T08:30:00Z&platform=android&search=ann": "1",
	} {
		values, err := url.ParseQuery(query)
		if err != nil {
			t.Fatal(err)
		}
		if got := bodies(list(t, fromPhone, values)); got != want {
			t.Errorf("%q listed %q, want %q", query, got, want)
		}
	}
	for _, query := range []string{"platform=beos", "limit=0", "limit=101", "since=today", "sort=title"} {
		if code := fromPhone.Get("/notifications?" + query).Code; code != http.StatusUnprocessableEntity {
			t.Errorf("%q answered %d", query, code)
		}
	}
	coretest.WantStatus(t, fromPhone.Get("/notifications?cursor=broken!").Code, http.StatusBadRequest)
}

func TestSearchTakesWildcardsLiterally(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	for _, body := range []string{"50% off", "50 euro off", "snake_case", "snakeXcase", `C:\Temp`, "C:Temp", "Ваша СКИДКА", "Café"} {
		mirror(t, api, phone, map[string]any{"body": body, "title": "", "conversation": "Shop"})
	}
	mirror(t, api, phone, map[string]any{"body": "elsewhere", "title": "Parcel", "conversation": "Courier", "appName": "Post", "appId": "com.example.parcels"})

	for search, want := range map[string]string{
		"50%":              "50% off",
		"%":                "50% off",
		"0%off":            "",
		"50% o":            "50% off",
		"snake_case":       "snake_case",
		"_":                "snake_case",
		`\`:                `C:\Temp`,
		`c:\temp`:          `C:\Temp`,
		`\%`:               "",
		"SNAKEX":           "snakeXcase",
		" 50 euro ":        "50 euro off",
		"скидка":           "Ваша СКИДКА",
		"CAFE\u0301":       "Café",
		"parcel":           "elsewhere",
		"courier":          "elsewhere",
		"post":             "elsewhere",
		"example.parcels":  "elsewhere",
		"Parcel elsewhere": "",
		"50%\x00":          "50% off",
		"\xff":             "",
	} {
		if got := bodies(list(t, api, url.Values{"search": {search}})); got != want {
			t.Errorf("searching %q found %q, want %q", search, got, want)
		}
	}
	if got := len(list(t, api, url.Values{"search": {"  "}}).Items); got != 9 {
		t.Errorf("a blank search found %d", got)
	}
}

func TestSearchReadsAMonthInAMoment(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	mirror(t, api, phone, map[string]any{"appId": "com.example.app", "body": "the only one with a needle"})
	_, err := h.database.Exec(t.Context(), `INSERT INTO notifications (source_id, title, body, posted_at)
		SELECT id, 'Number ' || number, repeat(md5(number::text), 5), now() FROM notification_sources, generate_series(1, 9000) AS number`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.database.Exec(t.Context(), "VACUUM ANALYZE notifications"); err != nil {
		t.Fatal(err)
	}
	started := time.Now()
	if got := bodies(list(t, api, url.Values{"search": {"Needle"}})); got != "the only one with a needle" {
		t.Fatalf("found %q", got)
	}
	if took := time.Since(started); took > 2*time.Second {
		t.Fatalf("the search took %s", took)
	}
}

func TestSearchFindsAnAppByItsNameAndItsPackage(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	mirror(t, api, phone, map[string]any{"body": "named", "appId": "com.example.parcels", "appName": "Cafe\u0301 Post"})
	mirror(t, api, phone, map[string]any{"body": "other", "appId": "com.example.mail", "appName": "Mail"})
	for search, want := range map[string]string{"CAF\u00c9 p": "named", "e.parc": "named", "com.example": "other,named", "mail": "other"} {
		if got := bodies(list(t, api, url.Values{"search": {search}})); got != want {
			t.Errorf("searching %q found %q, want %q", search, got, want)
		}
	}
	if got := list(t, api, url.Values{"search": {"parcels"}}).Items[0].AppName; got != "Cafe\u0301 Post" {
		t.Errorf("the app is called %q", got)
	}
}

func TestGetNotification(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	mirror(t, api, phone, map[string]any{"body": "another"})
	wanted := mirror(t, api, phone, map[string]any{"body": "wanted"})

	response := h.serve(t, tablet).Get("/notifications/" + wanted.NotificationID)
	coretest.WantStatus(t, response.Code, http.StatusOK)
	found := coretest.Decode[Notification](t, response.Body.Bytes())
	if listed := list(t, api, nil).Items[0]; !reflect.DeepEqual(found, listed) || found.Body != "wanted" {
		t.Fatalf("read %+v, listed %+v", found, listed)
	}
	coretest.WantStatus(t, api.Get("/notifications/"+uuid.NewString()).Code, http.StatusNotFound)
	coretest.WantStatus(t, api.Get("/notifications/1").Code, http.StatusUnprocessableEntity)
	coretest.WantStatus(t, api.Delete("/notifications/"+wanted.NotificationID).Code, http.StatusNoContent)
	coretest.WantStatus(t, api.Get("/notifications/"+wanted.NotificationID).Code, http.StatusNotFound)
}

func TestDeleteNotification(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	kept := mirror(t, api, phone, map[string]any{"body": "kept"})
	removed := mirror(t, api, phone, map[string]any{"body": "removed"})

	response := h.serve(t, tablet).Delete("/notifications/" + removed.NotificationID)
	coretest.WantStatus(t, response.Code, http.StatusNoContent)
	if page := list(t, api, nil); len(page.Items) != 1 || page.Items[0].ID != kept.NotificationID {
		t.Fatalf("listed %+v", page.Items)
	}
	if published := h.Events.Published(); published[len(published)-1] != events.NotificationDeleted {
		t.Fatalf("other pages hear %v", published)
	}
	if taken := h.Push.Withdrawn(); !slices.Equal(taken, []string{pushKey(uuid.MustParse(removed.NotificationID))}) {
		t.Fatalf("the phones forget %v", taken)
	}
	coretest.WantStatus(t, api.Delete("/notifications/"+removed.NotificationID).Code, http.StatusNotFound)
	coretest.WantStatus(t, api.Delete("/notifications/"+uuid.NewString()).Code, http.StatusNotFound)
	coretest.WantStatus(t, api.Delete("/notifications/1").Code, http.StatusUnprocessableEntity)
}

func TestASelectionOfNotificationsIsDeletedAtOnce(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	kept := mirror(t, api, phone, map[string]any{"body": "kept"})
	first := mirror(t, api, phone, map[string]any{"body": "first"})
	second := mirror(t, api, phone, map[string]any{"body": "second"})

	chosen := []string{first.NotificationID, second.NotificationID, uuid.NewString()}
	coretest.WantStatus(t, api.Post("/notification-deletions", map[string]any{"notificationIds": append(chosen, "nothing")}).Code, http.StatusUnprocessableEntity)
	coretest.WantStatus(t, api.Post("/notification-deletions", map[string]any{"notificationIds": []string{}}).Code, http.StatusUnprocessableEntity)
	coretest.WantStatus(t, api.Post("/notification-deletions", map[string]any{"notificationIds": chosen}).Code, http.StatusNoContent)
	if page := list(t, api, nil); len(page.Items) != 1 || page.Items[0].ID != kept.NotificationID {
		t.Fatalf("listed %+v", page.Items)
	}
	taken := h.Push.Withdrawn()
	slices.Sort(taken)
	want := []string{pushKey(uuid.MustParse(first.NotificationID)), pushKey(uuid.MustParse(second.NotificationID))}
	slices.Sort(want)
	if !slices.Equal(taken, want) {
		t.Fatalf("the phones forget %v, want %v", taken, want)
	}
	coretest.WantStatus(t, api.Post("/notification-deletions", map[string]any{"notificationIds": chosen}).Code, http.StatusNoContent)
}

func TestOldNotificationsAreDeleted(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	mirror(t, api, phone, map[string]any{"body": "old", "postedAt": "2031-01-01T00:00:00Z"})
	h.clock.advance(time.Hour)
	mirror(t, api, phone, map[string]any{"body": "young", "postedAt": "2020-01-01T00:00:00Z"})
	h.clock.advance(h.service.retention - time.Minute)

	h.run(t)
	until.True(t, "the old notification is deleted", func() bool { return h.count(t) == 1 })
	if got := bodies(list(t, api, nil)); got != "young" {
		t.Fatalf("kept %q", got)
	}
	until.True(t, "the memory of repeats is cleared", func() bool {
		var remembered int
		err := h.database.QueryRow(t.Context(), "SELECT count(*) FROM recent_notifications").Scan(&remembered)
		return err == nil && remembered == 0
	})
}

func TestExpiryRepeatsAndSurvivesFailures(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	if _, err := h.database.Exec(t.Context(), "ALTER TABLE notifications RENAME TO hidden"); err != nil {
		t.Fatal(err)
	}
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		h.service.repeat(t.Context(), 10*time.Millisecond, h.service.expire)
	}()
	t.Cleanup(func() { until.Received(t, finished) })
	until.True(t, "a failure is logged", func() bool { return h.logs.String() != "" })
	if _, err := h.database.Exec(t.Context(), "ALTER TABLE hidden RENAME TO notifications"); err != nil {
		t.Fatal(err)
	}

	mirror(t, api, phone, nil)
	if h.count(t) != 1 {
		t.Fatal("a new notification was deleted")
	}
	h.clock.advance(h.service.retention + time.Second)
	until.True(t, "a later round deletes the notification", func() bool { return h.count(t) == 0 })
}

func TestRunRefusesARetentionThatDeletesEverything(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	mirror(t, h.serve(t, phone), phone, nil)
	for _, retention := range []time.Duration{0, -time.Hour} {
		h.Dependencies.Config.NotificationRetention = retention
		if err := h.newService().Run(t.Context()); err == nil {
			t.Fatalf("Run() accepted a retention of %s", retention)
		}
	}
	if h.count(t) != 1 {
		t.Fatal("the notification was deleted")
	}
}
