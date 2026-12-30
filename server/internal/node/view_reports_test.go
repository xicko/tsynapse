package node

import (
	"context"
	"errors"
	"log/slog"
	"net/netip"
	"sync"
	"testing"
	"testing/synctest"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

type viewHub struct {
	mutex   sync.Mutex
	failure error
	heard   []nodelink.ScreenViews
}

func (h *viewHub) Call(_ context.Context, _ string, parameters, _ any) error {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	h.heard = append(h.heard, parameters.(nodelink.ScreenViews))
	return h.failure
}

func (h *viewHub) turn(failure error) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	h.failure = failure
}

func (h *viewHub) calls() []nodelink.ScreenViews {
	synctest.Wait()
	h.mutex.Lock()
	defer h.mutex.Unlock()
	return h.heard
}

type shownViews struct {
	news chan struct{}
	now  nodelink.ScreenViews
}

func (s *shownViews) News() <-chan struct{}     { return s.news }
func (s *shownViews) Now() nodelink.ScreenViews { return s.now }

func TestTheHubHearsWhoLooksNowAndEachChange(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		hub, views := &viewHub{}, &shownViews{news: make(chan struct{}, 1)}
		reports := &viewReports{hub: hub, views: views, logger: slog.New(slog.DiscardHandler), greeted: make(chan struct{})}
		ended := make(chan error, 1)
		go func() { ended <- reports.keep(t.Context()) }()
		if len(hub.calls()) != 0 {
			t.Fatal("it told the hub before the greeting")
		}
		reports.begin()
		if len(hub.calls()) != 1 {
			t.Fatalf("the hub heard %+v", hub.calls())
		}

		hub.turn(errors.New("not now"))
		views.now = nodelink.ScreenViews{Views: []nodelink.ScreenView{{Way: nodelink.WayVNC, From: netip.MustParseAddr("100.64.0.9")}}, Sees: true}
		views.news <- struct{}{}
		if len(hub.calls()) != 2 {
			t.Fatalf("the hub heard %+v", hub.calls())
		}
		hub.turn(nil)
		until.StillAfter(tellViewsAgain)
		if heard := hub.calls(); len(heard) != 3 || !heard[2].Equal(views.now) {
			t.Fatalf("the hub heard %+v", heard)
		}
		until.StillAfter(2 * tellViewsAgain)
		if len(hub.calls()) != 3 {
			t.Fatalf("the hub heard the same again: %+v", hub.calls())
		}

		hub.turn(nodelink.Errorf(nodelink.CodeUnknownMethod, "an older hub"))
		views.news <- struct{}{}
		if err := <-ended; err != nil {
			t.Errorf("an older hub ended the link: %v", err)
		}
	})
}
