package node

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/comeback"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

type afterRestart struct {
	mutex   sync.Mutex
	missing comeback.Missing
	changes chan struct{}
	failure error
	heard   []nodelink.NotBack
}

func (a *afterRestart) Missing() comeback.Missing {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	return a.missing
}

func (a *afterRestart) turn(failure error, missing comeback.Missing) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	a.failure, a.missing = failure, missing
}

func (a *afterRestart) counts() (heard []int, isDated bool) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	isDated = true
	for _, one := range a.heard {
		heard = append(heard, one.Count)
		isDated = isDated && one.Since.IsZero() == (one.Count == 0)
	}
	return heard, isDated
}

func (a *afterRestart) Changes() <-chan struct{} { return a.changes }

func (a *afterRestart) Call(_ context.Context, _ string, parameters, _ any) error {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	a.heard = append(a.heard, parameters.(nodelink.NotBack))
	return a.failure
}

func TestTheHubHearsHowMuchIsMissingAndNoNames(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		since := time.Now()
		told := &afterRestart{changes: make(chan struct{}, 1), failure: errors.New("the database is away")}
		reports := &missingReports{hub: told, keeper: told, greeted: make(chan struct{}), logger: slog.New(slog.DiscardHandler)}
		ended := make(chan error, 1)
		go func() { ended <- reports.keep(t.Context()) }()
		want := func(counts ...int) {
			t.Helper()
			synctest.Wait()
			if heard, isDated := told.counts(); !slices.Equal(heard, counts) || !isDated {
				t.Fatalf("the hub heard %v, want %v, with the time of the restart: %v", heard, counts, isDated)
			}
		}
		want()
		reports.begin()
		want(0)
		told.turn(nil, comeback.Missing{})
		until.StillAfter(tellMissingAgain + time.Second)
		want(0, 0)
		missing := comeback.Missing{Since: since, Things: []comeback.Thing{{Kind: comeback.Tmux, Name: "work"}, {Kind: comeback.Port, Name: "web", Port: 3000}}}
		told.turn(nil, missing)
		told.changes <- struct{}{}
		want(0, 0, 2)
		told.turn(nodelink.Errorf(nodelink.CodeUnknownMethod, "an older hub"), missing)
		told.changes <- struct{}{}
		if err := <-ended; err != nil {
			t.Errorf("an older hub ends the link: %v", err)
		}
	})
}
