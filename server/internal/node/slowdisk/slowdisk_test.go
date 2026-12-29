package slowdisk_test

import (
	"context"
	"errors"
	"runtime"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/slowdisk"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestTheAnswerOfTheDiskComesThrough(t *testing.T) {
	t.Parallel()
	refused := errors.New("no such folder")
	answer, err := slowdisk.Ask(t.Context(), "answers", func() (int, error) { return 3, refused })
	if answer != 3 || !errors.Is(err, refused) {
		t.Errorf("the answer is %d, %v", answer, err)
	}
}

func TestADiskThatHangsHoldsNobodyUp(t *testing.T) {
	t.Parallel()
	ctx, giveUp := context.WithCancel(t.Context())
	hangs := make(chan struct{})
	defer close(hangs)
	answer, err := slowdisk.Ask(ctx, "hangs", func() (int, error) {
		giveUp()
		<-hangs
		return 3, nil
	})
	if answer != 0 || !nodelink.HasCode(err, nodelink.CodeUnavailable) {
		t.Errorf("a disk that hangs answers %d, %v", answer, err)
	}
}

func TestADeadDiskKeepsOnlyAFewWaiting(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		hangs, begun := make(chan struct{}), atomic.Int64{}
		ask := func(place string) error {
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			_, err := slowdisk.Ask(ctx, place, func() (int, error) { begun.Add(1); <-hangs; return 0, nil })
			return err
		}
		began := time.Now()
		for range 3 * slowdisk.MostAtOnce {
			if err := ask("/mnt/dead"); !nodelink.HasCode(err, nodelink.CodeUnavailable) {
				t.Fatalf("a dead disk says %v", err)
			}
		}
		if waited := time.Since(began); begun.Load() != slowdisk.MostAtOnce || waited != slowdisk.MostAtOnce*time.Second {
			t.Errorf("%d wait for a dead disk, and it took %s", begun.Load(), waited)
		}
		if answer, err := slowdisk.Ask(t.Context(), "/home/ada", func() (int, error) { return 7, nil }); answer != 7 || err != nil {
			t.Errorf("another disk says %d, %v", answer, err)
		}
		close(hangs)
		synctest.Wait()
		if answer, err := slowdisk.Ask(t.Context(), "/mnt/dead", func() (int, error) { return 7, nil }); answer != 7 || err != nil {
			t.Errorf("the disk is back and says %d, %v", answer, err)
		}
	})
}

func TestThePlaceOfAPath(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("each drive is a place there")
	}
	for path, want := range map[string]string{"/mnt/nas/films/a.mkv": "/mnt/nas", "/mnt/nas": "/mnt/nas", "/mnt/nas/../stick/a": "/mnt/stick", "/data": "/data", "/": "/", "": "."} {
		if got := slowdisk.PlaceOf(path); got != want {
			t.Errorf("%q is at %q, want %q", path, got, want)
		}
	}
}
