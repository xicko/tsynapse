package devices

import (
	"context"
	"net/http"
	"net/netip"
	"slices"
	"testing"
	"time"

	"tailscale.com/ipn/ipnstate"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const homeRouter = "00:00:5e:00:53:ff"

func (b *bench) reportNetworks(nodeID string, networks ...nodelink.WakeNetwork) {
	b.t.Helper()
	if err := b.report(nodeID, nodelink.WakeCards{Networks: networks}); err != nil {
		b.t.Fatal(err)
	}
}

func homeNetwork(router string) nodelink.WakeNetwork {
	return nodelink.WakeNetwork{Prefix: netip.MustParsePrefix("192.0.2.0/24"), Router: router}
}

func (b *bench) follow(peers ...*ipnstate.PeerStatus) {
	b.t.Helper()
	b.Tailnet.Value = tailnetOf(peers...)
	if err := b.service.followWakes(b.t.Context()); err != nil {
		b.t.Fatal(err)
	}
}

func (b *bench) lastWake() Wake {
	b.t.Helper()
	found := b.device(serverID).LastWake
	if found == nil {
		b.t.Fatal("the last wake is not shown")
	}
	return *found
}

func TestAWakeIsFollowedUntilTheDeviceIsOnline(t *testing.T) {
	t.Parallel()
	bench, wakes := newWakeBench(t, nil)
	started := bench.clock.read()
	bench.wake(http.StatusAccepted)
	bench.wantEvents(updated(serverID))
	if got := bench.lastWake(); !got.StartedAt.Equal(started) || got.FinishedAt != nil || got.CameOnline || got.Sure {
		t.Fatalf("a new wake = %+v", got)
	}
	wakes.take()

	bench.clock.advance(38 * time.Second)
	bench.follow(phone(), offline(server()))
	if got := wakes.take(); len(got) != 2 {
		t.Fatalf("repeated %q, want every node again", got)
	}
	bench.wantEvents()

	bench.follow(phone(), server())
	bench.wantEvents(updated(serverID), updated(serverID))
	if got := bench.lastWake(); !got.CameOnline || got.FinishedAt == nil || !got.FinishedAt.Equal(started.Add(38*time.Second)) {
		t.Fatalf("a finished wake = %+v", got)
	}
	if !bench.device(serverID).Online {
		t.Error("the device came online, and the list still says that it is off")
	}
	bench.follow(phone(), offline(server()))
	if got := wakes.take(); len(got) != 0 {
		t.Fatalf("a finished wake was repeated: %q", got)
	}
	bench.wantAlerts()

	bench.clock.advance(wakeShown)
	if got := bench.device(serverID).LastWake; got != nil {
		t.Fatalf("an old wake is still shown: %+v", got)
	}
}

func TestADeviceThatStaysOffIsSaidToBeOff(t *testing.T) {
	t.Parallel()
	bench, wakes := newWakeBench(t, nil)
	bench.wake(http.StatusAccepted)
	wakes.take()
	bench.start()

	bench.clock.advance(wakeRepeats)
	bench.follow(offline(server()))
	if got := wakes.take(); len(got) != 0 {
		t.Fatalf("still sending after a minute: %q", got)
	}
	if got := bench.lastWake(); got.FinishedAt != nil {
		t.Fatalf("gave up too early: %+v", got)
	}
	bench.clock.advance(core.WakePatience - wakeRepeats)
	bench.events.take()
	bench.follow(offline(server()))
	bench.wantEvents(updated(serverID))
	if got := bench.lastWake(); got.FinishedAt == nil || got.CameOnline {
		t.Fatalf("a wake without an answer = %+v", got)
	}
	bench.wake(http.StatusAccepted)
	if got := bench.lastWake(); got.FinishedAt != nil {
		t.Fatalf("the next wake = %+v", got)
	}
}

func TestAWakeEndsWhenTheClockGoesBackOrTheDeviceIsRemoved(t *testing.T) {
	t.Parallel()
	bench, wakes := newWakeBench(t, nil)
	bench.wake(http.StatusAccepted)
	wakes.take()
	bench.sync(phone())
	bench.follow(phone())
	if got := wakes.take(); len(got) != 0 {
		t.Fatalf("a removed device was woken: %q", got)
	}
	bench.clock.advance(-time.Hour)
	bench.follow(phone())
	if open, err := bench.service.queries.ListOpenWakes(t.Context()); err != nil || len(open) != 0 {
		t.Fatalf("open wakes = %+v, %v", open, err)
	}
}

func TestAWakeIsNotRepeatedAfterItWasTurnedOff(t *testing.T) {
	t.Parallel()
	bench, wakes := newWakeBench(t, nil)
	bench.wake(http.StatusAccepted)
	wakes.take()
	bench.Settings.Values.WakeEnabled = false
	bench.clock.advance(wakeCheckInterval)
	bench.follow(offline(server()))
	if got := wakes.take(); len(got) != 0 {
		t.Fatalf("sent %q although waking is off", got)
	}
}

type askedNode struct {
	nodeID   string
	networks []nodelink.WakeNetwork
}

func (b *bench) recordNetworks(answers map[string]any) *[]askedNode {
	asked := &[]askedNode{}
	b.Nodes.Handlers[nodelink.MethodWakeSend] = func(nodeID string, parameters any) (any, error) {
		b.asking.Lock()
		defer b.asking.Unlock()
		*asked = append(*asked, askedNode{nodeID, parameters.(nodelink.WakeSend).Networks})
		if err, failed := answers[nodeID].(error); failed && len(parameters.(nodelink.WakeSend).Networks) > 0 {
			return nil, err
		}
		if answer, found := answers[nodeID].(nodelink.WakeSent); found && len(parameters.(nodelink.WakeSend).Networks) > 0 {
			return answer, nil
		}
		return nodelink.WakeSent{}, nil
	}
	return asked
}

func TestOnlyNodesOnItsNetworkAreAsked(t *testing.T) {
	t.Parallel()
	home := homeNetwork(homeRouter)
	refusal := nodelink.Errorf(nodelink.CodeUnavailable, "macOS does not let tsyn use the local network")
	tests := map[string]struct {
		laptop []nodelink.WakeNetwork
		answer any
		status int
		nearby bool
		all    bool
	}{
		"the same router":     {[]nodelink.WakeNetwork{home}, nil, http.StatusAccepted, true, false},
		"another router":      {[]nodelink.WakeNetwork{homeNetwork("00:00:5e:00:53:fe")}, nil, http.StatusAccepted, false, true},
		"an unknown router":   {[]nodelink.WakeNetwork{homeNetwork("")}, nil, http.StatusAccepted, false, true},
		"an old node":         {nil, nil, http.StatusAccepted, false, true},
		"it has just left":    {[]nodelink.WakeNetwork{home}, nodelink.WakeSent{Absent: true}, http.StatusAccepted, true, true},
		"it has disconnected": {[]nodelink.WakeNetwork{home}, nodelink.ErrDisconnected, http.StatusAccepted, true, true},
		"the system refuses":  {[]nodelink.WakeNetwork{home}, refusal, http.StatusServiceUnavailable, true, false},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			bench, _ := newWakeBench(t, nil)
			bench.serverReports(cardOf("01", "Ethernet", nodelink.MediumWired))
			if test.laptop != nil {
				bench.reportNetworks(laptopID, append(test.laptop, nodelink.WakeNetwork{Prefix: netip.MustParsePrefix("198.51.100.0/24"), Router: homeRouter})...)
			}
			asked := bench.recordNetworks(map[string]any{laptopID: test.answer})
			bench.wake(test.status)
			nearby := slices.IndexFunc(*asked, func(call askedNode) bool { return len(call.networks) > 0 })
			if (nearby >= 0) != test.nearby {
				t.Fatalf("asked %+v", *asked)
			}
			if test.nearby && ((*asked)[nearby].nodeID != laptopID || !slices.Equal((*asked)[nearby].networks, []nodelink.WakeNetwork{home})) {
				t.Errorf("asked %+v, want only the laptop, and only for the network that both share", (*asked)[nearby])
			}
			if all := slices.ContainsFunc(*asked, func(call askedNode) bool { return call.nodeID == phoneID }); all != test.all {
				t.Errorf("asked %+v", *asked)
			}
			if test.status == http.StatusAccepted && bench.lastWake().Sure == test.all {
				t.Errorf("wake = %+v", bench.lastWake())
			}
		})
	}
}

func TestADeviceDoesNotWakeItself(t *testing.T) {
	t.Parallel()
	bench, wakes := newWakeBench(t, nil)
	bench.Nodes.Capable[nodelink.CapabilityWake] = []string{serverID}
	bench.wake(http.StatusServiceUnavailable)
	if got := wakes.take(); len(got) != 0 {
		t.Fatalf("sent = %q", got)
	}
}

func TestTheHubWatchesWhileAWakeIsOpen(t *testing.T) {
	t.Parallel()
	bench, _ := newWakeBench(t, nil)
	bench.service.interval, bench.service.wakeInterval = time.Hour, time.Millisecond
	ctx, stop := context.WithCancel(t.Context())
	ended := make(chan error, 1)
	bench.Tailnet.Value = tailnetOf(phone(), server())
	go func() { ended <- bench.service.Run(ctx) }()
	bench.wake(http.StatusAccepted)
	deadline := time.Now().Add(20 * time.Second)
	for bench.lastWake().FinishedAt == nil {
		if time.Now().After(deadline) {
			t.Fatal("nobody noticed that the device is online")
		}
		time.Sleep(10 * time.Millisecond)
	}
	stop()
	if err := <-ended; err != nil {
		t.Fatal(err)
	}
	coretest.WantStatus(t, bench.api.Post("/devices/"+serverID+"/wake").Code, http.StatusTooManyRequests)
}
