package terminals

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"golang.org/x/sync/singleflight"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/picture"
	"github.com/xicko/tsynapse/server/internal/terminals/store"
)

const (
	openAction   = "terminal.open"
	joinAction   = "terminal.join"
	closeAction  = "terminal.close"
	openTimeout  = 15 * time.Second
	auditTimeout = 5 * time.Second

	terminalsPerLogin = 32
)

var errNoTerminals = huma.Error503ServiceUnavailable("tsynapse on the computer is not connected or does not allow terminals")

type Service struct {
	dependencies core.Dependencies
	queries      *store.Queries
	limits       limits

	restoring  sync.Mutex
	isRestored bool

	byHand agentsByHand

	repeats  singleflight.Group
	pictures picture.Door

	mutex    sync.Mutex
	stopping bool
	sessions map[string]*session
	opening  map[string]string
	held     map[string]int
	active   sync.WaitGroup
}

func New(dependencies core.Dependencies) *Service {
	return &Service{
		dependencies: dependencies,
		queries:      store.New(dependencies.Database),
		limits:       defaultLimits,
		pictures:     picture.NewDoor(),
		sessions:     map[string]*session{},
		opening:      map[string]string{},
		held:         map[string]int{},
	}
}

func (s *Service) Run(ctx context.Context) error {
	if err := s.restored(ctx); err != nil {
		s.dependencies.Logger.Error("the terminals of the last run are looked up again when somebody asks", "error", err)
	}
	ticker := time.NewTicker(s.limits.sweep)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			s.leave()
			return nil
		case <-ticker.C:
			s.sweep(s.dependencies.Now())
		}
	}
}

func (s *Service) sweep(now time.Time) {
	for _, known := range s.all() {
		if known.abandon(now, s.limits) {
			s.dismiss(context.Background(), known, "the terminal was left alone")
		}
	}
}

func (s *Service) all() []*session {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	all := make([]*session, 0, len(s.sessions))
	for _, known := range s.sessions {
		all = append(all, known)
	}
	return all
}

func (s *Service) leave() {
	s.mutex.Lock()
	s.stopping = true
	remaining := s.sessions
	s.sessions = map[string]*session{}
	s.mutex.Unlock()
	for _, left := range remaining {
		farewell := goodbye{status: statusGone, reason: errStopping.Error()}
		if left.isKept {
			farewell.status = websocket.StatusServiceRestart
		}
		left.end(context.Background(), errStopping, farewell)
	}
	s.active.Wait()
}

func (s *Service) open(ctx context.Context, owner string, wanted wish) (Terminal, error) {
	if err := s.restored(ctx); err != nil {
		return Terminal{}, err
	}
	_, target := wanted.audited()
	if !slices.Contains(s.dependencies.Nodes.WithCapability(wanted.way().capability), wanted.nodeID) {
		s.record(ctx, wanted.action, target, core.Refused)
		return Terminal{}, errNoTerminals
	}
	if !s.reserve(owner) {
		s.record(ctx, wanted.action, target, core.Refused)
		return Terminal{}, huma.Error409Conflict(fmt.Sprintf("you have %d terminals, close one first", terminalsPerLogin))
	}
	opened, err := s.start(ctx, owner, wanted)
	if err != nil {
		s.giveBack(owner)
		s.record(ctx, wanted.action, target, core.Failed)
		return Terminal{}, err
	}
	s.record(ctx, wanted.action, target, core.Succeeded)
	close(opened.announced)
	s.tellChange()
	return opened.describe(), nil
}

func (s *Service) tellChange() {
	s.dependencies.Events.Publish(events.TerminalsUpdated, nil)
}

func (s *Service) start(ctx context.Context, owner string, wanted wish) (*session, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	terminalID, at := id.String(), wanted.place
	method, request := wanted.opening(terminalID)
	s.expect(terminalID, at.nodeID)
	defer s.expected(terminalID)
	stream, err := s.dependencies.Nodes.Open(context.WithoutCancel(ctx), at.nodeID, method, request)
	if err != nil {
		return nil, s.explain(ctx, at, err)
	}
	first, err := firstOutput(ctx, stream)
	if _, ok := errors.AsType[*nodelink.Error](err); !ok {
		s.noteUse(ctx, at)
	}
	if err != nil {
		stream.Close()
		s.closeLater(at, terminalID)
		return nil, s.explain(ctx, at, err)
	}
	now := s.dependencies.Now()
	opened := newSession(Terminal{
		ID:        terminalID,
		NodeID:    at.nodeID,
		DeviceID:  at.deviceID,
		Directory: wanted.request.Directory,
		CreatedAt: now.UTC(),
	}, owner, first.Kept != nil, now)
	current := newLine(stream, false)
	opened.key, opened.openedBy = wanted.key, deviceOf(ctx)
	opened.join(current, first)
	if opened.isKept {
		if err := s.keep(ctx, opened); err != nil {
			stream.Close()
			s.closeLater(at, terminalID)
			return nil, err
		}
	}
	if !s.add(opened, current) {
		stream.Close()
		s.closeLater(at, terminalID)
		return nil, huma.Error503ServiceUnavailable(errStopping.Error())
	}
	if wanted.typed != "" {
		go opened.typeAtPrompt(wanted.typed)
	}
	return opened, nil
}

func (s *Service) expect(terminalID, nodeID string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.opening[terminalID] = nodeID
}

func (s *Service) expected(terminalID string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	delete(s.opening, terminalID)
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

func (s *Service) giveBack(owner string) {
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

func (s *Service) add(opened *session, current *line) bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.stopping {
		return false
	}
	s.sessions[opened.terminal.ID] = opened
	s.active.Go(func() { s.follow(opened, current) })
	return true
}

func (s *Service) follow(opened *session, current *line) {
	defer close(opened.recorded)
	defer opened.stop(nil)
	exit, err := s.keepUp(opened, current)
	if opened.isKept && errors.Is(err, errStopping) {
		return
	}
	outcome := core.Succeeded
	if !errors.Is(err, errClosed) && !errors.Is(err, errStopping) {
		if err != nil {
			outcome = core.Failed
			s.dependencies.Logger.Warn("a terminal was lost", "node", opened.terminal.NodeID, "error", err)
		}
		hasViewer := opened.conclude(exit, err)
		s.tellChange()
		if err != nil && !hasViewer {
			s.forget(opened)
		}
	}
	<-opened.announced
	action, target := opened.terminal.place().audited()
	s.record(opened.whoClosed(), action, target, outcome)
}

func (s *Service) record(ctx context.Context, action, target string, outcome core.Outcome) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), auditTimeout)
	defer cancel()
	if err := s.dependencies.Audit.Record(ctx, action, target, outcome); err != nil {
		s.dependencies.Logger.Error("record a terminal", "action", action, "target", target, "error", err)
	}
}

func (s *Service) list(ctx context.Context, owner string) ([]Terminal, error) {
	if err := s.restored(ctx); err != nil {
		return nil, err
	}
	owned := []Terminal{}
	for _, known := range s.all() {
		if known.owner == owner {
			owned = append(owned, known.describe())
		}
	}
	slices.SortFunc(owned, func(a, b Terminal) int { return cmp.Compare(a.ID, b.ID) })
	return owned, nil
}

func (s *Service) find(ctx context.Context, owner, id string) (*session, error) {
	if err := s.restored(ctx); err != nil {
		return nil, err
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	found, exists := s.sessions[id]
	if !exists || found.owner != owner {
		return nil, huma.Error404NotFound("the terminal does not exist")
	}
	return found, nil
}

func (s *Service) close(ctx context.Context, owner, id string) error {
	closing, err := s.find(ctx, owner, id)
	if err != nil {
		return err
	}
	s.dismiss(ctx, closing, errClosed.Error())
	select {
	case <-closing.recorded:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *Service) dismiss(closedBy context.Context, ending *session, reason string) {
	ending.end(closedBy, errClosed, goodbye{status: statusGone, reason: reason})
	s.forget(ending)
}

func (s *Service) forget(ended *session) {
	s.mutex.Lock()
	_, isListed := s.sessions[ended.terminal.ID]
	if isListed {
		delete(s.sessions, ended.terminal.ID)
		s.letGo(ended.owner)
	}
	s.mutex.Unlock()
	if isListed {
		s.tellChange()
	}
	if isListed && ended.isKept {
		s.closeLater(ended.terminal.place(), ended.terminal.ID)
	}
}

func (s *Service) closeLater(at place, terminalID string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.stopping {
		return
	}
	s.active.Go(func() { s.closeOnNode(at, terminalID) })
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
