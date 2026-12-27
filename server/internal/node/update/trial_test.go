//go:build unix

package update

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/installed"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func worksAfter(event string) string {
	return "while [ ! -e '" + event + "' ]; do sleep 0.01; done\n" + works
}

func (l *laptop) hear(t *testing.T, version string) {
	t.Helper()
	l.Linked(nodelink.HubRelease{Version: version})
	l.mustLeave(t, l.care(t, nothingRuns))
}

func TestAProgramThatDoesNotWorkIsLeftOut(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		behaviour string
		patience  time.Duration
		leaving   time.Duration
		reason    string
	}{
		"it ends at once":          {endsAtOnce, patience, patience, "panic: the new program is broken"},
		"it says why it ends":      {saysWhy, patience, patience, "the settings cannot be read"},
		"it links and ends":        {linksAndEnds, patience, patience, "stopped by itself: exit status 1"},
		"it hangs":                 {hangs, 5 * time.Millisecond, patience, "does not link to the hub"},
		"it hangs and never stops": {hangsForever, 5 * time.Millisecond, time.Millisecond, "does not link to the hub"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			laptop := newLaptop(t)
			laptop.pace.Trial.Patience, laptop.pace.Trial.Leaving, laptop.pace.Trial.Proven = test.patience, test.leaving, patience
			laptop.release(t, newRelease, oldTime+1, test.behaviour)
			for attempt := range mostAttempts {
				laptop.hear(t, newRelease)
				if laptop.Try(t.Context()) {
					t.Fatal("the program was replaced")
				}
				laptop.waitFor(t, nodelink.UpdateFailed, test.reason)
				laptop.wantFiles(t, laptop.first, "")
				if found := laptop.known(t); found.Attempts != attempt+1 {
					t.Fatalf("%d attempts are known, want %d", found.Attempts, attempt+1)
				}
			}

			laptop.startAgain(nil)
			laptop.Linked(nodelink.HubRelease{Version: newRelease})
			if wait := laptop.look(t.Context(), doing(nothingRuns)); wait != laptop.pace.Idle {
				t.Fatalf("the computer tries again after %s", wait)
			}
			laptop.waitFor(t, nodelink.UpdateFailed, test.reason)

			laptop.Told(nodelink.HubRelease{Version: newRelease, Retry: true})
			laptop.mustLeave(t, laptop.care(t, nothingRuns))
			third := laptop.release(t, nextOne, oldTime+2, works)
			laptop.hear(t, nextOne)
			if !laptop.Try(t.Context()) {
				t.Fatalf("a later release has no chance: %+v", laptop.Update())
			}
			laptop.wantFiles(t, third, laptop.first)
		})
	}
}

func TestAProgramThatEndedWhileTheComputerSleptIsNotProven(t *testing.T) {
	t.Parallel()
	laptop := newLaptop(t)
	laptop.pace.Trial.Proven = time.Nanosecond
	for range 500 {
		asleep := &child{links: make(chan bool, 1), ended: make(chan struct{}), errors: &lastWords{}}
		asleep.links <- true
		close(asleep.ended)
		waited := time.Duration(0)
		if laptop.watch(t.Context(), asleep, &waited) == nil {
			t.Fatal("a program that ended counts as proven")
		}
	}
}

func TestAProgramThatDoesNotStartHereIsNotTried(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct{ content, reason string }{
		"it is for another computer": {"\x7fELF for another processor", "does not start here"},
		"it is another version":      {programThat(oldRelease, works), "says that it is"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			laptop := newLaptop(t)
			laptop.hub.offer(t, laptop.key.Sign(t, describe(newRelease, oldTime+1, test.content)), test.content)
			laptop.Linked(nodelink.HubRelease{Version: newRelease})
			ctx, stop := context.WithCancel(t.Context())
			left := make(chan bool, 1)
			go func() { left <- laptop.Care(ctx, doing(nothingRuns)) }()
			until.True(t, "the update is tried as often as allowed", func() bool { return laptop.known(t).Attempts >= mostAttempts })
			laptop.waitFor(t, nodelink.UpdateFailed, test.reason)
			stop()
			if until.Received(t, left) {
				t.Fatal("the node left")
			}
			laptop.wantFiles(t, laptop.first, "")
		})
	}
}

func TestAProgramThatIsStillBusyIsAskedAgain(t *testing.T) {
	t.Parallel()
	laptop := newLaptop(t)
	next := laptop.place.Next()
	if err := os.WriteFile(next, []byte(programThat(newRelease, works)), installed.Mode); err != nil {
		t.Fatal(err)
	}
	writing, err := os.OpenFile(next, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	time.AfterFunc(busyPause/2, func() { _ = writing.Close() })
	if err := laptop.check(t.Context(), record{To: Program{Release: newRelease}}); err != nil {
		t.Fatalf("a program that is still written counts as broken: %v", err)
	}
}

func TestTimeWithoutANetworkIsNoFailure(t *testing.T) {
	t.Parallel()
	laptop := newLaptop(t)
	network := filepath.Join(t.TempDir(), "network")
	second := laptop.release(t, newRelease, oldTime+1, worksAfter(network))
	laptop.hear(t, newRelease)
	laptop.pace.Trial.Patience = laptop.pace.Trial.Probe
	laptop.hub.setAway(true)
	asked := len(laptop.hub.questions())
	replaced := make(chan bool, 1)
	go func() { replaced <- laptop.Try(t.Context()) }()
	until.True(t, "the new program asks the hub ten times", func() bool { return len(laptop.hub.questions()) >= asked+10*len(", ready") })
	if err := os.WriteFile(network, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if !until.Received(t, replaced) {
		t.Fatalf("the program was not replaced: %+v", laptop.Update())
	}
	laptop.wantFiles(t, second, laptop.first)
}

func TestAComputerThatIsSwitchedOffInTheMiddleTriesAgain(t *testing.T) {
	t.Parallel()
	laptop := newLaptop(t)
	second := laptop.release(t, newRelease, oldTime+1, works)
	laptop.hear(t, newRelease)
	laptop.pace.Trial.Proven = patience
	ctx, switchOff := context.WithCancel(t.Context())
	replaced := make(chan bool, 1)
	go func() { replaced <- laptop.Try(ctx) }()
	until.True(t, "the update is tried", func() bool { return laptop.known(t).Attempts > 0 })
	switchOff()
	if until.Received(t, replaced) {
		t.Fatal("the program was replaced before it had proven itself")
	}
	laptop.wantFiles(t, laptop.first, "")
	if found := laptop.known(t); found.Attempts != 0 {
		t.Fatalf("switching off counts as %d failed attempts", found.Attempts)
	}

	for attempts := range mostAttempts + 1 {
		laptop.startAgain(nil)
		cut := laptop.known(t)
		cut.Attempts = attempts
		if err := cut.write(laptop.options.Record); err != nil {
			t.Fatal(err)
		}
		laptop.Linked(nodelink.HubRelease{Version: newRelease})
		laptop.look(t.Context(), doing(nothingRuns))
		if laptop.IsReady() != (attempts < mostAttempts) {
			t.Fatalf("after %d power cuts the update is %+v", attempts, laptop.Update())
		}
	}
	laptop.waitFor(t, nodelink.UpdateFailed, "stopped 3 times")

	laptop.startAgain(nil)
	laptop.Told(nodelink.HubRelease{Version: newRelease, Retry: true})
	laptop.mustLeave(t, laptop.care(t, nothingRuns))
	if !laptop.Try(t.Context()) {
		t.Fatalf("the program was not replaced: %+v", laptop.Update())
	}
	laptop.wantFiles(t, second, laptop.first)
}

func TestAnInstallationByHandWins(t *testing.T) {
	t.Parallel()
	laptop := newLaptop(t)
	installed := filepath.Join(t.TempDir(), "installed")
	laptop.release(t, newRelease, oldTime+1, worksAfter(installed))
	laptop.hear(t, newRelease)
	replaced := make(chan bool, 1)
	go func() { replaced <- laptop.Try(t.Context()) }()
	until.True(t, "the update is tried", func() bool { return laptop.known(t).Attempts > 0 })
	byHand := filepath.Join(t.TempDir(), "by hand")
	if err := os.WriteFile(byHand, []byte("by hand"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := laptop.place.Put(byHand); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(installed, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if !until.Received(t, replaced) {
		t.Fatalf("the old program goes on: %+v", laptop.Update())
	}
	laptop.wantFiles(t, "by hand", "")
}

func TestADownloadThatDisappearedIsNotTried(t *testing.T) {
	t.Parallel()
	laptop := newLaptop(t)
	laptop.release(t, newRelease, oldTime+1, works)
	laptop.hear(t, newRelease)
	if err := os.WriteFile(laptop.place.Next(), []byte("something else"), 0o600); err != nil {
		t.Fatal(err)
	}
	if laptop.Try(t.Context()) {
		t.Fatal("another program was put in place")
	}
	laptop.wantFiles(t, laptop.first, "")
	laptop.hear(t, newRelease)
	if !laptop.Try(t.Context()) {
		t.Fatalf("the program was not loaded again: %+v", laptop.Update())
	}
}
