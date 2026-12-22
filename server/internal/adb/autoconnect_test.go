package adb

import (
	"context"
	"errors"
	"net/netip"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func startService(t *testing.T, service *Service) {
	t.Helper()
	ctx, stop := context.WithCancel(t.Context())
	finished := make(chan error, 1)
	go func() { finished <- service.Run(ctx) }()
	t.Cleanup(func() {
		stop()
		if err := <-finished; err != nil {
			t.Errorf("Run() = %v", err)
		}
	})
}

func wantConnects(t *testing.T, nodes *fakeNodes, want ...string) {
	t.Helper()
	synctest.Wait()
	got := nodes.calls()
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Fatalf("calls = %q, want %q", got, want)
	}
	nodes.forget()
}

func TestAndroidDevicesAreConnectedAtStartOnATimerAndWhenANodeLinks(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		service, _, nodes := newService(map[string]*fakeNode{"a": listing()}, phone)
		startService(t, service)
		wantConnects(t, nodes, "a connect "+phoneSerial)

		time.Sleep(time.Minute)
		wantConnects(t, nodes)

		nodes.link("b", listing())
		wantConnects(t, nodes, "b connect "+phoneSerial)

		nodes.unlink("a")
		wantConnects(t, nodes)
		nodes.link("a", listing())
		wantConnects(t, nodes, "a connect "+phoneSerial)

		time.Sleep(reconnectInterval)
		wantConnects(t, nodes, "a connect "+phoneSerial, "b connect "+phoneSerial)
	})
}

func TestANodeThatLinksAgainIsNoticedAtOnce(t *testing.T) {
	t.Parallel()
	for name, relink := range map[string]func(*fakeNodes){
		"after a short drop": func(nodes *fakeNodes) {
			nodes.unlink("a")
			synctest.Wait()
			nodes.link("a", listing())
		},
		"in place of a dead link": func(nodes *fakeNodes) { nodes.link("a", listing()) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				service, _, nodes := newService(map[string]*fakeNode{"a": listing()}, phone)
				startService(t, service)
				wantConnects(t, nodes, "a connect "+phoneSerial)
				time.Sleep(time.Minute)
				relink(nodes)
				wantConnects(t, nodes, "a connect "+phoneSerial)
			})
		})
	}
}

type countedEvents struct {
	*events.Hub
	subscriptions []*events.Subscription
}

func (c *countedEvents) Subscribe() *events.Subscription {
	c.subscriptions = append(c.subscriptions, c.Hub.Subscribe())
	return c.subscriptions[len(c.subscriptions)-1]
}

func TestLinksAreStillNoticedAfterFallingBehindTheEvents(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		service, _, nodes := newService(map[string]*fakeNode{"a": listing()}, phone)
		counted := &countedEvents{Hub: nodes.events}
		service.dependencies.Events = counted
		startService(t, service)
		wantConnects(t, nodes, "a connect "+phoneSerial)

		nodes.events.Unsubscribe(counted.subscriptions[0])
		wantConnects(t, nodes, "a connect "+phoneSerial)
		nodes.link("b", listing())
		wantConnects(t, nodes, "b connect "+phoneSerial)
	})
}

func TestRunNeedsEventsItCanFollow(t *testing.T) {
	t.Parallel()
	service, fixture, _ := newService(nil)
	service.dependencies.Events = fixture.Events
	if err := service.Run(t.Context()); err == nil {
		t.Fatal("Run() ignored events it cannot follow")
	}
}

func TestOnlyReachableAndroidDevicesAreConnected(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		variant := func(id string, address string, change func(*core.Device)) core.Device {
			device := phone
			device.ID, device.Address = id, netip.MustParseAddr(address)
			change(&device)
			return device
		}
		service, _, nodes := newService(map[string]*fakeNode{"a": listing(
			nodelink.ADBDevice{Serial: "100.64.0.21:5555", State: "device"},
			nodelink.ADBDevice{Serial: "100.64.0.22:5555", State: "unauthorized"},
			nodelink.ADBDevice{Serial: "100.64.0.23:5555", State: "offline"},
		)},
			variant("missing", "100.64.0.20", func(*core.Device) {}),
			variant("connected", "100.64.0.21", func(*core.Device) {}),
			variant("unauthorized", "100.64.0.22", func(*core.Device) {}),
			variant("offline connection", "100.64.0.23", func(*core.Device) {}),
			variant("offline device", "100.64.0.24", func(device *core.Device) { device.Online = false }),
			variant("no port", "100.64.0.25", func(device *core.Device) { device.ADBPort = 0 }),
			variant("computer", "100.64.0.26", func(device *core.Device) { device.OS = "linux" }),
		)
		startService(t, service)
		wantConnects(t, nodes, "a connect 100.64.0.20:5555", "a connect 100.64.0.23:5555")
	})
}

func TestAPhoneThatDoesNotAnswerHoldsNothingUp(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		silent := listing()
		silent.connect = func(ctx context.Context, _ string) (nodelink.ADBDevice, error) {
			return nodelink.ADBDevice{}, hang(ctx)
		}
		broken := listing()
		broken.list = func(context.Context) error { return errors.New("adb is broken") }
		service, _, nodes := newService(map[string]*fakeNode{"broken": broken, "silent": silent}, phone)
		startService(t, service)
		wantConnects(t, nodes, "silent connect "+phoneSerial)

		nodes.link("b", listing())
		wantConnects(t, nodes, "b connect "+phoneSerial)

		time.Sleep(reconnectInterval)
		wantConnects(t, nodes, "b connect "+phoneSerial, "silent connect "+phoneSerial)
	})
}

type unreadableDevices struct {
	core.Devices
	failures int
}

func (u *unreadableDevices) List(ctx context.Context) ([]core.Device, error) {
	if u.failures > 0 {
		u.failures--
		return nil, errors.New("the database is away")
	}
	return u.Devices.List(ctx)
}

func TestTheTimerSurvivesADatabaseError(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		service, fixture, nodes := newService(map[string]*fakeNode{"a": listing()}, phone)
		service.dependencies.Devices = &unreadableDevices{Devices: fixture.Devices, failures: 1}
		startService(t, service)
		wantConnects(t, nodes)
		time.Sleep(reconnectInterval)
		wantConnects(t, nodes, "a connect "+phoneSerial)
	})
}
