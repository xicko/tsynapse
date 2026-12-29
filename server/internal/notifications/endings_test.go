package notifications

import (
	"net/http"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
)

func (h *harness) endedAs(t *testing.T, api humatest.TestAPI, caller identity.Caller, ago time.Duration, shownAs, ending string) {
	t.Helper()
	removal := map[string]any{"shownAs": shownAs, "removedAt": h.ago(ago), "ending": ending}
	response := api.Post("/devices/"+caller.DeviceID+"/notification-removals", map[string]any{"sentAt": h.ago(0), "items": []any{removal}})
	coretest.WantStatus(t, response.Code, http.StatusNoContent)
}

func (h *harness) kept(t *testing.T, id string) (category, ending string) {
	t.Helper()
	row := h.database.QueryRow(t.Context(), "SELECT coalesce(category, ''), coalesce(ending, '') FROM notifications WHERE id = $1", id)
	if err := row.Scan(&category, &ending); err != nil {
		t.Fatal(err)
	}
	return category, ending
}

func TestTheHubKeepsHowANotificationEnded(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	sent := h.mirrorBatch(t, api, phone, h.batch(nil,
		item(1, map[string]any{"title": "Rain", "shownAs": "a", "category": "event"}),
		item(2, map[string]any{"title": "Wind", "shownAs": "b"}),
		item(3, map[string]any{"title": "Snow", "shownAs": "c"}),
		item(4, map[string]any{"title": "Gone before it was sent", "shownAs": "d", "dismissed": true, "postedAt": h.ago(time.Minute)}),
	))
	h.clock.advance(time.Second)
	for shownAs, ending := range map[string]string{"a": "opened", "b": "thrown", "c": "swiped"} {
		h.endedAs(t, api, phone, 0, shownAs, ending)
	}
	h.endedAs(t, api, phone, 2*time.Second, "d", "by-app")
	h.endedAs(t, api, phone, 0, "a", "swiped")
	for index, want := range []string{"opened", "", "swiped", "by-app"} {
		if _, ending := h.kept(t, sent.Results[index].NotificationID); ending != want {
			t.Errorf("number %d ended as %q, not %q", index+1, ending, want)
		}
	}
	if category, _ := h.kept(t, sent.Results[0].NotificationID); category != "event" {
		t.Errorf("the category is %q", category)
	}
}
