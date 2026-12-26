package adb

import (
	"context"
	"fmt"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	dialogCode = "012345"
	dialogCall = " pair 100.64.0.7:37123 " + dialogCode
)

func dialogFor(nodeID string) map[string]any {
	return map[string]any{"nodeId": nodeID, "port": 37123, "code": dialogCode}
}

func pairable(t *testing.T, api humatest.TestAPI) []string {
	t.Helper()
	response := api.Get("/devices/phone/adb/pair")
	coretest.WantStatus(t, response.Code, http.StatusOK)
	var names []string
	for _, computer := range coretest.Decode[ADBPairingComputerList](t, response.Body.Bytes()).Items {
		names = append(names, computer.NodeID+" "+computer.DisplayName)
	}
	return names
}

func TestTheComputersThatThePhoneDoesNotKnowAreNamedFirst(t *testing.T) {
	t.Parallel()
	desk := core.Device{ID: hubNode, Name: "desk.example.ts.net", OS: "linux"}
	service, fixture, nodes := newService(map[string]*fakeNode{hubNode: listing(), nearNode: listing(), farNode: listing()}, phone, desk)
	fixture.Places.Hub = hubNode
	fixture.Places.Near = map[string][]string{phone.ID: {nearNode}}
	api := coretest.Serve(t, service, coretest.Caller)
	hub, near, far := hubNode+" desk", nearNode+" "+nearNode, farNode+" "+farNode
	if got := pairable(t, api); !slices.Equal(got, []string{hub, near, far}) {
		t.Fatalf("named %q", got)
	}
	if calls := nodes.calls(); len(calls) != 0 {
		t.Fatalf("a look at the computers called %q", calls)
	}
	coretest.WantStatus(t, api.Post("/devices/phone/adb/pair", dialogFor(hubNode)).Code, http.StatusOK)
	if got := pairable(t, api); !slices.Equal(got, []string{near, far, hub}) {
		t.Fatalf("after one was paired, named %q", got)
	}
	nobody, _, _ := serve(t, map[string]*fakeNode{}, phone, desk)
	wantProblem(t, nobody.Get("/devices/phone/adb/pair"), noComputer)
	coretest.WantStatus(t, nobody.Get("/devices/"+hubNode+"/adb/pair").Code, http.StatusConflict)
}

func TestOnlyTheNamedComputerIsPaired(t *testing.T) {
	t.Parallel()
	failing := func(code nodelink.Code) *fakeNode { return listing().refusesToPair(nodelink.Errorf(code, "adb.pair")) }
	tooOld := listing()
	tooOld.pair = func(context.Context, nodelink.ADBPair) (nodelink.ADBPaired, error) {
		return nodelink.ADBPaired{IsTooOld: true}, nil
	}
	for name, test := range map[string]struct {
		named  *fakeNode
		status int
		says   string
	}{
		"it works":              {listing(), http.StatusOK, `"nodeId":"named"`},
		"the code is wrong":     {listing().refusesToPair(nil), http.StatusConflict, wrongCode},
		"the dialog is closed":  {failing(nodelink.CodeUnavailable), http.StatusConflict, notPairing},
		"its tsyn is too old":   {failing(nodelink.CodeUnknownMethod), http.StatusConflict, olderNode},
		"its adb is too old":    {tooOld, http.StatusConflict, "The adb on named is too old to pair"},
		"it leaves in between":  {listing().refusesToPair(nodelink.ErrDisconnected), http.StatusConflict, leftDetail},
		"it is not there":       {nil, http.StatusConflict, leftDetail},
		"it breaks for another": {failing(nodelink.CodeInternal), http.StatusBadGateway, "adb.pair"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			linked, want := map[string]*fakeNode{"better": listing()}, []string(nil)
			if test.named != nil {
				linked["named"], want = test.named, []string{"named" + dialogCall}
			}
			service, fixture, nodes := newService(linked, phone)
			fixture.Places.Hub = "better"
			response := coretest.Serve(t, service, coretest.Caller).Post("/devices/phone/adb/pair", dialogFor("named"))
			if response.Code != test.status || !strings.Contains(response.Body.String(), test.says) || strings.Contains(response.Body.String(), dialogCode) {
				t.Fatalf("answered %d: %s", response.Code, response.Body)
			}
			if test.status != http.StatusOK {
				wantAudit(t, fixture, "adb.pair", core.Failed)
			}
			if calls := nodes.calls(); !slices.Equal(calls, want) {
				t.Fatalf("calls = %q, want %q", calls, want)
			}
		})
	}
}

func TestAPhoneThatIsSilentOverTailscaleIsPairedInItsOwnNetwork(t *testing.T) {
	t.Parallel()
	const overTailnet, inTheHome = "100.64.0.7:37123", "192.168.7.20:37123"
	atHome := phone
	atHome.PlaceAddress = netip.MustParseAddr("192.168.7.20")
	only := func(answers string, answer nodelink.ADBPaired) *fakeNode {
		node := listing()
		node.pair = func(_ context.Context, request nodelink.ADBPair) (nodelink.ADBPaired, error) {
			if request.Address != answers {
				return nodelink.ADBPaired{}, nodelink.Errorf(nodelink.CodeUnavailable, "nobody answers on the pairing port")
			}
			return answer, nil
		}
		return node
	}
	paired := nodelink.ADBPaired{IsPaired: true}
	bothWays := []string{nearNode + " pair " + overTailnet, nearNode + " pair " + inTheHome}
	for name, test := range map[string]struct {
		device core.Device
		named  string
		near   *fakeNode
		status int
		says   string
		calls  []string
	}{
		"the named computer is there": {atHome, nearNode, only(inTheHome, paired), http.StatusOK, `"inItsNetwork":true`, bothWays},
		"the code is wrong there":     {atHome, nearNode, only(inTheHome, nodelink.ADBPaired{}), http.StatusConflict, wrongCode, bothWays},
		"it is silent there, too":     {atHome, nearNode, only("", paired), http.StatusConflict, nowhereDetail + dialogDetail, bothWays},
		"another computer is there": {atHome, hubNode, only(inTheHome, paired), http.StatusConflict, dialogDetail + fmt.Sprintf(besideDetail, nearNode),
			[]string{hubNode + " pair " + overTailnet}},
		"the hub does not know its address there": {phone, nearNode, only(inTheHome, paired), http.StatusConflict, overTailscaleDetail + dialogDetail + `"`,
			[]string{nearNode + " pair " + overTailnet}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			service, fixture, nodes := newService(map[string]*fakeNode{hubNode: only("", paired), nearNode: test.near, farNode: only(inTheHome, paired)}, test.device)
			fixture.Places.Hub = hubNode
			fixture.Places.Near = map[string][]string{phone.ID: {nearNode}}
			response := coretest.Serve(t, service, coretest.Caller).Post("/devices/phone/adb/pair", dialogFor(test.named))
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
		"letters": map[string]any{"nodeId": "desk", "port": 37123, "code": "98765a"}, "too long": map[string]any{"nodeId": "desk", "port": 37123, "code": "9876543"},
		"no port": map[string]any{"nodeId": "desk", "code": "987654"}, "no computer": map[string]any{"port": 37123, "code": "987654"}, "a port that is none": map[string]any{"nodeId": "desk", "port": 70000, "code": "987654"},
		"a number": map[string]any{"nodeId": "desk", "port": 37123, "code": 987654}, "something else": map[string]any{"nodeId": "desk", "port": 37123, "code": "987654", "more": true},
	} {
		response := api.Post("/devices/phone/adb/pair", body)
		if response.Code != http.StatusUnprocessableEntity || strings.Contains(response.Body.String(), "98765") {
			t.Errorf("%s: %d %s", name, response.Code, response.Body)
		}
	}
	coretest.WantStatus(t, api.Post("/devices/computer/adb/pair", dialogFor("desk")).Code, http.StatusConflict)
	response := api.Post("/devices/debugging/adb/pair", map[string]any{"nodeId": "desk", "port": 40123, "code": dialogCode})
	coretest.WantStatus(t, response.Code, http.StatusConflict)
	wantProblem(t, response, otherPort)
	coretest.WantStatus(t, api.Post("/devices/nobody/adb/pair", dialogFor("desk")).Code, http.StatusNotFound)
	if calls := nodes.calls(); len(calls) != 0 {
		t.Fatalf("calls = %q", calls)
	}
}

func TestAComputerThatThePhoneForgotIsNamedFirstAgain(t *testing.T) {
	t.Parallel()
	pairing := phone
	pairing.ADBPort, pairing.ADBPairs = 40123, true
	node := listing()
	service, _, _ := newService(map[string]*fakeNode{"desk": node, "other": listing()}, pairing)
	service.learn(t.Context(), phone.ID, "desk", stateReady)
	node.connect = func(context.Context, string) (nodelink.ADBDevice, error) {
		return nodelink.ADBDevice{}, nodelink.Errorf(nodelink.CodeUnavailable, "adb could not connect: %s", noHandshake)
	}
	api := coretest.Serve(t, service, coretest.Caller)
	if got := pairable(t, api); !slices.Equal(got, []string{"other other", "desk desk"}) {
		t.Fatalf("while the phone knows it, named %q", got)
	}
	wantProblem(t, api.Post("/devices/phone/adb/connect"), unpaired)
	if got := pairable(t, api); !slices.Equal(got, []string{"desk desk", "other other"}) {
		t.Fatalf("after the phone forgot it, named %q", got)
	}
}
