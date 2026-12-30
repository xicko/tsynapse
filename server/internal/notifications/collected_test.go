package notifications

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
)

func TestARuleCanCollectWithoutAPush(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	first, _ := blockChannel(t, api, map[string]any{"onlyCollects": true})
	h.mirrorBatch(t, api, phone, h.batch(nil, forecast(1, map[string]any{"body": "14° and rain"})))
	if pushed := h.Push.Sent(); h.count(t) != 1 || len(pushed) != 0 {
		t.Fatalf("kept %d and pushed %d, want one that nobody hears of", h.count(t), len(pushed))
	}
	if kept := list(t, api, url.Values{}).Items; !kept[0].Silent {
		t.Fatalf("computers show a message for %+v", kept[0])
	}
	h.mirrorBatch(t, api, phone, h.batch(nil, forecast(2, map[string]any{"channelId": "warnings", "body": "Storm tonight"})))
	if pushed := h.Push.Sent(); len(pushed) != 1 {
		t.Fatalf("pushed %d of another channel, want 1", len(pushed))
	}

	blocked, _ := blockChannel(t, api, nil)
	if !first.OnlyCollects || blocked.OnlyCollects || blocked.ID != first.ID {
		t.Fatalf("the rule %+v became %+v", first, blocked)
	}
	if _, status := blockChannel(t, api, nil); status != http.StatusConflict {
		t.Fatalf("the same rule again answered %d", status)
	}
	h.mirrorBatch(t, api, phone, h.batch(nil, forecast(3, map[string]any{"body": "9° and wind"})))
	if h.count(t) != 2 {
		t.Fatalf("kept %d, want 2", h.count(t))
	}
	again, _ := blockChannel(t, api, map[string]any{"onlyCollects": true})
	if rules := coretest.Decode[core.Page[NotificationRule]](t, api.Get("/notification-rules").Body.Bytes()).Items; len(rules) != 1 || rules[0] != again || again.ID != first.ID {
		t.Fatalf("the rule %+v became %+v", blocked, rules)
	}
	coretest.WantStatus(t, api.Delete("/notification-rules/"+again.ID).Code, http.StatusNoContent)
	coretest.WantStatus(t, api.Delete("/notification-rules/"+again.ID).Code, http.StatusNotFound)
}
