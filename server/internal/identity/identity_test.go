package identity

import (
	"context"
	"errors"
	"net/netip"
	"strings"
	"testing"

	"tailscale.com/client/local"
	"tailscale.com/client/tailscale/apitype"
	"tailscale.com/ipn/ipnstate"
	"tailscale.com/tailcfg"
)

type fakeClient struct {
	response *apitype.WhoIsResponse
	status   *ipnstate.Status
	err      error
}

func (f fakeClient) WhoIs(context.Context, string) (*apitype.WhoIsResponse, error) {
	return f.response, f.err
}

func (f fakeClient) StatusWithoutPeers(context.Context) (*ipnstate.Status, error) {
	return f.status, f.err
}

func TestTailscaleResolve(t *testing.T) {
	profile := &tailcfg.UserProfile{LoginName: "me@example.com", DisplayName: "Me"}

	t.Run("a person's device", func(t *testing.T) {
		node := &tailcfg.Node{StableID: "n1", Name: "phone.example.ts.net."}
		resolver := Tailscale{client: fakeClient{response: &apitype.WhoIsResponse{Node: node, UserProfile: profile}}}
		caller, err := resolver.Resolve(t.Context(), "100.64.0.2:1")
		if err != nil {
			t.Fatal(err)
		}
		if caller.Login != "me@example.com" || caller.DeviceID != "n1" || caller.DeviceName != "phone.example.ts.net" {
			t.Fatalf("unexpected caller %+v", caller)
		}
	})

	t.Run("a tagged device has no login", func(t *testing.T) {
		node := &tailcfg.Node{StableID: "n2", Tags: []string{"tag:server"}}
		resolver := Tailscale{client: fakeClient{response: &apitype.WhoIsResponse{Node: node, UserProfile: profile}}}
		caller, err := resolver.Resolve(t.Context(), "100.64.0.3:1")
		if err != nil {
			t.Fatal(err)
		}
		if caller.Login != "" || len(caller.Tags) != 1 {
			t.Fatalf("unexpected caller %+v", caller)
		}
	})

	t.Run("an unknown address", func(t *testing.T) {
		resolver := Tailscale{client: fakeClient{err: local.ErrPeerNotFound}}
		if _, err := resolver.Resolve(t.Context(), "192.0.2.1:1"); !errors.Is(err, ErrUnknownPeer) {
			t.Fatalf("error = %v, want ErrUnknownPeer", err)
		}
	})
}

func TestTailscaleHasAddress(t *testing.T) {
	own := netip.MustParseAddr("100.64.0.2")
	tailnet := Tailscale{client: fakeClient{status: &ipnstate.Status{TailscaleIPs: []netip.Addr{own}}}}
	for address, want := range map[netip.Addr]bool{own: true, netip.MustParseAddr("100.64.0.3"): false} {
		if has, err := tailnet.HasAddress(t.Context(), address); err != nil || has != want {
			t.Errorf("HasAddress(%s) = %v, %v, want %v", address, has, err, want)
		}
	}
	away := errors.New("not running")
	if _, err := (Tailscale{client: fakeClient{err: away}}).HasAddress(t.Context(), own); !errors.Is(err, away) {
		t.Errorf("error = %v, want %v", err, away)
	}
}

func TestPolicyAllows(t *testing.T) {
	policy := Policy{Logins: []string{"me@example.com"}, Tags: []string{"tag:server"}}
	cases := map[string]struct {
		caller Caller
		want   bool
	}{
		"allowed login":              {Caller{Login: "Me@Example.com"}, true},
		"another login":              {Caller{Login: "you@example.com"}, false},
		"allowed tag":                {Caller{Tags: []string{"tag:server"}}, true},
		"another tag":                {Caller{Tags: []string{"tag:ci"}}, false},
		"a tag never uses its login": {Caller{Login: "me@example.com", Tags: []string{"tag:ci"}}, false},
		"nobody":                     {Caller{}, false},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			if got := policy.Allows(testCase.caller); got != testCase.want {
				t.Fatalf("Allows() = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestAComputerIsConnectedOnlyWhenTailscaleReachesItsServers(t *testing.T) {
	online := func(is bool) *ipnstate.PeerStatus { return &ipnstate.PeerStatus{Online: is} }
	for name, test := range map[string]struct {
		client fakeClient
		want   bool
	}{
		"online":          {fakeClient{status: &ipnstate.Status{BackendState: "Running", Self: online(true)}}, true},
		"without network": {fakeClient{status: &ipnstate.Status{BackendState: "Running", Self: online(false)}}, false},
		"turned off":      {fakeClient{status: &ipnstate.Status{BackendState: "Stopped", Self: online(true)}}, false},
		"not signed in":   {fakeClient{status: &ipnstate.Status{BackendState: "NeedsLogin"}}, false},
		"not running":     {fakeClient{err: errors.New("no such socket")}, false},
	} {
		if err := (Tailscale{client: test.client}).Connected(t.Context()); (err == nil) != test.want {
			t.Errorf("%s: Connected() = %v", name, err)
		}
	}
}

func TestWhyTailscaleIsAwayIsSaidPlainly(t *testing.T) {
	for state, want := range map[string]string{
		"":                 "does not run",
		"NeedsLogin":       "not logged in",
		"NeedsMachineAuth": "has to approve",
		"Stopped":          "turned off",
		"NoState":          "not connected",
	} {
		client := fakeClient{status: &ipnstate.Status{BackendState: state}}
		if state == "" {
			client = fakeClient{err: errors.New("no such socket")}
		}
		_, err := (Tailscale{client: client}).Standing(t.Context())
		if away, isAway := errors.AsType[AwayError](err); !isAway || !strings.Contains(string(away), want) {
			t.Errorf("in the state %q it says %v, want %q", state, err, want)
		}
	}
}
