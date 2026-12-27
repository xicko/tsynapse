package news

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/node/idle"
)

var errAway = errors.New("the hub is away")

var (
	atWork  = idle.State{}
	resting = idle.State{Unused: awayAfter}
	locked  = idle.State{IsAway: true}
)

func untilTheEnd(ctx context.Context, _ func()) error {
	<-ctx.Done()
	return ctx.Err()
}

func nobodyIsHere() *presence {
	return &presence{look: func(context.Context) (idle.State, error) { return resting, nil }, follow: untilTheEnd}
}

type watched struct {
	mutex   sync.Mutex
	started time.Time
	seen    idle.State
	lastUse time.Time
	lookErr error
	tellErr error
	deaf    error
	looks   int
	told    []string
	changed func()
	ended   chan error
}

func watchPresence(t *testing.T, w *watched) {
	t.Helper()
	w.started, w.ended = time.Now(), make(chan error, 1)
	made := &presence{
		look: func(context.Context) (idle.State, error) {
			w.mutex.Lock()
			defer w.mutex.Unlock()
			w.looks++
			seen := w.seen
			if !w.lastUse.IsZero() {
				seen.Unused = time.Since(w.lastUse)
			}
			return seen, w.lookErr
		},
		follow: func(ctx context.Context, changed func()) error {
			if w.deaf != nil {
				return w.deaf
			}
			w.mutex.Lock()
			w.changed = changed
			w.mutex.Unlock()
			return untilTheEnd(ctx, changed)
		},
		tell: func(_ context.Context, inUse bool) error {
			w.mutex.Lock()
			defer w.mutex.Unlock()
			said := "away"
			if inUse {
				said = "in use"
			}
			w.told = append(w.told, time.Since(w.started).String()+" "+said)
			return w.tellErr
		},
		logger: slog.New(slog.DiscardHandler),
	}
	go func() { w.ended <- made.run(t.Context()) }()
}

func (w *watched) change(seen idle.State, tellErr error) {
	w.mutex.Lock()
	defer w.mutex.Unlock()
	w.seen, w.lastUse, w.tellErr = seen, time.Time{}, tellErr
}

func (w *watched) fail(reason error) {
	w.mutex.Lock()
	defer w.mutex.Unlock()
	w.lookErr = reason
}

func (w *watched) signal(seen idle.State) {
	w.change(seen, nil)
	w.mutex.Lock()
	defer w.mutex.Unlock()
	w.changed()
}

func (w *watched) wantLooks(t *testing.T, atMost int) {
	t.Helper()
	w.mutex.Lock()
	defer w.mutex.Unlock()
	if w.looks > atMost {
		t.Fatalf("%d looks, want at most %d", w.looks, atMost)
	}
	w.looks = 0
}

func (w *watched) want(t *testing.T, passed time.Duration, want ...string) {
	t.Helper()
	until.StillAfter(passed)
	w.mutex.Lock()
	defer w.mutex.Unlock()
	if !slices.Equal(w.told, want) {
		t.Fatalf("told %q, want %q", w.told, want)
	}
	w.told = nil
}

func TestTheHubHearsWhileTheComputerIsInUse(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		w := &watched{seen: resting}
		watchPresence(t, w)
		w.want(t, 5*time.Minute-time.Second)
		w.change(atWork, nil)
		w.want(t, 4*time.Minute, "5m0s in use", "7m0s in use")
		w.wantLooks(t, 32)
		w.change(resting, nil)
		w.want(t, 5*time.Minute, "9m0s away")
	})
}

func TestTheEndOfUseIsSaidAtItsMoment(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		w := &watched{lastUse: time.Now().Add(-time.Minute)}
		watchPresence(t, w)
		w.want(t, 3*time.Minute, "0s in use", "1m0s away")
	})
}

func TestTheHubNeverForgetsAComputerInUse(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		w := &watched{lastUse: time.Now().Add(-90 * time.Second)}
		watchPresence(t, w)
		w.want(t, time.Second, "0s in use")
		w.change(atWork, nil)
		w.want(t, 5*time.Minute, "2m0s in use", "4m0s in use")
	})
}

func TestALockIsSaidAtOnceAndLooksRest(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		w := &watched{seen: atWork}
		watchPresence(t, w)
		w.want(t, 10*time.Second, "0s in use")
		w.signal(locked)
		w.want(t, 2*time.Second, "11s away")
		w.wantLooks(t, 2)
		w.want(t, time.Hour)
		w.wantLooks(t, 60)
		w.signal(atWork)
		w.want(t, 2*time.Second, "1h0m13s in use")
	})
}

func TestALockIsNoticedLaterWithoutItsSignal(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		w := &watched{seen: atWork, deaf: errAway}
		watchPresence(t, w)
		w.want(t, time.Second, "0s in use")
		w.change(locked, nil)
		w.want(t, 2*time.Minute, "2m0s away")
		w.change(atWork, nil)
		w.want(t, time.Minute, "3m0s in use")
	})
}

func TestALostWordIsSaidAgain(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		w := &watched{seen: atWork, tellErr: errAway}
		watchPresence(t, w)
		w.want(t, time.Second, "0s in use")
		w.change(atWork, nil)
		w.want(t, time.Minute, "10s in use")
		w.change(resting, errAway)
		w.want(t, 70*time.Second, "2m10s away")
		w.change(resting, nil)
		w.want(t, 5*time.Minute, "2m20s away")
	})
}

func TestOneLookThatFailsDoesNotEndTheWatch(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		w := &watched{seen: resting}
		watchPresence(t, w)
		w.want(t, time.Second)
		w.fail(errAway)
		w.want(t, 10*time.Minute)
		w.wantLooks(t, 12)
		w.fail(nil)
		w.change(atWork, nil)
		until.StillAfter(lookAfterFailure)
		w.mutex.Lock()
		defer w.mutex.Unlock()
		if len(w.told) != 1 || !strings.HasSuffix(w.told[0], "in use") {
			t.Fatalf("told %q after the system answered again", w.told)
		}
	})
}

func TestAnOldHubHearsOnlyOnceThatAComputerIsInUse(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		w := &watched{seen: atWork, tellErr: node.ErrUnknownPath}
		watchPresence(t, w)
		if err := <-w.ended; err != nil || len(w.told) != 1 {
			t.Fatalf("run() = %v after %q", err, w.told)
		}
	})
}

func TestTheHubIsToldOverTheNetwork(t *testing.T) {
	t.Parallel()
	hub := newLiveHub(t)
	running := watch(t, config.Node{HubURL: hub.server.URL})
	until.True(t, "the hub knows that the computer is in use", func() bool { return hub.asked("/api/v1/devices/desk/activity") > 0 })
	running.end()
}
