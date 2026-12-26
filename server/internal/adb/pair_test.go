package adb

import (
	"context"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	dialogCode = "012345"
	dialogCall = " pair 100.64.0.7:37123 " + dialogCode
)

var dialog = map[string]any{"port": 37123, "code": dialogCode}

func TestTheBestComputerThatThePhoneDoesNotKnowIsPaired(t *testing.T) {
	t.Parallel()
	service, fixture, nodes := newService(map[string]*fakeNode{hubNode: listing(), nearNode: listing(), farNode: listing()}, phone)
	fixture.Places.Hub = hubNode
	fixture.Places.Near = map[string][]string{phone.ID: {nearNode}}
	api := coretest.Serve(t, service, coretest.Caller)
	for _, want := range []string{hubNode, nearNode, farNode, hubNode} {
		nodes.forget()
		response := api.Post("/devices/phone/adb/pair", dialog)
		coretest.WantStatus(t, response.Code, http.StatusOK)
		if got := coretest.Decode[ADBPairing](t, response.Body.Bytes()).NodeID; got != want {
			t.Fatalf("%s was paired, want %s", got, want)
		}
		if calls := nodes.calls(); !slices.Equal(calls, []string{want + dialogCall}) {
			t.Fatalf("calls = %q", calls)
		}
	}
}

func TestWhyAPhoneWasNotPaired(t *testing.T) {
	t.Parallel()
	unavailable := nodelink.Errorf(nodelink.CodeUnavailable, "nobody answers on the pairing port")
	older := nodelink.Errorf(nodelink.CodeUnknownMethod, "adb.pair")
	for name, test := range map[string]struct {
		nodes  map[string]*fakeNode
		status int
		kind   string
		calls  int
	}{
		"a wrong code is not tried on a second computer": {map[string]*fakeNode{"a": listing().refusesToPair(nil), "b": listing()}, http.StatusConflict, wrongCode, 1},
		"the dialog is closed":                           {map[string]*fakeNode{"a": listing().refusesToPair(unavailable), "b": listing()}, http.StatusConflict, notPairing, 1},
		"every computer is too old":                      {map[string]*fakeNode{"a": listing().refusesToPair(older)}, http.StatusConflict, olderNode, 1},
		"there is no computer":                           {map[string]*fakeNode{}, http.StatusServiceUnavailable, noComputer, 0},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api, fixture, nodes := serve(t, test.nodes, phone)
			response := api.Post("/devices/phone/adb/pair", dialog)
			coretest.WantStatus(t, response.Code, test.status)
			wantProblem(t, response, test.kind)
			wantAudit(t, fixture, "adb.pair", core.Failed)
			if calls := nodes.calls(); len(calls) != test.calls {
				t.Fatalf("calls = %q, want %d", calls, test.calls)
			}
			if strings.Contains(response.Body.String(), dialogCode) {
				t.Fatalf("the answer names the code: %s", response.Body)
			}
		})
	}
	api, _, nodes := serve(t, map[string]*fakeNode{"a": listing().refusesToPair(older), "b": listing()}, phone)
	coretest.WantStatus(t, api.Post("/devices/phone/adb/pair", dialog).Code, http.StatusOK)
	if calls := nodes.calls(); !slices.Equal(calls, []string{"a" + dialogCall, "b" + dialogCall}) {
		t.Fatalf("beside an older computer the calls are %q", calls)
	}
}

func TestAPhoneThatIsSilentOverTailscaleIsPairedInItsOwnNetwork(t *testing.T) {
	t.Parallel()
	silent := nodelink.Errorf(nodelink.CodeUnavailable, "nobody answers on the pairing port")
	atHome := phone
	atHome.PlaceAddress = netip.MustParseAddr("192.168.7.20")
	only := func(answers string, answer nodelink.ADBPaired) *fakeNode {
		node := listing()
		node.pair = func(_ context.Context, request nodelink.ADBPair) (nodelink.ADBPaired, error) {
			if request.Address != answers {
				return nodelink.ADBPaired{}, silent
			}
			return answer, nil
		}
		return node
	}
	const overTailnet, inTheHome = "100.64.0.7:37123", "192.168.7.20:37123"
	for name, test := range map[string]struct {
		device core.Device
		near   *fakeNode
		status int
		says   string
		calls  []string
	}{
		"a computer there pairs it": {atHome, only(inTheHome, nodelink.ADBPaired{IsPaired: true}), http.StatusOK, `"inItsNetwork":true`,
			[]string{hubNode + " pair " + overTailnet, nearNode + " pair " + inTheHome}},
		"the code is wrong there": {atHome, only(inTheHome, nodelink.ADBPaired{}), http.StatusConflict, wrongCode,
			[]string{hubNode + " pair " + overTailnet, nearNode + " pair " + inTheHome}},
		"it is silent there, too": {atHome, only("", nodelink.ADBPaired{}), http.StatusConflict, "neither over Tailscale nor in its own network",
			[]string{hubNode + " pair " + overTailnet, nearNode + " pair " + inTheHome}},
		"the hub does not know its address there": {phone, only(inTheHome, nodelink.ADBPaired{IsPaired: true}), http.StatusConflict, "none of your computers is in the same network",
			[]string{hubNode + " pair " + overTailnet}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			service, fixture, nodes := newService(map[string]*fakeNode{hubNode: only("", nodelink.ADBPaired{}), nearNode: test.near, farNode: only(inTheHome, nodelink.ADBPaired{IsPaired: true})}, test.device)
			fixture.Places.Hub = hubNode
			fixture.Places.Near = map[string][]string{phone.ID: {nearNode}}
			response := coretest.Serve(t, service, coretest.Caller).Post("/devices/phone/adb/pair", dialog)
			if response.Code != test.status || !strings.Contains(response.Body.String(), test.says) {
				t.Fatalf("answered %d: %s", response.Code, response.Body)
			}
			var want []string
			for _, call := range test.calls {
				want = append(want, call+" "+dialogCode)
			}
			if calls := nodes.calls(); !slices.Equal(calls, want) {
				t.Fatalf("calls = %q, want %q", calls, want)
			}
		})
	}
}

func TestARefusedPairingNeverRepeatsWhatWasTyped(t *testing.T) {
	t.Parallel()
	computer := phone
	computer.ID, computer.OS = "computer", "linux"
	debugging := phone
	debugging.ID, debugging.ADBPort = "debugging", 40123
	api, _, nodes := serve(t, map[string]*fakeNode{"desk": listing()}, phone, computer, debugging)
	for name, body := range map[string]any{
		"letters": map[string]any{"port": 37123, "code": "98765a"}, "too long": map[string]any{"port": 37123, "code": "9876543"},
		"no port": map[string]any{"code": "987654"}, "a port that is none": map[string]any{"port": 70000, "code": "987654"},
		"a number": map[string]any{"port": 37123, "code": 987654}, "something else": map[string]any{"port": 37123, "code": "987654", "more": true},
	} {
		response := api.Post("/devices/phone/adb/pair", body)
		if response.Code != http.StatusUnprocessableEntity || strings.Contains(response.Body.String(), "98765") {
			t.Errorf("%s: %d %s", name, response.Code, response.Body)
		}
	}
	coretest.WantStatus(t, api.Post("/devices/computer/adb/pair", dialog).Code, http.StatusConflict)
	response := api.Post("/devices/debugging/adb/pair", map[string]any{"port": 40123, "code": dialogCode})
	coretest.WantStatus(t, response.Code, http.StatusConflict)
	wantProblem(t, response, otherPort)
	coretest.WantStatus(t, api.Post("/devices/nobody/adb/pair", dialog).Code, http.StatusNotFound)
	if calls := nodes.calls(); len(calls) != 0 {
		t.Fatalf("calls = %q", calls)
	}
}

func TestAPhoneThatForgotAComputerIsPairedWithItAgain(t *testing.T) {
	t.Parallel()
	pairing := phone
	pairing.ADBPort, pairing.ADBPairs = 40123, true
	node := listing()
	service, _, nodes := newService(map[string]*fakeNode{"desk": node, "other": listing()}, pairing)
	service.learn(t.Context(), phone.ID, "desk", stateReady)
	node.connect = func(context.Context, string) (nodelink.ADBDevice, error) {
		return nodelink.ADBDevice{}, nodelink.Errorf(nodelink.CodeUnavailable, "adb could not connect: %s", noHandshake)
	}
	api := coretest.Serve(t, service, coretest.Caller)
	wantProblem(t, api.Post("/devices/phone/adb/connect"), unpaired)
	nodes.forget()
	coretest.WantStatus(t, api.Post("/devices/phone/adb/pair", dialog).Code, http.StatusOK)
	if calls := nodes.calls(); !slices.Equal(calls, []string{"desk" + dialogCall}) {
		t.Fatalf("calls = %q", calls)
	}
}
