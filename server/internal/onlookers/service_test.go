package onlookers

import (
	"context"
	"encoding/json"
	"net/netip"
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	laptop = "laptop"
	attic  = "attic"
	phone  = "phone"
)

type bench struct {
	*coretest.Fixture
	t       *testing.T
	service *Service
	now     time.Time
}

func newBench(t *testing.T) *bench {
	t.Helper()
	made := &bench{Fixture: coretest.New(nil), t: t, now: time.Date(2026, 5, 4, 12, 0, 0, 0, time.UTC)}
	made.Dependencies.Now = func() time.Time { return made.now }
	made.Devices.Items = []core.Device{{ID: laptop, Name: laptop, OS: "macOS"}, {ID: attic, Name: attic, OS: "linux"}, {ID: phone, Name: phone, OS: "android"}}
	made.Places.At = map[netip.Addr]string{
		netip.MustParseAddr("100.64.0.9"): laptop,
		netip.MustParseAddr("100.64.0.8"): attic,
		netip.MustParseAddr("100.64.0.7"): phone,
	}
	made.Nodes.Linked = []string{laptop, attic}
	made.service = New(made.Dependencies)
	return made
}

func (b *bench) report(nodeID string, views ...nodelink.ScreenView) {
	b.t.Helper()
	body, err := json.Marshal(nodelink.ScreenViews{Views: views, Sees: true})
	if err != nil {
		b.t.Fatal(err)
	}
	if _, err := b.service.LinkHandlers(nodeID)[nodelink.MethodScreenViews](b.t.Context(), body, nil); err != nil {
		b.t.Fatal(err)
	}
}

func (b *bench) wantAt(deviceID string, want ...core.Onlooker) {
	b.t.Helper()
	if got := b.service.Of(deviceID); !slices.Equal(got, want) {
		b.t.Fatalf("%s is looked at by %+v, want %+v", deviceID, got, want)
	}
}

func (b *bench) wantNudges(want int) {
	b.t.Helper()
	if got := b.Push.Nudged(core.NudgeOnlookers); len(got) != want {
		b.t.Fatalf("the phone was nudged %v, want %d times", got, want)
	}
}

func TestAScreenHasItsOnlookersUntilTheyLeave(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	began := b.now.Add(-time.Minute)
	from := nodelink.ScreenView{Way: nodelink.WayVNC, From: netip.MustParseAddr("100.64.0.9"), Since: began}
	stranger := nodelink.ScreenView{Way: nodelink.WayRemoteDesktop, From: netip.MustParseAddr("203.0.113.9"), Since: b.now, BeganBefore: true}
	b.report(attic, from, stranger)
	known := core.Onlooker{DeviceID: laptop, Name: laptop, Way: "vnc", Since: began}
	unknown := core.Onlooker{Address: "203.0.113.9", Way: "remote-desktop", Since: b.now, BeganBefore: true}
	b.wantAt(attic, known, unknown)
	b.Security.WantNoted(t,
		core.SecurityEvent{Kind: core.ScreenWatched, DeviceID: attic, OtherDeviceID: laptop, Service: "vnc", At: began},
		core.SecurityEvent{Kind: core.ScreenWatched, DeviceID: attic, Service: "remote-desktop", Address: "203.0.113.9", At: b.now},
	)
	if !slices.Contains(b.Events.Published(), events.DeviceUpdated) {
		t.Error("nobody heard that the device changed")
	}
	if sees, isKnown := b.service.Sees(attic); !sees || !isKnown {
		t.Error("it is not known that the computer sees it")
	}

	from.Since = b.now
	b.report(attic, from)
	b.wantAt(attic, known)
	b.Security.WantNoted(t)
	b.report(attic)
	b.wantAt(attic)
	b.wantNudges(0)
}

func TestAPhoneHearsThatScrcpyBeganAndEnded(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.Devices.UsePhones(laptop)
	view := nodelink.ScreenView{Way: nodelink.WayScrcpy, Phone: []netip.Addr{netip.MustParseAddr("192.168.1.7"), netip.MustParseAddr("100.64.0.7")}, OnlyWatches: true, Since: b.now}
	b.report(laptop, view, nodelink.ScreenView{Way: nodelink.WayScrcpy, Phone: []netip.Addr{netip.MustParseAddr("192.168.1.20")}, Since: b.now})
	b.wantAt(phone, core.Onlooker{DeviceID: laptop, Name: laptop, Way: "scrcpy", OnlyWatches: true, Since: b.now})
	b.wantAt(laptop)
	b.wantNudges(1)
	b.Security.WantNoted(t, core.SecurityEvent{Kind: core.ScreenWatched, DeviceID: phone, OtherDeviceID: laptop, Service: "scrcpy", At: b.now, Quiet: true})

	b.now = b.now.Add(toldAgainAfter)
	b.service.tidy(t.Context())
	b.wantNudges(2)
	b.report(laptop)
	b.wantAt(phone)
	b.wantNudges(3)
}

func TestAComputerThatIsGoneLooksAtNothing(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.report(laptop, nodelink.ScreenView{Way: nodelink.WayScrcpy, Phone: []netip.Addr{netip.MustParseAddr("100.64.0.7")}, Since: b.now})
	b.Nodes.Linked = nil
	b.service.tidy(t.Context())
	b.now = b.now.Add(forgottenAfter - time.Second)
	b.service.tidy(t.Context())
	if len(b.service.Of(phone)) != 1 {
		t.Fatal("a short break ended the look")
	}
	b.now = b.now.Add(time.Second)
	b.service.tidy(t.Context())
	b.wantAt(phone)
	b.wantNudges(2)
}

func TestTheAppShowsAPhoneToo(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	caller := func(deviceID string) context.Context {
		return identity.WithCaller(t.Context(), identity.Caller{DeviceID: deviceID})
	}
	ended := b.service.Shown(caller(laptop), "screen-1", phone)
	b.wantAt(phone, core.Onlooker{DeviceID: laptop, Name: laptop, Way: "scrcpy", Since: b.now})
	b.service.Shown(caller(attic), "screen-1", phone)
	b.wantAt(phone, core.Onlooker{DeviceID: attic, Name: attic, Way: "scrcpy", Since: b.now})
	b.now = b.now.Add(2 * forgottenAfter)
	b.service.tidy(t.Context())
	if len(b.service.Of(phone)) != 1 {
		t.Fatal("the app is no computer that can be gone")
	}
	ended()
	b.wantAt(phone)
	b.Security.WantNoted(t)
}
