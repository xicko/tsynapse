package nodes

import (
	"context"
	"fmt"
	"maps"
	"net/http"
	"sync"

	"github.com/coder/websocket"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/nodes/store"
)

type Service struct {
	dependencies core.Dependencies
	queries      *store.Queries
	registry     *nodelink.Registry
	modules      []core.LinkModule
	linking      sync.Mutex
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
	s.linking.Lock()
	defer s.linking.Unlock()
	if err := s.queries.DisconnectOtherNodes(ctx, s.registry.NodeIDs()); err != nil {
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
	session.leave()
}

func (s *Service) handlers(session *session) map[string]nodelink.Handler {
	handlers := map[string]nodelink.Handler{nodelink.MethodHello: session.hello}
	for _, module := range s.modules {
		maps.Copy(handlers, module.LinkHandlers(session.caller.DeviceID))
	}
	return handlers
}
