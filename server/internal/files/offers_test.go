package files

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"maps"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
)

const (
	straightPhone   = "n6"
	straightAddress = "100.64.0.6"
	offerPort       = 4200
)

var offered = url.Values{"offered": {"true"}}

func newHarnessWithStraightPhone(t *testing.T) *harness {
	t.Helper()
	h := newHarnessWithPhone(t)
	h.fixture.Devices.Items = append(h.fixture.Devices.Items, core.Device{
		ID: straightPhone, Name: "pocket-six.example.ts.net", Address: netip.MustParseAddr(straightAddress), ReceivesFiles: true, FetchesStraight: true,
	})
	return h
}

func forPhone(content []byte, changes map[string]any) map[string]any {
	fields := map[string]any{
		"recipientId": straightPhone, "name": "film.mp4", "mediaType": "video/mp4", "port": offerPort,
		"sizeBytes": len(content), "sha256": hashOf(content),
	}
	maps.Copy(fields, changes)
	return fields
}

func (h *harness) tryToOffer(key string, fields map[string]any) answer {
	h.t.Helper()
	encoded, err := json.Marshal(fields)
	if err != nil {
		h.t.Fatal(err)
	}
	h.callAs(coretest.Caller.DeviceID)
	return h.call(http.MethodPost, "/file-offers", map[string]string{"Content-Type": "application/json", "Idempotency-Key": key}, bytes.NewReader(encoded))
}

func (h *harness) offer(fields map[string]any) FileOffer {
	h.t.Helper()
	got := h.tryToOffer(requestKey, fields)
	h.want(got, http.StatusOK)
	return coretest.Decode[FileOffer](h.t, got.body)
}

func (h *harness) renew(offerID string) FileOffer {
	h.t.Helper()
	h.callAs(coretest.Caller.DeviceID)
	got := h.call(http.MethodPost, "/file-offers/"+offerID+"/renewals", nil, nil)
	h.want(got, http.StatusOK)
	return coretest.Decode[FileOffer](h.t, got.body)
}

func (h *harness) offeredTo(offerID string) OfferedFile {
	h.t.Helper()
	h.callAs(straightPhone)
	got := h.get("/file-offers/" + offerID)
	h.want(got, http.StatusOK)
	return coretest.Decode[OfferedFile](h.t, got.body)
}

func (h *harness) waitingAt(deviceID string, query url.Values) []WaitingFile {
	h.t.Helper()
	h.callAs(deviceID)
	got := h.get("/waiting-files?" + query.Encode())
	h.want(got, http.StatusOK)
	return coretest.Decode[core.Page[WaitingFile]](h.t, got.body).Items
}

func TestAPhoneTakesAnOfferStraight(t *testing.T) {
	t.Parallel()
	h := newHarnessWithStraightPhone(t)
	var logs bytes.Buffer
	h.fixture.Dependencies.Logger = slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	h.restart()
	content := pattern(5000, 1)
	group := map[string]any{"key": "holiday-1", "name": "Holiday", "count": 2, "folder": "sea"}
	made := h.offer(forPhone(content, map[string]any{"group": group}))
	if made.State != "open" || made.FetchKey == "" || made.ProofKey == "" || made.FetchKey == made.ProofKey || made.RecipientAddress != straightAddress {
		t.Fatalf("the offer is %+v", made)
	}
	if nudged := h.fixture.Push.Nudged(core.NudgeOffers); !slices.Equal(nudged, []string{straightPhone}) {
		t.Fatalf("the hub woke %v", nudged)
	}
	if entries := h.fixture.Audit.Entries(); !slices.Equal(entries, []coretest.AuditEntry{{Action: offerAction, Target: straightPhone, Outcome: core.Succeeded}}) {
		t.Fatalf("audit = %+v", entries)
	}
	if again := h.offer(forPhone(content, map[string]any{"group": group})); again != made {
		t.Fatalf("the same offer again is %+v, want %+v", again, made)
	}

	source := OfferSource{URL: "http://100.64.0.1:4200", FetchKey: made.FetchKey, ProofKey: made.ProofKey}
	waiting := h.waitingAt(straightPhone, offered)
	if len(waiting) != 1 || waiting[0].ID != made.ID || waiting[0].Offer == nil || *waiting[0].Offer != source || waiting[0].SHA256 != hashOf(content) {
		t.Fatalf("the phone sees %+v", waiting)
	}
	if one := waiting[0]; one.GroupKey != "holiday-1" || one.GroupName != "Holiday" || one.GroupCount != 2 || one.Folder != "sea" || one.MediaType != "video/mp4" {
		t.Fatalf("the phone sees %+v", one)
	}
	if known := h.waitingAt(straightPhone, nil); len(known) != 0 {
		t.Fatalf("an older app sees %+v", known)
	}
	if told := h.offeredTo(made.ID); told.State != "open" || told.Source == nil || *told.Source != source {
		t.Fatalf("the phone hears %+v", told)
	}

	h.want(h.reportAs(straightPhone, made.ID, `{}`), http.StatusNoContent)
	h.want(h.reportAs(straightPhone, made.ID, `{}`), http.StatusNoContent)
	if told := h.offeredTo(made.ID); told.State != "taken" || told.Source != nil {
		t.Fatalf("afterwards the phone hears %+v", told)
	}
	if told := h.renew(made.ID); told != (FileOffer{ID: made.ID, State: "taken"}) {
		t.Fatalf("afterwards the sender hears %+v", told)
	}
	if told := h.offer(forPhone(content, nil)); told.State != "taken" {
		t.Fatalf("the same file sent again gives %+v", told)
	}
	if left := h.waitingAt(straightPhone, offered); len(left) != 0 {
		t.Fatalf("%+v still waits", left)
	}
	arrived := h.arrivals("").Items
	if len(arrived) != 1 || arrived[0].Way != "direct" || arrived[0].RecipientID != straightPhone || arrived[0].Group == nil || arrived[0].Group.Key != "holiday-1" {
		t.Fatalf("arrived: %+v", arrived)
	}
	if h.events.count(events.FileArrived, "") != 1 || len(coretest.Decode[page](t, h.get("/files").body).Items) != 0 {
		t.Fatal("the hub has a file, or did not say once that it arrived")
	}
	if text := logs.String(); strings.Contains(text, made.FetchKey) || strings.Contains(text, made.ProofKey) {
		t.Fatalf("a key is in the log:\n%s", text)
	}
}

func TestTheHubTakesOverAnOffer(t *testing.T) {
	t.Parallel()
	h := newHarnessWithStraightPhone(t)
	content := pattern(1000, 1)
	made := h.offer(forPhone(content, nil))
	upload := func() Upload {
		h.callAs(coretest.Caller.DeviceID)
		got := h.proposeWith(requestKey, map[string]any{"name": "film.mp4", "sizeBytes": len(content), "sha256": hashOf(content), "recipientId": straightPhone})
		h.want(got, http.StatusCreated)
		return coretest.Decode[Upload](t, got.body)
	}
	begun := upload()
	if begun.ID != made.ID {
		t.Fatalf("the upload is %s, want the id of the offer %s", begun.ID, made.ID)
	}
	h.wantAppended(h.append(begun.ID, 0, content[:400]), 400, "incomplete")
	if waiting := h.waitingAt(straightPhone, offered); len(waiting) != 1 || waiting[0].Offer == nil {
		t.Fatalf("while the hub gets it the phone sees %+v", waiting)
	}
	h.callAs(coretest.Caller.DeviceID)
	h.wantAppended(h.append(begun.ID, 400, content[400:]), 1000, "complete")
	if waiting := h.waitingAt(straightPhone, offered); len(waiting) != 1 || waiting[0].Offer != nil || waiting[0].ID != made.ID {
		t.Fatalf("when the hub has it the phone sees %+v", waiting)
	}
	h.want(h.tryToOffer(requestKey, forPhone(content, nil)), http.StatusConflict)
	h.want(h.reportAs(straightPhone, made.ID, `{}`), http.StatusNoContent)
	if arrived := h.arrivals("").Items; len(arrived) != 1 || arrived[0].Way != "hub" {
		t.Fatalf("arrived: %+v", arrived)
	}
}

func TestAKeyStaysWithItsFileForUploadsAndOffers(t *testing.T) {
	t.Parallel()
	content := pattern(1000, 1)
	fields := map[string]any{"name": "film.mp4", "sizeBytes": len(content), "sha256": hashOf(content), "recipientId": straightPhone}
	for name, change := range map[string]map[string]any{
		"another size":   {"sizeBytes": 999},
		"another hash":   {"sha256": hashOf(pattern(1000, 2))},
		"another device": {"recipientId": receivingPhone},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			other := maps.Clone(fields)
			maps.Copy(other, change)
			h := newHarnessWithStraightPhone(t)
			h.callAs(coretest.Caller.DeviceID)
			begun := coretest.Decode[Upload](t, h.proposeWith(requestKey, other).body)
			h.want(h.tryToOffer(requestKey, forPhone(content, nil)), http.StatusConflict)
			if kept := h.received(begun.ID); kept != 0 {
				t.Fatalf("the upload stands at %d", kept)
			}

			h = newHarnessWithStraightPhone(t)
			made := h.offer(forPhone(content, nil))
			h.want(h.proposeWith(requestKey, other), http.StatusConflict)
			if again := h.proposeWith(requestKey, fields); coretest.Decode[Upload](t, again.body).ID != made.ID {
				t.Fatalf("the file of the offer is refused: %s", again.body)
			}
		})
	}
}

func TestAPhoneThatWakesLateEndsTheUpload(t *testing.T) {
	t.Parallel()
	h := newHarnessWithStraightPhone(t)
	content := pattern(1000, 1)
	h.callAs(coretest.Caller.DeviceID)
	fields := map[string]any{"name": "film.mp4", "sizeBytes": len(content), "sha256": hashOf(content), "recipientId": straightPhone}
	begun := coretest.Decode[Upload](t, h.proposeWith(requestKey, fields).body)
	h.wantAppended(h.append(begun.ID, 0, content[:400]), 400, "incomplete")
	made := h.offer(forPhone(content, nil))
	if made.ID != begun.ID {
		t.Fatalf("the offer is %s, want the id of the upload %s", made.ID, begun.ID)
	}
	h.want(h.reportAs(straightPhone, made.ID, `{}`), http.StatusNoContent)
	h.callAs(coretest.Caller.DeviceID)
	h.want(h.append(begun.ID, 400, content[400:]), http.StatusNotFound)
	h.wantOnDisk(begun.ID, false)
	if arrived := h.arrivals("").Items; len(arrived) != 1 || arrived[0].Way != "direct" {
		t.Fatalf("arrived: %+v", arrived)
	}
}

func TestAnOfferLivesAsLongAsItsSender(t *testing.T) {
	t.Parallel()
	h := newHarnessWithStraightPhone(t)
	content := pattern(1000, 1)
	made := h.offer(forPhone(content, nil))
	for range 4 {
		h.clock.advance(4 * time.Minute)
		if told := h.renew(made.ID); told != made {
			t.Fatalf("a renewed offer is %+v, want %+v", told, made)
		}
	}
	h.restart()
	if told := h.offeredTo(made.ID); told.State != "open" || told.Source.FetchKey != made.FetchKey {
		t.Fatalf("after a restart the phone hears %+v", told)
	}
	h.clock.advance(6 * time.Minute)
	if told := h.offeredTo(made.ID); told.State != "closed" || told.Source != nil || len(h.waitingAt(straightPhone, offered)) != 0 {
		t.Fatalf("without its sender the offer is %+v", told)
	}
	if err := h.service.expire(t.Context()); err != nil {
		t.Fatal(err)
	}
	if told := h.renew(made.ID); told != (FileOffer{ID: made.ID, State: "closed"}) {
		t.Fatalf("the sender hears %+v", told)
	}
	again := h.offer(forPhone(content, map[string]any{"port": offerPort + 1}))
	if again.ID != made.ID || again.State != "open" || again.FetchKey == made.FetchKey || again.ProofKey == made.ProofKey {
		t.Fatalf("offered again it is %+v, before it was %+v", again, made)
	}
	if told := h.offeredTo(made.ID); told.Source == nil || told.Source.URL != "http://100.64.0.1:4201" {
		t.Fatalf("the phone hears %+v", told)
	}
	h.callAs(coretest.Caller.DeviceID)
	h.want(h.remove("/file-offers/"+made.ID), http.StatusNoContent)
	if told := h.offeredTo(made.ID); told.State != "closed" {
		t.Fatalf("a withdrawn offer is %+v", told)
	}
	h.clock.advance(8 * 24 * time.Hour)
	if err := h.service.expire(t.Context()); err != nil {
		t.Fatal(err)
	}
	h.want(h.get("/file-offers/"+made.ID), http.StatusNotFound)
}

func TestAPhoneSaysWhyItCannotTakeAnOffer(t *testing.T) {
	t.Parallel()
	h := newHarnessWithStraightPhone(t)
	made := h.offer(forPhone(pattern(1000, 1), nil))
	h.want(h.reportAs(straightPhone, made.ID, `{"problem":"there is no space for it"}`), http.StatusNoContent)
	told := h.renew(made.ID)
	if told.State != "closed" || told.Problem == nil || *told.Problem != "there is no space for it" || told.FetchKey != "" {
		t.Fatalf("the sender hears %+v", told)
	}
	if len(h.arrivals("").Items) != 0 {
		t.Fatal("it is in the list of what arrived")
	}
}

func TestOnlySenderAndRecipientKnowAnOffer(t *testing.T) {
	t.Parallel()
	h := newHarnessWithStraightPhone(t)
	made := h.offer(forPhone(pattern(1000, 1), nil))
	for _, deviceID := range []string{receivingPhone, straightPhone} {
		h.callAs(deviceID)
		h.want(h.call(http.MethodPost, "/file-offers/"+made.ID+"/renewals", nil, nil), http.StatusNotFound)
		h.want(h.remove("/file-offers/"+made.ID), http.StatusNoContent)
	}
	for _, deviceID := range []string{receivingPhone, coretest.Caller.DeviceID} {
		h.callAs(deviceID)
		h.want(h.get("/file-offers/"+made.ID), http.StatusNotFound)
	}
	h.want(h.reportAs(receivingPhone, made.ID, `{}`), http.StatusNotFound)
	if len(h.waitingAt(receivingPhone, offered)) != 0 || h.offeredTo(made.ID).State != "open" {
		t.Fatal("another device sees or changes the offer")
	}
}

func TestAnOfferNeedsAPhoneThatFetchesStraight(t *testing.T) {
	t.Parallel()
	h := newHarnessWithStraightPhone(t)
	content := pattern(1000, 1)
	for name, one := range map[string]struct {
		changes map[string]any
		status  int
	}{
		"an older app":     {map[string]any{"recipientId": receivingPhone}, http.StatusConflict},
		"a computer":       {map[string]any{"recipientId": computer}, http.StatusConflict},
		"itself":           {map[string]any{"recipientId": coretest.Caller.DeviceID}, http.StatusUnprocessableEntity},
		"nobody":           {map[string]any{"recipientId": "n-nobody"}, http.StatusUnprocessableEntity},
		"an empty file":    {map[string]any{"sizeBytes": 0}, http.StatusUnprocessableEntity},
		"no port":          {map[string]any{"port": 0}, http.StatusUnprocessableEntity},
		"a wrong type":     {map[string]any{"mediaType": "video mp4"}, http.StatusUnprocessableEntity},
		"a folder outside": {map[string]any{"group": map[string]any{"key": "holiday-1", "name": "a", "count": 1, "folder": ".."}}, http.StatusUnprocessableEntity},
	} {
		if got := h.tryToOffer(requestKey, forPhone(content, one.changes)); got.status != one.status {
			t.Errorf("%s gives %d, want %d: %s", name, got.status, one.status, got.body)
		}
	}
	if nudged := h.fixture.Push.Nudged(core.NudgeOffers); len(nudged) != 0 {
		t.Fatalf("the hub woke %v", nudged)
	}
	h.offer(forPhone(content, nil))
	h.want(h.tryToOffer(requestKey, forPhone(pattern(1000, 2), nil)), http.StatusConflict)
	h.fixture.Devices.Items[0].Address = h.fixture.Devices.Items[2].Address
	h.want(h.tryToOffer("another-key", forPhone(content, nil)), http.StatusServiceUnavailable)
}
