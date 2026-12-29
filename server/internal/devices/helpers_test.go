package devices

import (
	"context"
	"net/http"
	"net/netip"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/jackc/pgx/v5/pgxpool"
	"tailscale.com/client/local"
	"tailscale.com/client/tailscale/apitype"
	"tailscale.com/ipn/ipnstate"
	"tailscale.com/tailcfg"
	"tailscale.com/types/key"
	"tailscale.com/types/views"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/events"
)

const (
	laptopID = "n1"
	phoneID  = "n2"
	serverID = "n3"
	ownerID  = tailcfg.UserID(7)
	otherID  = tailcfg.UserID(8)
)

type published struct {
	kind     events.Type
	deviceID string
}

type recorder struct {
	mutex  sync.Mutex
	events []published
}

func (r *recorder) Publish(kind events.Type, data any) {
	entry := published{kind: kind}
	if device, found := data.(events.DeviceData); found {
		entry.deviceID = device.DeviceID
	}
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.events = append(r.events, entry)
}

func (r *recorder) take() []published {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	taken := r.events
	r.events = nil
	return taken
}

type handClock struct {
	mutex sync.Mutex
	now   time.Time
}

func (c *handClock) read() time.Time {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	return c.now
}

func (c *handClock) advance(duration time.Duration) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.now = c.now.Add(duration)
}

type bench struct {
	*coretest.Fixture
	t       *testing.T
	pool    *pgxpool.Pool
	service *Service
	events  *recorder
	clock   *handClock
	api     humatest.TestAPI
	asking  sync.Mutex
	open    []string
	tried   []string
}

func newBench(t *testing.T, peers ...*ipnstate.PeerStatus) *bench {
	t.Helper()
	pool := databasetest.New(t)
	current := &bench{
		Fixture: coretest.New(pool),
		t:       t,
		pool:    pool,
		events:  &recorder{},
		clock:   &handClock{now: time.Date(2026, 5, 4, 12, 0, 0, 0, time.UTC)},
	}
	current.Dependencies.Events = current.events
	current.Dependencies.Now = current.clock.read
	current.Dependencies.Config.AllowedLogins = []string{"Me@example.com"}
	current.start()
	if len(peers) > 0 {
		current.sync(peers...)
		current.events.take()
	}
	return current
}

func (b *bench) start() {
	b.service = New(b.Dependencies)
	b.service.answers = b.answersOnPort
	b.api = coretest.Serve(b.t, b.service, coretest.Caller)
}

func (b *bench) sync(peers ...*ipnstate.PeerStatus) {
	b.t.Helper()
	b.Tailnet.Value = tailnetOf(peers...)
	if err := b.service.sync(b.t.Context()); err != nil {
		b.t.Fatal(err)
	}
	b.clock.advance(syncInterval)
}

func (b *bench) device(deviceID string) Device {
	b.t.Helper()
	response := b.api.Get("/devices/" + deviceID)
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[Device](b.t, response.Body.Bytes())
}

func (b *bench) wantEvents(want ...published) {
	b.t.Helper()
	if got := b.events.take(); !slices.Equal(got, want) {
		b.t.Fatalf("events = %v, want %v", got, want)
	}
}

func (b *bench) wantAlerts(want ...string) {
	b.t.Helper()
	var got []string
	for _, message := range b.Push.Sent() {
		got = append(got, message.Title.String()+": "+message.Body.String())
	}
	if !slices.Equal(got, want) {
		b.t.Fatalf("alerts = %q, want %q", got, want)
	}
}

func (b *bench) change(deviceID string, config map[string]any) {
	b.t.Helper()
	response := b.api.Patch("/devices/"+deviceID+"/config", config)
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	b.events.take()
}

func updated(deviceID string) published {
	return published{kind: events.DeviceUpdated, deviceID: deviceID}
}

func synced() published {
	return published{kind: events.DevicesSynced}
}

func tailnetOf(peers ...*ipnstate.PeerStatus) *ipnstate.Status {
	status := &ipnstate.Status{
		BackendState: "Running",
		Self:         laptop(),
		Peer:         map[key.NodePublic]*ipnstate.PeerStatus{},
		User: map[tailcfg.UserID]tailcfg.UserProfile{
			ownerID: {LoginName: "me@example.com"},
			otherID: {LoginName: "you@example.com"},
		},
	}
	for _, peer := range peers {
		if string(peer.ID) == laptopID {
			status.Self = peer
			continue
		}
		status.Peer[key.NewNode().Public()] = peer
	}
	return status
}

func laptop() *ipnstate.PeerStatus {
	return peerOf(laptopID, "laptop", "macOS", "100.64.0.1")
}

func phone() *ipnstate.PeerStatus {
	return peerOf(phoneID, "phone", "android", "100.64.0.2")
}

func server() *ipnstate.PeerStatus {
	return peerOf(serverID, "server", "linux", "100.64.0.3")
}

func offline(peer *ipnstate.PeerStatus) *ipnstate.PeerStatus {
	peer.Online = false
	return peer
}

func ofOther(peer *ipnstate.PeerStatus) *ipnstate.PeerStatus {
	peer.UserID = otherID
	return peer
}

func tagged(peer *ipnstate.PeerStatus, tags ...string) *ipnstate.PeerStatus {
	peer.Tags = new(views.SliceOf(tags))
	return peer
}

func peerOf(id, name, system, address string) *ipnstate.PeerStatus {
	return &ipnstate.PeerStatus{
		ID:           tailcfg.StableNodeID(id),
		HostName:     name + "-host",
		DNSName:      name + ".example.ts.net.",
		OS:           system,
		UserID:       ownerID,
		TailscaleIPs: []netip.Addr{netip.MustParseAddr(address), netip.MustParseAddr("fd7a:115c:a1e0::1")},
		Online:       true,
	}
}

type tailnetFunc func(ctx context.Context) (*ipnstate.Status, error)

func (f tailnetFunc) Status(ctx context.Context) (*ipnstate.Status, error) {
	return f(ctx)
}

func (f tailnetFunc) WhoIs(context.Context, string) (*apitype.WhoIsResponse, error) {
	return nil, local.ErrPeerNotFound
}

func (f tailnetFunc) Ping(context.Context, netip.Addr, tailcfg.PingType) (*ipnstate.PingResult, error) {
	return nil, local.ErrPeerNotFound
}
