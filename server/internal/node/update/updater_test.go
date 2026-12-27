//go:build unix

package update

import (
	"context"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/release/releasetest"
	"github.com/xicko/tsynapse/server/internal/until"
)

func TestAComputerFollowsItsHub(t *testing.T) {
	t.Parallel()
	laptop := newLaptop(t)
	second := laptop.release(t, newRelease, oldTime+1, works)
	laptop.Linked(nodelink.HubRelease{Version: newRelease})
	laptop.mustLeave(t, laptop.care(t, nothingRuns))
	laptop.waitFor(t, nodelink.UpdateRunning, "")
	laptop.wantFiles(t, laptop.first, "")
	if !laptop.Try(t.Context()) {
		t.Fatalf("the program was not replaced: %+v", laptop.Update())
	}
	laptop.wantFiles(t, second, laptop.first)
	if found := laptop.known(t); found.From.Release != oldRelease || found.To.Release != newRelease {
		t.Fatalf("the record is %+v", found)
	}
}

func TestNothingIsReplacedWhileSomethingRuns(t *testing.T) {
	t.Parallel()
	laptop := newLaptop(t)
	laptop.release(t, newRelease, oldTime+1, works)
	var isDone atomic.Bool
	left := laptop.care(t, func() string {
		if isDone.Load() {
			return ""
		}
		return "a terminal is open"
	})
	laptop.Linked(nodelink.HubRelease{Version: newRelease})
	laptop.waitFor(t, nodelink.UpdateWaiting, "a terminal is open")
	select {
	case <-left:
		t.Fatal("the node left while a terminal was open")
	default:
	}
	isDone.Store(true)
	laptop.mustLeave(t, left)
}

func TestABusyComputerLoadsOnlyWhatItInstalls(t *testing.T) {
	t.Parallel()
	laptop := newLaptop(t)
	var isDone atomic.Bool
	var looks atomic.Int64
	left := laptop.care(t, func() string {
		looks.Add(1)
		if isDone.Load() {
			return ""
		}
		return "an agent works"
	})
	newest := ""
	for number := range int64(5) {
		version := fmt.Sprintf("2026-12-24-%012d", number)
		newest = laptop.release(t, version, oldTime+1+number, works)
		laptop.Told(nodelink.HubRelease{Version: version, Retry: number == 3})
		until.Equal(t, "the number of versions it asked about", int(number)+1, func() int {
			return strings.Count(laptop.hub.questions(), "programs")
		})
		laptop.waitFor(t, nodelink.UpdateWaiting, "an agent works")
	}
	seen := looks.Load()
	until.True(t, "the computer looks again", func() bool { return looks.Load() > seen+20 })
	if asked := laptop.hub.questions(); asked != "programs, programs, programs, programs, programs" {
		t.Fatalf("a busy computer asked for %s", asked)
	}
	isDone.Store(true)
	laptop.mustLeave(t, left)
	if asked := laptop.hub.questions(); asked != "programs, programs, programs, programs, programs, programs, program" {
		t.Fatalf("until it rested the computer asked for %s", asked)
	}
	if !laptop.Try(t.Context()) {
		t.Fatalf("the program was not replaced: %+v", laptop.Update())
	}
	laptop.wantFiles(t, newest, laptop.first)
}

func TestADownloadSaysThatItInterruptsNothing(t *testing.T) {
	t.Parallel()
	laptop := newLaptop(t)
	laptop.release(t, newRelease, oldTime+1, works)
	open := laptop.hub.keepWaiting()
	defer open()
	left := laptop.care(t, nothingRuns)
	laptop.Linked(nodelink.HubRelease{Version: newRelease})
	laptop.waitFor(t, nodelink.UpdateRunning, onlyDownloads)
	open()
	laptop.mustLeave(t, left)
	if now := laptop.Update(); now != (nodelink.Update{State: nodelink.UpdateRunning}) {
		t.Fatalf("the node leaves and says %+v", now)
	}
}

func TestAComputerTakesNothingItCannotTrust(t *testing.T) {
	t.Parallel()
	content := programThat(newRelease, works)
	for name, test := range map[string]struct {
		prepare func(t *testing.T, laptop *laptop)
		state   nodelink.UpdateState
		reason  string
	}{
		"a list without a signature": {func(t *testing.T, laptop *laptop) {
			signed := laptop.key.Sign(t, describe(newRelease, oldTime+1, content))
			signed.Signature = ""
			laptop.hub.offer(t, signed, content)
		}, nodelink.UpdateImpossible, "is not signed"},
		"the key of somebody else": {func(t *testing.T, laptop *laptop) {
			laptop.hub.offer(t, releasetest.NewKey(t).Sign(t, describe(newRelease, oldTime+1, content)), content)
		}, nodelink.UpdateImpossible, "not signed with a key that this computer knows"},
		"an old release with a signature": {func(t *testing.T, laptop *laptop) {
			laptop.release(t, newRelease, oldTime-1, works)
		}, nodelink.UpdateImpossible, "older version"},
		"the same time and another release": {func(t *testing.T, laptop *laptop) {
			laptop.release(t, newRelease, oldTime, works)
		}, nodelink.UpdateImpossible, "older version"},
		"another program than the signed one": {func(t *testing.T, laptop *laptop) {
			laptop.hub.offer(t, laptop.key.Sign(t, describe(newRelease, oldTime+1, content)), strings.Replace(content, "linked", "hacked", 1))
		}, nodelink.UpdateFailed, "not the one that was signed"},
		"another release than the hub runs": {func(t *testing.T, laptop *laptop) {
			laptop.release(t, nextOne, oldTime+1, works)
		}, nodelink.UpdateFailed, "gives out " + nextOne},
		"no program for this computer": {func(t *testing.T, laptop *laptop) {
			described := describe(newRelease, oldTime+1, content)
			described.Programs[0].Arch = "amd64"
			laptop.hub.offer(t, laptop.key.Sign(t, described), content)
		}, nodelink.UpdateImpossible, "linux on arm64"},
		"no key": {func(t *testing.T, laptop *laptop) {
			laptop.release(t, newRelease, oldTime+1, works)
			laptop.startAgain(func(options *Options) { options.Key = "" })
		}, nodelink.UpdateImpossible, "does not know the key"},
		"a program that is no release": {func(t *testing.T, laptop *laptop) {
			laptop.release(t, newRelease, oldTime+1, works)
			laptop.startAgain(func(options *Options) { options.BuiltAt = 0 })
		}, nodelink.UpdateImpossible, "does not come from a release"},
		"a hub without programs": {func(*testing.T, *laptop) {}, nodelink.UpdateFailed, "with 404"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			laptop := newLaptop(t)
			test.prepare(t, laptop)
			laptop.Linked(nodelink.HubRelease{Version: newRelease})
			ctx, stop := context.WithCancel(t.Context())
			left := make(chan bool, 1)
			go func() { left <- laptop.Care(ctx, staysOpen{t}) }()
			laptop.waitFor(t, test.state, test.reason)
			stop()
			if until.Received(t, left) {
				t.Fatal("the node left")
			}
			laptop.wantFiles(t, laptop.first, "")
			if _, err := os.Stat(laptop.place.Next()); !os.IsNotExist(err) {
				t.Fatalf("a program waits for its turn: %v", err)
			}
		})
	}
}

func TestAnUpdateCanBeSwitchedOff(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		isOff bool
		told  nodelink.HubRelease
		want  nodelink.UpdateState
	}{
		"on the computer":  {true, nodelink.HubRelease{Version: newRelease}, nodelink.UpdateOff},
		"on the hub":       {false, nodelink.HubRelease{Version: newRelease, Hold: true}, nodelink.UpdateNone},
		"by an older hub":  {false, nodelink.HubRelease{}, nodelink.UpdateNone},
		"by the same hub":  {false, nodelink.HubRelease{Version: oldRelease}, nodelink.UpdateNone},
		"off and the same": {true, nodelink.HubRelease{Version: oldRelease}, nodelink.UpdateOff},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			laptop := newLaptop(t)
			laptop.release(t, newRelease, oldTime+1, works)
			laptop.startAgain(func(options *Options) { options.Off = test.isOff })
			laptop.Linked(test.told)
			if wait := laptop.look(t.Context(), doing(nothingRuns)); wait != laptop.pace.Idle || laptop.IsReady() {
				t.Fatalf("the computer looks again after %s", wait)
			}
			if now := laptop.Update(); now.State != test.want || now.Reason != "" {
				t.Fatalf("the update is %+v", now)
			}
			if asked := laptop.hub.questions(); asked != "" {
				t.Fatalf("the hub was asked for %s", asked)
			}
		})
	}
}

func TestADownloadThatBrokeOffGoesOn(t *testing.T) {
	t.Parallel()
	laptop := newLaptop(t)
	laptop.release(t, newRelease, oldTime+1, works)
	laptop.hub.cutAfter = 40
	laptop.Linked(nodelink.HubRelease{Version: newRelease})
	laptop.mustLeave(t, laptop.care(t, nothingRuns))
	if asked, want := laptop.hub.questions(), "programs, program, programs, program bytes=40-"; asked != want {
		t.Fatalf("the hub was asked for %q, want %q", asked, want)
	}
}

func TestAPackedProgramArrivesWhole(t *testing.T) {
	t.Parallel()
	laptop := newLaptop(t)
	program := laptop.release(t, newRelease, oldTime+1, works)
	laptop.hub.pack(t, program)
	laptop.Linked(nodelink.HubRelease{Version: newRelease})
	laptop.mustLeave(t, laptop.care(t, nothingRuns))
	laptop.wantNext(t, program)
	if asked, want := laptop.hub.questions(), "programs, program"; asked != want {
		t.Fatalf("the hub was asked for %q, want %q", asked, want)
	}
}

func TestAPackedDownloadThatBrokeOffGoesOn(t *testing.T) {
	t.Parallel()
	laptop := newLaptop(t)
	program := laptop.release(t, newRelease, oldTime+1, works)
	laptop.hub.pack(t, program)
	laptop.hub.cutAfter = len(laptop.hub.packed) / 2
	laptop.Linked(nodelink.HubRelease{Version: newRelease})
	laptop.mustLeave(t, laptop.care(t, nothingRuns))
	laptop.wantNext(t, program)
	if asked := laptop.hub.questions(); !regexp.MustCompile(`^programs, program, programs, program bytes=[1-9]\d*-$`).MatchString(asked) {
		t.Fatalf("the hub was asked for %q", asked)
	}
}

func TestAPackedAnswerIsNotUnpackedWithoutAnEnd(t *testing.T) {
	t.Parallel()
	laptop := newLaptop(t)
	program := laptop.release(t, newRelease, oldTime+1, works)
	laptop.hub.pack(t, program+strings.Repeat(" ", 8<<20))
	signed := describe(newRelease, oldTime+1, program).Programs[0]
	part := laptop.place.Part(signed.SHA256)
	if err := laptop.download(t.Context(), signed, part); err != nil {
		t.Fatal(err)
	}
	if size := sizeOf(part); size != signed.SizeBytes {
		t.Fatalf("%d bytes were written, want %d", size, signed.SizeBytes)
	}
}

func TestAFullDiskChangesNothing(t *testing.T) {
	t.Parallel()
	laptop := newLaptop(t)
	laptop.release(t, newRelease, oldTime+1, works)
	var isFull atomic.Bool
	isFull.Store(true)
	laptop.free = func(string) (int64, error) {
		if isFull.Load() {
			return spareRoom, nil
		}
		return 2 * spareRoom, nil
	}
	laptop.Linked(nodelink.HubRelease{Version: newRelease})
	left := laptop.care(t, nothingRuns)
	laptop.waitFor(t, nodelink.UpdateFailed, "the disk of this computer is full")
	laptop.wantFiles(t, laptop.first, "")
	isFull.Store(false)
	laptop.mustLeave(t, left)
}

func TestAComputerGoesBackWithItsHub(t *testing.T) {
	t.Parallel()
	laptop := newLaptop(t)
	second := laptop.release(t, newRelease, oldTime+1, works)
	laptop.Linked(nodelink.HubRelease{Version: newRelease})
	laptop.mustLeave(t, laptop.care(t, nothingRuns))
	if !laptop.Try(t.Context()) {
		t.Fatalf("the program was not replaced: %+v", laptop.Update())
	}

	laptop.hub.list = nil
	for _, step := range []struct {
		runs, builtAt, wanted, program, previous string
	}{
		{newRelease, "new", oldRelease, laptop.first, second},
		{oldRelease, "old", newRelease, second, laptop.first},
	} {
		laptop.startAgain(func(options *Options) {
			options.Release, options.BuiltAt = step.runs, oldTime
			if step.builtAt == "new" {
				options.BuiltAt++
			}
			options.Key = ""
		})
		laptop.Linked(nodelink.HubRelease{Version: step.wanted})
		laptop.mustLeave(t, laptop.care(t, nothingRuns))
		if !laptop.Try(t.Context()) {
			t.Fatalf("the computer did not go to %s: %+v", step.wanted, laptop.Update())
		}
		laptop.wantFiles(t, step.program, step.previous)
	}
}

func TestAChangedOldProgramDoesNotComeBack(t *testing.T) {
	t.Parallel()
	laptop := newLaptop(t)
	if err := errors.Join(
		os.WriteFile(laptop.place.Previous(), []byte("another program"), 0o600),
		record{From: Program{Release: newRelease, BuiltAt: 1, SHA256: checksum("the old program")}, To: laptop.own}.write(laptop.options.Record),
	); err != nil {
		t.Fatal(err)
	}
	laptop.release(t, newRelease, 1, works)
	laptop.Linked(nodelink.HubRelease{Version: newRelease})
	left := laptop.care(t, nothingRuns)
	laptop.waitFor(t, nodelink.UpdateImpossible, "kept no program of it")
	select {
	case <-left:
		t.Fatal("the node left")
	default:
	}
}
