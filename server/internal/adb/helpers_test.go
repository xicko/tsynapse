package adb

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http/httptest"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const phoneSerial = "100.64.0.7:5555"

var phone = core.Device{
	ID:      "phone",
	Name:    "phone.example.ts.net",
	OS:      "android",
	Address: netip.MustParseAddr("100.64.0.7"),
	Online:  true,
	ADBPort: 5555,
}

type fakeNodes struct {
	mutex   sync.Mutex
	linked  map[string]*fakeNode
	history []string
	events  *events.Stream
}

type fakeNode struct {
	devices []nodelink.ADBDevice
	looks   atomic.Int64
	list    func(context.Context) error
	connect func(ctx context.Context, serial string) (nodelink.ADBDevice, error)
	run     func(ctx context.Context, request nodelink.ADBRun) (nodelink.ADBResult, error)
	pair    func(ctx context.Context, request nodelink.ADBPair) (nodelink.ADBPaired, error)
}

func (f *fakeNodes) link(nodeID string, node *fakeNode) {
	f.mutex.Lock()
	f.linked[nodeID] = node
	f.mutex.Unlock()
	f.events.Publish(events.NodeUpdated, events.NodeData{NodeID: nodeID})
}

func (f *fakeNodes) unlink(nodeID string) {
	f.mutex.Lock()
	delete(f.linked, nodeID)
	f.mutex.Unlock()
	f.events.Publish(events.NodeUpdated, events.NodeData{NodeID: nodeID})
}

func (f *fakeNodes) calls() []string {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return slices.Clone(f.history)
}

func (f *fakeNodes) forget() {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.history = nil
}

func (f *fakeNodes) NodeIDs() []string {
	return f.WithCapability(nodelink.CapabilityADB)
}

func (f *fakeNodes) WithCapability(capability nodelink.Capability) []string {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	var nodeIDs []string
	if capability == nodelink.CapabilityADB {
		for nodeID := range f.linked {
			nodeIDs = append(nodeIDs, nodeID)
		}
	}
	slices.Sort(nodeIDs)
	return nodeIDs
}

func (f *fakeNodes) Open(context.Context, string, string, any) (*nodelink.Stream, error) {
	return nil, errors.New("adb opens no streams")
}

func (f *fakeNodes) Call(ctx context.Context, nodeID, method string, parameters, result any) error {
	f.mutex.Lock()
	node := f.linked[nodeID]
	f.mutex.Unlock()
	if node == nil {
		return nodelink.ErrDisconnected
	}
	answer, err := f.answer(ctx, nodeID, node, method, parameters)
	if err != nil {
		return err
	}
	encoded, err := json.Marshal(answer)
	if err != nil {
		return err
	}
	return json.Unmarshal(encoded, result)
}

func (f *fakeNodes) answer(ctx context.Context, nodeID string, node *fakeNode, method string, parameters any) (any, error) {
	switch request := parameters.(type) {
	case nodelink.ADBConnect:
		f.remember(nodeID + " connect " + request.Serial)
		return node.connect(ctx, request.Serial)
	case nodelink.ADBPair:
		f.remember(nodeID + " pair " + request.Address + " " + request.Code)
		return node.pair(ctx, request)
	case nodelink.ADBRun:
		f.remember(fmt.Sprintf("%s run %s %q", nodeID, request.Serial, request.Arguments))
		return node.run(ctx, request)
	}
	if method != nodelink.MethodADBDevices {
		return nil, fmt.Errorf("unexpected method %s", method)
	}
	if node.list != nil {
		if err := node.list(ctx); err != nil {
			return nil, err
		}
	}
	search, isSearch := parameters.(nodelink.ADBList)
	if !isSearch {
		return nil, fmt.Errorf("%s was asked with %T", method, parameters)
	}
	return nodelink.ADBDevices{Devices: node.answersTo(search)}, nil
}

func (n *fakeNode) answersTo(search nodelink.ADBList) []nodelink.ADBDevice {
	if search.LooksForCables {
		n.looks.Add(1)
	}
	if n.looks.Load() > 0 {
		return n.devices
	}
	return slices.DeleteFunc(slices.Clone(n.devices), func(device nodelink.ADBDevice) bool { return device.Cable != "" })
}

func (f *fakeNodes) remember(call string) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.history = append(f.history, call)
}

func listing(states ...nodelink.ADBDevice) *fakeNode {
	return &fakeNode{
		devices: states,
		connect: func(context.Context, string) (nodelink.ADBDevice, error) {
			return nodelink.ADBDevice{}, nodelink.Errorf(nodelink.CodeUnavailable, "adb could not connect: Connection refused")
		},
		run: func(context.Context, nodelink.ADBRun) (nodelink.ADBResult, error) {
			return nodelink.ADBResult{Output: "ok"}, nil
		},
		pair: func(context.Context, nodelink.ADBPair) (nodelink.ADBPaired, error) {
			return nodelink.ADBPaired{IsPaired: true}, nil
		},
	}
}

func (n *fakeNode) refusesToPair(err error) *fakeNode {
	n.pair = func(context.Context, nodelink.ADBPair) (nodelink.ADBPaired, error) { return nodelink.ADBPaired{}, err }
	return n
}

func inState(state string) nodelink.ADBDevice {
	return nodelink.ADBDevice{Serial: phoneSerial, State: state}
}

func (n *fakeNode) connectsAs(state string) *fakeNode {
	n.connect = func(_ context.Context, serial string) (nodelink.ADBDevice, error) {
		return nodelink.ADBDevice{Serial: serial, State: state, Model: "Sample 7"}, nil
	}
	return n
}

func hang(ctx context.Context) error {
	<-ctx.Done()
	return ctx.Err()
}

type rememberedGrants struct {
	mutex   sync.Mutex
	granted []string
}

func (r *rememberedGrants) list(_ context.Context, deviceID string) ([]string, error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	var nodeIDs []string
	for _, grant := range r.granted {
		if nodeID, matches := strings.CutPrefix(grant, deviceID+" "); matches {
			nodeIDs = append(nodeIDs, nodeID)
		}
	}
	return nodeIDs, nil
}

func (r *rememberedGrants) allow(_ context.Context, deviceID, nodeID string) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.granted = append(r.granted, deviceID+" "+nodeID)
	return nil
}

func (r *rememberedGrants) deny(_ context.Context, deviceID, nodeID string) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.granted = slices.DeleteFunc(r.granted, func(grant string) bool { return grant == deviceID+" "+nodeID })
	return nil
}

func newService(nodes map[string]*fakeNode, devices ...core.Device) (*Service, *coretest.Fixture, *fakeNodes) {
	fixture := coretest.New(nil)
	fixture.Devices.Items = devices
	fake := &fakeNodes{linked: nodes, events: events.NewStream("test", slog.New(slog.DiscardHandler))}
	fixture.Dependencies.Nodes = fake
	fixture.Dependencies.Events = fake.events
	service := New(fixture.Dependencies)
	service.permissions = newPermissions(&rememberedGrants{})
	return service, fixture, fake
}

func serve(t *testing.T, nodes map[string]*fakeNode, devices ...core.Device) (humatest.TestAPI, *coretest.Fixture, *fakeNodes) {
	t.Helper()
	service, fixture, fake := newService(nodes, devices...)
	return coretest.Serve(t, service, coretest.Caller), fixture, fake
}

func wantProblem(t *testing.T, response *httptest.ResponseRecorder, kind string) {
	t.Helper()
	if problem := coretest.Decode[huma.ErrorModel](t, response.Body.Bytes()); problem.Type != "urn:tsynapse:"+kind {
		t.Fatalf("problem = %+v, want the type %s", problem, kind)
	}
}

func wantAudit(t *testing.T, fixture *coretest.Fixture, action string, outcome core.Outcome) {
	t.Helper()
	want := []coretest.AuditEntry{{Action: action, Target: phone.ID, Outcome: outcome}}
	if got := fixture.Audit.Entries(); !slices.Equal(got, want) {
		t.Fatalf("audit = %+v, want %+v", got, want)
	}
}
