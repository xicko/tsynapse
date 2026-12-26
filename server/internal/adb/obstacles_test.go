package adb

import (
	"context"
	"net/http"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func failingToConnect(words string) *fakeNode {
	node := listing()
	node.connect = func(context.Context, string) (nodelink.ADBDevice, error) {
		return nodelink.ADBDevice{}, nodelink.Errorf(nodelink.CodeUnavailable, "%s", words)
	}
	return node
}

func TestAPhoneThatCannotBeReachedSaysWhy(t *testing.T) {
	t.Parallel()
	online, away, wireless, typedPort := phone, phone, phone, phone
	away.Online = false
	wireless.ADBPort, wireless.ADBPairs = 41237, true
	typedPort.ADBPort = 41237
	const connecting = "adb could not connect: "
	for name, test := range map[string]struct {
		device core.Device
		words  []string
		status int
		kind   string
	}{
		"closed":                                {online, []string{connecting + "Connection refused"}, http.StatusServiceUnavailable, refused},
		"closed, seen from Windows":             {online, []string{connecting + "No connection could be made because the target machine actively refused it. (10061)"}, http.StatusServiceUnavailable, refused},
		"closed, though marked as offline":      {away, []string{connecting + "Connection refused"}, http.StatusServiceUnavailable, refused},
		"silent":                                {online, []string{connecting + "Operation timed out"}, http.StatusServiceUnavailable, silent},
		"silent, seen from Linux":               {online, []string{connecting + "No route to host"}, http.StatusServiceUnavailable, silent},
		"silent, seen from Windows":             {online, []string{connecting + "A connection attempt failed because the connected party did not properly respond after a period of time. (10060)"}, http.StatusServiceUnavailable, silent},
		"silent until adb is stopped":           {online, []string{"adb did not finish within 20s"}, http.StatusServiceUnavailable, silent},
		"offline":                               {away, []string{connecting + "Operation timed out"}, http.StatusServiceUnavailable, offline},
		"wireless debugging without a pair":     {wireless, []string{connecting + noHandshake}, http.StatusConflict, unpaired},
		"a typed port that needs a pair":        {typedPort, []string{connecting + noHandshake}, http.StatusConflict, unpaired},
		"a computer with an old adb":            {online, []string{nodelink.ErrADBTooOld.Message}, http.StatusConflict, olderADB},
		"another one says more than an old adb": {online, []string{connecting + "Operation timed out", nodelink.ErrADBTooOld.Message}, http.StatusServiceUnavailable, silent},
		"one computer is told more than others": {online, []string{connecting + "Connection refused", connecting + "Operation timed out"}, http.StatusServiceUnavailable, refused},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			nodes := map[string]*fakeNode{}
			for index, words := range test.words {
				nodes[string(rune('a'+index))] = failingToConnect(words)
			}
			api, _, _ := serve(t, nodes, test.device)
			response := api.Post("/devices/phone/adb/connect")
			coretest.WantStatus(t, response.Code, test.status)
			wantProblem(t, response, test.kind)
			response = api.Post("/devices/phone/adb/commands", map[string]any{"arguments": []string{"get-state"}})
			coretest.WantStatus(t, response.Code, test.status)
			wantProblem(t, response, test.kind)
		})
	}
}

func TestProblemsThatNeedNoPhone(t *testing.T) {
	t.Parallel()
	withoutPort := phone
	withoutPort.ADBPort = 0
	for name, test := range map[string]struct {
		device core.Device
		nodes  map[string]*fakeNode
		status int
		kind   string
	}{
		"no port":     {withoutPort, map[string]*fakeNode{"a": listing()}, http.StatusConflict, noPort},
		"no computer": {phone, nil, http.StatusServiceUnavailable, noComputer},
		"not allowed": {phone, map[string]*fakeNode{"a": listing(inState("unauthorized"))}, http.StatusConflict, notAllowed},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api, _, _ := serve(t, test.nodes, test.device)
			response := api.Post("/devices/phone/adb/commands", map[string]any{"arguments": []string{"get-state"}})
			coretest.WantStatus(t, response.Code, test.status)
			wantProblem(t, response, test.kind)
		})
	}
}

func TestAnOfflinePhoneIsAnsweredWithinTenSeconds(t *testing.T) {
	t.Parallel()
	away := phone
	away.Online = false
	for name, node := range map[string]*fakeNode{
		"not connected":   listing(),
		"still connected": listing(inState(stateReady)),
	} {
		node.connect = func(ctx context.Context, _ string) (nodelink.ADBDevice, error) {
			return nodelink.ADBDevice{}, hang(ctx)
		}
		node.run = func(ctx context.Context, _ nodelink.ADBRun) (nodelink.ADBResult, error) {
			return nodelink.ADBResult{}, hang(ctx)
		}
		for path, body := range map[string]map[string]any{
			"connect":  {},
			"commands": {"arguments": []string{"logcat"}},
			"unlock":   {"pin": "2580"},
		} {
			t.Run(name+" "+path, func(t *testing.T) {
				t.Parallel()
				synctest.Test(t, func(t *testing.T) {
					stuck := listing()
					stuck.list = hang
					api, _, _ := serve(t, map[string]*fakeNode{"a": node, "b": stuck}, away)
					started := time.Now()
					response := api.Post("/devices/phone/adb/"+path, body)
					coretest.WantStatus(t, response.Code, http.StatusServiceUnavailable)
					wantProblem(t, response, offline)
					if elapsed := time.Since(started); elapsed > 10*time.Second {
						t.Errorf("the answer took %s", elapsed)
					}
				})
			})
		}
	}
}

func TestAPhoneThatIsBackBeforeTheHubKnowsItWorks(t *testing.T) {
	t.Parallel()
	away := phone
	away.Online = false
	api, _, nodes := serve(t, map[string]*fakeNode{"a": listing(inState(stateReady))}, away)
	response := api.Post("/devices/phone/adb/commands", map[string]any{"arguments": []string{"get-state"}})
	coretest.WantStatus(t, response.Code, http.StatusOK)
	want := []string{`a run ` + phoneSerial + ` ["shell" "true"]`, `a run ` + phoneSerial + ` ["get-state"]`}
	if calls := nodes.calls(); !slices.Equal(calls, want) {
		t.Fatalf("calls = %q, want %q", calls, want)
	}
}
