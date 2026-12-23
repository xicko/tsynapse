package notifications

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type batchHub struct {
	device string
	take   func(ctx context.Context, batch nodelink.MirrorBatch) error

	mutex   sync.Mutex
	batches []nodelink.MirrorBatch
	last    map[string]int64
	stored  []string
	singles int
}

func (h *batchHub) Hub() string { return h.device }

func (h *batchHub) Call(ctx context.Context, method string, parameters, result any) error {
	batch, isBatch := parameters.(nodelink.MirrorBatch)
	h.mutex.Lock()
	if !isBatch || method != nodelink.MethodNotificationsMirrorBatch {
		h.singles++
		h.mutex.Unlock()
		return errors.New("this hub takes batches")
	}
	h.batches = append(h.batches, batch)
	h.mutex.Unlock()
	if h.take != nil {
		if err := h.take(ctx, batch); err != nil {
			return err
		}
	}
	*result.(*nodelink.MirrorReceipt) = nodelink.MirrorReceipt{LastSequence: h.settle(batch)}
	return nil
}

func (h *batchHub) settle(batch nodelink.MirrorBatch) int64 {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	if h.last == nil {
		h.last = map[string]int64{}
	}
	for _, item := range batch.Items {
		if item.Sequence > h.last[batch.QueueID] {
			h.last[batch.QueueID] = item.Sequence
			h.stored = append(h.stored, item.Content.Title)
		}
	}
	return h.last[batch.QueueID]
}

func (h *batchHub) sizes() []int {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	found := make([]int, 0, len(h.batches))
	for _, batch := range h.batches {
		found = append(found, len(batch.Items))
	}
	return found
}

func (h *batchHub) titles() []string {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	return slices.Clone(h.stored)
}

func (h *batchHub) wantStored(t *testing.T, want ...string) {
	t.Helper()
	if stored := h.titles(); !slices.Equal(stored, want) {
		t.Fatalf("the hub stored %q, want %q", stored, want)
	}
}

func (e *Executor) joined(t *testing.T, hub *batchHub) (unlink func()) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	finished := make(chan error, 1)
	go func() { finished <- e.Run(ctx, hub) }()
	synctest.Wait()
	return sync.OnceFunc(func() {
		cancel()
		if err := <-finished; err != nil {
			t.Errorf("Run() = %v, which would drop the hub link", err)
		}
	})
}

func collect(executor *Executor, count int) (want []string) {
	for number := range count {
		title := strconv.Itoa(number)
		executor.accept(posted{appID: "app" + strconv.Itoa(number%50), title: title, at: time.Now()})
		want = append(want, title)
	}
	return want
}

func TestThousandsArriveInAFewBatches(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		executor, _ := loggedExecutor(nil)
		want := collect(executor, 5_000)
		hub := &batchHub{}
		started := time.Now()
		defer executor.joined(t, hub)()
		if waited := time.Since(started); waited > 0 || len(hub.batches) != 50 {
			t.Fatalf("%d batches after %s", len(hub.batches), waited)
		}
		hub.wantStored(t, want...)
		if first, last := hub.batches[0], hub.batches[49]; first.Remaining != 4_900 || last.Remaining != 0 || hub.singles != 0 {
			t.Fatalf("%d and %d remain, %d single calls", first.Remaining, last.Remaining, hub.singles)
		}
	})
}

func TestAMessageGoesOutAtOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		executor, _ := loggedExecutor(nil)
		hub := &batchHub{}
		defer executor.joined(t, hub)()
		executor.accept(message("one"))
		synctest.Wait()
		hub.wantStored(t, "one")
		if sent := hub.batches[0]; !sent.SentAt.Equal(time.Now()) || sent.QueueID == "" {
			t.Fatalf("sent %+v", sent)
		}
	})
}

func TestALostAnswerOfABatchStoresNothingTwice(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		executor, _ := loggedExecutor(nil)
		want := collect(executor, 250)
		hub := &batchHub{}
		lost := 0
		hub.take = func(_ context.Context, batch nodelink.MirrorBatch) error {
			if lost < 5 {
				lost++
				hub.settle(batch)
				return nodelink.ErrDisconnected
			}
			return nil
		}
		defer executor.joined(t, hub)()
		pass(3 * 24 * time.Hour)
		hub.wantStored(t, want...)
	})
}

func TestASlowLinkGetsSmallerBatches(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		executor, _ := loggedExecutor(nil)
		want := collect(executor, 100)
		slow := true
		hub := &batchHub{take: func(ctx context.Context, batch nodelink.MirrorBatch) error {
			if slow && len(batch.Items) > 12 {
				<-ctx.Done()
				return ctx.Err()
			}
			slow = false
			return nil
		}}
		defer executor.joined(t, hub)()
		pass(10 * time.Minute)
		if got := hub.sizes(); !slices.Equal(got, []int{100, 50, 25, 12, 24, 48, 16}) {
			t.Fatalf("the batches had %v items", got)
		}
		hub.wantStored(t, want...)
	})
}

func TestABatchTheHubCannotReadIsTakenApart(t *testing.T) {
	for name, code := range map[string]nodelink.Code{"not valid": nodelink.CodeInvalid, "an error of the hub": nodelink.CodeInternal} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				executor, written := loggedExecutor(nil)
				want := slices.DeleteFunc(collect(executor, 100), func(title string) bool { return title == "37" })
				hub := &batchHub{take: func(_ context.Context, batch nodelink.MirrorBatch) error {
					if slices.ContainsFunc(batch.Items, func(item nodelink.MirroredItem) bool { return item.Content.Title == "37" }) {
						return nodelink.Errorf(code, "no")
					}
					return nil
				}}
				defer executor.joined(t, hub)()
				pass(longestWait + time.Hour)
				hub.wantStored(t, want...)
				if !executor.outbox.isEmpty() || written.String() == "" {
					t.Fatalf("%v still wait, the log is %q", titles(executor.outbox), written)
				}
			})
		})
	}
}

func TestAHubThatSettlesNothingIsNotAskedInALoop(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		executor, _ := loggedExecutor(nil)
		collect(executor, 3)
		silent := &silentHub{}
		ctx, cancel := context.WithCancel(t.Context())
		finished := make(chan error, 1)
		go func() { finished <- executor.Run(ctx, silent) }()
		pass(10 * time.Minute)
		cancel()
		if err := <-finished; err != nil {
			t.Errorf("Run() = %v, which would drop the hub link", err)
		}
		if silent.calls < 10 || silent.calls > 25 {
			t.Fatalf("asked %d times in ten minutes", silent.calls)
		}
	})
}

type silentHub struct{ calls int }

func (h *silentHub) Call(context.Context, string, any, any) error {
	h.calls++
	return nil
}

func TestTheNextHubIsAskedForBatchesAgain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		executor, _ := loggedExecutor(nil)
		executor.accept(message("one"))
		old := &fakeHub{}
		executor.linkTo(t, old)()
		wantTitles(t, old, "one")
		executor.accept(message("two"))
		updated := &batchHub{}
		defer executor.joined(t, updated)()
		updated.wantStored(t, "two")
	})
}

func TestAFloodReachesANewHubSlowly(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		executor, _ := loggedExecutor(nil)
		hub := &batchHub{}
		defer executor.joined(t, hub)()
		for number := range 12_000 {
			executor.accept(posted{appID: "loud", title: "loud " + strconv.Itoa(number), at: time.Now()})
			if number == 6_000 {
				executor.accept(message("a real one"))
			}
			pass(5 * time.Millisecond)
		}
		if count := len(hub.titles()); count > mostBatchedAtOnce+500 {
			t.Fatalf("the hub stored %d within a minute", count)
		}
		pass(time.Minute)
		if !slices.Contains(hub.titles(), "a real one") {
			t.Fatal("the flood hides the message of another app")
		}
	})
}

func TestTheLogOfABatchHoldsNoText(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		executor, written := loggedExecutor(nil)
		executor.accept(message("Ann"))
		refusals := []error{nodelink.ErrDisconnected, nodelink.Errorf(nodelink.CodeInternal, "broken"), nodelink.Errorf(nodelink.CodeInvalid, "not valid")}
		hub := &batchHub{take: func(context.Context, nodelink.MirrorBatch) error {
			refusal := refusals[0]
			refusals = refusals[1:]
			return refusal
		}}
		defer executor.joined(t, hub)()
		pass(time.Minute)
		if len(refusals) != 0 || written.String() == "" {
			t.Fatalf("%d refusals were not used, the log is %q", len(refusals), written)
		}
		for _, private := range []string{"Ann", "123456", "org.example.Chat"} {
			if strings.Contains(written.String(), private) {
				t.Errorf("the log holds %q: %s", private, written)
			}
		}
	})
}
