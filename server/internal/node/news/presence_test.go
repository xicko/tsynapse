package news

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node"
)

var errAway = errors.New("the hub is away")

func nobodyIsHere() *presence {
	return &presence{idleTime: func(context.Context) (time.Duration, error) { return awayAfter, nil }}
}

type watched struct {
	mutex   sync.Mutex
	started time.Time
	idleFor time.Duration
	idleErr error
	tellErr error
	told    []string
	ended   chan error
}

func watchPresence(t *testing.T, w *watched) {
	t.Helper()
	w.started, w.ended = time.Now(), make(chan error, 1)
	made := &presence{
		idleTime: func(context.Context) (time.Duration, error) {
			w.mutex.Lock()
			defer w.mutex.Unlock()
			return w.idleFor, w.idleErr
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

func (w *watched) change(idleFor time.Duration, tellErr error) {
	w.mutex.Lock()
	defer w.mutex.Unlock()
	w.idleFor, w.tellErr = idleFor, tellErr
}

func (w *watched) want(t *testing.T, passed time.Duration, want ...string) {
	t.Helper()
	time.Sleep(passed)
	synctest.Wait()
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
		w := &watched{idleFor: awayAfter}
		watchPresence(t, w)
		w.want(t, 5*time.Minute-time.Second)
		w.change(0, nil)
		w.want(t, 2*time.Minute, "5m0s in use", "6m0s in use")
		w.change(awayAfter, nil)
		w.want(t, 5*time.Minute, "7m0s away")
	})
}

func TestALostWordIsSaidAgain(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		w := &watched{tellErr: errAway}
		watchPresence(t, w)
		w.want(t, time.Second, "0s in use")
		w.change(0, nil)
		w.want(t, time.Minute, "30s in use")
		w.change(awayAfter, errAway)
		w.want(t, 30*time.Second, "1m30s away")
		w.change(awayAfter, nil)
		w.want(t, 5*time.Minute, "2m0s away")
	})
}

func TestNothingIsSaidWhenItCannotBeKnownOrHeard(t *testing.T) {
	t.Parallel()
	for name, w := range map[string]*watched{
		"an old hub":            {tellErr: node.ErrUnknownPath},
		"a system that is mute": {idleErr: errAway},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				watchPresence(t, w)
				if err := <-w.ended; err != nil || len(w.told) > 1 {
					t.Fatalf("run() = %v after %q", err, w.told)
				}
			})
		})
	}
}

func TestTheHubIsToldOverTheNetwork(t *testing.T) {
	t.Parallel()
	hub := newLiveHub(t)
	running := watch(t, config.Node{HubURL: hub.server.URL})
	for deadline := time.Now().Add(patience); hub.asked("/api/v1/devices/desk/activity") == 0; time.Sleep(5 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the hub does not know that the computer is in use")
		}
	}
	running.end()
}
