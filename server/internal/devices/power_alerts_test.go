package devices

import (
	"net/http"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	serverOffline = "server: Now offline"
	serverOnline  = "server: Now online"
)

func (b *powerBench) seen(times int, online bool) {
	b.t.Helper()
	for range times {
		if online {
			b.sync(phone(), server())
		} else {
			b.sync(phone(), offline(server()))
		}
	}
}

func (b *powerBench) leaves(action string) {
	b.t.Helper()
	b.change(http.StatusAccepted, action)
	b.link(false)
	b.polls(surelyGone, powerCheckInterval)
	b.wantState(powerGone)
}

func TestADepartureThatSomebodyAskedForIsNoNews(t *testing.T) {
	t.Parallel()
	for action, back := range map[string][]string{
		"sleep":     {serverOnline},
		"shut-down": {serverOnline},
		"restart":   nil,
	} {
		t.Run(action, func(t *testing.T) {
			t.Parallel()
			bench := newPowerBench(t)
			bench.leaves(action)
			bench.seen(3, true)
			bench.seen(4, false)
			bench.wantAlerts()
			bench.returns()
			bench.seen(3, true)
			bench.wantAlerts(back...)

			bench.link(false)
			bench.seen(2, false)
			bench.seen(2, true)
			bench.wantAlerts(append(back, serverOffline, serverOnline)...)
		})
	}
}

func TestADepartureIsNoNewsBeforeItsLinkIsGone(t *testing.T) {
	t.Parallel()
	bench := newPowerBench(t)
	bench.change(http.StatusAccepted, "sleep")
	bench.seen(1, false)
	bench.link(false)
	bench.polls(surelyGone, powerCheckInterval)
	bench.wantState(powerGone)
	bench.seen(2, false)
	bench.wantAlerts()
}

func TestOnlyARestartHasToComeBack(t *testing.T) {
	t.Parallel()
	for action, late := range map[string][]string{"sleep": nil, "shut-down": nil, "restart": {serverOffline}} {
		t.Run(action, func(t *testing.T) {
			t.Parallel()
			bench := newPowerBench(t)
			askedAt := bench.clock.read()
			bench.leaves(action)
			for bench.clock.read().Sub(askedAt) < restartLimit {
				bench.seen(1, false)
				bench.wantAlerts()
			}
			bench.seen(3, false)
			bench.wantAlerts(late...)
			bench.clock.advance(48 * time.Hour)
			bench.seen(2, false)
			bench.wantAlerts(late...)
			bench.returns()
			bench.seen(2, true)
			bench.wantAlerts(append(late, serverOnline)...)
		})
	}
}

func TestARequestThatDidNotWorkSilencesNothing(t *testing.T) {
	t.Parallel()
	for name, spoil := range map[string]func(bench *powerBench){
		"the computer said that it cannot": func(bench *powerBench) {
			bench.change(http.StatusAccepted, "shut-down")
			if err := bench.tell(nodelink.MethodPowerFailed, nodelink.PowerFailed{Action: nodelink.PowerShutDown, Reason: "no"}); err != nil {
				bench.t.Fatal(err)
			}
		},
		"it was still on after a minute": func(bench *powerBench) {
			bench.change(http.StatusAccepted, "shut-down")
			bench.polls(1, powerPatience)
			bench.wantState(powerStayed)
			bench.link(false)
			bench.polls(surelyGone, powerCheckInterval)
			bench.wantState(powerGone)
		},
		"the computer refused it": func(bench *powerBench) {
			bench.answer = nodelink.ErrDisconnected
			bench.change(http.StatusServiceUnavailable, "sleep")
		},
		"it was a lock": func(bench *powerBench) {
			bench.change(http.StatusAccepted, "lock")
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			bench := newPowerBench(t)
			spoil(bench)
			bench.link(false)
			bench.seen(2, false)
			bench.wantAlerts(serverOffline)
			bench.returns()
			bench.seen(2, true)
			bench.wantAlerts(serverOffline, serverOnline)
		})
	}
}

func TestARequestThatFailsLateGivesTheAlertBack(t *testing.T) {
	t.Parallel()
	bench := newPowerBench(t)
	bench.change(http.StatusAccepted, "shut-down")
	bench.seen(1, false)
	if err := bench.tell(nodelink.MethodPowerFailed, nodelink.PowerFailed{Action: nodelink.PowerShutDown, Reason: "no"}); err != nil {
		t.Fatal(err)
	}
	bench.link(false)
	bench.seen(1, false)
	bench.wantAlerts(serverOffline)
}

func TestAComputerThatComesBackForAMomentAndLeavesByItselfIsNews(t *testing.T) {
	t.Parallel()
	bench := newPowerBench(t)
	bench.leaves("sleep")
	bench.seen(3, false)
	bench.returns()
	bench.seen(1, true)
	bench.link(false)
	bench.seen(1, false)
	bench.wantAlerts()
	bench.seen(3, false)
	bench.wantAlerts(serverOffline)
}

func TestOnlyTheComputerThatWasAskedIsSilent(t *testing.T) {
	t.Parallel()
	bench := newPowerBench(t)
	bench.leaves("sleep")
	for range 2 {
		bench.sync(offline(phone()), offline(server()))
	}
	bench.wantAlerts("phone: Now offline")
}
