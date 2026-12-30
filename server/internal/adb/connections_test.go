package adb

import (
	"context"
	"net/http"
	"net/netip"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestListMatchesSerialsByAddressAndPort(t *testing.T) {
	t.Parallel()
	tablet := core.Device{ID: "tablet", OS: "android", Address: netip.MustParseAddr("fd7a:115c:a1e0::7"), ADBPort: 37215}
	watch := core.Device{ID: "watch", OS: "android", Address: netip.MustParseAddr("100.64.0.8")}
	api, _, _ := serve(t, map[string]*fakeNode{
		"server": listing(
			nodelink.ADBDevice{Serial: "100.64.0.8:5555", State: "device"},
			nodelink.ADBDevice{Serial: phoneSerial, State: "device", Model: "Sample 7"},
			nodelink.ADBDevice{Serial: "[fd7a:115c:a1e0::7]:37215", State: "offline"},
		),
		"laptop": listing(
			nodelink.ADBDevice{Serial: "0123456789ABCDEF", State: "no permissions"},
			nodelink.ADBDevice{Serial: "100.64.0.7:5556", State: "device"},
			nodelink.ADBDevice{Serial: phoneSerial, State: "unauthorized", Fingerprint: "BB:74:7B"},
		),
	}, phone, tablet, watch)

	response := api.Get("/adb/connections")
	coretest.WantStatus(t, response.Code, http.StatusOK)
	want := []ADBConnection{
		{NodeID: "laptop", Serial: "0123456789ABCDEF", State: "other"},
		{NodeID: "laptop", Serial: phoneSerial, State: "unauthorized", DeviceID: "phone", Fingerprint: "BB:74:7B"},
		{NodeID: "laptop", Serial: "100.64.0.7:5556", State: "device"},
		{NodeID: "server", Serial: phoneSerial, State: "device", Model: "Sample 7", DeviceID: "phone"},
		{NodeID: "server", Serial: "100.64.0.8:5555", State: "device"},
		{NodeID: "server", Serial: "[fd7a:115c:a1e0::7]:37215", State: "offline", DeviceID: "tablet"},
	}
	if got := coretest.Decode[ADBConnectionList](t, response.Body.Bytes()).Items; !reflect.DeepEqual(got, want) {
		t.Fatalf("connections = %+v, want %+v", got, want)
	}
}

func TestListWithoutNodesIsEmpty(t *testing.T) {
	t.Parallel()
	api, _, _ := serve(t, nil, phone)
	response := api.Get("/adb/connections")
	coretest.WantStatus(t, response.Code, http.StatusOK)
	if got := coretest.Decode[ADBConnectionList](t, response.Body.Bytes()); got.Items == nil || len(got.Items) != 0 {
		t.Fatalf("connections = %+v", got)
	}
}

func TestListSurvivesOneFailingNodeButNotAll(t *testing.T) {
	t.Parallel()
	broken := listing()
	broken.list = func(context.Context) error { return nodelink.ErrDisconnected }
	api, _, nodes := serve(t, map[string]*fakeNode{"broken": broken, "server": listing(inState("device"))}, phone)

	response := api.Get("/adb/connections")
	coretest.WantStatus(t, response.Code, http.StatusOK)
	if got := coretest.Decode[ADBConnectionList](t, response.Body.Bytes()); len(got.Items) != 1 {
		t.Fatalf("connections = %+v", got)
	}
	nodes.unlink("server")
	coretest.WantStatus(t, api.Get("/adb/connections").Code, http.StatusServiceUnavailable)
}

func TestConnect(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		nodes  map[string]*fakeNode
		status int
		want   ADBConnection
		calls  []string
	}{
		"uses the connection that works": {
			nodes:  map[string]*fakeNode{"a": listing(), "b": listing(inState("device"))},
			status: http.StatusOK,
			want:   ADBConnection{DeviceID: "phone", NodeID: "b", Serial: phoneSerial, State: "device"},
		},
		"tries the next node": {
			nodes:  map[string]*fakeNode{"a": listing(), "b": listing().connectsAs("device")},
			status: http.StatusOK,
			want:   ADBConnection{DeviceID: "phone", NodeID: "b", Serial: phoneSerial, State: "device", Model: "Sample 7"},
			calls:  []string{"a connect " + phoneSerial, "b connect " + phoneSerial},
		},
		"stops at the first that works": {
			nodes:  map[string]*fakeNode{"a": listing().connectsAs("device"), "b": listing().connectsAs("device")},
			status: http.StatusOK,
			want:   ADBConnection{DeviceID: "phone", NodeID: "a", Serial: phoneSerial, State: "device", Model: "Sample 7"},
			calls:  []string{"a connect " + phoneSerial},
		},
		"reports that the phone must allow it": {
			nodes:  map[string]*fakeNode{"a": listing(inState("unauthorized")).connectsAs("unauthorized"), "b": listing()},
			status: http.StatusOK,
			want:   ADBConnection{DeviceID: "phone", NodeID: "a", Serial: phoneSerial, State: "unauthorized", Model: "Sample 7"},
			calls:  []string{"b connect " + phoneSerial, "a connect " + phoneSerial},
		},
		"asks for one computer only": {
			nodes:  map[string]*fakeNode{"a": listing().connectsAs("unauthorized"), "b": listing().connectsAs("unauthorized")},
			status: http.StatusOK,
			want:   ADBConnection{DeviceID: "phone", NodeID: "a", Serial: phoneSerial, State: "unauthorized", Model: "Sample 7"},
			calls:  []string{"a connect " + phoneSerial},
		},
		"asks for the next one when pressed again": {
			nodes:  map[string]*fakeNode{"a": listing(inState("unauthorized")), "b": listing().connectsAs("unauthorized")},
			status: http.StatusOK,
			want:   ADBConnection{DeviceID: "phone", NodeID: "b", Serial: phoneSerial, State: "unauthorized", Model: "Sample 7"},
			calls:  []string{"b connect " + phoneSerial},
		},
		"fails when no node can": {
			nodes:  map[string]*fakeNode{"a": listing()},
			status: http.StatusServiceUnavailable,
			calls:  []string{"a connect " + phoneSerial},
		},
		"fails without a node": {status: http.StatusServiceUnavailable},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api, fixture, nodes := serve(t, test.nodes, phone)
			response := api.Post("/devices/phone/adb/connect")
			coretest.WantStatus(t, response.Code, test.status)
			outcome := core.Failed
			if test.status == http.StatusOK {
				outcome = core.Succeeded
				if got := coretest.Decode[ADBConnection](t, response.Body.Bytes()); got != test.want {
					t.Errorf("connection = %+v, want %+v", got, test.want)
				}
			}
			if got := nodes.calls(); !slices.Equal(got, test.calls) {
				t.Errorf("calls = %q, want %q", got, test.calls)
			}
			wantAudit(t, fixture, "adb.connect", outcome)
		})
	}
}

func TestDevicesThatCannotBeReached(t *testing.T) {
	t.Parallel()
	noPort := phone
	noPort.ID, noPort.ADBPort = "no-port", 0
	noAddress := phone
	noAddress.ID, noAddress.Address = "no-address", netip.Addr{}
	api, fixture, nodes := serve(t, map[string]*fakeNode{"a": listing(inState("device"))}, noPort, noAddress)
	for deviceID, status := range map[string]int{
		"unknown":    http.StatusNotFound,
		"no-port":    http.StatusConflict,
		"no-address": http.StatusConflict,
	} {
		path := "/devices/" + deviceID + "/adb"
		coretest.WantStatus(t, api.Post(path+"/connect").Code, status)
		coretest.WantStatus(t, api.Post(path+"/commands", map[string]any{"arguments": []string{"shell"}}).Code, status)
		coretest.WantStatus(t, api.Post(path+"/unlock", map[string]any{"pin": "4821"}).Code, status)
		coretest.WantStatus(t, api.Post(path+"/input", map[string]any{"kind": "tap", "x": 1, "y": 2}).Code, status)
	}
	if calls, entries := nodes.calls(), fixture.Audit.Entries(); len(calls) != 0 || len(entries) != 0 {
		t.Fatalf("calls = %q, audit = %+v, want none", calls, entries)
	}
}

func TestReadyPicksANode(t *testing.T) {
	t.Parallel()
	stuck := listing()
	stuck.list = hang
	for name, test := range map[string]struct {
		nodes  map[string]*fakeNode
		status int
		nodeID string
	}{
		"connected":                      {map[string]*fakeNode{"a": listing(), "b": listing(inState("device"))}, http.StatusOK, "b"},
		"connected while one node hangs": {map[string]*fakeNode{"a": stuck, "b": listing(inState("device"))}, http.StatusOK, "b"},
		"connects when missing":          {map[string]*fakeNode{"a": listing().connectsAs("device")}, http.StatusOK, "a"},
		"connects again when offline":    {map[string]*fakeNode{"a": listing(inState("offline")).connectsAs("device")}, http.StatusOK, "a"},
		"a command asks for no second":   {map[string]*fakeNode{"a": listing(inState("unauthorized")), "b": listing().connectsAs("device")}, http.StatusConflict, ""},
		"not allowed":                    {map[string]*fakeNode{"a": listing(inState("unauthorized"))}, http.StatusConflict, ""},
		"not allowed after connecting":   {map[string]*fakeNode{"a": listing().connectsAs("unauthorized")}, http.StatusConflict, ""},
		"still offline after connecting": {map[string]*fakeNode{"a": listing().connectsAs("offline")}, http.StatusServiceUnavailable, ""},
		"unreachable":                    {map[string]*fakeNode{"a": listing()}, http.StatusServiceUnavailable, ""},
		"no node":                        {nil, http.StatusServiceUnavailable, ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api, _, nodes := serve(t, test.nodes, phone)
			started := time.Now()
			response := api.Post("/devices/phone/adb/commands", map[string]any{"arguments": []string{"get-state"}})
			coretest.WantStatus(t, response.Code, test.status)
			if elapsed := time.Since(started); elapsed >= listTimeout {
				t.Errorf("the answer took %s", elapsed)
			}
			if test.status == http.StatusOK {
				if got := coretest.Decode[ADBResult](t, response.Body.Bytes()); got.NodeID != test.nodeID {
					t.Errorf("node = %q, want %q", got.NodeID, test.nodeID)
				}
			}
			if (name == "not allowed" || name == "a command asks for no second") && len(nodes.calls()) != 0 {
				t.Errorf("calls = %q, a command must not ask the phone again", nodes.calls())
			}
		})
	}
}

func TestAComputerThatThePhoneAllowsIsPreferred(t *testing.T) {
	t.Parallel()
	command := &RunADBInput{PathInput: PathInput{DeviceID: phone.ID}}
	command.Body.Arguments = []string{"get-state"}
	service, _, nodes := newService(map[string]*fakeNode{
		"a": listing().connectsAs("unauthorized"),
		"b": listing().connectsAs("device"),
	}, phone, core.Device{ID: "a", Name: "desk.example.ts.net"})

	_, err := service.run(t.Context(), command)
	if err == nil || !strings.Contains(err.Error(), "has not allowed desk yet") {
		t.Fatalf("err = %v, want the name of the computer to allow", err)
	}
	service.learn(t.Context(), phone.ID, "b", stateReady)
	nodes.forget()
	result, err := service.run(t.Context(), command)
	if err != nil || result.Body.NodeID != "b" || nodes.calls()[0] != "b connect "+phoneSerial {
		t.Fatalf("result = %+v, %v, calls = %q", result, err, nodes.calls())
	}
	service.learn(t.Context(), phone.ID, "b", stateUnauthorized)
	if allowed, _ := service.orderFor(t.Context(), phone.ID).allowedFirst([]string{"a", "b"}); len(allowed) != 0 {
		t.Fatalf("allowed = %q after the phone forgot the computer", allowed)
	}
}

func TestConnectingToOneDeviceIsNotRepeatedAtTheSameTime(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		var mutex sync.Mutex
		active, most := 0, 0
		node := listing()
		node.connect = func(_ context.Context, serial string) (nodelink.ADBDevice, error) {
			mutex.Lock()
			active++
			most = max(most, active)
			mutex.Unlock()
			<-time.After(time.Second)
			mutex.Lock()
			active--
			mutex.Unlock()
			return nodelink.ADBDevice{Serial: serial, State: "device"}, nil
		}
		service, _, nodes := newService(map[string]*fakeNode{"a": node}, phone)
		var group sync.WaitGroup
		for range 5 {
			group.Go(func() {
				if _, err := service.connectOn(t.Context(), "a", phoneSerial); err != nil {
					t.Error(err)
				}
			})
		}
		group.Wait()
		if most != 1 || len(nodes.calls()) != 5 {
			t.Fatalf("%d at the same time in %d calls", most, len(nodes.calls()))
		}
	})
}
