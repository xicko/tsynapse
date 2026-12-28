package files

import (
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

func (h *harness) sendToComputer(key string, content []byte) File {
	h.t.Helper()
	got := h.proposeWith(key, map[string]any{"name": "a.txt", "sizeBytes": len(content), "sha256": hashOf(content), "recipientId": computer})
	h.want(got, http.StatusCreated)
	id := coretest.Decode[Upload](h.t, got.body).ID
	if len(content) > 0 {
		h.wantAppended(h.append(id, 0, content), int64(len(content)), "complete")
	}
	return h.file(id)
}

func (h *harness) waitingAfter(nodeID, fileID string) (nodelink.WaitingFiles, error) {
	h.t.Helper()
	body, err := json.Marshal(nodelink.FilesAfter{FileID: fileID})
	if err != nil {
		h.t.Fatal(err)
	}
	result, err := h.service.LinkHandlers(nodeID)[nodelink.MethodFilesWaiting](h.t.Context(), body, nil)
	if err != nil {
		return nodelink.WaitingFiles{}, err
	}
	waiting, valid := result.(nodelink.WaitingFiles)
	if !valid {
		h.t.Fatalf("the hub answered %v", result)
	}
	return waiting, nil
}

func (h *harness) waiting(nodeID string) []string {
	h.t.Helper()
	waiting, err := h.waitingAfter(nodeID, "")
	if err != nil {
		h.t.Fatal(err)
	}
	ids := []string{}
	for _, file := range waiting.Items {
		ids = append(ids, file.FileID)
	}
	return ids
}

func (h *harness) report(nodeID, body string) error {
	h.t.Helper()
	_, err := h.service.LinkHandlers(nodeID)[nodelink.MethodFilesDelivered](h.t.Context(), json.RawMessage(body), nil)
	return err
}

func (h *harness) delivered(nodeID, fileID, problem string) {
	h.t.Helper()
	body, err := json.Marshal(nodelink.FileDelivered{FileID: fileID, Problem: problem})
	if err != nil {
		h.t.Fatal(err)
	}
	if err := h.report(nodeID, string(body)); err != nil {
		h.t.Fatal(err)
	}
}

func TestAFileForAComputerWaitsForIt(t *testing.T) {
	t.Parallel()
	h := newHarnessWithComputer(t)
	content := pattern(10, 1)
	file := h.sendToComputer(requestKey, content)
	h.store("for everybody", content)
	unfinished := h.propose(map[string]any{"name": "b", "sizeBytes": 10, "recipientId": computer})
	h.want(unfinished, http.StatusCreated)
	if file.RecipientID == nil || *file.RecipientID != computer || file.DeliveredAt != nil {
		t.Fatalf("the file is %+v", file)
	}

	got, err := h.waitingAfter(computer, "")
	if err != nil {
		t.Fatal(err)
	}
	want := nodelink.WaitingFiles{Items: []nodelink.WaitingFile{{
		FileID: file.ID, SenderID: coretest.Caller.DeviceID, SenderName: "My phone", Key: requestKey, Name: "a.txt", SizeBytes: 10, SHA256: hashOf(content),
	}}}
	if !slices.Equal(got.Items, want.Items) || got.More {
		t.Fatalf("waiting = %+v, want %+v", got, want)
	}
	if others := h.waiting("n3"); len(others) != 0 {
		t.Fatalf("another computer is told about %q", others)
	}

	h.delivered("n3", file.ID, "")
	if got := h.waiting(computer); len(got) != 1 {
		t.Fatal("another computer took the file off the list")
	}
	h.clock.advance(time.Minute)
	h.delivered(computer, file.ID, "")
	taken := h.file(file.ID)
	if taken.DeliveredAt == nil || !taken.DeliveredAt.Equal(h.clock.Now()) || taken.DeliveryProblem != nil {
		t.Fatalf("the delivered file is %+v", taken)
	}
	if left := h.waiting(computer); len(left) != 0 {
		t.Fatalf("still waiting: %q", left)
	}
	h.delivered(computer, file.ID, "")
	h.delivered(computer, file.ID, "too late")
	if count := h.events.count(events.FileUpdated, file.ID); count != 1 {
		t.Fatalf("published %d updates, want 1", count)
	}
	if again := h.file(file.ID); again.DeliveryProblem != nil {
		t.Fatalf("a delivered file got the problem %q", *again.DeliveryProblem)
	}
}

func TestFilesThatCannotBeTakenDoNotHideNewerOnes(t *testing.T) {
	t.Parallel()
	h := newHarnessWithComputer(t)
	sent := []string{}
	for number := range waitingLimit + 1 {
		file := h.sendToComputer("request-"+strconv.Itoa(number), nil)
		sent = append(sent, file.ID)
		if number < waitingLimit {
			h.delivered(computer, file.ID, "it could not write")
		}
	}
	first, err := h.waitingAfter(computer, "")
	if err != nil || len(first.Items) != waitingLimit || !first.More {
		t.Fatalf("the first page has %d files and more = %v, %v", len(first.Items), first.More, err)
	}
	rest, err := h.waitingAfter(computer, first.Items[waitingLimit-1].FileID)
	if err != nil || rest.More || len(rest.Items) != 1 || rest.Items[0].FileID != sent[waitingLimit] {
		t.Fatalf("the rest is %+v, %v", rest, err)
	}
	if _, err := h.waitingAfter(computer, "the newest"); !nodelink.HasCode(err, nodelink.CodeInvalid) {
		t.Fatalf("a page after something that is no file got %v", err)
	}
}

func TestADeliveryProblemIsShownUntilItIsOver(t *testing.T) {
	t.Parallel()
	h := newHarnessWithComputer(t)
	file := h.sendToComputer(requestKey, pattern(10, 1))
	h.delivered(computer, file.ID, "it has no room")
	h.delivered(computer, file.ID, "it has no room")
	got := h.file(file.ID)
	if got.DeliveryProblem == nil || *got.DeliveryProblem != "it has no room" || got.DeliveredAt != nil {
		t.Fatalf("the file is %+v", got)
	}
	if count := h.events.count(events.FileUpdated, file.ID); count != 1 {
		t.Fatalf("published %d updates for one problem", count)
	}
	h.delivered(computer, file.ID, strings.Repeat("é", 1000))
	if got := h.file(file.ID); len([]rune(*got.DeliveryProblem)) != longestProblem {
		t.Fatalf("kept a problem of %d characters", len([]rune(*got.DeliveryProblem)))
	}
	if len(h.waiting(computer)) != 1 {
		t.Fatal("a file with a problem does not wait any more")
	}
	h.delivered(computer, file.ID, "")
	if got := h.file(file.ID); got.DeliveryProblem != nil || got.DeliveredAt == nil {
		t.Fatalf("the delivered file is %+v", got)
	}
}

func TestAReportThatIsNotValidIsRefused(t *testing.T) {
	t.Parallel()
	h := newHarnessWithComputer(t)
	file := h.sendToComputer(requestKey, pattern(10, 1))
	for _, body := range []string{`[]`, `{}`, `{"fileId":"x"}`, `{"fileId":"` + file.ID + `","problem":"\u0000"}`} {
		if err := h.report(computer, body); !nodelink.HasCode(err, nodelink.CodeInvalid) {
			t.Errorf("the report %s got %v", body, err)
		}
	}
	h.delivered(computer, newID(t), "")
	if len(h.waiting(computer)) != 1 {
		t.Fatal("a report about another file took this one off the list")
	}
}

func TestAFileThatIsDeletedOnItsWayDoesNotArrive(t *testing.T) {
	t.Parallel()
	h := newHarnessWithComputer(t)
	for name, step := range map[string]struct {
		caller string
		breaks bool
	}{
		"its-recipient": {computer, true},
		"somebody-else": {coretest.Caller.DeviceID, false},
	} {
		file := h.sendToComputer(name, pattern(32<<20, 1))
		h.callAs(step.caller)
		request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, h.url+"/files/"+file.ID+"/content", nil)
		if err != nil {
			t.Fatal(err)
		}
		fetched, err := h.client.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		h.callAs(coretest.Caller.DeviceID)
		h.want(h.remove("/files/"+file.ID), http.StatusNoContent)
		content, err := io.ReadAll(fetched.Body)
		if broke := err != nil && int64(len(content)) < file.SizeBytes; broke != step.breaks {
			t.Errorf("%s got %d of %d bytes, %v", name, len(content), file.SizeBytes, err)
		}
		_ = fetched.Body.Close()
	}
	until.True(t, "no fetch is left", func() bool {
		h.service.fetches.mutex.Lock()
		defer h.service.fetches.mutex.Unlock()
		return len(h.service.fetches.running) == 0
	})
}

func TestAnExpiredOrDeletedFileDoesNotWait(t *testing.T) {
	t.Parallel()
	h := newHarnessWithComputer(t)
	deleted := h.sendToComputer(requestKey, pattern(10, 1))
	got := h.propose(map[string]any{"name": "short", "sizeBytes": 0, "recipientId": computer, "expiresAt": h.clock.Now().Add(time.Minute)})
	h.want(got, http.StatusCreated)
	if len(h.waiting(computer)) != 2 {
		t.Fatalf("waiting = %q", h.waiting(computer))
	}
	h.want(h.remove("/files/"+deleted.ID), http.StatusNoContent)
	h.clock.advance(time.Minute + time.Second)
	if left := h.waiting(computer); len(left) != 0 {
		t.Fatalf("waiting = %q", left)
	}
}

func TestAComputerIsNudgedAndNobodyIsPushed(t *testing.T) {
	t.Parallel()
	h := newHarnessWithComputer(t)
	var nudges atomic.Int32
	h.fixture.Nodes.Handlers[nodelink.MethodFilesLook] = func(nodeID string, _ any) (any, error) {
		if nodeID != computer {
			t.Errorf("%s was nudged", nodeID)
		}
		nudges.Add(1)
		return struct{}{}, nil
	}
	h.sendToComputer("request-1", pattern(10, 1))
	if nudges.Load() != 0 {
		t.Fatal("a computer that does not receive files was asked")
	}
	h.fixture.Nodes.Capable = map[nodelink.Capability][]string{nodelink.CapabilityFiles: {computer}}
	h.sendToComputer("request-2", pattern(10, 1))
	h.sendToComputer("request-3", nil)
	if nudges.Load() != 2 {
		t.Fatalf("nudged %d times, want 2", nudges.Load())
	}
	if sent := h.fixture.Push.Sent(); len(sent) != 0 {
		t.Fatalf("pushed %+v for a file that is for one computer", sent)
	}
	h.store("for everybody", pattern(10, 1))
	if sent := h.fixture.Push.Sent(); len(sent) != 1 || nudges.Load() != 2 {
		t.Fatalf("pushed %+v and nudged %d times", sent, nudges.Load())
	}
}

func TestARecipientIsAnotherDevice(t *testing.T) {
	t.Parallel()
	h := newHarnessWithComputer(t)
	for _, recipientID := range []string{coretest.Caller.DeviceID, "n404"} {
		h.want(h.propose(map[string]any{"name": "a", "sizeBytes": 1, "recipientId": recipientID}), http.StatusUnprocessableEntity)
	}
}

func TestAKeyBelongsToOneRecipient(t *testing.T) {
	t.Parallel()
	h := newHarnessWithComputer(t)
	fields := map[string]any{"name": "a", "sizeBytes": 600, "recipientId": computer}
	first := h.createWithKey(fields)
	if again := h.createWithKey(fields); again.ID != first.ID {
		t.Fatalf("the repeated request started %s", again.ID)
	}
	delete(fields, "recipientId")
	h.want(h.proposeWith(requestKey, fields), http.StatusConflict)
}
