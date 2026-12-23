package notifications

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type brokenReader struct {
	works bool
}

func (r *brokenReader) watch(ctx context.Context, ready func(), _ func(posted)) error {
	if !r.works {
		return errors.New("access was taken away")
	}
	ready()
	<-ctx.Done()
	return ctx.Err()
}

func (h *batchHub) reports() []nodelink.MirrorReport {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	found := make([]nodelink.MirrorReport, 0, len(h.batches))
	for _, batch := range h.batches {
		found = append(found, batch.MirrorReport)
	}
	return found
}

func (h *batchHub) wantStates(t *testing.T, want ...string) {
	t.Helper()
	reports := h.reports()
	if len(reports) != len(want) {
		t.Fatalf("reported %+v, want %q", reports, want)
	}
	for index, report := range reports {
		if report.State != want[index] {
			t.Fatalf("reported %+v, want %q", reports, want)
		}
	}
}

func TestTheHubHearsThatTheReaderStopped(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		reader := &brokenReader{works: true}
		executor, _ := loggedExecutor(reader)
		stop := executor.watching(t)
		hub := &batchHub{}
		defer executor.joined(t, hub)()
		hub.wantStates(t, readerWorks)
		stop()

		reader.works = false
		stop = executor.watching(t)
		pass(troubleAfter - 5*time.Second)
		hub.wantStates(t, readerWorks)
		pass(2 * newsInterval)
		hub.wantStates(t, readerWorks, readerFailed)
		pass(reportsAtLeast)
		hub.wantStates(t, readerWorks, readerFailed, readerFailed)
		stop()

		reader.works = true
		defer executor.watching(t)()
		hub.wantStates(t, readerWorks, readerFailed, readerFailed, readerWorks)
	})
}

func TestTheHubHearsHowManyWereLeftOut(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		executor, _ := loggedExecutor(&brokenReader{works: true})
		defer executor.watching(t)()
		stored := time.Now()
		for range mostAtOnceOfApp + 3 {
			executor.outbox.add(nodelink.MirroredNotification{AppID: "loop", Title: "again", PostedAt: stored})
		}
		pass(time.Minute)
		hub := &batchHub{}
		defer executor.joined(t, hub)()
		reports := hub.reports()
		if len(reports) == 0 || reports[0].LeftOut != 3 || reports[0].WaitingSince == nil || !reports[0].WaitingSince.Equal(stored) {
			t.Fatalf("reported %+v", reports)
		}
	})
}

func TestAnOldHubGetsNoReports(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		executor, _ := loggedExecutor(&brokenReader{works: true})
		defer executor.watching(t)()
		asked := 0
		hub := &batchHub{take: func(context.Context, nodelink.MirrorBatch) error {
			asked++
			return nodelink.Errorf(nodelink.CodeUnknownMethod, "unknown method")
		}}
		defer executor.joined(t, hub)()
		pass(3 * reportsAtLeast)
		if asked != 1 || hub.singles != 0 {
			t.Fatalf("asked %d times and sent %d", asked, hub.singles)
		}
	})
}
