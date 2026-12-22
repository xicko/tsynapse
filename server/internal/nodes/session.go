package nodes

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/nodes/store"
)

const (
	storeTimeout     = 5 * time.Second
	descriptionLimit = 300
)

type session struct {
	service *Service
	caller  identity.Caller
	peer    *nodelink.Peer
	link    atomic.Pointer[nodelink.Link]
}

func (s *session) hello(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var hello nodelink.Hello
	if err := json.Unmarshal(body, &hello); err != nil || len(hello.Version)+len(hello.OS)+len(hello.Arch) > descriptionLimit {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the hello message is not valid")
	}
	s.service.linking.Lock()
	defer s.service.linking.Unlock()
	if s.link.Load() != nil {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "hello was already sent")
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), storeTimeout)
	defer cancel()
	return struct{}{}, s.join(ctx, hello)
}

func (s *session) join(ctx context.Context, hello nodelink.Hello) error {
	node := candidate{id: s.caller.DeviceID, name: strings.ToLower(s.caller.DeviceName)}
	if slices.Contains(s.service.trust.names(), node.name) {
		holder, err := s.service.queries.ClaimName(ctx, store.ClaimNameParams{Name: node.name, NodeID: node.id})
		if err != nil {
			return fmt.Errorf("claim the node's name: %w", err)
		}
		node.nameHolder = holder
	}
	err := s.service.queries.ConnectNode(ctx, store.ConnectNodeParams{
		ID:           s.caller.DeviceID,
		Name:         s.caller.DeviceName,
		Version:      hello.Version,
		Os:           hello.OS,
		Arch:         hello.Arch,
		Capabilities: converted[string](recognized(hello.Capabilities)),
	})
	if err != nil {
		return fmt.Errorf("store the node: %w", err)
	}
	reached := s.service.trust.judge(node, hello.Capabilities)
	s.link.Store(s.service.registry.Add(node.id, reached.used, s.peer))
	s.report(hello, reached)
	s.service.dependencies.Events.Publish(events.NodeUpdated, events.NodeData{NodeID: node.id})
	return nil
}

func (s *session) report(hello nodelink.Hello, reached verdict) {
	logger := s.service.dependencies.Logger.With("node", s.caller.DeviceID, "name", s.caller.DeviceName)
	logger.Info("node linked", "version", hello.Version, "capabilities", reached.used)
	for _, withheld := range reached.withheld {
		logger.Warn("a capability of a node is not in use", "capability", withheld.Capability, "reason", withheld.Reason)
	}
	if slices.ContainsFunc(hello.Capabilities, func(capability nodelink.Capability) bool {
		return !slices.Contains(knownCapabilities, capability)
	}) {
		logger.Warn("a node offers a capability that this hub does not know", "version", hello.Version)
	}
}

func (s *session) guarded(method string, handle nodelink.Handler) nodelink.Handler {
	return func(ctx context.Context, body json.RawMessage, stream *nodelink.Stream) (any, error) {
		if link := s.link.Load(); link == nil || !link.Covers(method) {
			return nil, nodelink.Errorf(nodelink.CodeForbidden, "the hub does not take %s from this node", method)
		}
		return handle(ctx, body, stream)
	}
}

func (s *session) leave() {
	s.service.linking.Lock()
	defer s.service.linking.Unlock()
	link := s.link.Load()
	if link == nil || !s.service.registry.Remove(link) {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), storeTimeout)
	defer cancel()
	if err := s.service.queries.DisconnectNode(ctx, s.caller.DeviceID); err != nil {
		s.service.dependencies.Logger.Error("store a node disconnect", "node", s.caller.DeviceID, "error", err)
	}
	s.service.dependencies.Events.Publish(events.NodeUpdated, events.NodeData{NodeID: s.caller.DeviceID})
}
