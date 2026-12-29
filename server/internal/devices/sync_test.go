package devices

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"tailscale.com/ipn/ipnstate"
	"tailscale.com/types/views"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
)

func TestSyncPublishesOnlyWhatChanged(t *testing.T) {
	t.Parallel()
	bench := newBench(t)

	bench.sync(phone(), server())
	bench.wantEvents(synced())

	bench.sync(phone(), server())
	bench.wantEvents()

	bench.sync(offline(phone()), server())
	bench.wantEvents(updated(phoneID))

	renamed := server()
	renamed.DNSName = "closet.example.ts.net."
	bench.sync(offline(phone()), renamed)
	bench.wantEvents(updated(serverID))
	if got := bench.device(serverID); got.DisplayName != "closet" {
		t.Fatalf("display name = %q", got.DisplayName)
	}

	bench.sync(phone())
	bench.wantEvents(synced(), updated(phoneID))
}

func TestSyncNoticesEveryDetail(t *testing.T) {
	t.Parallel()
	expiry := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)
	changes := map[string]func(peer *ipnstate.PeerStatus){
		"hostname":  func(peer *ipnstate.PeerStatus) { peer.HostName = "other" },
		"system":    func(peer *ipnstate.PeerStatus) { peer.OS = "linux" },
		"owner":     func(peer *ipnstate.PeerStatus) { peer.UserID = 0 },
		"addresses": func(peer *ipnstate.PeerStatus) { peer.TailscaleIPs = peer.TailscaleIPs[:1] },
		"tagging":   func(peer *ipnstate.PeerStatus) { tagged(peer, "tag:kiosk") },
		"expiry":    func(peer *ipnstate.PeerStatus) { peer.KeyExpiry = &expiry },
		"last seen": func(peer *ipnstate.PeerStatus) { peer.LastSeen = expiry },
		"joined":    func(peer *ipnstate.PeerStatus) { peer.Created = expiry },
		"exit node": func(peer *ipnstate.PeerStatus) { peer.ExitNodeOption = true },
		"networks":  func(peer *ipnstate.PeerStatus) { offering(peer, "198.51.100.0/24") },
	}
	bench := newBench(t)
	for name, change := range changes {
		bench.sync(offline(phone()))
		bench.events.take()
		changed := offline(phone())
		change(changed)
		bench.sync(changed)
		if got := bench.events.take(); !slices.Equal(got, []published{updated(phoneID)}) {
			t.Errorf("%s: events = %v", name, got)
		}
		bench.sync(changed)
		if got := bench.events.take(); len(got) != 0 {
			t.Errorf("%s: a repeated sync published %v", name, got)
		}
	}
}

func offering(peer *ipnstate.PeerStatus, networks ...string) *ipnstate.PeerStatus {
	offered := make([]netip.Prefix, 0, len(networks))
	for _, network := range networks {
		offered = append(offered, netip.MustParsePrefix(network))
	}
	routes := views.SliceOf(offered)
	peer.PrimaryRoutes = &routes
	return peer
}

func TestSyncKeepsWhatADeviceOffers(t *testing.T) {
	t.Parallel()
	joined := time.Date(2025, 2, 3, 4, 5, 6, 0, time.UTC)
	router := offering(server(), "198.51.100.0/24", "0.0.0.0/0", "192.0.2.0/24", "::/0")
	router.ExitNodeOption, router.Created = true, joined
	bench := newBench(t, router)
	got := bench.device(serverID)
	if !got.ExitNode || got.JoinedAt == nil || !got.JoinedAt.Equal(joined) {
		t.Errorf("device = %+v", got)
	}
	if !slices.Equal(got.OfferedNetworks, []string{"192.0.2.0/24", "198.51.100.0/24"}) {
		t.Errorf("offered networks = %q", got.OfferedNetworks)
	}
	if plain := bench.device(laptopID); plain.ExitNode || plain.JoinedAt != nil || len(plain.OfferedNetworks) > 0 {
		t.Errorf("device = %+v", plain)
	}
}

func TestSyncNoticesAnotherTag(t *testing.T) {
	t.Parallel()
	bench := newBench(t, tagged(phone(), "tag:kiosk"))
	for _, tags := range [][]string{{"tag:server"}, {"tag:server", "tag:kiosk"}, {"tag:kiosk"}} {
		bench.sync(tagged(phone(), tags...))
		bench.wantEvents(updated(phoneID))
		if got := bench.device(phoneID).Tags; !slices.Equal(got, tags) {
			t.Fatalf("tags = %q, want %q", got, tags)
		}
		bench.sync(tagged(phone(), tags...))
		bench.wantEvents()
	}
}

func TestSyncKeepsWhatTailscaleReports(t *testing.T) {
	t.Parallel()
	expiry := time.Date(2026, 9, 1, 8, 0, 0, 0, time.UTC)
	lastSeen := time.Date(2026, 5, 1, 7, 0, 0, 100, time.UTC)
	mobile := offline(phone())
	mobile.KeyExpiry = &expiry
	mobile.LastSeen = lastSeen
	unnamed := server()
	unnamed.DNSName = ""
	unnamed.TailscaleIPs = nil
	bench := newBench(t, mobile, tagged(unnamed, "tag:server"))

	got := bench.device(phoneID)
	if got.Name != "phone.example.ts.net" || got.DisplayName != "phone" || got.Hostname != "phone-host" || got.OS != "android" {
		t.Errorf("names = %+v", got)
	}
	if got.OwnerLogin != "me@example.com" || got.Online || got.Current || got.Battery != nil {
		t.Errorf("state = %+v", got)
	}
	if !slices.Equal(got.Addresses, []string{"100.64.0.2", "fd7a:115c:a1e0::1"}) || got.Tags == nil || len(got.Tags) != 0 {
		t.Errorf("addresses = %q, tags = %q", got.Addresses, got.Tags)
	}
	if got.KeyExpiresAt == nil || !got.KeyExpiresAt.Equal(expiry) || got.LastSeenAt == nil || !got.LastSeenAt.Equal(lastSeen.Truncate(time.Microsecond)) {
		t.Errorf("times = %v, %v", got.KeyExpiresAt, got.LastSeenAt)
	}
	if got.Config != (DeviceConfig{BatterySyncEnabled: true, AlertsEnabled: true, AgentUse: core.AgentsAsk, AlwaysOn: alwaysOnAutomatic, Character: characters[1]}) {
		t.Errorf("config = %+v", got.Config)
	}

	got = bench.device(serverID)
	if got.Name != "server-host" || got.OwnerLogin != "" || !slices.Equal(got.Tags, []string{"tag:server"}) || got.Addresses == nil {
		t.Errorf("tagged device = %+v", got)
	}
	if self := bench.device(laptopID); !self.Current {
		t.Error("the calling device is not marked as current")
	}
}

func TestSyncSkipsPeersThatAreNotDevices(t *testing.T) {
	t.Parallel()
	exit := peerOf("n4", "se-got-wg-001", "", "100.64.0.4")
	exit.DNSName = "se-got-wg-001.mullvad.ts.net."
	sharee := peerOf("n5", "guest", "iOS", "100.64.0.5")
	sharee.ShareeNode = true
	bench := newBench(t, phone(), exit, sharee, peerOf("", "nobody", "linux", "100.64.0.6"))

	devices, err := bench.service.List(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, device := range devices {
		ids = append(ids, device.ID)
	}
	if !slices.Equal(ids, []string{laptopID, phoneID}) {
		t.Fatalf("devices = %q", ids)
	}
}

func TestLastSeenSurvivesGoingOffline(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	bench.sync(phone())
	seen := bench.clock.read()
	bench.sync(phone())
	bench.sync(offline(phone()))
	bench.sync(offline(phone()))
	if got := bench.device(phoneID); got.LastSeenAt == nil || !got.LastSeenAt.Equal(seen) {
		t.Fatalf("last seen = %v, want the last sync that saw it, %v", got.LastSeenAt, seen)
	}
}

func TestRemovedDeviceReturnsWithItsConfig(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone(), server())
	bench.change(phoneID, map[string]any{"alertsEnabled": false, "adbPort": 5555})

	bench.sync(server())
	bench.wantEvents(synced())
	coretest.WantStatus(t, bench.api.Get("/devices/"+phoneID).Code, http.StatusNotFound)
	if _, err := bench.service.Find(t.Context(), phoneID); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("Find() = %v", err)
	}
	var online bool
	var removedAt *time.Time
	row := bench.pool.QueryRow(t.Context(), "SELECT online, removed_at FROM devices WHERE id = $1", phoneID)
	if err := row.Scan(&online, &removedAt); err != nil || online || removedAt == nil {
		t.Fatalf("online = %v, removed_at = %v, %v", online, removedAt, err)
	}

	bench.sync(server())
	bench.wantEvents()

	bench.sync(phone(), server())
	bench.wantEvents(synced())
	if got := bench.device(phoneID); got.Config.AlertsEnabled || got.Config.ADBPort != 5555 || !got.Online {
		t.Fatalf("the device came back as %+v", got)
	}
}

func TestSyncChangesNothingWhileTailscaleIsNotReady(t *testing.T) {
	t.Parallel()
	stopped := tailnetOf()
	stopped.BackendState = "Stopped"
	unknown := tailnetOf()
	unknown.Self = nil
	disconnected := tailnetOf(offline(laptop()))
	statuses := map[string]tailnetFunc{
		"stopped":      func(context.Context) (*ipnstate.Status, error) { return stopped, nil },
		"signed out":   func(context.Context) (*ipnstate.Status, error) { return unknown, nil },
		"disconnected": func(context.Context) (*ipnstate.Status, error) { return disconnected, nil },
		"unreachable":  func(context.Context) (*ipnstate.Status, error) { return nil, errors.New("no daemon") },
	}
	bench := newBench(t, phone(), server())
	for name, status := range statuses {
		bench.service.dependencies.Tailnet = status
		if err := bench.service.sync(t.Context()); err == nil {
			t.Errorf("%s: the sync reported success", name)
		}
		devices, err := bench.service.List(t.Context())
		if err != nil || len(devices) != 3 || !devices[1].Online {
			t.Errorf("%s: devices = %+v, %v", name, devices, err)
		}
	}
	bench.wantEvents()
	bench.wantAlerts()
}

func TestFailedWriteIsNotPublishedAndIsTriedAgain(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone())
	if _, err := bench.pool.Exec(t.Context(), "ALTER TABLE devices ADD CONSTRAINT broken CHECK (name <> 'server.example.ts.net')"); err != nil {
		t.Fatal(err)
	}
	bench.Tailnet.Value = tailnetOf(offline(phone()), server())
	if err := bench.service.sync(t.Context()); err == nil {
		t.Fatal("the sync reported success")
	}
	bench.wantEvents()
	bench.Security.WantNoted(t)
	if !bench.device(phoneID).Online {
		t.Fatal("half of the sync was stored")
	}

	if _, err := bench.pool.Exec(t.Context(), "ALTER TABLE devices DROP CONSTRAINT broken"); err != nil {
		t.Fatal(err)
	}
	bench.sync(offline(phone()), server())
	bench.wantEvents(synced(), updated(phoneID))
	bench.Security.WantNoted(t, core.SecurityEvent{Kind: core.NewDevice, DeviceID: serverID, DeviceName: "server"})
}

func TestRunSyncsAtStartAndKeepsGoing(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	var log strings.Builder
	calls := 0
	isGoingOn := make(chan struct{})
	bench.Dependencies.Logger = slog.New(slog.NewTextHandler(&log, nil))
	bench.Dependencies.Tailnet = tailnetFunc(func(context.Context) (*ipnstate.Status, error) {
		calls++
		switch calls {
		case 1, 2:
			return nil, errors.New("no daemon")
		case 4:
			close(isGoingOn)
		}
		return tailnetOf(phone()), nil
	})
	service := New(bench.Dependencies)
	if service.interval != 30*time.Second {
		t.Fatalf("interval = %v", service.interval)
	}
	service.interval = time.Millisecond

	ctx, stop := context.WithCancel(t.Context())
	finished := make(chan error, 1)
	go func() { finished <- service.Run(ctx) }()
	until.Received(t, isGoingOn)
	if devices, err := service.List(t.Context()); err != nil || len(devices) != 2 {
		t.Errorf("%d devices are listed, %v", len(devices), err)
	}
	bench.device(phoneID)
	stop()
	if err := until.Received(t, finished); err != nil {
		t.Fatalf("Run() = %v after it was stopped", err)
	}
	if got := strings.Count(log.String(), "sync the tailnet devices"); got != 1 {
		t.Errorf("the same problem was logged %d times", got)
	}
	if !strings.Contains(log.String(), "works again") {
		t.Error("the recovery was not logged")
	}
}

func TestTheHubRemembersWhoUsedIt(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	used := func(service *Service) map[string]bool {
		t.Helper()
		devices, err := service.List(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		found := map[string]bool{}
		for _, device := range devices {
			found[device.ID] = device.UsesHub
		}
		return found
	}
	bench.sync(phone(), server())
	if got := used(bench.service); got[phoneID] || got[serverID] {
		t.Fatalf("before any request: %v", got)
	}
	bench.service.Heard(phoneID)
	if got := used(bench.service); !got[phoneID] || got[serverID] {
		t.Fatalf("after a request of the phone: %v", got)
	}
	bench.sync(phone(), server())
	if got := used(New(bench.Dependencies)); !got[phoneID] || got[serverID] {
		t.Fatalf("after a restart: %v", got)
	}
}
