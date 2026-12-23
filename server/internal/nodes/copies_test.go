package nodes

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/backuplink"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (h *harness) keepers() []core.TrustedNode {
	h.t.Helper()
	trusted, err := h.service.TrustedWith(h.t.Context(), backuplink.Capability)
	if err != nil {
		h.t.Fatal(err)
	}
	return trusted
}

func TestAComputerKeepsCopiesOnlyWhenItIsAllowed(t *testing.T) {
	t.Parallel()
	h := newTrustHarness(t)
	h.link(laptop, nodelink.CapabilityBattery, backuplink.Capability)
	offered := h.node(laptop)
	if !offered.OffersCopies || len(offered.Withheld) != 0 || slices.Contains(offered.Capabilities, "backup") {
		t.Fatalf("a computer that offers copies is listed as %+v", offered)
	}
	if keepers := h.keepers(); len(keepers) != 0 {
		t.Fatalf("keepers %v", keepers)
	}
	h.wantChange(laptop, http.MethodPut, laptop.DeviceID, "backup", http.StatusForbidden)
	h.wantChange(phone, http.MethodPut, laptop.DeviceID, "backup", http.StatusNoContent)
	allowed := h.node(laptop)
	if allowed.OffersCopies || !slices.Contains(allowed.Capabilities, "backup") {
		t.Fatalf("a computer that was allowed is listed as %+v", allowed)
	}
	if keepers := h.keepers(); len(keepers) != 1 || keepers[0].ID != laptop.DeviceID || !keepers[0].Connected {
		t.Fatalf("keepers %v", keepers)
	}
	if using := h.registry.WithCapability(backuplink.Capability); !slices.Equal(using, []string{laptop.DeviceID}) {
		t.Fatalf("used %v", using)
	}
	h.wantChange(phone, http.MethodDelete, laptop.DeviceID, "backup", http.StatusNoContent)
	if using := h.registry.WithCapability(backuplink.Capability); len(using) != 0 || len(h.keepers()) != 0 {
		t.Fatalf("still used %v", using)
	}
}

func TestDevelopmentModeAsksBeforeItGivesCopiesAway(t *testing.T) {
	t.Parallel()
	open := trust{everyone: true}
	reached := open.judge(candidate{id: "nLAPTOP"}, []nodelink.Capability{nodelink.CapabilityADB, backuplink.Capability})
	if !slices.Equal(reached.used, []nodelink.Capability{nodelink.CapabilityADB}) || !reached.offersCopies {
		t.Fatalf("judged %+v", reached)
	}
}

func TestTheComputerOfTheHubIsNoSecondPlace(t *testing.T) {
	t.Parallel()
	hub := &net.TCPAddr{IP: net.ParseIP("100.64.0.1"), Port: 7420}
	for remote, want := range map[string]bool{
		"100.64.0.1:50000":          true,
		"[::ffff:100.64.0.1]:50000": true,
		"100.64.0.2:50000":          false,
		"127.0.0.1:50000":           false,
	} {
		request := httptest.NewRequestWithContext(context.WithValue(t.Context(), http.LocalAddrContextKey, hub), http.MethodGet, "/", nil)
		request.RemoteAddr = remote
		if isOnHub(request) != want {
			t.Errorf("%s runs on the computer of the hub: %t", remote, !want)
		}
	}
	offered := []nodelink.Capability{nodelink.CapabilityBattery, backuplink.Capability}
	if useful := (&session{onHub: true}).useful(offered); !slices.Equal(useful, offered[:1]) {
		t.Errorf("uses %v", useful)
	}
}
