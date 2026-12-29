package notifications

import (
	"context"
	"errors"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/httpx"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/until"
)

const (
	firstKey  = "first-key"
	nobody    = "0197a000-0000-7000-8000-0000000000a2"
	waitingAt = "/devices/phone1/notification-answers"
)

type asked struct {
	status int
	body   []byte
}

func offering(changes map[string]any) map[string]any {
	made := map[string]any{
		"answerable": true,
		"buttons":    []map[string]any{{"title": "Mark as read", "harmless": true}, {"title": "Delete"}},
	}
	maps.Copy(made, changes)
	return made
}

func (h *harness) offered(t *testing.T, changes map[string]any) string {
	t.Helper()
	result := h.mirrorBatch(t, h.serve(t, phone), phone, h.batch(nil, h.chat(1, "Ann", "At six?", offering(changes))))
	return result.Results[0].NotificationID
}

func (h *harness) ask(t *testing.T, notificationID string, body map[string]any) <-chan asked {
	t.Helper()
	api := h.serve(t, tablet)
	answered := make(chan asked, 1)
	go func() {
		response := api.Post("/notifications/"+notificationID+"/answers", "Idempotency-Key: "+firstKey, body)
		answered <- asked{status: response.Code, body: response.Body.Bytes()}
	}()
	return answered
}

func (h *harness) takes(t *testing.T, api humatest.TestAPI) []WaitingAnswer {
	t.Helper()
	response := api.Post(waitingAt)
	coretest.WantStatus(t, response.Code, http.StatusOK)
	return coretest.Decode[WaitingAnswers](t, response.Body.Bytes()).Items
}

func (h *harness) waitsFor(t *testing.T, api humatest.TestAPI) WaitingAnswer {
	t.Helper()
	var taken []WaitingAnswer
	until.True(t, "an answer waits for the phone", func() bool {
		taken = append(taken, h.takes(t, api)...)
		return len(taken) > 0
	})
	return taken[0]
}

func wantEnd(t *testing.T, answered <-chan asked, want string) {
	t.Helper()
	got := until.Received(t, answered)
	coretest.WantStatus(t, got.status, http.StatusOK)
	if outcome := coretest.Decode[AnswerResult](t, got.body).Outcome; outcome != want {
		t.Fatalf("it ended as %q, want %q", outcome, want)
	}
}

func (h *harness) wantNothingHeld(t *testing.T) {
	t.Helper()
	h.service.answers.mutex.Lock()
	defer h.service.answers.mutex.Unlock()
	for _, one := range h.service.answers.held {
		if one.content != (WaitingAnswer{}) {
			t.Fatalf("the hub still holds %+v", one.content)
		}
	}
}

func TestAnOfferIsListedWithItsNotification(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	long := strings.Repeat("x", 2*longestButton)
	h.offered(t, map[string]any{"buttons": []map[string]any{
		{"title": "Mark as read", "harmless": true}, {"title": "Mark as read"}, {"title": " "}, {"title": long}, {"title": "Archive"}, {"title": "Delete"}, {"title": "Mute"}, {"title": "Call"}, {"title": "Snooze"},
	}})
	found := list(t, h.serve(t, tablet), nil).Items[0]
	titles := make([]string, 0, len(found.Buttons))
	for _, button := range found.Buttons {
		titles = append(titles, button.Title)
	}
	want := []string{"Mark as read", "Archive", "Delete", "Mute", "Call"}
	if !found.Answerable || !slices.Equal(titles, want) || !found.Buttons[0].Harmless || found.Buttons[1].Harmless {
		t.Fatalf("listed %+v", found.NotificationOffer)
	}
}

func TestAnUpdateChangesTheOffer(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	id := h.offered(t, nil)
	h.mirrorBatch(t, h.serve(t, phone), phone, h.batch(nil, h.chat(2, "Ann", "At seven?", map[string]any{"update": true})))
	page := list(t, h.serve(t, tablet), nil)
	if len(page.Items) != 1 || page.Items[0].ID != id || page.Items[0].Answerable || len(page.Items[0].Buttons) != 0 {
		t.Fatalf("listed %+v", page.Items)
	}
}

func TestAnAnswerReachesThePhoneOnce(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	id := h.offered(t, nil)
	phoneAPI := h.serve(t, phone)
	answered := h.ask(t, id, map[string]any{"text": " Yes, at six \n"})
	taken := h.waitsFor(t, phoneAPI)
	if want := (WaitingAnswer{ID: firstKey, ShownAs: familyChat, Title: "Ann", Conversation: "Family", Text: "Yes, at six"}); taken != want {
		t.Fatalf("the phone took %+v, want %+v", taken, want)
	}
	again := h.ask(t, id, map[string]any{"text": "Yes, at six"})
	if more := h.takes(t, phoneAPI); len(more) != 0 {
		t.Fatalf("the phone took it twice: %+v", more)
	}
	h.wantNothingHeld(t)
	coretest.WantStatus(t, phoneAPI.Put(waitingAt+"/"+firstKey, map[string]any{"outcome": "done"}).Code, http.StatusNoContent)
	wantEnd(t, answered, "done")
	wantEnd(t, again, "done")
	wantEnd(t, h.ask(t, id, map[string]any{"text": "Yes, at six"}), "done")
	if nudged := h.Push.Nudged(core.NudgeAnswers); !slices.Equal(nudged, []string{phone.DeviceID}) {
		t.Fatalf("nudged %v", nudged)
	}
	if noted := h.Audit.Entries(); !slices.Equal(noted, []coretest.AuditEntry{{Action: answerAction, Target: phone.DeviceID, Outcome: core.Succeeded}}) {
		t.Fatalf("noted %+v", noted)
	}
	h.endedAs(t, phoneAPI, phone, 0, familyChat, "by-app")
	if _, ending := h.kept(t, id); ending != "answered" {
		t.Errorf("an answered notification ended as %q", ending)
	}
}

func TestAPhoneSaysThatItsOwnerDidNotTurnItOn(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	phoneAPI := h.serve(t, phone)
	answered := h.ask(t, h.offered(t, nil), map[string]any{"button": "Delete"})
	if taken := h.waitsFor(t, phoneAPI); taken.Button != "Delete" || taken.Text != "" {
		t.Fatalf("the phone took %+v", taken)
	}
	coretest.WantStatus(t, phoneAPI.Put(waitingAt+"/"+firstKey, map[string]any{"outcome": "off"}).Code, http.StatusNoContent)
	wantEnd(t, answered, "off")
	if noted := h.Audit.Entries(); !slices.Equal(noted, []coretest.AuditEntry{{Action: pressAction, Target: phone.DeviceID, Outcome: core.Refused}}) {
		t.Fatalf("noted %+v", noted)
	}
}

func TestAnAnswerThatNobodyFetchesIsNeverSentLater(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.service.untilTaken = 10 * time.Millisecond
	id := h.offered(t, nil)
	wantEnd(t, h.ask(t, id, map[string]any{"text": "Yes"}), outcomeUnreachable)
	h.wantNothingHeld(t)
	if late := h.takes(t, h.serve(t, phone)); len(late) != 0 {
		t.Fatalf("a late phone took %+v", late)
	}
}

func TestAPhoneThatFallsSilentLeavesItUnknown(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.service.untilSettled = 10 * time.Millisecond
	id := h.offered(t, nil)
	phoneAPI := h.serve(t, phone)
	answered := h.ask(t, id, map[string]any{"text": "Yes"})
	h.waitsFor(t, phoneAPI)
	wantEnd(t, answered, outcomeUnknown)
	coretest.WantStatus(t, phoneAPI.Put(waitingAt+"/"+firstKey, map[string]any{"outcome": "done"}).Code, http.StatusNoContent)
	wantEnd(t, h.ask(t, id, map[string]any{"text": "Yes"}), "done")
}

func TestAnAnswerThatArrivedIsNotCalledGone(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	id := h.offered(t, nil)
	phoneAPI := h.serve(t, phone)
	answered := h.ask(t, id, map[string]any{"text": "Yes"})
	h.waitsFor(t, phoneAPI)
	coretest.WantStatus(t, phoneAPI.Put(waitingAt+"/"+firstKey, map[string]any{"outcome": "done"}).Code, http.StatusNoContent)
	wantEnd(t, answered, "done")
	h.removedAt(t, phoneAPI, phone, 0, familyChat)
	wantEnd(t, h.ask(t, id, map[string]any{"text": "Yes"}), "done")
}

func TestAHubThatStartedAgainKnowsWhatThePhoneFetched(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	id := h.offered(t, nil)
	other := h.mirrorBatch(t, h.serve(t, phone), phone, h.batch(nil, h.chat(5, "Ben", "At seven?", offering(map[string]any{"shownAs": "another"})))).Results[0].NotificationID
	phoneAPI := h.serve(t, phone)
	answered := h.ask(t, id, map[string]any{"text": "secrettext"})
	h.waitsFor(t, phoneAPI)
	h.service.endAnswers()
	wantEnd(t, answered, outcomeUnknown)
	if stored := h.single(t, "SELECT count(*)::text FROM notification_answers WHERE notification_answers::text NOT LIKE '%secret%'"); stored != "1" {
		t.Fatalf("%s answers are noted without their text", stored)
	}

	h.service = h.newService()
	phoneAPI = h.serve(t, phone)
	wantEnd(t, h.ask(t, id, map[string]any{"text": "secrettext"}), outcomeUnknown)
	if again := h.takes(t, phoneAPI); len(again) != 0 {
		t.Fatalf("the phone took it twice: %+v", again)
	}
	coretest.WantStatus(t, until.Received(t, h.ask(t, other, map[string]any{"text": "secrettext"})).status, http.StatusConflict)
	coretest.WantStatus(t, phoneAPI.Put(waitingAt+"/"+firstKey, map[string]any{"outcome": "done"}).Code, http.StatusNoContent)
	wantEnd(t, h.ask(t, id, map[string]any{"text": "secrettext"}), "done")

	h.clock.advance(rememberOutcomesFor + time.Second)
	if err := h.service.expire(t.Context()); err != nil {
		t.Fatal(err)
	}
	if stored := h.single(t, "SELECT count(*)::text FROM notification_answers"); stored != "0" {
		t.Fatalf("%s answers are still noted after a day", stored)
	}
}

func TestAnAnswerThatCannotBeNotedIsNotHandedOver(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	answered := h.ask(t, h.offered(t, nil), map[string]any{"text": "Yes"})
	until.True(t, "the phone is nudged", func() bool { return len(h.Push.Nudged(core.NudgeAnswers)) == 1 })
	h.execute(t, "ALTER TABLE notification_answers RENAME TO away")
	coretest.WantStatus(t, h.serve(t, phone).Post(waitingAt).Code, http.StatusInternalServerError)
	wantEnd(t, answered, outcomeUnreachable)
	h.wantNothingHeld(t)
}

func TestAHubThatStopsKeepsNobodyWaiting(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	stop := h.run(t)
	id := h.offered(t, nil)
	answered := h.ask(t, id, map[string]any{"text": "Yes"})
	until.True(t, "the phone is nudged", func() bool { return len(h.Push.Nudged(core.NudgeAnswers)) == 1 })
	stop()
	wantEnd(t, answered, outcomeUnreachable)
}

func TestWhatCannotBeAnsweredIsRefusedAtOnce(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	id := h.offered(t, nil)
	plain := h.mirrorBatch(t, h.serve(t, phone), phone, h.batch(nil, item(5, nil))).Results[0].NotificationID
	path := func(id string) string { return "/notifications/" + id + "/answers" }
	for name, one := range map[string]struct {
		caller identity.Caller
		id     string
		body   map[string]any
		want   int
	}{
		"neither":         {tablet, id, map[string]any{"text": "  "}, http.StatusUnprocessableEntity},
		"both":            {tablet, id, map[string]any{"text": "Yes", "button": "Delete"}, http.StatusUnprocessableEntity},
		"no such button":  {tablet, id, map[string]any{"button": "Pay"}, http.StatusUnprocessableEntity},
		"no field":        {tablet, plain, map[string]any{"text": "Yes"}, http.StatusUnprocessableEntity},
		"no notification": {tablet, nobody, map[string]any{"text": "Yes"}, http.StatusNotFound},
		"no person":       {identity.Caller{DeviceID: "server1"}, id, map[string]any{"text": "Yes"}, http.StatusForbidden},
	} {
		if got := h.serve(t, one.caller).Post(path(one.id), "Idempotency-Key: "+firstKey, one.body); got.Code != one.want {
			t.Errorf("%s: answered %d %s, want %d", name, got.Code, got.Body, one.want)
		}
	}
	h.removedAt(t, h.serve(t, phone), phone, 0, familyChat)
	wantEnd(t, h.ask(t, id, map[string]any{"text": "Yes"}), outcomeGone)
	if nudged := h.Push.Nudged(core.NudgeAnswers); len(nudged) != 0 {
		t.Fatalf("nudged %v", nudged)
	}
}

func TestOnlyThePhoneItselfTakesAndSettles(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	other := h.serve(t, tablet)
	coretest.WantStatus(t, other.Post(waitingAt).Code, http.StatusForbidden)
	coretest.WantStatus(t, other.Put(waitingAt+"/"+firstKey, map[string]any{"outcome": "done"}).Code, http.StatusForbidden)
	coretest.WantStatus(t, h.serve(t, phone).Put(waitingAt+"/"+firstKey, map[string]any{"outcome": "done"}).Code, http.StatusNotFound)
}

func TestADeskHoldsOnlySoManyForOnePhone(t *testing.T) {
	t.Parallel()
	desk := newAnswerDesk()
	at := time.Date(2030, 5, 1, 12, 0, 0, 0, time.UTC)
	for index := range mostWaitingAnswers {
		if _, isNew, err := desk.put("phone1", "n", WaitingAnswer{ID: strings.Repeat("k", index+1)}, at); !isNew || err != nil {
			t.Fatalf("answer %d: %v %v", index, isNew, err)
		}
	}
	if _, _, err := desk.put("phone1", "n", WaitingAnswer{ID: "more"}, at); !errors.Is(err, errDeskFull) {
		t.Fatalf("one more: %v", err)
	}
	if _, _, err := desk.put("phone2", "n", WaitingAnswer{ID: "k"}, at); !errors.Is(err, errOtherAnswer) {
		t.Fatalf("the key of another phone: %v", err)
	}
	if _, _, err := desk.put("phone1", "n", WaitingAnswer{ID: "k", Text: "Another text"}, at); !errors.Is(err, errOtherAnswer) {
		t.Fatalf("the key of another text: %v", err)
	}
	desk.endAll(at)
	if _, isNew, err := desk.put("phone1", "n", WaitingAnswer{ID: "k"}, at.Add(20*time.Hour)); isNew || err != nil {
		t.Fatalf("the same answer in the evening: %v %v", isNew, err)
	}
	if _, _, err := desk.put("phone1", "n", WaitingAnswer{ID: "more"}, at.Add(rememberOutcomesFor+time.Second)); err != nil || len(desk.held) != 1 {
		t.Fatalf("after a while: %v with %d", err, len(desk.held))
	}
}

func TestTheTextOfAnAnswerIsWrittenNowhere(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.service.untilTaken = time.Millisecond
	id := h.offered(t, nil)
	handler, _ := httpx.NewRouter(httpx.Options{
		Version:      "test",
		Logger:       h.Dependencies.Logger,
		Resolver:     identity.Fixed{Caller: phone},
		Policy:       identity.Policy{Logins: []string{phone.Login}},
		AllowedHosts: []string{"hub"},
		Modules:      []core.Module{h.service},
	})
	for _, body := range []string{
		`{"text":"secrettext"}`,
		`{"button":"secretbutton"}`,
		`{"text":"` + strings.Repeat("secretlong", 401) + `"}`,
		`{"text":"secretbroken"`,
	} {
		request := httptest.NewRequestWithContext(context.WithoutCancel(t.Context()), http.MethodPost, "http://hub"+httpx.BasePath+"/notifications/"+id+"/answers", strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("Idempotency-Key", firstKey)
		handler.ServeHTTP(httptest.NewRecorder(), request)
	}
	if logs := h.logs.String(); strings.Count(logs, `"msg":"request"`) != 4 || strings.Contains(logs, "secret") {
		t.Fatalf("logged %s", logs)
	}
	if stored := h.single(t, "SELECT count(*)::text FROM notifications WHERE notifications::text LIKE '%secret%'"); stored != "0" {
		t.Fatal("the text is in the database")
	}
}
