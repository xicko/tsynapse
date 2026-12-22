package nodes

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"time"

	"github.com/coder/websocket"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/nodes/store"
)

const storeTimeout = 5 * time.Second

type Service struct {
	dependencies core.Dependencies
	queries      *store.Queries
	registry     *nodelink.Registry
	modules      []core.LinkModule
}

func New(dependencies core.Dependencies, registry *nodelink.Registry, modules []core.LinkModule) *Service {
	return &Service{
		dependencies: dependencies,
		queries:      store.New(dependencies.Database),
		registry:     registry,
		modules:      modules,
	}
}

func (s *Service) Run(ctx context.Context) error {
	if err := s.queries.DisconnectAllNodes(ctx); err != nil {
		return fmt.Errorf("reset node connections: %w", err)
	}
	return nil
}

func (s *Service) accept(response http.ResponseWriter, request *http.Request) {
	caller, found := identity.FromContext(request.Context())
	if !found || request.Header.Get("Origin") != "" {
		http.Error(response, "nodes only", http.StatusForbidden)
		return
	}
	connection, err := websocket.Accept(response, request, nil)
	if err != nil {
		s.dependencies.Logger.Debug("accept a node link", "error", err)
		return
	}
	session := &session{service: s, caller: caller}
	session.peer = nodelink.NewPeer(connection, "h", s.handlers(session), s.dependencies.Logger)
	err = session.peer.Run(request.Context())
	s.dependencies.Logger.Info("node link closed", "node", caller.DeviceID, "reason", err)
	session.end()
}

func (s *Service) handlers(session *session) map[string]nodelink.Handler {
	handlers := map[string]nodelink.Handler{nodelink.MethodHello: session.hello}
	for _, module := range s.modules {
		maps.Copy(handlers, module.LinkHandlers(session.caller.DeviceID))
	}
	return handlers
}

type session struct {
	service *Service
	caller  identity.Caller
	peer    *nodelink.Peer
	link    *nodelink.Link
}

func (s *session) hello(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var hello nodelink.Hello
	if err := json.Unmarshal(body, &hello); err != nil {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the hello message is not valid")
	}
	if s.link != nil {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "hello was already sent")
	}
	capabilities := make([]string, 0, len(hello.Capabilities))
	for _, capability := range hello.Capabilities {
		capabilities = append(capabilities, string(capability))
	}
	slices.Sort(capabilities)
	err := s.service.queries.ConnectNode(ctx, store.ConnectNodeParams{
		ID:           s.caller.DeviceID,
		Name:         s.caller.DeviceName,
		Version:      hello.Version,
		Os:           hello.OS,
		Arch:         hello.Arch,
		Capabilities: capabilities,
	})
	if err != nil {
		return nil, fmt.Errorf("store the node: %w", err)
	}
	s.link = s.service.registry.Add(s.caller.DeviceID, hello, s.peer)
	s.service.dependencies.Events.Publish(events.NodeUpdated, events.NodeData{NodeID: s.caller.DeviceID})
	return struct{}{}, nil
}

func (s *session) end() {
	if s.link == nil || !s.service.registry.Remove(s.link) {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), storeTimeout)
	defer cancel()
	if err := s.service.queries.DisconnectNode(ctx, s.caller.DeviceID); err != nil && !errors.Is(err, context.Canceled) {
		s.service.dependencies.Logger.Error("store a node disconnect", "node", s.caller.DeviceID, "error", err)
	}
	s.service.dependencies.Events.Publish(events.NodeUpdated, events.NodeData{NodeID: s.caller.DeviceID})
}
