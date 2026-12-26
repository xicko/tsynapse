package room

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/diskspace"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

const gigabyte = 1_000_000_000

func TestOnlyALowDiskIsAskedWhatCanBeFreed(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		free, freeable, want int64
		isKnown, isAsked     bool
	}{
		"room enough":                  {free: 400, freeable: 450, isKnown: true, want: 400},
		"low, and nothing can go":      {free: 10, freeable: 10, isKnown: true, want: 10, isAsked: true},
		"low, and the system can help": {free: 10, freeable: 90, isKnown: true, want: 90, isAsked: true},
		"low, and nobody knows more":   {free: 10, freeable: 90, want: 10, isAsked: true},
		"more than the disk has":       {free: 10, freeable: 900, isKnown: true, want: 500, isAsked: true},
	} {
		isAsked := false
		watcher := New()
		watcher.measure = func(string) (diskspace.Space, error) {
			return diskspace.Space{Free: test.free * gigabyte, Total: 500 * gigabyte}, nil
		}
		watcher.freeable = func(context.Context, string) (int64, bool) {
			isAsked = true
			return test.freeable * gigabyte, test.isKnown
		}
		space, err := watcher.spaceAt(t.Context(), "/home/me")
		if err != nil || space.Free != test.want*gigabyte || isAsked != test.isAsked {
			t.Errorf("%s: %+v, %v, asked %t", name, space, err, isAsked)
		}
	}
}

func TestADriveOfWindowsFillsUpWhileLinuxShowsRoom(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		free := map[string]int64{"/home/me": 613, "/mnt/c": 90}
		watcher := New()
		watcher.places = func(context.Context, string) []place {
			return []place{{folder: "/home/me", role: nodelink.DiskHome}, {folder: "/mnt/c", name: "C:", role: nodelink.DiskHost}, {folder: "/mnt/d", name: "D:"}}
		}
		watcher.measure = func(folder string) (diskspace.Space, error) {
			if folder == "/mnt/d" {
				return diskspace.Space{}, errors.New("not there")
			}
			return diskspace.Space{Free: free[folder] * gigabyte, Total: 1000 * gigabyte}, nil
		}
		var disks []nodelink.Disk
		for range 6*12 + 1 {
			var err error
			if disks, err = watcher.Look(t.Context()); err == nil {
				t.Fatal("a disk that is not there is no problem")
			}
			if time.Now().Minute()%20 == 0 {
				free["/mnt/c"] -= 2
			}
			until.StillAfter(5 * time.Minute)
		}
		if len(disks) != 2 || disks[0].FullInSeconds != 0 || disks[0].Name != "" {
			t.Fatalf("it found %+v", disks)
		}
		host := disks[1]
		if left := time.Duration(host.FullInSeconds) * time.Second; host.Name != "C:" || host.Role != nodelink.DiskHost || left < 7*time.Hour || left > 11*time.Hour {
			t.Fatalf("the drive of Windows is %+v, full in %s", host, left)
		}
	})
}

func TestAnAnswerThatIsNoAmountIsLeftOut(t *testing.T) {
	t.Parallel()
	for answer, want := range map[string]int64{"52428800\n": 52428800, "0": 0, "undefined": 0, "": 0, "-4": 0, "1.5e+21": 0} {
		if amount, isKnown := bytesOf(answer); isKnown != (want > 0) || isKnown && amount != want {
			t.Errorf("%q gives %d, %t", answer, amount, isKnown)
		}
	}
}

func TestThisComputerIsMeasured(t *testing.T) {
	disks, err := New().Look(t.Context())
	if err != nil || len(disks) == 0 || disks[0].TotalBytes <= 0 || disks[0].Role != nodelink.DiskHome {
		t.Fatalf("Look() = %+v, %v", disks, err)
	}
}
