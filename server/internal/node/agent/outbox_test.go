package agent

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func openFolder(t *testing.T, directory string) *os.Root {
	t.Helper()
	folder, err := os.OpenRoot(directory)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = folder.Close() })
	return folder
}

func newTestBox(t *testing.T, directory, sessionID string) *outbox {
	t.Helper()
	box, err := openOutbox(openFolder(t, directory), sessionID, func() {}, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(box.close)
	return box
}

func fill(t *testing.T, box *outbox, count int) {
	t.Helper()
	for number := range count {
		box.add(t.Context(), nodelink.AgentEvent{Kind: "message", Text: strconv.Itoa(number + 1)}, false)
	}
}

func numbers(events []nodelink.AgentEvent) []int64 {
	var found []int64
	for _, event := range events {
		found = append(found, event.Number)
	}
	return found
}

func wantBatch(t *testing.T, box *outbox, first, last int64) {
	t.Helper()
	found := numbers(box.batch())
	if int64(len(found)) != last-first+1 || found[0] != first || found[len(found)-1] != last {
		t.Fatalf("batch = %v, want %d to %d", found, first, last)
	}
}

func TestUnconfirmedEventsSurviveARestart(t *testing.T) {
	t.Parallel()
	directory, id := t.TempDir(), uuid.NewString()
	box := newTestBox(t, directory, id)
	fill(t, box, 5)
	if err := box.confirm(2); err != nil {
		t.Fatal(err)
	}
	box.close()

	reopened := newTestBox(t, directory, id)
	wantBatch(t, reopened, 1, 5)
	if err := reopened.confirm(2); err != nil {
		t.Fatal(err)
	}
	wantBatch(t, reopened, 3, 5)
	fill(t, reopened, 1)
	wantBatch(t, reopened, 3, 6)
	if err := reopened.confirm(6); err != nil {
		t.Fatal(err)
	}
	reopened.close()
	if again := newTestBox(t, directory, id); !again.isEmpty() {
		t.Fatalf("confirmed events came back: %v", again.batch())
	}
}

func TestAHalfWrittenEventIsDropped(t *testing.T) {
	t.Parallel()
	directory, id := t.TempDir(), uuid.NewString()
	box := newTestBox(t, directory, id)
	fill(t, box, 3)
	box.close()
	path := filepath.Join(directory, id+spoolSuffix)
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, content[:len(content)-10], 0o600); err != nil {
		t.Fatal(err)
	}
	reopened := newTestBox(t, directory, id)
	wantBatch(t, reopened, 1, 2)
	fill(t, reopened, 1)
	reopened.close()
	wantBatch(t, newTestBox(t, directory, id), 1, 3)
}

func TestEventsContinueAfterTheHubsLastNumber(t *testing.T) {
	t.Parallel()
	box := newTestBox(t, t.TempDir(), uuid.NewString())
	box.startAfter(40)
	fill(t, box, 2)
	wantBatch(t, box, 41, 42)
	if err := box.confirm(10); err != nil {
		t.Fatal(err)
	}
	wantBatch(t, box, 11, 12)
	fill(t, box, 1)
	wantBatch(t, box, 11, 13)
}

func TestTheLastRestKeepsItsPlace(t *testing.T) {
	t.Parallel()
	box := newTestBox(t, t.TempDir(), uuid.NewString())
	box.startAfter(40)
	fill(t, box, 1)
	box.add(t.Context(), nodelink.AgentEvent{Kind: "state", State: stateIdle}, true)
	fill(t, box, 1)
	for _, step := range []struct{ confirmed, rested int64 }{{40, 42}, {10, 12}, {12, 12}} {
		if err := box.confirm(step.confirmed); err != nil {
			t.Fatal(err)
		}
		if !box.hasRestedSince(step.rested-1) || box.hasRestedSince(step.rested) {
			t.Fatalf("after %d the agent rested at %d, want %d", step.confirmed, box.rested, step.rested)
		}
	}
	box.startAfter(12)
	if box.hasRestedSince(1) {
		t.Fatal("a new run rested before it began")
	}
}

func TestBatchesHaveALimit(t *testing.T) {
	t.Parallel()
	box := newTestBox(t, t.TempDir(), uuid.NewString())
	fill(t, box, batchEvents+5)
	if got := len(box.batch()); got != batchEvents {
		t.Fatalf("a batch has %d events", got)
	}
	large := newTestBox(t, t.TempDir(), uuid.NewString())
	for range 3 {
		large.add(t.Context(), nodelink.AgentEvent{Text: strings.Repeat("a", batchBytes*2/3)}, false)
	}
	if got := len(large.batch()); got != 1 {
		t.Fatalf("a batch has %d large events", got)
	}
}

func TestAFullOutboxHoldsTheAgentBack(t *testing.T) {
	t.Parallel()
	folder := openFolder(t, t.TempDir())
	synctest.Test(t, func(t *testing.T) {
		box, err := openOutbox(folder, uuid.NewString(), func() {}, slog.New(slog.DiscardHandler))
		if err != nil {
			t.Fatal(err)
		}
		defer box.close()
		fill(t, box, outboxEvents)
		added := make(chan struct{})
		go func() {
			defer close(added)
			box.add(t.Context(), nodelink.AgentEvent{Text: "one more"}, false)
		}()
		synctest.Wait()
		select {
		case <-added:
			t.Fatal("a full outbox took another event")
		default:
		}
		box.add(t.Context(), nodelink.AgentEvent{Kind: "state", State: stateIdle}, true)
		if err := box.confirm(100); err != nil {
			t.Fatal(err)
		}
		<-added
		if box.last != outboxEvents+2 {
			t.Fatalf("the last event is %d", box.last)
		}

		fill(t, box, 98)
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		last := box.last
		box.add(ctx, nodelink.AgentEvent{Text: "stopped"}, false)
		if box.last != last {
			t.Fatal("a stopped agent grew a full outbox")
		}
	})
}

func TestOnlySessionFilesAreRead(t *testing.T) {
	t.Parallel()
	directory, id := t.TempDir(), uuid.NewString()
	for _, name := range []string{id + spoolSuffix, id + spoolSuffix + ".new", "notes.jsonl", "readme"} {
		if err := os.WriteFile(filepath.Join(directory, name), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	left, err := leftSessions(openFolder(t, directory))
	if err != nil || len(left) != 1 || left[0] != id {
		t.Fatalf("leftSessions() = %v, %v", left, err)
	}
}

func TestARequestWaitsForTheEventsBeforeIt(t *testing.T) {
	t.Parallel()
	directory, id := t.TempDir(), uuid.NewString()
	synctest.Test(t, func(t *testing.T) {
		box := newTestBox(t, directory, id)
		waits := func(number int64) time.Duration {
			began := time.Now()
			box.waitUntilConfirmed(t.Context(), number)
			return time.Since(began)
		}
		confirms := func(number int64) {
			<-time.After(time.Millisecond)
			if err := box.confirm(number); err != nil {
				t.Error(err)
			}
		}
		if waited := waits(box.lastNumber()); waited != 0 {
			t.Fatalf("waited %s for nothing", waited)
		}
		fill(t, box, 2)
		asked := box.lastNumber()
		fill(t, box, 1)
		go func() {
			confirms(1)
			confirms(2)
		}()
		if waited := waits(asked); waited != 2*time.Millisecond {
			t.Fatalf("waited %s, want until the second event arrived", waited)
		}
		if waited := waits(box.lastNumber()); waited != confirmTimeout*slowness {
			t.Fatalf("waited %s for a hub that takes no events", waited)
		}
	})
}
