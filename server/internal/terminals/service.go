package terminals

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	openAction   = "terminal.open"
	closeAction  = "terminal.close"
	openTimeout  = 15 * time.Second
	auditTimeout = 5 * time.Second

	terminalsPerLogin = 32
)

type Service struct {
	dependencies core.Dependencies
	limits       limits

	mutex    sync.Mutex
	stopping bool
	sessions map[string]*session
	held     map[string]int
	active   sync.WaitGroup
}

func New(dependencies core.Dependencies) *Service {
	return &Service{
		dependencies: dependencies,
		limits:       defaultLimits,
		sessions:     map[string]*session{},
		held:         map[string]int{},
	}
}

func (s *Service) Run(ctx context.Context) error {
	<-ctx.Done()
	s.mutex.Lock()
	s.stopping = true
	remaining := s.sessions
	s.sessions = map[string]*session{}
	s.mutex.Unlock()
	for _, left := range remaining {
		left.end(context.Background(), "the hub is stopping")
	}
	s.active.Wait()
	return nil
}

func (s *Service) open(ctx context.Context, owner, nodeID string, request nodelink.TerminalOpen) (Terminal, error) {
	if !slices.Contains(s.dependencies.Nodes.WithCapability(nodelink.CapabilityTerminal), nodeID) {
		s.record(ctx, openAction, nodeID, core.Refused)
		return Terminal{}, huma.Error503ServiceUnavailable("the node is not connected or does not allow terminals")
	}
	if !s.reserve(owner) {
		s.record(ctx, openAction, nodeID, core.Refused)
		return Terminal{}, huma.Error409Conflict(fmt.Sprintf("you have %d terminals, close one first", terminalsPerLogin))
	}
	opened, err := s.start(ctx, owner, nodeID, request)
	if err != nil {
		s.release(owner)
		s.record(ctx, openAction, nodeID, core.Failed)
		return Terminal{}, err
	}
	s.record(ctx, openAction, nodeID, core.Succeeded)
	go s.follow(opened)
	return opened.terminal, nil
}

func (s *Service) start(ctx context.Context, owner, nodeID string, request nodelink.TerminalOpen) (*session, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	stream, err := s.dependencies.Nodes.Open(context.WithoutCancel(ctx), nodeID, nodelink.MethodTerminalOpen, request)
	if err != nil {
		return nil, core.NodeError(err)
	}
	ctx, cancel := context.WithTimeout(ctx, openTimeout)
	defer cancel()
	if err := stream.Receive(ctx, &nodelink.TerminalOutput{}); err != nil {
		stream.Close()
		return nil, core.NodeError(err)
	}
	opened := newSession(Terminal{
		ID:        id.String(),
		NodeID:    nodeID,
		Directory: request.Directory,
		CreatedAt: s.dependencies.Now().UTC(),
	}, owner, stream)
	if !s.add(opened) {
		stream.Close()
		return nil, huma.Error503ServiceUnavailable("the hub is stopping")
	}
	return opened, nil
}

func (s *Service) reserve(owner string) bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.held[owner] >= terminalsPerLogin {
		return false
	}
	s.held[owner]++
	return true
}

func (s *Service) release(owner string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.letGo(owner)
}

func (s *Service) letGo(owner string) {
	s.held[owner]--
	if s.held[owner] == 0 {
		delete(s.held, owner)
	}
}

func (s *Service) add(opened *session) bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.stopping {
		return false
	}
	s.active.Add(1)
	s.sessions[opened.terminal.ID] = opened
	s.wait(opened, nil)
	return true
}

func (s *Service) follow(opened *session) {
	defer s.active.Done()
	defer close(opened.recorded)
	outcome := core.Succeeded
	closedBy, err := opened.follow()
	if err != nil {
		outcome = core.Failed
		s.dependencies.Logger.Warn("a terminal was lost", "node", opened.terminal.NodeID, "error", err)
	}
	s.record(closedBy, closeAction, opened.terminal.NodeID, outcome)
}

func (s *Service) record(ctx context.Context, action, nodeID string, outcome core.Outcome) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), auditTimeout)
	defer cancel()
	if err := s.dependencies.Audit.Record(ctx, action, nodeID, outcome); err != nil {
		s.dependencies.Logger.Error("record a terminal", "action", action, "node", nodeID, "error", err)
	}
}

func (s *Service) list(owner string) []Terminal {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	owned := []Terminal{}
	for _, session := range s.sessions {
		if session.owner == owner {
			owned = append(owned, session.terminal)
		}
	}
	slices.SortFunc(owned, func(a, b Terminal) int { return cmp.Compare(a.ID, b.ID) })
	return owned
}

func (s *Service) find(owner string, id string) (*session, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	found, exists := s.sessions[id]
	if !exists || found.owner != owner {
		return nil, huma.Error404NotFound("the terminal does not exist")
	}
	return found, nil
}

func (s *Service) close(ctx context.Context, owner string, id string) error {
	closing, err := s.find(owner, id)
	if err != nil {
		return err
	}
	s.forget(closing)
	closing.end(ctx, "the terminal was closed")
	select {
	case <-closing.recorded:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *Service) forget(ended *session) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if _, listed := s.sessions[ended.terminal.ID]; listed {
		delete(s.sessions, ended.terminal.ID)
		s.letGo(ended.owner)
	}
}

func (s *Service) wait(unattended *session, last *viewer) {
	unattended.detach(last, s.limits.grace, func() {
		s.forget(unattended)
		unattended.end(context.Background(), "the terminal was left alone")
	})
}

func (s *Service) arrive() bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.stopping {
		return false
	}
	s.active.Add(1)
	return true
}
