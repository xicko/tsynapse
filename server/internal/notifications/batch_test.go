package notifications

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
)

const queue = "0197a000-0000-7000-8000-000000000001"

func item(sequence int, changes map[string]any) map[string]any {
	content := message(map[string]any{"sequence": sequence, "body": fmt.Sprintf("message %d", sequence)})
	for key, value := range changes {
		content[key] = value
	}
	return content
}

func (h *harness) batch(changes map[string]any, items ...map[string]any) map[string]any {
	body := map[string]any{"queueId": queue, "sentAt": h.clock.now().Format(time.RFC3339Nano), "remaining": 0, "items": items}
	if items == nil {
		body["items"] = []any{}
	}
	for key, value := range changes {
		body[key] = value
	}
	return body
}

func (h *harness) mirrorBatch(t *testing.T, api humatest.TestAPI, caller identity.Caller, body map[string]any) MirrorBatchResult {
	t.Helper()
	response := api.Post("/devices/"+caller.DeviceID+"/notifications/batch", body)
	coretest.WantStatus(t, response.Code, http.StatusOK)
	return coretest.Decode[MirrorBatchResult](t, response.Body.Bytes())
}

func outcomes(result MirrorBatchResult) string {
	found := make([]string, 0, len(result.Results))
	for _, one := range result.Results {
		found = append(found, one.Outcome)
	}
	return strings.Join(found, ",")
}

func (h *harness) wantTotals(t *testing.T, stored, published, pushed int) {
	t.Helper()
	announced := len(h.Events.Published()) - h.changes()
	if h.count(t) != stored || announced != published || len(h.Push.Sent()) != pushed {
		t.Fatalf("stored %d, published %d, pushed %d, want %d, %d and %d",
			h.count(t), announced, len(h.Push.Sent()), stored, published, pushed)
	}
}

func TestABatchIsStoredWithOneEvent(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	var items []map[string]any
	for sequence := 1; sequence <= mostInBatch; sequence++ {
		items = append(items, item(sequence, nil))
	}
	result := h.mirrorBatch(t, api, phone, h.batch(nil, items...))
	if result.LastSequence != mostInBatch || len(result.Results) != mostInBatch {
		t.Fatalf("settled up to %d with %d results", result.LastSequence, len(result.Results))
	}
	for _, one := range result.Results {
		if one.Outcome != outcomeStored || one.NotificationID == "" {
			t.Fatalf("answered %+v", one)
		}
	}
	h.wantTotals(t, mostInBatch, 1, mostLiveAtOnce)
}

func TestWhatDoesNotRingOfABatchBecomesOneQuietMessage(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	var items []map[string]any
	for sequence := 1; sequence <= mostInBatch; sequence++ {
		items = append(items, item(sequence, nil))
	}
	h.mirrorBatch(t, api, phone, h.batch(nil, items...))
	h.service.announcer.end()

	sent := h.Push.Sent()
	if len(sent) != mostLiveAtOnce+1 {
		t.Fatalf("sent %d messages", len(sent))
	}
	for _, alone := range sent[:mostLiveAtOnce] {
		if !alone.Urgent || alone.Quiet {
			t.Fatalf("a live notification is announced as %+v", alone)
		}
	}
	summary := sent[mostLiveAtOnce]
	left := fmt.Sprintf(": %d more notifications", mostInBatch-mostLiveAtOnce)
	if summary.Key != "catch-up:"+phone.DeviceID || !summary.Quiet || summary.Urgent || !strings.HasSuffix(summary.Title, left) {
		t.Fatalf("the rest is announced as %+v", summary)
	}
}

func TestABatchSentAgainStoresAndPushesNothing(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	body := h.batch(nil, item(1, nil), item(2, nil), item(3, map[string]any{"distinct": true}))
	h.mirrorBatch(t, api, phone, body)
	for range 3 {
		h.clock.advance(3 * 24 * time.Hour)
		if err := h.service.expire(t.Context()); err != nil {
			t.Fatal(err)
		}
		h.service = h.newService()
		result := h.mirrorBatch(t, h.serve(t, phone), phone, body)
		if result.LastSequence != 3 || outcomes(result) != "duplicate,duplicate,duplicate" {
			t.Fatalf("answered %+v", result)
		}
	}
	h.wantTotals(t, 3, 1, 3)
}

func TestABatchThatOverlapsStoresOnlyTheRest(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	h.mirrorBatch(t, api, phone, h.batch(nil, item(1, nil), item(2, nil)))
	result := h.mirrorBatch(t, api, phone, h.batch(nil, item(2, nil), item(7, nil), item(7, nil)))
	if result.LastSequence != 7 || outcomes(result) != "duplicate,stored,duplicate" {
		t.Fatalf("answered %+v", result)
	}
	h.wantTotals(t, 3, 2, 3)
}

func TestQueuesDoNotShareTheirSequences(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.mirrorBatch(t, h.serve(t, phone), phone, h.batch(nil, item(9, nil)))
	other := h.batch(map[string]any{"queueId": "0197a000-0000-7000-8000-000000000002"}, item(1, nil))
	if result := h.mirrorBatch(t, h.serve(t, phone), phone, other); outcomes(result) != outcomeStored {
		t.Fatalf("a new queue of the phone: %+v", result)
	}
	if result := h.mirrorBatch(t, h.serve(t, tablet), tablet, h.batch(nil, item(1, nil))); outcomes(result) != outcomeStored {
		t.Fatalf("the same queue id on another device: %+v", result)
	}
}

func TestRacingBatchesStoreEverythingOnce(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	var items []map[string]any
	for sequence := 1; sequence <= 40; sequence++ {
		items = append(items, item(sequence, map[string]any{"distinct": true}))
	}
	body := h.batch(nil, items...)
	var racing sync.WaitGroup
	for range 6 {
		racing.Go(func() {
			if response := api.Post("/devices/"+phone.DeviceID+"/notifications/batch", body); response.Code != http.StatusOK {
				t.Errorf("answered %d", response.Code)
			}
		})
	}
	racing.Wait()
	h.wantTotals(t, 40, 1, mostLiveAtOnce)
}

func TestOneBadItemDoesNotHoldUpTheOthers(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	result := h.mirrorBatch(t, api, phone, h.batch(nil,
		item(1, nil),
		item(2, map[string]any{"appId": " \x00 "}),
		item(3, map[string]any{"platform": "ios"}),
		item(4, map[string]any{"postedAt": "57000-01-01T00:00:00Z"}),
		item(5, map[string]any{"title": strings.Repeat("ө", 5_000), "body": strings.Repeat("ө", 20_000)}),
		item(6, map[string]any{"laterField": true}),
	))
	if outcomes(result) != "stored,refused,refused,refused,stored,stored" || result.LastSequence != 6 {
		t.Fatalf("answered %+v", result)
	}
	for _, one := range result.Results[1:4] {
		if one.Reason == "" || one.NotificationID != "" {
			t.Fatalf("a refusal without its reason: %+v", one)
		}
	}
	h.wantTotals(t, 3, 1, 3)
}

func TestAnItemTheDatabaseRefusesIsLeftOut(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	if _, err := h.database.Exec(t.Context(), "ALTER TABLE notifications ADD CONSTRAINT refused CHECK (title <> 'Poison')"); err != nil {
		t.Fatal(err)
	}
	result := h.mirrorBatch(t, h.serve(t, phone), phone, h.batch(nil,
		item(1, nil), item(2, map[string]any{"title": "Poison", "body": "private words"}), item(3, nil)))
	if outcomes(result) != "stored,refused,stored" || result.LastSequence != 3 {
		t.Fatalf("answered %+v", result)
	}
	h.wantTotals(t, 2, 1, 2)
	if logged := h.logs.String(); strings.Contains(logged, "private words") || !strings.Contains(logged, `"count":1`) {
		t.Fatalf("logged %s", logged)
	}
}

func TestABatchIsKeptForLaterWhenTheDatabaseFails(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	body := h.batch(nil, item(1, nil), item(2, nil))
	if _, err := h.database.Exec(t.Context(), "ALTER TABLE notifications RENAME TO away"); err != nil {
		t.Fatal(err)
	}
	coretest.WantStatus(t, api.Post("/devices/"+phone.DeviceID+"/notifications/batch", body).Code, http.StatusServiceUnavailable)
	if _, err := h.database.Exec(t.Context(), "ALTER TABLE away RENAME TO notifications"); err != nil {
		t.Fatal(err)
	}
	h.wantTotals(t, 0, 0, 0)
	if result := h.mirrorBatch(t, api, phone, body); outcomes(result) != "stored,stored" {
		t.Fatalf("answered %+v", result)
	}
}

func TestABatchKeepsTheRulesAndRepeats(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	block(t, api, "text", "secret", "")
	same := map[string]any{"body": "ok"}
	spoken := map[string]any{"body": "ok", "distinct": true}
	result := h.mirrorBatch(t, api, phone, h.batch(nil,
		item(1, map[string]any{"body": "a SECRET"}),
		item(2, same), item(3, same),
		item(4, spoken), item(5, map[string]any{"body": "ok", "distinct": true, "postedAt": "2030-05-01T11:59:59Z"}), item(6, spoken),
	))
	if got := outcomes(result); got != "blocked,stored,duplicate,stored,stored,duplicate" {
		t.Fatalf("answered %s", got)
	}
}

func TestADismissedNotificationIsStoredButNotPushed(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.mirrorBatch(t, h.serve(t, phone), phone, h.batch(nil, item(1, map[string]any{"dismissed": true}), item(2, nil)))
	h.wantTotals(t, 2, 1, 1)
}

func TestAnEmptyBatchIsOnlyAReport(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	h.mirrorBatch(t, api, phone, h.batch(nil, item(4, nil)))
	if result := h.mirrorBatch(t, api, phone, h.batch(nil)); result.LastSequence != 4 || len(result.Results) != 0 {
		t.Fatalf("answered %+v", result)
	}
	h.wantTotals(t, 1, 1, 1)
}

func TestABatchBelongsToTheDeviceThatSendsIt(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	response := h.serve(t, tablet).Post("/devices/"+phone.DeviceID+"/notifications/batch", h.batch(nil, item(1, nil)))
	coretest.WantStatus(t, response.Code, http.StatusForbidden)
	h.wantTotals(t, 0, 0, 0)
}

func TestABatchThatIsNoBatchIsRefused(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	tooMany := slices.Repeat([]map[string]any{item(1, nil)}, mostInBatch+1)
	for name, body := range map[string]map[string]any{
		"no queue":      h.batch(map[string]any{"queueId": "phone"}, item(1, nil)),
		"no time":       h.batch(map[string]any{"sentAt": "yesterday"}, item(1, nil)),
		"no sequence":   h.batch(nil, item(0, nil)),
		"101 items":     h.batch(nil, tooMany...),
		"less than all": h.batch(map[string]any{"remaining": -1}),
	} {
		if response := api.Post("/devices/"+phone.DeviceID+"/notifications/batch", body); response.Code != http.StatusUnprocessableEntity {
			t.Errorf("%s answered %d", name, response.Code)
		}
	}
	h.wantTotals(t, 0, 0, 0)
}

func TestQueuesOfDevicesThatAreGoneAreForgotten(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	h.mirrorBatch(t, api, phone, h.batch(nil, item(1, nil)))
	queues := func() (known int) {
		if err := h.database.QueryRow(t.Context(), "SELECT count(*) FROM mirror_queues").Scan(&known); err != nil {
			t.Fatal(err)
		}
		return known
	}
	for _, step := range []struct {
		wait time.Duration
		want int
	}{{rememberQueuesFor, 1}, {time.Second, 0}} {
		h.clock.advance(step.wait)
		if err := h.service.expire(t.Context()); err != nil {
			t.Fatal(err)
		}
		if known := queues(); known != step.want {
			t.Fatalf("%d queues are known, want %d", known, step.want)
		}
	}
}
