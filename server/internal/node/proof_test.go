package node

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/hubproof"
	"github.com/xicko/tsynapse/server/internal/node/succession"
	"github.com/xicko/tsynapse/server/internal/until"
)

const (
	hubAddress = "http://100.64.0.9:7420"
	oldServer  = "nOLD1CNTRL"
	newServer  = "nNEW2CNTRL"
)

type tailnetConnection struct{ net.Conn }

func (tailnetConnection) LocalAddr() net.Addr {
	return net.TCPAddrFromAddrPort(netip.MustParseAddrPort("100.64.0.5:50000"))
}

func (tailnetConnection) RemoteAddr() net.Addr {
	return net.TCPAddrFromAddrPort(netip.MustParseAddrPort("100.64.0.9:7420"))
}

type fakeServer struct {
	seed   []byte
	device string
	claims string
	links  atomic.Int32
	proofs atomic.Int32
}

func (s *fakeServer) ServeHTTP(response http.ResponseWriter, request *http.Request) {
	if request.URL.Path == "/api/v1/nodes/link" {
		s.links.Add(1)
		connection, err := websocket.Accept(response, request, nil)
		if err != nil {
			return
		}
		_, _, _ = connection.Read(request.Context())
		<-request.Context().Done()
		return
	}
	challenge, err := hex.DecodeString(request.URL.Query().Get("challenge"))
	if err != nil || request.URL.Path != "/api/v1"+hubproof.Path || s.seed == nil {
		response.WriteHeader(http.StatusNotFound)
		return
	}
	s.proofs.Add(1)
	proof, err := hubproof.Make(s.seed, challenge, s.claims)
	if err == nil {
		_ = json.NewEncoder(response).Encode(proof)
	}
}

type movingNode struct {
	*Node
	folder string
	logs   *bytes.Buffer
}

func newMovingNode(t *testing.T, folder string, at *fakeServer) movingNode {
	t.Helper()
	server := httptest.NewServer(at)
	t.Cleanup(server.Close)
	var logs bytes.Buffer
	settings := config.Node{HubURL: hubAddress, HubDevice: oldServer, StateDir: folder}
	made, err := New(t.Context(), settings, nil, slog.New(slog.NewTextHandler(&logs, nil)))
	if err != nil {
		t.Fatal(err)
	}
	made.hub.tailnet = fakeTailnet{own: "100.64.0.5", devices: map[string]string{"100.64.0.9:7420": at.device}}
	made.hub.open = func(ctx context.Context, network, _ string) (net.Conn, error) {
		connection, err := (&net.Dialer{}).DialContext(ctx, network, server.Listener.Addr().String())
		return tailnetConnection{connection}, err
	}
	return movingNode{Node: made, folder: folder, logs: &logs}
}

func (n movingNode) linkUntil(t *testing.T, reached func() bool) error {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	ended := make(chan error, 1)
	go func() { ended <- n.connect(ctx) }()
	for deadline := time.Now().Add(until.Patience()); !reached(); time.Sleep(5 * time.Millisecond) {
		select {
		case err := <-ended:
			return err
		default:
		}
		if time.Now().After(deadline) {
			t.Fatal("the node did not get that far")
		}
	}
	cancel()
	if err := until.Received(t, ended); err != nil && !errors.Is(err, context.Canceled) {
		t.Logf("the link ended with %v", err)
	}
	return nil
}

func (n movingNode) knows(device string) func() bool {
	return func() bool {
		known := succession.Read(n.folder, oldServer)
		return len(known.PublicKey) > 0 && known.IsAt(device)
	}
}

func meetOldServer(t *testing.T, seed []byte) (folder string) {
	t.Helper()
	folder = t.TempDir()
	before := newMovingNode(t, folder, &fakeServer{seed: seed, device: oldServer, claims: oldServer})
	if err := before.linkUntil(t, before.knows(oldServer)); err != nil {
		t.Fatal(err)
	}
	return folder
}

func TestANodeFollowsItsHubToANewServer(t *testing.T) {
	t.Parallel()
	seed := hubproof.NewSeed()
	folder := meetOldServer(t, seed)
	moved := &fakeServer{seed: seed, device: newServer, claims: newServer}
	after := newMovingNode(t, folder, moved)
	if err := after.linkUntil(t, func() bool { return moved.links.Load() > 0 }); err != nil {
		t.Fatal(err)
	}
	if !after.knows(newServer)() || !after.isAgreed(newServer) || after.isAgreed("nOTHER3CNTRL") {
		t.Fatalf("known: %+v", succession.Read(folder, oldServer))
	}
	if !strings.Contains(after.logs.String(), "moved to another computer") {
		t.Fatalf("the log says nothing: %s", after.logs)
	}
	after.agreeOn(oldServer)
	started := &fakeServer{device: newServer}
	again := newMovingNode(t, folder, started)
	if err := again.linkUntil(t, func() bool { return started.links.Load() > 0 }); err != nil {
		t.Fatal(err)
	}
}

func TestNobodyElseTakesThePlaceOfTheHub(t *testing.T) {
	t.Parallel()
	seed := hubproof.NewSeed()
	folder := meetOldServer(t, seed)
	for name, stranger := range map[string]*fakeServer{
		"with a key of its own":           {seed: hubproof.NewSeed(), device: "nTHIEF3CNTRL", claims: "nTHIEF3CNTRL"},
		"with the answer of the real hub": {seed: seed, device: "nTHIEF3CNTRL", claims: oldServer},
		"without an answer":               {device: "nTHIEF3CNTRL"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			node := newMovingNode(t, folder, stranger)
			if err := node.connect(t.Context()); !errors.Is(err, errAnotherDevice) || !errors.Is(err, errNoProof) {
				t.Fatalf("connect() = %v", err)
			}
			if stranger.links.Load() != 0 || succession.Read(folder, oldServer).MovedTo != "" {
				t.Fatal("the stranger is the hub now")
			}
		})
	}
}

func TestANodeThatNeverSawTheKeyDoesNotAskForOne(t *testing.T) {
	t.Parallel()
	moved := &fakeServer{seed: hubproof.NewSeed(), device: newServer, claims: newServer}
	node := newMovingNode(t, t.TempDir(), moved)
	if err := node.connect(t.Context()); !errors.Is(err, errAnotherDevice) {
		t.Fatalf("connect() = %v", err)
	}
	if moved.proofs.Load() != 0 || moved.links.Load() != 0 {
		t.Fatal("the node spoke to a computer that it does not know")
	}
}
