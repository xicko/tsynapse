package screens

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	joinAction      = core.ScreenAction + ".join"
	closeAction     = core.ScreenAction + ".close"
	olderNode       = "adb:older-node"
	openTimeout     = 20 * time.Second
	auditTimeout    = 5 * time.Second
	screensPerLogin = 4
)

var (
	errClosed   = errors.New("the screen was closed")
	errLeft     = errors.New("nobody looks at the screen")
	errStopping = errors.New("the hub is stopping")
	errProtocol = errors.New("the computer broke the protocol of the screen")
)

type limits struct {
	unseen  time.Duration
	left    time.Duration
	ping    time.Duration
	silence time.Duration
}

var defaultLimits = limits{
	unseen:  20 * time.Second,
	left:    10 * time.Second,
	ping:    5 * time.Second,
	silence: 10 * time.Second,
}

type onlookers interface {
	Shown(ctx context.Context, screenID, deviceID string) (ended func())
}

type Service struct {
	dependencies core.Dependencies
	limits       limits
	onlookers    onlookers

	mutex    sync.Mutex
	stopping bool
	sessions map[string]*session
	held     map[string]int
	active   sync.WaitGroup
}

func New(dependencies core.Dependencies) *Service {
	return &Service{dependencies: dependencies, limits: defaultLimits, sessions: map[string]*session{}, held: map[string]int{}}
}

func (s *Service) UseOnlookers(onlookers onlookers) { s.onlookers = onlookers }

func (s *Service) Run(ctx context.Context) error {
	<-ctx.Done()
	s.leave()
	return nil
}

func (s *Service) leave() {
	s.mutex.Lock()
	s.stopping = true
	for _, open := range s.sessions {
		open.stop(errStopping)
	}
	s.mutex.Unlock()
	s.active.Wait()
}

func (s *Service) open(ctx context.Context, owner, deviceID string, wanted nodelink.ScreenOpen) (Screen, error) {
	phone, err := s.dependencies.Phones.ReadyForScreen(ctx, deviceID)
	if err != nil {
		return Screen{}, err
	}
	if !s.reserve(owner) {
		s.record(ctx, core.ScreenAction, deviceID, core.Refused)
		return Screen{}, huma.Error409Conflict(fmt.Sprintf("you look at %d screens, close one first", screensPerLogin))
	}
	wanted.Serial = phone.Serial
	opened, err := s.start(ctx, owner, Screen{DeviceID: deviceID, NodeID: phone.NodeID}, wanted)
	if err != nil {
		s.giveBack(owner)
		s.record(ctx, core.ScreenAction, deviceID, core.Failed)
		return Screen{}, err
	}
	s.record(ctx, core.ScreenAction, deviceID, core.Succeeded)
	close(opened.announced)
	return opened.screen, nil
}

func (s *Service) start(ctx context.Context, owner string, screen Screen, wanted nodelink.ScreenOpen) (*session, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	stream, err := s.dependencies.Nodes.Open(context.WithoutCancel(ctx), screen.NodeID, nodelink.MethodADBScreen, wanted)
	if err != nil {
		return nil, s.explain(ctx, screen.NodeID, err)
	}
	err = accepted(ctx, stream)
	if _, ok := errors.AsType[*nodelink.Error](err); !ok {
		s.noteUse(ctx, screen.DeviceID)
	}
	if err != nil {
		stream.Close()
		return nil, s.explain(ctx, screen.NodeID, err)
	}
	screen.ID, screen.CreatedAt = id.String(), s.dependencies.Now().UTC()
	opened := newSession(context.WithoutCancel(ctx), owner, screen, stream, s.limits)
	if !s.add(opened) {
		stream.Close()
		return nil, huma.Error503ServiceUnavailable(errStopping.Error())
	}
	return opened, nil
}

func accepted(ctx context.Context, stream *nodelink.Stream) error {
	ctx, cancel := context.WithTimeout(ctx, openTimeout)
	defer cancel()
	var first nodelink.ScreenOutput
	if err := stream.Receive(ctx, &first); err != nil {
		return err
	}
	if !first.Accepted {
		return errProtocol
	}
	return nil
}

func (s *Service) explain(ctx context.Context, nodeID string, err error) error {
	if !nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
		return core.NodeError(err)
	}
	return core.Problem(http.StatusServiceUnavailable, olderNode, core.TooOld(core.NameOf(ctx, s.dependencies.Devices, nodeID), "show the screen of a phone"))
}

func (s *Service) reserve(owner string) bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.held[owner] >= screensPerLogin {
		return false
	}
	s.held[owner]++
	return true
}

func (s *Service) giveBack(owner string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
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
	s.sessions[opened.screen.ID] = opened
	s.active.Go(func() { s.follow(opened) })
	return true
}

func (s *Service) follow(opened *session) {
	letGo := s.dependencies.Devices.Control(opened.screen.DeviceID)
	ended := s.shownTo(opened.context, opened)
	err := opened.run()
	letGo()
	ended()
	<-opened.announced
	outcome := core.Succeeded
	if !errors.Is(err, errClosed) && !errors.Is(err, errLeft) && !errors.Is(err, errStopping) {
		outcome = core.Failed
		s.dependencies.Logger.Warn("the screen of a phone was lost", "node", opened.screen.NodeID, "error", err)
	}
	s.record(opened.context, closeAction, opened.screen.DeviceID, outcome)
	close(opened.recorded)
	s.giveBack(opened.owner)
	opened.conclude(err)
	s.mutex.Lock()
	defer s.mutex.Unlock()
	delete(s.sessions, opened.screen.ID)
}

func (s *Service) find(owner, id string) (*session, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	found, exists := s.sessions[id]
	if !exists || found.owner != owner {
		return nil, huma.Error404NotFound("this screen is not shown any more")
	}
	return found, nil
}

func (s *Service) noteUse(ctx context.Context, deviceID string) {
	s.dependencies.Security.NoteUse(ctx, core.PhoneControlled, deviceID)
}

func (s *Service) noteGuest(ctx context.Context, joined *session) {
	guest, _ := identity.FromContext(ctx)
	if opener, _ := identity.FromContext(joined.context); opener.DeviceID == guest.DeviceID {
		return
	}
	s.record(ctx, joinAction, joined.screen.DeviceID, core.Succeeded)
	if ended := s.shownTo(ctx, joined); joined.living.Err() != nil {
		ended()
	}
	s.noteUse(ctx, joined.screen.DeviceID)
}

func (s *Service) shownTo(ctx context.Context, shown *session) (ended func()) {
	if s.onlookers == nil {
		return func() {}
	}
	return s.onlookers.Shown(ctx, shown.screen.ID, shown.screen.DeviceID)
}

func (s *Service) record(ctx context.Context, action, deviceID string, outcome core.Outcome) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), auditTimeout)
	defer cancel()
	if err := s.dependencies.Audit.Record(ctx, action, deviceID, outcome); err != nil {
		s.dependencies.Logger.Error("record the screen of a phone", "action", action, "device", deviceID, "error", err)
	}
}
