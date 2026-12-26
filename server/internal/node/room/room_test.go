package room

import (
	"context"
	"errors"
	"testing"

	"github.com/xicko/tsynapse/server/internal/diskspace"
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
		space, err := measured(t.Context(), "/home/me", func(string) (diskspace.Space, error) {
			return diskspace.Space{Free: test.free * gigabyte, Total: 500 * gigabyte}, nil
		}, func(context.Context, string) (int64, bool) {
			isAsked = true
			return test.freeable * gigabyte, test.isKnown
		})
		if err != nil || space.Free != test.want*gigabyte || isAsked != test.isAsked {
			t.Errorf("%s: %+v, %v, asked %t", name, space, err, isAsked)
		}
	}
	failure := errors.New("gone")
	if _, err := measured(t.Context(), "/", func(string) (diskspace.Space, error) { return diskspace.Space{}, failure }, freeable); !errors.Is(err, failure) {
		t.Errorf("a disk that is gone gives %v", err)
	}
}

func TestAnAnswerThatIsNoAmountIsLeftOut(t *testing.T) {
	t.Parallel()
	for answer, want := range map[string]int64{"52428800\n": 52428800, "0": 0, "undefined": 0, "": 0, "-4": 0, "1.5e+21": 0} {
		if amount, isKnown := bytesOf(answer); isKnown != (want > 0) || isKnown && amount != want {
			t.Errorf("%q gives %d, %t", answer, amount, isKnown)
		}
	}
}

func TestTheDiskOfTheHomeFolderIsMeasured(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	if space, err := Measure(t.Context()); err != nil || space.Total <= 0 {
		t.Fatalf("Measure() = %+v, %v", space, err)
	}
}
