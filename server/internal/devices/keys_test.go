package devices

import (
	"errors"
	"strings"
	"testing"
	"time"

	"tailscale.com/ipn/ipnstate"

	"github.com/xicko/tsynapse/server/internal/core"
)

func expiring(peer *ipnstate.PeerStatus, at time.Time) *ipnstate.PeerStatus {
	peer.KeyExpiry = &at
	return peer
}

func (b *bench) look(kind string) map[string]core.Finding {
	b.t.Helper()
	for _, check := range b.service.Checks() {
		if check.Kind != kind {
			continue
		}
		findings, err := check.Look(b.t.Context())
		if err != nil {
			b.t.Fatal(err)
		}
		found := map[string]core.Finding{}
		for _, finding := range findings {
			found[finding.DeviceID] = finding
		}
		return found
	}
	b.t.Fatalf("nobody looks for %s", kind)
	return nil
}

func TestAKeyIsAnnouncedInSteps(t *testing.T) {
	t.Parallel()
	const hour = time.Hour
	for name, test := range map[string]struct {
		left  time.Duration
		level int32
		title string
	}{
		"far away":       {15 * day, 0, ""},
		"two weeks":      {14 * day, 1, "phone: its Tailscale key expires in 14 days"},
		"nine days":      {8*day + 2*hour, 1, "phone: its Tailscale key expires in 9 days"},
		"three days":     {3 * day, 2, "phone: its Tailscale key expires in 3 days"},
		"one day":        {day, 3, "phone: its Tailscale key expires in less than a day"},
		"expired":        {-hour, 4, "phone: its Tailscale key has expired"},
		"expired a week": {-7 * day, 4, "phone: its Tailscale key has expired"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			bench := newBench(t)
			bench.sync(expiring(phone(), bench.clock.read().Add(test.left)), server())
			found := bench.look(keyKind)
			finding := found[phoneID]
			if finding.Level != test.level || finding.Urgent || (test.level > 0 && finding.Title != test.title) {
				t.Fatalf("found %+v, want level %d and %q", finding, test.level, test.title)
			}
			if never, isNamed := found[serverID]; !isNamed || never.Level != 0 {
				t.Errorf("a key that never expires gives %+v", never)
			}
			if got := bench.device(phoneID).KeyExpired; got != (test.level == expiredLevel) {
				t.Errorf("keyExpired = %v", got)
			}
		})
	}
}

func TestTheKeyOfTheHubIsUrgent(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	bench.sync(expiring(laptop(), bench.clock.read().Add(3*day)), phone())
	finding := bench.look(keyKind)[laptopID]
	if !finding.Urgent || finding.Level != 2 || finding.Title != "The hub stops in 3 days, its Tailscale key expires" {
		t.Fatalf("found %+v", finding)
	}
	if !strings.Contains(finding.Action, "on laptop, or turn off key expiry") {
		t.Errorf("action = %q", finding.Action)
	}
}

func TestDevicesThatNobodyUsesAreNotAnnounced(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	now := bench.clock.read()
	unused := offline(expiring(phone(), now.Add(2*day)))
	unused.LastSeen = now.Add(-31 * day)
	bench.sync(unused, offline(expiring(server(), now.Add(-15*day))))
	if found := bench.look(keyKind); len(found) != 1 {
		t.Fatalf("found %+v, want only the hub", found)
	}
}

func TestNobodyKnowsTheHubBeforeTheFirstSync(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone())
	bench.start()
	if _, err := bench.service.lookAtKeys(t.Context()); !errors.Is(err, core.ErrTooEarly) {
		t.Fatalf("error = %v", err)
	}
}

func TestADeviceWhoseKeyExpiredIsNotJustOffline(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone(), server())
	expired := offline(phone())
	expired.Expired = true
	for range 3 {
		bench.sync(expired, offline(server()))
	}
	bench.wantAlerts("server: Now offline")
	bench.sync(phone(), offline(server()))
	bench.sync(phone(), offline(server()))
	bench.wantAlerts("server: Now offline", "phone: Now online")
	if bench.device(phoneID).KeyExpired {
		t.Error("the renewed key counts as expired")
	}
}
