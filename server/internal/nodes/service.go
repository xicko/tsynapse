package nodes

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"

	"github.com/coder/websocket"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/nodes/store"
)

var errReplaced = errors.New("a newer link of this computer took its place")

type Service struct {
	dependencies core.Dependencies
	queries      *store.Queries
	registry     *nodelink.Registry
	modules      []core.LinkModule
	trust        trust
	turns        *turns
	rivals       *rivals
	disks        *disks
	unlinked     core.Lasting
	testPhones   core.MarkedPhones
}

func New(dependencies core.Dependencies, registry *nodelink.Registry, modules []core.LinkModule) *Service {
	return &Service{
		dependencies: dependencies,
		queries:      store.New(dependencies.Database),
		registry:     registry,
		modules:      modules,
		trust:        newTrust(dependencies.Config),
		turns:        newTurns(),
		rivals:       newRivals(),
		disks:        newDisks(),
	}
}

func (s *Service) UseTestPhones(phones core.MarkedPhones) {
	s.testPhones = phones
}

func (s *Service) Run(ctx context.Context) error {
	for _, capability := range s.trust.unlisted() {
		s.dependencies.Logger.Info("no node may offer this capability", "capability", capability, "setting", trustSetting)
	}
	if err := s.queries.ForgetOtherNames(ctx, s.trust.names()); err != nil {
		return fmt.Errorf("forget names that are no longer trusted: %w", err)
	}
	nodeIDs, err := s.queries.ListOpenNodeIDs(ctx)
	if err != nil {
		return fmt.Errorf("list the nodes of the last run: %w", err)
	}
	for _, nodeID := range nodeIDs {
		if err := s.storeDisconnect(ctx, nodeID); err != nil {
			return fmt.Errorf("reset a node connection: %w", err)
		}
	}
	return nil
}

func (s *Service) storeDisconnect(ctx context.Context, nodeID string) error {
	release, err := s.turns.take(ctx, nodeID)
	if err != nil {
		return err
	}
	defer release()
	if slices.Contains(s.registry.NodeIDs(), nodeID) {
		return nil
	}
	return s.queries.DisconnectNode(ctx, nodeID)
}

func (s *Service) accept(response http.ResponseWriter, request *http.Request) {
	caller, found := identity.FromContext(request.Context())
	if !found || caller.DeviceID == "" || request.Header.Get("Origin") != "" {
		http.Error(response, "nodes only", http.StatusForbidden)
		return
	}
	connection, err := websocket.Accept(response, request, nil)
	if err != nil {
		s.dependencies.Logger.Debug("accept a node link", "error", err)
		return
	}
	session := &session{service: s, caller: caller, onHub: isOnHub(request)}
	session.peer = nodelink.NewPeer(connection, "h", s.handlers(session), s.dependencies.Logger)
	err = session.peer.Run(request.Context())
	if session.wasReplaced() {
		err = errReplaced
	}
	s.dependencies.Logger.Info("node link closed", "node", caller.DeviceID, "reason", err)
	session.leave()
}

func (s *Service) tell(ctx context.Context, nodeID string, used []nodelink.Capability) {
	for _, module := range s.modules {
		if watcher, watches := module.(core.NodeWatcher); watches {
			watcher.NodeChanged(ctx, nodeID, used)
		}
	}
}

func (s *Service) handlers(session *session) map[string]nodelink.Handler {
	handlers := map[string]nodelink.Handler{
		nodelink.MethodHello:  session.hello,
		nodelink.MethodOffer:  session.offer,
		nodelink.MethodUpdate: session.update,
		nodelink.MethodDisk:   session.disk,
	}
	for _, module := range s.modules {
		for method, handle := range module.LinkHandlers(session.caller.DeviceID) {
			handlers[method] = session.guarded(method, handle)
		}
	}
	return handlers
}
