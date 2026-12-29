package notifications

import (
	"context"
	"net/http"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/xicko/tsynapse/server/internal/until"
	"github.com/xicko/tsynapse/server/internal/wording"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
)

func TestMirrorStoresPublishesAndPushes(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)

	result := mirror(t, api, phone, map[string]any{"appName": "Chat"})
	wantOutcome(t, result, outcomeStored)

	page := list(t, api, nil)
	want := Notification{
		NotificationContent: NotificationContent{
			Platform: "android", AppID: "com.example.chat", AppName: "Chat", Title: "Ann", Body: "See you at six",
			Conversation: "Family", PostedAt: time.Date(2030, 5, 1, 11, 59, 58, 0, time.UTC),
		},
		ID:       result.NotificationID,
		DeviceID: phone.DeviceID,
	}
	if len(page.Items) != 1 || !reflect.DeepEqual(page.Items[0], want) {
		t.Fatalf("listed %+v, want %+v", page.Items, want)
	}
	if published := h.Events.Published(); len(published) != 1 || published[0] != events.NotificationCreated {
		t.Fatalf("published %v", published)
	}
	sent := h.Push.Sent()
	wantMessage := core.Message{
		Title: wording.AsIs("phone: Chat"), Body: wording.AsIs("Ann\nSee you at six"), Category: "notification", Urgent: true, GivesWay: true, OnComputers: true,
		Key:             "notification:" + result.NotificationID,
		Bundle:          phone.DeviceID + "/android/com.example.chat",
		HappenedAt:      want.PostedAt,
		ExpiresAt:       h.clock.now().Add(copyUsefulFor),
		Data:            map[string]string{"notificationId": result.NotificationID, "deviceId": phone.DeviceID},
		ExcludeDeviceID: phone.DeviceID,
		AlreadyShownOn:  []string{phone.DeviceID},
	}
	if len(sent) != 1 || !reflect.DeepEqual(sent[0], wantMessage) {
		t.Fatalf("pushed %+v, want %+v", sent, wantMessage)
	}
}

func TestMirrorAcceptsOnlyTheDeviceItself(t *testing.T) {
	t.Parallel()
	h := newHarness(t)

	response := h.serve(t, tablet).Post("/devices/"+phone.DeviceID+"/notifications", message(nil))
	coretest.WantStatus(t, response.Code, http.StatusForbidden)
	if h.count(t) != 0 || len(h.Events.Published()) != 0 || len(h.Push.Sent()) != 0 {
		t.Fatal("another device mirrored a notification for the phone")
	}
}

func TestMirrorDropsRepeats(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	fromPhone, fromTablet := h.serve(t, phone), h.serve(t, tablet)

	wantOutcome(t, mirror(t, fromPhone, phone, nil), outcomeStored)
	h.clock.advance(29 * time.Second)
	wantOutcome(t, mirror(t, fromPhone, phone, map[string]any{"postedAt": "2030-05-01T12:00:27Z"}), outcomeDuplicate)
	if len(h.Events.Published()) != 1 || len(h.Push.Sent()) != 1 {
		t.Fatal("a repeat was published or pushed")
	}

	wantOutcome(t, mirror(t, fromTablet, tablet, nil), outcomeStored)
	for _, change := range []map[string]any{
		{"title": "Bob"}, {"body": "See you at seven"}, {"conversation": "Work"}, {"appId": "com.example.mail"},
		{"title": "Ann See", "body": "you at six"},
	} {
		wantOutcome(t, mirror(t, fromPhone, phone, change), outcomeStored)
	}

	wantOutcome(t, mirror(t, fromPhone, phone, map[string]any{"postedAt": "2030-05-01T12:00:28Z"}), outcomeStored)
}

func TestMirrorStoresEqualNotificationsThatArriveTogether(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	for _, postedAt := range []string{"2030-05-01T08:00:00Z", "2030-05-01T11:00:00Z", "2030-05-01T09:30:00Z"} {
		wantOutcome(t, mirror(t, api, phone, map[string]any{"postedAt": postedAt}), outcomeStored)
	}
	h.service.announcer.missed.End()
	if h.count(t) != 3 || len(h.Events.Published()) != 3 || len(h.Push.Sent()) != 3 {
		t.Fatal("a notification that waited on the phone was lost")
	}
}

func TestMirrorStoresANotificationSentAgainOnlyOnce(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	wantOutcome(t, mirror(t, api, phone, nil), outcomeStored)
	for range 3 {
		h.clock.advance(8 * time.Hour)
		if err := h.service.expire(t.Context()); err != nil {
			t.Fatal(err)
		}
		wantOutcome(t, mirror(t, api, phone, nil), outcomeDuplicate)
	}
	if h.count(t) != 1 || len(h.Events.Published()) != 1 || len(h.Push.Sent()) != 1 {
		t.Fatal("a notification was stored or pushed again after its answer was lost")
	}
}

func TestMirrorDropsRepeatsAfterARestart(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	wantOutcome(t, mirror(t, h.serve(t, phone), phone, nil), outcomeStored)
	h.service = h.newService()
	wantOutcome(t, mirror(t, h.serve(t, phone), phone, nil), outcomeDuplicate)
}

func TestMirrorDropsRepeatsOfADeletedNotification(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	stored := mirror(t, api, phone, nil)
	coretest.WantStatus(t, api.Delete("/notifications/"+stored.NotificationID).Code, http.StatusNoContent)

	h.clock.advance(repeatWindow - time.Second)
	if err := h.service.expire(t.Context()); err != nil {
		t.Fatal(err)
	}
	wantOutcome(t, mirror(t, api, phone, nil), outcomeDuplicate)
	h.clock.advance(time.Second)
	wantOutcome(t, mirror(t, api, phone, nil), outcomeDuplicate)
	if h.count(t) != 0 || len(h.Events.Published()) != 2 || len(h.Push.Sent()) != 1 {
		t.Fatal("a deleted notification came back")
	}
	wantOutcome(t, mirror(t, api, phone, map[string]any{"postedAt": "2030-05-01T12:00:28Z"}), outcomeStored)
}

func TestMirrorAcceptsARetryAfterAFailure(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	if _, err := h.database.Exec(t.Context(), "ALTER TABLE notifications ADD CONSTRAINT refused CHECK (title <> 'Ann')"); err != nil {
		t.Fatal(err)
	}
	response := api.Post("/devices/"+phone.DeviceID+"/notifications", message(nil))
	coretest.WantStatus(t, response.Code, http.StatusInternalServerError)
	if _, err := h.database.Exec(t.Context(), "ALTER TABLE notifications DROP CONSTRAINT refused"); err != nil {
		t.Fatal(err)
	}
	wantOutcome(t, mirror(t, api, phone, nil), outcomeStored)
}

func TestMirrorStoresOneOfRacingRepeats(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	first := h.serve(t, phone)
	h.service = h.newService()
	second := h.serve(t, phone)

	const rounds, racers = 12, 8
	for round := range rounds {
		h.clock.advance(betweenLive)
		outcomes := make(chan string, racers)
		start := make(chan struct{})
		var racing sync.WaitGroup
		for racer := range racers {
			api := first
			if racer%2 == 1 {
				api = second
			}
			racing.Go(func() {
				<-start
				response := api.Post("/devices/"+phone.DeviceID+"/notifications", message(map[string]any{"title": strings.Repeat("a", round+1)}))
				outcomes <- coretest.Decode[MirrorResult](t, response.Body.Bytes()).Outcome
			})
		}
		close(start)
		racing.Wait()
		close(outcomes)
		counts := map[string]int{}
		for outcome := range outcomes {
			counts[outcome]++
		}
		if counts[outcomeStored] != 1 || counts[outcomeDuplicate] != racers-1 {
			t.Fatalf("round %d ended with %v", round, counts)
		}
	}
	if h.count(t) != rounds || len(h.Push.Sent()) != rounds || len(h.Events.Published()) != rounds {
		t.Fatalf("stored %d, pushed %d, published %d, want %d of each", h.count(t), len(h.Push.Sent()), len(h.Events.Published()), rounds)
	}
}

func TestMirrorFinishesWhenTheDeviceHangsUp(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	content := NotificationContent{Platform: "android", AppID: "com.example.chat", Title: "Ann", PostedAt: h.clock.now()}

	holder, err := h.database.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = holder.Rollback(context.Background()) })
	if _, err := holder.Exec(t.Context(), "INSERT INTO recent_notifications (fingerprint, posted_at, stored_at) VALUES ($1, $2, $2)",
		fingerprint(phone.DeviceID, content.AppID, content), h.clock.now()); err != nil {
		t.Fatal(err)
	}
	ctx, hangUp := context.WithCancel(identity.WithCaller(t.Context(), phone))
	defer hangUp()
	outcomes := make(chan string, 1)
	go func() {
		result, err := h.service.mirror(ctx, &MirrorInput{DeviceID: phone.DeviceID, Body: content})
		if err != nil {
			outcomes <- err.Error()
			return
		}
		outcomes <- result.Body.Outcome
	}()
	until.True(t, "the request waits for the other one", func() bool {
		var waiting int
		err := h.database.QueryRow(t.Context(), `SELECT count(*) FROM pg_stat_activity
			WHERE datname = current_database() AND wait_event_type = 'Lock'`).Scan(&waiting)
		return err == nil && waiting == 1
	})
	hangUp()
	if err := holder.Rollback(t.Context()); err != nil {
		t.Fatal(err)
	}
	if outcome := until.Received(t, outcomes); outcome != outcomeStored {
		t.Fatalf("the request ended with %q", outcome)
	}
	if h.count(t) != 1 || len(h.Events.Published()) != 1 || len(h.Push.Sent()) != 1 {
		t.Fatal("the notification was stored without being announced")
	}
}

type timedPush struct {
	remaining chan time.Duration
}

func (p timedPush) Send(ctx context.Context, _ core.Message) error {
	deadline, limited := ctx.Deadline()
	if !limited {
		p.remaining <- 0
		return nil
	}
	p.remaining <- time.Until(deadline)
	return nil
}

func (timedPush) Withdraw(...string) {}

func (timedPush) WithdrawItems(...string) {}

func (timedPush) WithdrawFrom(string, string) {}

func (timedPush) Nudge(string, core.NudgeAbout) {}

func (timedPush) ShowWork(map[string]string, time.Time) {}

func TestMirrorLimitsHowLongAPushMayTake(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	push := timedPush{remaining: make(chan time.Duration, 1)}
	h.Dependencies.Push = push
	h.service = h.newService()
	wantOutcome(t, mirror(t, h.serve(t, phone), phone, nil), outcomeStored)
	if remaining := until.Received(t, push.remaining); remaining <= 0 || remaining > finishTimeout {
		t.Fatalf("the push had %s left", remaining)
	}
}

func TestMirrorHandlesOddContent(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)

	wantOutcome(t, mirror(t, api, phone, map[string]any{"title": "a\x00b", "body": strings.Repeat("я", 10000)}), outcomeStored)
	page := list(t, api, nil)
	if page.Items[0].Title != "ab" || utf8.RuneCountInString(page.Items[0].Body) != 10000 {
		t.Fatal("the text was not kept")
	}
	if pushed := h.Push.Sent()[0].Body; utf8.RuneCountInString(pushed.String()) != pushTextLimit || !strings.HasSuffix(pushed.String(), "…") {
		t.Fatalf("pushed %d characters", utf8.RuneCountInString(pushed.String()))
	}

	for name, change := range map[string]map[string]any{
		"blank app":        {"appId": " \x00 "},
		"unknown platform": {"platform": "beos"},
		"long title":       {"title": strings.Repeat("a", 1001)},
		"long body":        {"body": strings.Repeat("a", 10001)},
		"bad time":         {"postedAt": "yesterday"},
		"time past 9999":   {"postedAt": "9999-12-31T23:59:59-10:00"},
		"time before 0000": {"postedAt": "0000-01-01T00:00:00+10:00"},
		"unknown field":    {"deviceId": tablet.DeviceID},
	} {
		response := api.Post("/devices/"+phone.DeviceID+"/notifications", message(change))
		if response.Code != http.StatusUnprocessableEntity {
			t.Errorf("%s answered %d", name, response.Code)
		}
	}
	if h.count(t) != 1 || len(list(t, api, nil).Items) != 1 {
		t.Fatal("bad input was stored")
	}
}
