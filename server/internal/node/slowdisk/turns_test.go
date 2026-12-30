package slowdisk_test

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/slowdisk"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const patience = 15 * time.Second

func TestEverybodyInALineGetsATurn(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const people = 50 * slowdisk.MostInTurn
		var busy, most atomic.Int64
		var asking sync.WaitGroup
		began := time.Now()
		for number := range people {
			asking.Go(func() {
				answer, err := slowdisk.AskInTurn(t.Context(), "album", patience, func(context.Context) (int, error) {
					most.Store(max(most.Load(), busy.Add(1)))
					defer busy.Add(-1)
					<-time.After(100 * time.Millisecond)
					return number, nil
				})
				if answer != number || err != nil {
					t.Errorf("number %d gets %d, %v", number, answer, err)
				}
			})
		}
		asking.Wait()
		if took := time.Since(began); most.Load() != slowdisk.MostInTurn || took != 5*time.Second {
			t.Errorf("%d were asked at once, and all took %s", most.Load(), took)
		}
	})
}

func TestWhoLeavesTheLineIsNotAsked(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		goesOn := make(chan struct{})
		var asked atomic.Int64
		ask := func(ctx context.Context) error {
			_, err := slowdisk.AskInTurn(ctx, "album", patience, func(context.Context) (int, error) {
				asked.Add(1)
				<-goesOn
				return 0, nil
			})
			return err
		}
		ctx, leaves := context.WithCancel(t.Context())
		var gone, stays sync.WaitGroup
		for range 3 * slowdisk.MostInTurn {
			gone.Go(func() {
				if err := ask(ctx); !nodelink.HasCode(err, nodelink.CodeUnavailable) {
					t.Errorf("who left hears %v", err)
				}
			})
		}
		synctest.Wait()
		stays.Go(func() {
			if err := ask(t.Context()); err != nil {
				t.Errorf("who stays hears %v", err)
			}
		})
		synctest.Wait()
		leaves()
		gone.Wait()
		close(goesOn)
		stays.Wait()
		if asked.Load() != slowdisk.MostInTurn+1 {
			t.Errorf("%d were asked", asked.Load())
		}
	})
}

func TestALineBeforeADeadDiskEnds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		hangs, begun := make(chan struct{}), atomic.Int64{}
		ask := func(place string) error {
			_, err := slowdisk.AskInTurn(t.Context(), place, patience, func(context.Context) (int, error) {
				begun.Add(1)
				<-hangs
				return 0, nil
			})
			return err
		}
		var asking sync.WaitGroup
		began := time.Now()
		for range 10 * slowdisk.MostInTurn {
			asking.Go(func() {
				if err := ask("/mnt/dead"); !nodelink.HasCode(err, nodelink.CodeUnavailable) || time.Since(began) != patience {
					t.Errorf("a dead disk says %v after %s", err, time.Since(began))
				}
			})
		}
		asking.Wait()
		if err := ask("/mnt/dead"); !nodelink.HasCode(err, nodelink.CodeUnavailable) || time.Since(began) != patience || begun.Load() != slowdisk.MostInTurn {
			t.Errorf("the next one hears %v after %s, and %d wait for the disk", err, time.Since(began), begun.Load())
		}
		refused := errors.New("no such file")
		if _, err := slowdisk.AskInTurn(t.Context(), "/home/ada", patience, func(context.Context) (int, error) { return 0, refused }); !errors.Is(err, refused) {
			t.Errorf("another disk says %v", err)
		}
		close(hangs)
		synctest.Wait()
		if err := ask("/mnt/dead"); err != nil {
			t.Errorf("the disk is back and says %v", err)
		}
	})
}
