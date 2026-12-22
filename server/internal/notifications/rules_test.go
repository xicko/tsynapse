package notifications

import (
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
)

func TestRulesBlockByAppAndText(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		kind, pattern string
		change        map[string]any
		want          string
	}{
		"app":                      {"app", "com.example.chat", nil, outcomeBlocked},
		"app in another case":      {"app", "COM.Example.Chat", nil, outcomeBlocked},
		"copy of the app":          {"app", "com.example.chat", map[string]any{"appId": "org.sample.torch"}, outcomeBlocked},
		"rule on a copy":           {"app", "org.sample.torch", map[string]any{"appId": "org.sample.torch"}, outcomeBlocked},
		"app of a copy":            {"app", "org.sample.torch", nil, outcomeBlocked},
		"copy of the same app":     {"app", "Org.Sample.Torch", map[string]any{"appId": "net.invented.Ruler"}, outcomeBlocked},
		"app beside a copy":        {"app", "org.sample.torch", map[string]any{"appId": "com.example.mail"}, outcomeStored},
		"windows app of that name": {"app", "com.example.chat", map[string]any{"platform": "windows", "appId": "org.sample.torch"}, outcomeStored},
		"app with a suffix":        {"app", "com.example.chat", map[string]any{"appId": "com.example.chat_9f86d081"}, outcomeStored},
		"part of an app":           {"app", "com.example", nil, outcomeStored},
		"longer app":               {"app", "com.example.chat.beta", nil, outcomeStored},
		"app rule and the text":    {"app", "Ann", nil, outcomeStored},
		"windows app":              {"app", "Example.Mail_8wekyb3d8bbwe!App", map[string]any{"platform": "windows", "appId": "Example.Mail_8wekyb3d8bbwe!App"}, outcomeBlocked},
		"title":                    {"text", "aNN", nil, outcomeBlocked},
		"body":                     {"text", "YOU AT", nil, outcomeBlocked},
		"conversation":             {"text", "famil", nil, outcomeBlocked},
		"text outside ascii":       {"text", "СКИДКА", map[string]any{"body": "Ваша скидка 20%"}, outcomeBlocked},
		"text composed otherwise":  {"text", "cafe\u0301", map[string]any{"body": "CAFÉ on the corner"}, outcomeBlocked},
		"text with a wildcard":     {"text", "s%x", nil, outcomeStored},
		"text and the app":         {"text", "com.example", nil, outcomeStored},
		"text across two fields":   {"text", "Ann\nSee", nil, outcomeStored},
		"text with spaces around ": {"text", "  six  ", nil, outcomeBlocked},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			h := newHarness(t)
			h.alias(t, chatCopies)
			api := h.serve(t, phone)
			block(t, api, test.kind, test.pattern, "")
			wantOutcome(t, mirror(t, api, phone, test.change), test.want)
			wantCount := map[string]int{outcomeStored: 1, outcomeBlocked: 0}[test.want]
			if h.count(t) != wantCount || len(h.Events.Published()) != wantCount || len(h.Push.Sent()) != wantCount {
				t.Fatalf("stored %d, published %d, pushed %d, want %d of each",
					h.count(t), len(h.Events.Published()), len(h.Push.Sent()), wantCount)
			}
		})
	}
}

func TestRulesCoverOneDeviceOrAll(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	fromPhone, fromTablet := h.serve(t, phone), h.serve(t, tablet)

	onlyPhone := block(t, fromTablet, "app", "com.example.chat", phone.DeviceID)
	if onlyPhone.DeviceID != phone.DeviceID {
		t.Fatalf("created %+v", onlyPhone)
	}
	wantOutcome(t, mirror(t, fromPhone, phone, nil), outcomeBlocked)
	wantOutcome(t, mirror(t, fromTablet, tablet, nil), outcomeStored)

	everywhere := block(t, fromPhone, "text", "invoice", "")
	if everywhere.DeviceID != "" {
		t.Fatalf("created %+v", everywhere)
	}
	invoice := map[string]any{"appId": "com.example.mail", "title": "Invoice 12"}
	wantOutcome(t, mirror(t, fromPhone, phone, invoice), outcomeBlocked)
	wantOutcome(t, mirror(t, fromTablet, tablet, invoice), outcomeBlocked)

	coretest.WantStatus(t, fromPhone.Delete("/notification-rules/"+onlyPhone.ID).Code, http.StatusNoContent)
	coretest.WantStatus(t, fromPhone.Delete("/notification-rules/"+everywhere.ID).Code, http.StatusNoContent)
	wantOutcome(t, mirror(t, fromPhone, phone, nil), outcomeStored)
	wantOutcome(t, mirror(t, fromTablet, tablet, invoice), outcomeStored)
}

func TestCreateRuleRefusesRepeatsAndBadInput(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)

	response := api.Post("/notification-rules", map[string]any{"kind": "text", "pattern": " Promo "})
	coretest.WantStatus(t, response.Code, http.StatusCreated)
	created := coretest.Decode[NotificationRule](t, response.Body.Bytes())
	if created.Pattern != "Promo" || created.Kind != "text" || created.CreatedAt.IsZero() {
		t.Fatalf("created %+v", created)
	}
	if location := response.Header().Get("Location"); location != "/api/v1/notification-rules/"+created.ID {
		t.Fatalf("Location = %q", location)
	}

	coretest.WantStatus(t, api.Post("/notification-rules", map[string]any{"kind": "text", "pattern": "promo"}).Code, http.StatusConflict)
	block(t, api, "app", "promo", "")
	block(t, api, "text", "promo", phone.DeviceID)
	block(t, api, "text", "promo", tablet.DeviceID)
	coretest.WantStatus(t, api.Post("/notification-rules", map[string]any{"kind": "text", "pattern": "PROMO", "deviceId": phone.DeviceID}).Code, http.StatusConflict)

	for name, test := range map[string]struct {
		body     map[string]any
		location string
	}{
		"blank pattern":   {map[string]any{"kind": "text", "pattern": " \t "}, "body.pattern"},
		"empty pattern":   {map[string]any{"kind": "text", "pattern": ""}, "body.pattern"},
		"long pattern":    {map[string]any{"kind": "text", "pattern": strings.Repeat("a", 201)}, "body.pattern"},
		"unknown kind":    {map[string]any{"kind": "device", "pattern": "a"}, "body.kind"},
		"unknown device":  {map[string]any{"kind": "text", "pattern": "a", "deviceId": "gone"}, "body.deviceId"},
		"missing pattern": {map[string]any{"kind": "text"}, "body"},
	} {
		response := api.Post("/notification-rules", test.body)
		if response.Code != http.StatusUnprocessableEntity || !strings.Contains(response.Body.String(), `"location":"`+test.location+`"`) {
			t.Errorf("%s answered %d %s", name, response.Code, response.Body)
		}
	}
}

func TestListRulesPagesNewestFirst(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	for _, pattern := range []string{"one", "two", "three", "four", "five"} {
		block(t, api, "text", pattern, "")
	}

	patterns := []string{}
	cursor := ""
	for range 3 {
		response := api.Get("/notification-rules?" + url.Values{"limit": {"2"}, "cursor": {cursor}}.Encode())
		coretest.WantStatus(t, response.Code, http.StatusOK)
		page := coretest.Decode[core.Page[NotificationRule]](t, response.Body.Bytes())
		for _, rule := range page.Items {
			patterns = append(patterns, rule.Pattern)
		}
		cursor = page.NextCursor
	}
	if cursor != "" || !slices.Equal(patterns, []string{"five", "four", "three", "two", "one"}) {
		t.Fatalf("paged %v, then cursor %q", patterns, cursor)
	}
	coretest.WantStatus(t, api.Get("/notification-rules?cursor=broken!").Code, http.StatusBadRequest)
	coretest.WantStatus(t, api.Delete("/notification-rules/"+uuid.NewString()).Code, http.StatusNotFound)
	coretest.WantStatus(t, api.Delete("/notification-rules/1").Code, http.StatusUnprocessableEntity)
}
