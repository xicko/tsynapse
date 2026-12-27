package nodes

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/xicko/tsynapse/server/internal/backuplink"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/nodes/store"
)

const (
	storeTimeout = 5 * time.Second
	helloLimit   = 16 << 10
)

type session struct {
	service  *Service
	caller   identity.Caller
	peer     *nodelink.Peer
	onHub    bool
	greeting sync.Mutex
	link     atomic.Pointer[nodelink.Link]
	node     candidate
}

func (s *session) hello(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	if !s.greeting.TryLock() {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "another hello is still being answered")
	}
	defer s.greeting.Unlock()
	if s.link.Load() != nil {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "hello was already sent")
	}
	hello, err := readHello(body)
	if err != nil {
		return nil, err
	}
	release, err := s.service.turns.take(ctx, s.caller.DeviceID)
	if err != nil {
		return nil, err
	}
	defer release()
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), storeTimeout)
	defer cancel()
	isHeld, err := s.join(ctx, hello)
	if err != nil {
		return nil, err
	}
	return nodelink.Welcome{Release: s.service.releaseFor(isHeld)}, nil
}

func readHello(body json.RawMessage) (nodelink.Hello, error) {
	var hello nodelink.Hello
	if len(body) > helloLimit {
		return hello, nodelink.Errorf(nodelink.CodeInvalid, "the hello message is too long")
	}
	if err := json.Unmarshal(body, &hello); err != nil || strings.Contains(hello.Version+hello.OS+hello.Arch, "\x00") {
		return hello, nodelink.Errorf(nodelink.CodeInvalid, "the hello message is not valid")
	}
	return hello, nil
}

func isOnHub(request *http.Request) bool {
	local, isKnown := request.Context().Value(http.LocalAddrContextKey).(*net.TCPAddr)
	remote, err := netip.ParseAddrPort(request.RemoteAddr)
	if !isKnown || err != nil {
		return false
	}
	return !remote.Addr().IsLoopback() && remote.Addr().Unmap() == local.AddrPort().Addr().Unmap()
}

func (s *session) useful(offered []nodelink.Capability) []nodelink.Capability {
	return slices.DeleteFunc(slices.Clone(offered), func(capability nodelink.Capability) bool {
		return s.onHub && capability == backuplink.Capability
	})
}

func (s *session) offer(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var offered nodelink.Offer
	if len(body) > helloLimit || json.Unmarshal(body, &offered) != nil {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the offer is not valid")
	}
	offered.Capabilities = s.useful(offered.Capabilities)
	release, err := s.service.turns.take(ctx, s.caller.DeviceID)
	if err != nil {
		return nil, err
	}
	defer release()
	link := s.link.Load()
	if link == nil || !s.service.registry.Holds(link) {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "an offer needs a hello before it")
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), storeTimeout)
	defer cancel()
	lacks, err := json.Marshal(lacking(offered))
	if err != nil {
		return nil, err
	}
	err = s.service.queries.StoreOffer(ctx, store.StoreOfferParams{
		ID:           s.caller.DeviceID,
		Capabilities: converted[string](recognized(offered.Capabilities)),
		Unavailable:  lacks,
	})
	if err != nil {
		return nil, fmt.Errorf("store what a node offers: %w", err)
	}
	node := s.node
	if node.granted, err = s.service.grantedTo(ctx, node.id); err != nil {
		return nil, err
	}
	reached := s.service.trust.judge(node, offered.Capabilities)
	link.Use(reached.used)
	s.service.tell(ctx, node.id, reached.used)
	s.report("a node offers something else", offered, reached)
	s.service.askAbout(ctx, node.id, reached.withheld)
	s.service.dependencies.Events.Publish(events.NodeUpdated, events.NodeData{NodeID: s.caller.DeviceID})
	return struct{}{}, nil
}

func (s *session) join(ctx context.Context, hello nodelink.Hello) (isHeld bool, err error) {
	hello.Capabilities = s.useful(hello.Capabilities)
	node := candidate{id: s.caller.DeviceID, name: strings.ToLower(s.caller.DeviceName)}
	if slices.Contains(s.service.trust.names(), node.name) {
		holder, err := s.service.queries.ClaimName(ctx, store.ClaimNameParams{Name: node.name, NodeID: node.id})
		if err != nil {
			return false, fmt.Errorf("claim the node's name: %w", err)
		}
		node.nameHolder = holder
	}
	granted, err := s.service.grantedTo(ctx, node.id)
	if err != nil {
		return false, err
	}
	node.granted = granted
	offered := nodelink.Offer{Capabilities: hello.Capabilities, Unavailable: hello.Unavailable}
	lacks, err := json.Marshal(lacking(offered))
	if err != nil {
		return false, err
	}
	update := reported(hello.Update)
	isHeld, err = s.service.queries.ConnectNode(ctx, store.ConnectNodeParams{
		ID:           s.caller.DeviceID,
		Name:         s.caller.DeviceName,
		Version:      hello.Version,
		Os:           hello.OS,
		Arch:         hello.Arch,
		Capabilities: converted[string](recognized(hello.Capabilities)),
		Unavailable:  lacks,
		UpdateState:  string(update.State),
		UpdateReason: update.Reason,
	})
	if err != nil {
		return false, fmt.Errorf("store the node: %w", err)
	}
	s.introduce(ctx, hello)
	reached := s.service.trust.judge(node, hello.Capabilities)
	s.node = node
	link := s.service.registry.Add(node.id, reached.used, s.peer)
	s.link.Store(link)
	if link.TookOver && s.service.rivals.add(node.id, time.Now()) {
		s.service.dependencies.Logger.Warn("two nodes of one computer take the link from each other", "node", node.id, "name", s.caller.DeviceName)
	}
	s.service.tell(ctx, node.id, reached.used)
	s.report("node linked", offered, reached, "version", hello.Version)
	s.service.askAbout(ctx, node.id, reached.withheld)
	s.service.dependencies.Events.Publish(events.NodeUpdated, events.NodeData{NodeID: node.id})
	return isHeld, nil
}

func (s *session) introduce(ctx context.Context, hello nodelink.Hello) {
	if hello.Machine == nil {
		return
	}
	if err := s.service.dependencies.Devices.ReportMachine(ctx, s.caller.DeviceID, *hello.Machine, hello.Version); err != nil {
		s.service.dependencies.Logger.Error("store what a computer is", "node", s.caller.DeviceID, "error", err)
	}
}

func (s *session) report(news string, offered nodelink.Offer, reached verdict, details ...any) {
	logger := s.service.dependencies.Logger.With("node", s.caller.DeviceID, "name", s.caller.DeviceName).With(details...)
	logger.Info(news, "capabilities", reached.used)
	for _, withheld := range reached.withheld {
		logger.Warn("a capability of a node is not in use", "capability", withheld.Capability, "reason", withheld.Reason)
	}
	if slices.ContainsFunc(offered.Capabilities, func(capability nodelink.Capability) bool {
		return !slices.Contains(knownCapabilities, capability)
	}) {
		logger.Warn("a node offers a capability that this hub does not know")
	}
}

func (s *session) guarded(method string, handle nodelink.Handler) nodelink.Handler {
	return func(ctx context.Context, body json.RawMessage, stream *nodelink.Stream) (any, error) {
		if link := s.link.Load(); link == nil || !link.Covers(method) {
			return nil, nodelink.Errorf(nodelink.CodeForbidden, "the hub does not take %s from this computer", method)
		}
		return handle(ctx, body, stream)
	}
}

func (s *session) wasReplaced() bool {
	link := s.link.Load()
	return link != nil && !s.service.registry.Holds(link)
}

func (s *session) leave() {
	link := s.link.Load()
	if link == nil || !s.service.registry.Remove(link) {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), storeTimeout)
	defer cancel()
	if err := s.service.storeDisconnect(ctx, s.caller.DeviceID); err != nil {
		s.service.dependencies.Logger.Error("store a node disconnect", "node", s.caller.DeviceID, "error", err)
	}
	s.service.dependencies.Events.Publish(events.NodeUpdated, events.NodeData{NodeID: s.caller.DeviceID})
}
