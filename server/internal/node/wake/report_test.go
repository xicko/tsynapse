package wake

import (
	"context"
	"errors"
	"log/slog"
	"net/netip"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

const wakesNobody = ", wakes nobody"

type hubOfReports struct {
	mutex           sync.Mutex
	reports         []nodelink.WakeCards
	answer          error
	readiness       []string
	readinessAnswer error
}

func (h *hubOfReports) Call(_ context.Context, method string, parameters, _ any) error {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	switch method {
	case nodelink.MethodWakeCards:
		h.reports = append(h.reports, parameters.(nodelink.WakeCards))
		return h.answer
	case nodelink.MethodWakeReadiness:
		report := parameters.(nodelink.WakeReadiness)
		words := wordsOf(report.Checks)
		if report.CannotWakeOthers {
			words += wakesNobody
		}
		h.readiness = append(h.readiness, words)
		return h.readinessAnswer
	default:
		return errors.New("unexpected method " + method)
	}
}

func (h *hubOfReports) takeReadiness(answer error) []string {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	taken := h.readiness
	h.readiness, h.readinessAnswer = nil, answer
	return taken
}

func (h *hubOfReports) take(answer error) []nodelink.WakeCards {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	taken := h.reports
	h.reports, h.answer = nil, answer
	return taken
}

type changingCards struct {
	mutex sync.Mutex
	found survey
	err   error
}

func (c *changingCards) look(context.Context) (survey, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	return c.found, c.err
}

func (c *changingCards) set(found survey, err error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.found, c.err = found, err
}

func oneCard(t *testing.T, address string) survey {
	t.Helper()
	found := surveyOf(outletOf("eth0", address, "00:00:5e:00:53:ff"))
	found.cards[0].medium = nodelink.MediumWired
	found.cards[0].address = hardwareAddress(t, "00:00:5e:00:53:01")
	return found
}

func startReporting(t *testing.T, cards *changingCards, hub *hubOfReports) <-chan error {
	t.Helper()
	executor := &Executor{
		look:   cards.look,
		read:   func(context.Context, *card) []nodelink.WakeCheck { return nil },
		logger: slog.New(slog.DiscardHandler),
	}
	ended := make(chan error, 1)
	go func() { ended <- executor.Run(t.Context(), hub) }()
	synctest.Wait()
	return ended
}

func TestCardsAreReportedOnceUntilTheyChange(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		cards, hub := &changingCards{found: oneCard(t, "192.0.2.17/24")}, &hubOfReports{}
		startReporting(t, cards, hub)
		want := nodelink.WakeCard{
			MACAddress: "00:00:5e:00:53:01", Name: "eth0", Medium: nodelink.MediumWired,
			Address: netip.MustParsePrefix("192.0.2.17/24"), Router: "00:00:5e:00:53:ff",
		}
		if got := hub.take(nil); len(got) != 1 || len(got[0].Cards) != 1 || got[0].Cards[0] != want {
			t.Fatalf("reports = %+v, want %+v at once", got, want)
		} else if reachable := networkOf("192.0.2.0/24", "00:00:5e:00:53:ff"); !slices.Equal(got[0].Networks, []nodelink.WakeNetwork{reachable}) {
			t.Fatalf("networks = %+v, want %+v", got[0].Networks, reachable)
		}
		until.StillAfter(50 * time.Minute)
		if got := hub.take(nil); len(got) != 0 {
			t.Fatalf("the same cards were reported again: %+v", got)
		}
		until.StillAfter(12 * time.Minute)
		if got := hub.take(nil); len(got) != 1 {
			t.Fatalf("%d reports after an hour, want one", len(got))
		}
		cards.set(oneCard(t, "198.51.100.17/24"), nil)
		until.StillAfter(lookInterval)
		if got := hub.take(nil); len(got) != 1 || got[0].Cards[0].Address.String() != "198.51.100.17/24" {
			t.Fatalf("reports after a change = %+v", got)
		}
	})
}

func TestAFailedReportIsRepeatedSoon(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		cards, hub := &changingCards{found: oneCard(t, "192.0.2.17/24")}, &hubOfReports{}
		hub.take(nodelink.Errorf(nodelink.CodeNotFound, "this device is not known yet"))
		startReporting(t, cards, hub)
		hub.take(nil)
		until.StillAfter(retryInterval)
		if got := hub.take(nil); len(got) != 1 {
			t.Fatalf("%d reports after a refused one, want one", len(got))
		}
		cards.set(survey{}, errors.New("not now"))
		until.StillAfter(time.Hour)
		cards.set(oneCard(t, "192.0.2.17/24"), nil)
		until.StillAfter(retryInterval)
		if got := hub.take(nil); len(got) != 1 {
			t.Fatalf("%d reports after the cards could be read again, want one", len(got))
		}
	})
}

func TestAnOldHubIsNotAskedAgain(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		cards, hub := &changingCards{found: oneCard(t, "192.0.2.17/24")}, &hubOfReports{}
		hub.take(nodelink.Errorf(nodelink.CodeUnknownMethod, "unknown method"))
		hub.takeReadiness(nodelink.Errorf(nodelink.CodeUnknownMethod, "unknown method"))
		ended := startReporting(t, cards, hub)
		select {
		case err := <-ended:
			if err != nil {
				t.Fatal(err)
			}
		default:
			t.Fatal("the node goes on asking a hub that does not know the method")
		}
	})
}
