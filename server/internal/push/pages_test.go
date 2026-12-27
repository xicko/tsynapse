package push

import (
	"net/netip"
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
	for _, test := range []struct {
		category string
		data     map[string]string
		want     string
	}{
		{"agents", map[string]string{"sessionId": "s1", "approvalId": "a1"}, "/agents/approvals/a1"},
		{"agents", map[string]string{"sessionId": "s1"}, "/agents/s1"},
		{"agents", map[string]string{"projectId": "p1", "pullRequest": "12"}, "/agents/pulls/p1/12"},
		{"agents", map[string]string{"pullRequest": "12"}, "/agents"},
		{"devices", map[string]string{"deviceId": "nPHONE1CNTRL"}, "/devices/nPHONE1CNTRL"},
		{"devices", nil, "/devices"},
		{"files", map[string]string{"fileId": "f1"}, "/storage?open=f1"},
		{"jobs", map[string]string{"jobId": "j1"}, "/jobs/j1"},
		{"jobs", nil, "/crons"},
		{"rules", map[string]string{"ruleId": "r1"}, "/rules/r1"},
		{"note", map[string]string{"noteId": "n1", "deviceId": "d1"}, "/message"},
		{"note", map[string]string{"noteId": "n1", "deviceId": "d1", "chatWith": "d1"}, "/message/d1"},
		{"notification", map[string]string{"notificationId": "n1/../x"}, "/notifications?open=n1%2F..%2Fx"},
		{"broadcast", nil, ""},
	} {
		if got := pageOf(core.Message{Category: test.category, Data: test.data}); got != test.want {
			t.Errorf("%s with %v leads to %q, want %q", test.category, test.data, got, test.want)
		}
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
