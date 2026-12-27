package push

import (
	"net/netip"
	"os"
	"testing"

	"tailscale.com/ipn/ipnstate"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
)

func thisHub(withNames bool) *ipnstate.Status {
	return &ipnstate.Status{
		CurrentTailnet: &ipnstate.TailnetStatus{MagicDNSEnabled: withNames},
		Self: &ipnstate.PeerStatus{
			DNSName:      "hub.example.ts.net.",
			TailscaleIPs: []netip.Addr{netip.MustParseAddr("fd7a:115c:a1e0::1"), netip.MustParseAddr("100.64.0.1")},
		},
	}
}

func TestEveryMessageLeadsToItsPage(t *testing.T) {
	t.Parallel()
	source, err := os.ReadFile("testdata/pages.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range coretest.Decode[[]struct {
		Category core.Category
		Data     map[string]string
		Page     string
	}](t, source) {
		if got := pageOf(core.Message{Category: test.Category, Data: test.Data}); got != test.Page {
			t.Errorf("%s with %v leads to %q, want %q", test.Category, test.Data, got, test.Page)
		}
	}
	strange := core.Message{Category: core.CategoryNotification, Data: map[string]string{"notificationId": "n1/../x"}}
	if got := pageOf(strange); got != "/notifications?open=n1%2F..%2Fx" {
		t.Errorf("a strange id leads to %q", got)
	}
}

func TestALinkNeedsAnAddressThatOtherDevicesReach(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		listen string
		hub    *ipnstate.Status
		want   string
	}{
		"by name":          {"tailscale:7420", thisHub(true), "http://hub.example.ts.net:7420/message"},
		"by number":        {"tailscale:7420", thisHub(false), "http://100.64.0.1:7420/message"},
		"only on this one": {"127.0.0.1:7420", thisHub(true), ""},
		"signed out":       {"tailscale:7420", &ipnstate.Status{}, ""},
	} {
		pages := newPages(&coretest.Tailnet{Value: test.hub}, test.listen)
		if got := pages.linkTo(t.Context(), core.Message{Category: "note"}); got != test.want {
			t.Errorf("%s: the link is %q, want %q", name, got, test.want)
		}
	}
}
