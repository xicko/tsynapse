package notifications

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (h *harness) sendBatch(t *testing.T, nodeID string, batch any) (nodelink.MirrorReceipt, error) {
	t.Helper()
	body, isRaw := batch.(json.RawMessage)
	if !isRaw {
		encoded, err := json.Marshal(batch)
		if err != nil {
			t.Fatal(err)
		}
		body = encoded
	}
	answer, err := h.service.LinkHandlers(nodeID)[nodelink.MethodNotificationsMirrorBatch](t.Context(), body, nil)
	if err != nil {
		return nodelink.MirrorReceipt{}, err
	}
	return answer.(nodelink.MirrorReceipt), nil
}

func (h *harness) computerBatch(sequences ...int64) nodelink.MirrorBatch {
	batch := nodelink.MirrorBatch{QueueID: queue, SentAt: h.clock.now()}
	for _, sequence := range sequences {
		batch.Items = append(batch.Items, nodelink.MirroredItem{Sequence: sequence, Content: nodelink.MirroredNotification{
			Platform: "linux", AppID: "org.example.Chat", AppName: "Chat", Title: "Ann",
			Body: "message " + strconv.FormatInt(sequence, 10), PostedAt: h.clock.now().Add(-time.Second),
		}})
	}
	return batch
}

func TestAComputerSendsABatchOnce(t *testing.T) {
	t.Parallel()
	h := newComputerHarness(t)
	for range 3 {
		receipt, err := h.sendBatch(t, laptop.DeviceID, h.computerBatch(1, 2, 3))
		if err != nil || receipt.LastSequence != 3 || receipt.Refused != 0 {
			t.Fatalf("answered %+v, %v", receipt, err)
		}
		h.clock.advance(3 * 24 * time.Hour)
	}
	h.wantTotals(t, 3, 1, 3)
	if pushed := h.Push.Sent()[0]; pushed.Title.String() != "laptop: Chat" || pushed.ExcludeDeviceID != laptop.DeviceID {
		t.Fatalf("pushed %+v", pushed)
	}
}

func TestWhatAComputerFindsUnimportantIsKeptAndToldNobody(t *testing.T) {
	t.Parallel()
	h := newComputerHarness(t)
	batch := h.computerBatch(1, 2)
	batch.Items[0].Content.Silent = true
	if receipt, err := h.sendBatch(t, laptop.DeviceID, batch); err != nil || receipt.LastSequence != 2 {
		t.Fatalf("answered %+v, %v", receipt, err)
	}
	h.wantTotals(t, 2, 1, 1)
	if pushed := h.Push.Sent()[0]; !strings.Contains(pushed.Body.String(), "message 2") {
		t.Fatalf("pushed %+v", pushed)
	}
}

func TestABadItemOfAComputerIsCountedAndLeftOut(t *testing.T) {
	t.Parallel()
	h := newComputerHarness(t)
	batch := h.computerBatch(1, 2, 3)
	batch.Items[1].Content.Platform = "android"
	receipt, err := h.sendBatch(t, laptop.DeviceID, batch)
	if err != nil || receipt.LastSequence != 3 || receipt.Refused != 1 {
		t.Fatalf("answered %+v, %v", receipt, err)
	}
	h.wantTotals(t, 2, 1, 2)
}

func TestABatchOfAComputerThatIsNoBatchIsRefused(t *testing.T) {
	t.Parallel()
	h := newComputerHarness(t)
	withoutQueue, withoutTime := h.computerBatch(1), h.computerBatch(1)
	withoutQueue.QueueID, withoutTime.SentAt = "", time.Time{}
	for name, body := range map[string]any{
		"no JSON":     json.RawMessage(`{"items":`),
		"no queue":    withoutQueue,
		"no time":     withoutTime,
		"no sequence": h.computerBatch(0),
		"101 items":   h.computerBatch(make([]int64, mostInBatch+1)...),
	} {
		if _, err := h.sendBatch(t, laptop.DeviceID, body); !nodelink.HasCode(err, nodelink.CodeInvalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := h.sendBatch(t, "stranger", h.computerBatch(1)); !nodelink.HasCode(err, nodelink.CodeNotFound) {
		t.Errorf("a computer that is not known yet: %v", err)
	}
	h.wantTotals(t, 0, 0, 0)
}

func TestAComputerKeepsItsBatchWhileTheDatabaseIsAway(t *testing.T) {
	t.Parallel()
	h := newComputerHarness(t)
	h.service.devices = brokenDevices{problem: errors.New("dial tcp: connection refused")}
	if _, err := h.sendBatch(t, laptop.DeviceID, h.computerBatch(1)); !nodelink.HasCode(err, nodelink.CodeUnavailable) {
		t.Errorf("without its device: %v", err)
	}
	h.service.devices = h.Devices
	h.database.Close()
	if _, err := h.sendBatch(t, laptop.DeviceID, h.computerBatch(1)); !nodelink.HasCode(err, nodelink.CodeUnavailable) {
		t.Errorf("without a database: %v", err)
	}
	if strings.Contains(h.logs.String(), "message 1") {
		t.Fatalf("the log holds the text: %s", h.logs)
	}
}

func TestBatchesOfAComputerHaveALimit(t *testing.T) {
	t.Parallel()
	turns := newTurns(betweenBatched, mostBatchedAtOnce)
	now := time.Date(2030, 5, 1, 12, 0, 0, 0, time.UTC)
	for range mostBatchedAtOnce / mostInBatch {
		if !turns.take("laptop1", now, mostInBatch) {
			t.Fatal("a waiting queue was refused")
		}
	}
	if turns.take("laptop1", now, 1) || !turns.take("desk1", now, mostInBatch) {
		t.Fatal("the limit holds for the wrong computer")
	}
	if !turns.take("laptop1", now.Add(5*betweenBatched), 5) {
		t.Fatal("the room does not come back")
	}
}

func TestABatchIsFinishedWhenTheLinkEnds(t *testing.T) {
	t.Parallel()
	h := newComputerHarness(t)
	body, err := json.Marshal(h.computerBatch(1, 2))
	if err != nil {
		t.Fatal(err)
	}
	ctx, hangUp := context.WithCancel(t.Context())
	holder, err := h.database.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = holder.Rollback(context.Background()) })
	if _, err := holder.Exec(t.Context(), "INSERT INTO mirror_queues (device_id, queue_id, last_received_at) VALUES ($1, $2, now())", laptop.DeviceID, queue); err != nil {
		t.Fatal(err)
	}
	finished := make(chan error, 1)
	go func() {
		_, err := h.service.LinkHandlers(laptop.DeviceID)[nodelink.MethodNotificationsMirrorBatch](ctx, body, nil)
		finished <- err
	}()
	until.True(t, "the batch waits for the other one", func() bool {
		var waiting int
		err := h.database.QueryRow(t.Context(), `SELECT count(*) FROM pg_stat_activity
			WHERE datname = current_database() AND wait_event_type = 'Lock'`).Scan(&waiting)
		return err == nil && waiting == 1
	})
	hangUp()
	if err := holder.Rollback(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := until.Received(t, finished); err != nil {
		t.Fatal(err)
	}
	h.wantTotals(t, 2, 1, 2)
}
