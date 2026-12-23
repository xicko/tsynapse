package notifications

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

var laptop = identity.Caller{Login: "me@example.com", DeviceID: "laptop1", DeviceName: "laptop.example.ts.net"}

func newComputerHarness(t *testing.T) *harness {
	t.Helper()
	h := newHarness(t)
	h.Devices.Items = append(h.Devices.Items, core.Device{ID: laptop.DeviceID, Name: laptop.DeviceName})
	return h
}

func (h *harness) send(t *testing.T, nodeID string, changes map[string]any) error {
	t.Helper()
	content := message(map[string]any{"platform": "linux", "appId": "org.example.Chat", "appName": "Chat", "conversation": ""})
	for key, value := range changes {
		content[key] = value
	}
	body, err := json.Marshal(content)
	if err != nil {
		t.Fatal(err)
	}
	return h.sendRaw(t, nodeID, body)
}

func (h *harness) sendRaw(t *testing.T, nodeID string, body json.RawMessage) error {
	t.Helper()
	_, err := h.service.LinkHandlers(nodeID)[nodelink.MethodNotificationsMirror](t.Context(), body, nil)
	return err
}

func (h *harness) wantSent(t *testing.T, changes map[string]any) {
	t.Helper()
	if err := h.send(t, laptop.DeviceID, changes); err != nil {
		t.Fatal(err)
	}
}

func TestAComputerMirrorsLikeAPhone(t *testing.T) {
	t.Parallel()
	h := newComputerHarness(t)
	api := h.serve(t, phone)
	h.wantSent(t, map[string]any{"conversation": "chat.example.com"})
	h.wantSent(t, map[string]any{"platform": "windows", "body": "From Windows"})

	page := list(t, api, nil)
	if got := bodies(page); got != "From Windows,See you at six" {
		t.Fatalf("listed %q", got)
	}
	got := page.Items[1]
	if got.DeviceID != laptop.DeviceID || got.Platform != "linux" || got.AppID != "org.example.Chat" || got.AppName != "Chat" ||
		got.Title != "Ann" || got.Conversation != "chat.example.com" || !got.PostedAt.Equal(time.Date(2030, 5, 1, 11, 59, 58, 0, time.UTC)) {
		t.Fatalf("stored %+v", got)
	}
	pushed := h.Push.Sent()
	if len(pushed) != 2 || pushed[0].Title != "laptop: Chat" || pushed[0].Body != "Ann\nSee you at six" || pushed[0].ExcludeDeviceID != laptop.DeviceID {
		t.Fatalf("pushed %+v", pushed)
	}
}

func TestANotificationSentAgainIsStoredOnce(t *testing.T) {
	t.Parallel()
	h := newComputerHarness(t)
	for range 3 {
		h.wantSent(t, nil)
		h.clock.advance(2 * time.Hour)
	}
	if stored := h.count(t); stored != 1 || len(h.Push.Sent()) != 1 {
		t.Fatalf("stored %d and pushed %d for one notification", stored, len(h.Push.Sent()))
	}
}

func TestBlockRulesHoldForComputers(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		kind, pattern, deviceID string
	}{
		"an app":                  {"app", "org.example.Chat", ""},
		"an app on this computer": {"app", "org.example.Chat", laptop.DeviceID},
		"a text":                  {"text", "CODE 1234", ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			h := newComputerHarness(t)
			api := h.serve(t, phone)
			rule := block(t, api, test.kind, test.pattern, test.deviceID)
			h.wantSent(t, map[string]any{"body": "code 123456"})
			if stored := h.count(t); stored != 0 || len(h.Push.Sent()) != 0 {
				t.Fatalf("stored %d and pushed %d of a blocked notification", stored, len(h.Push.Sent()))
			}
			coretest.WantStatus(t, api.Delete("/notification-rules/"+rule.ID).Code, http.StatusNoContent)
			h.wantSent(t, map[string]any{"body": "code 123456"})
			if stored := h.count(t); stored != 1 {
				t.Fatalf("stored %d without the rule, want 1", stored)
			}
		})
	}
	h := newComputerHarness(t)
	block(t, h.serve(t, phone), "app", "org.example.Chat", phone.DeviceID)
	h.wantSent(t, nil)
	if stored := h.count(t); stored != 1 {
		t.Fatalf("a rule for the phone stopped the computer: %d stored", stored)
	}
}

type brokenDevices struct {
	core.Devices
	problem error
}

func (b brokenDevices) Find(context.Context, string) (core.Device, error) {
	return core.Device{}, b.problem
}

func TestRefusesABadNotificationOfAComputer(t *testing.T) {
	t.Parallel()
	h := newComputerHarness(t)
	for name, err := range map[string]error{
		"no JSON":             h.sendRaw(t, laptop.DeviceID, json.RawMessage(`{"platform":`)),
		"another type":        h.sendRaw(t, laptop.DeviceID, json.RawMessage(`{"title":7}`)),
		"nothing":             h.sendRaw(t, laptop.DeviceID, nil),
		"a phone":             h.send(t, laptop.DeviceID, map[string]any{"platform": "android"}),
		"a Mac":               h.send(t, laptop.DeviceID, map[string]any{"platform": "macos"}),
		"no app":              h.send(t, laptop.DeviceID, map[string]any{"appId": " \x00"}),
		"no time":             h.send(t, laptop.DeviceID, map[string]any{"postedAt": nil}),
		"an impossible time":  h.send(t, laptop.DeviceID, map[string]any{"postedAt": "0000-01-01T00:00:00+23:00"}),
		"a time with no zone": h.send(t, laptop.DeviceID, map[string]any{"postedAt": "2030-05-01T11:59:58"}),
	} {
		if !nodelink.HasCode(err, nodelink.CodeInvalid) {
			t.Errorf("%s: %v, want a refusal that ends it", name, err)
		}
	}
	if err := h.send(t, "stranger", nil); !nodelink.HasCode(err, nodelink.CodeNotFound) {
		t.Errorf("a computer that is not known yet: %v", err)
	}
	if stored := h.count(t); stored != 0 {
		t.Fatalf("stored %d", stored)
	}
	if strings.Contains(h.logs.String(), "See you at six") {
		t.Fatalf("the log holds the text: %s", h.logs)
	}
}

func TestAHubWithoutItsDatabaseAsksForTheNotificationLater(t *testing.T) {
	t.Parallel()
	h := newComputerHarness(t)
	aboutThisOne := &pgconn.PgError{Code: "22021"}
	for name, test := range map[string]struct {
		problem error
		later   bool
	}{
		"no connection":           {errors.New("dial tcp: connection refused"), true},
		"no answer":               {context.DeadlineExceeded, true},
		"a database that stops":   {&pgconn.PgError{Code: "57P01"}, true},
		"a full disk":             {&pgconn.PgError{Code: "53100"}, true},
		"a text it cannot store":  {aboutThisOne, false},
		"a link that ended early": {context.Canceled, false},
	} {
		h.service.devices = brokenDevices{problem: test.problem}
		err := h.send(t, laptop.DeviceID, nil)
		if later := nodelink.HasCode(err, nodelink.CodeUnavailable); later != test.later || (!later && !errors.Is(err, test.problem)) {
			t.Errorf("%s: %v, want an answer that keeps the order: %v", name, err, test.later)
		}
	}
	h.service.devices = h.Devices
	h.database.Close()
	if err := h.send(t, laptop.DeviceID, nil); !nodelink.HasCode(err, nodelink.CodeUnavailable) {
		t.Errorf("without a database: %v", err)
	}
	if logged := h.logs.String(); strings.Contains(logged, "See you at six") || !strings.Contains(logged, "connection refused") {
		t.Fatalf("the log should hold the reason and no text: %s", logged)
	}
}

func TestAComputerCannotFloodTheOtherDevices(t *testing.T) {
	t.Parallel()
	h := newComputerHarness(t)
	h.Devices.Items = append(h.Devices.Items, core.Device{ID: "desk1", Name: "desk.example.ts.net"})
	sent := 0
	flood := func() error {
		sent++
		return h.send(t, laptop.DeviceID, map[string]any{"body": strconv.Itoa(sent)})
	}
	for range mostAtOnce {
		if err := flood(); err != nil {
			t.Fatal(err)
		}
	}
	for range 100 {
		if err := flood(); !nodelink.HasCode(err, nodelink.CodeUnavailable) {
			t.Fatalf("notification %d: %v, want a refusal that lets the computer try again", sent, err)
		}
	}
	if err := h.send(t, "desk1", nil); err != nil {
		t.Fatalf("another computer: %v", err)
	}
	h.clock.advance(betweenTurns)
	if first, second := flood(), flood(); first != nil || second == nil {
		t.Fatalf("after %v: %v and %v, want room for one", betweenTurns, first, second)
	}
	h.service.announcer.missed.End()
	const oneOfTheOther, oneForTheRest = 1, 1
	if stored, pushed := h.count(t), len(h.Push.Sent()); stored != mostAtOnce+2 || pushed != mostLiveAtOnce+oneOfTheOther+oneForTheRest {
		t.Fatalf("stored %d and pushed %d", stored, pushed)
	}
}

func TestLongTextOfAComputerIsCut(t *testing.T) {
	t.Parallel()
	h := newComputerHarness(t)
	long := strings.Repeat("ө", 20_000)
	h.wantSent(t, map[string]any{"appId": long, "appName": long, "title": long, "body": long, "conversation": long})
	got := list(t, h.serve(t, phone), nil).Items[0]
	for name, test := range map[string]struct {
		text  string
		limit int
	}{
		"app": {got.AppID, 255}, "name": {got.AppName, 255}, "title": {got.Title, 1_000}, "body": {got.Body, 10_000}, "conversation": {got.Conversation, 1_000},
	} {
		if length := len([]rune(test.text)); length != test.limit {
			t.Errorf("the %s has %d characters, want %d", name, length, test.limit)
		}
	}
}
