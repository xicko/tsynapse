package adb

import (
	"context"
	"errors"
	"net/http"
	"net/netip"
	"slices"
	"testing"
	"testing/synctest"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/until"
)

func startService(t *testing.T, service *Service) {
	t.Helper()
	ctx, stop := context.WithCancel(t.Context())
	finished := make(chan error, 1)
	go func() { finished <- service.Run(ctx) }()
	t.Cleanup(func() {
		stop()
		if err := until.Received(t, finished); err != nil {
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

func TestAPhoneIsAskedOnceAndByOneComputer(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		service, fixture, nodes := newService(map[string]*fakeNode{
			"a": listing().connectsAs("unauthorized"),
			"b": listing().connectsAs("unauthorized"),
		}, phone)
		startService(t, service)
		wantConnects(t, nodes, "a connect "+phoneSerial)

		until.StillAfter(3 * askInterval)
		nodes.link("c", listing().connectsAs("unauthorized"))
		wantConnects(t, nodes)

		moved := phone
		moved.ADBPort = 40123
		fixture.Devices.Items = []core.Device{moved}
		nodes.events.Publish(events.DeviceUpdated, events.DeviceData{DeviceID: phone.ID})
		wantConnects(t, nodes, "a connect 100.64.0.7:40123")
	})
}

func TestAPhoneThatAllowsAComputerIsLeftAlone(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		service, _, nodes := newService(map[string]*fakeNode{"a": listing().connectsAs("device")}, phone)
		service.learn(t.Context(), phone.ID, "b", stateReady)
		startService(t, service)
		until.StillAfter(askInterval)
		wantConnects(t, nodes)
	})
}

func TestAPhoneThatIsConnectedOrAskingAlreadyIsLeftAlone(t *testing.T) {
	t.Parallel()
	for _, state := range []string{stateReady, stateUnauthorized} {
		synctest.Test(t, func(t *testing.T) {
			service, _, nodes := newService(map[string]*fakeNode{"a": listing(), "b": listing(inState(state))}, phone)
			startService(t, service)
			until.StillAfter(askInterval)
			wantConnects(t, nodes)
		})
	}
}

func TestAPhoneThatDoesNotAnswerIsTriedAgainLater(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		service, _, nodes := newService(map[string]*fakeNode{"a": listing(), "b": listing()}, phone)
		startService(t, service)
		wantConnects(t, nodes, "a connect "+phoneSerial, "b connect "+phoneSerial)
		nodes.events.Publish(events.DeviceUpdated, events.DeviceData{DeviceID: phone.ID})
		wantConnects(t, nodes)
		until.StillAfter(askInterval)
		wantConnects(t, nodes, "a connect "+phoneSerial, "b connect "+phoneSerial)
	})
}

type countedEvents struct {
	*events.Stream
	subscriptions []*events.Subscription
}

func (c *countedEvents) Subscribe() *events.Subscription {
	c.subscriptions = append(c.subscriptions, c.Stream.Subscribe())
	return c.subscriptions[len(c.subscriptions)-1]
}

func TestLinksAreStillNoticedAfterFallingBehindTheEvents(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		service, fixture, nodes := newService(map[string]*fakeNode{"a": listing().connectsAs("device")}, phone)
		counted := &countedEvents{Stream: nodes.events}
		service.dependencies.Events = counted
		startService(t, service)
		wantConnects(t, nodes, "a connect "+phoneSerial)

		tablet := phone
		tablet.ID, tablet.Address = "tablet", netip.MustParseAddr("100.64.0.8")
		fixture.Devices.Items = []core.Device{phone, tablet}
		nodes.events.Unsubscribe(counted.subscriptions[0])
		wantConnects(t, nodes, "a connect 100.64.0.8:5555")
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

func TestOnlyReachableAndroidDevicesAreAsked(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		variant := func(id string, address string, change func(*core.Device)) core.Device {
			device := phone
			device.ID, device.Address = id, netip.MustParseAddr(address)
			change(&device)
			return device
		}
		service, _, nodes := newService(map[string]*fakeNode{"a": listing()},
			variant("online", "100.64.0.20", func(*core.Device) {}),
			variant("guessed", "100.64.0.21", func(device *core.Device) { device.ADBGuessed = true }),
			variant("offline device", "100.64.0.24", func(device *core.Device) { device.Online = false }),
			variant("no port", "100.64.0.25", func(device *core.Device) { device.ADBPort = 0 }),
			variant("computer", "100.64.0.26", func(device *core.Device) { device.OS = "linux" }),
			variant("of another person", "100.64.0.27", func(device *core.Device) { device.BelongsToOther = true }),
		)
		startService(t, service)
		wantConnects(t, nodes, "a connect 100.64.0.20:5555")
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
		until.StillAfter(askInterval)
		wantConnects(t, nodes, "a connect "+phoneSerial)
	})
}

func TestAPressStillConnectsThePhoneOfAnotherPerson(t *testing.T) {
	t.Parallel()
	theirs := phone
	theirs.BelongsToOther = true
	api, _, nodes := serve(t, map[string]*fakeNode{"a": listing().connectsAs(stateReady)}, theirs)
	coretest.WantStatus(t, api.Post("/devices/phone/adb/connect").Code, http.StatusOK)
	if got := nodes.calls(); !slices.Contains(got, "a connect "+phoneSerial) {
		t.Fatalf("calls = %q, want one that connects", got)
	}
}
