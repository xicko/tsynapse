package cables

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/node/adb/ownserver"
	"github.com/xicko/tsynapse/server/internal/node/adb/usual"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	usualLinger = 10 * time.Minute

	dialPatience  = 500 * time.Millisecond
	emptyPatience = 1500 * time.Millisecond
	readyPatience = 3 * time.Second
	lookPause     = 100 * time.Millisecond

	protocolVersion = "0029"
	nameLength      = 12
)

var (
	ErrNotOurs = errors.New("the usual adb server belongs to another account or speaks another version")

	errUnplugged = nodelink.Errorf(nodelink.CodeUnavailable, "the phone is not on the cable any more")
)

type Server interface {
	ownserver.Dialer
	Environment() []string
}

type Seen struct {
	Server string
	Listed string
}

type session struct {
	Server
	name     string
	started  time.Time
	isShared bool
	port     uint32
	isOver   func() bool
	end      func()
}

type Servers struct {
	program func(ctx context.Context) (string, error)
	usual   usual.Server
	own     *ownserver.Servers

	opening sync.Mutex

	mutex   sync.Mutex
	current *session
	users   int
	usedAt  time.Time
}

func New(folder string, server usual.Server, program func(ctx context.Context) (string, error)) *Servers {
	return &Servers{program: program, usual: server, own: ownserver.NewForCables(folder, "cables", program)}
}

func (s *Servers) Look(ctx context.Context, areReady func(listed string) bool) (Seen, error) {
	found, release, err := s.open(ctx)
	if err != nil {
		return Seen{}, err
	}
	defer release()
	for {
		seen, err := found.list(ctx)
		if err != nil {
			return Seen{}, err
		}
		patience := readyPatience
		if seen.Listed == "" {
			patience = emptyPatience
		}
		if clock.AwakeSince(found.started) >= patience || seen.Listed != "" && areReady(seen.Listed) {
			return seen, nil
		}
		select {
		case <-ctx.Done():
			return Seen{}, ctx.Err()
		case <-time.After(lookPause):
		}
	}
}

func (s *Servers) See(ctx context.Context) (Seen, error) {
	s.mutex.Lock()
	found := s.current
	s.mutex.Unlock()
	if found == nil || found.isOver() {
		return Seen{}, nil
	}
	return found.list(ctx)
}

func (s *Servers) Hold(name string) (Server, func(), error) {
	held, release, isRunning := s.hold(func(running *session) bool { return running.name == name })
	if !isRunning {
		return nil, nil, errUnplugged
	}
	return held, release, nil
}

func (s *Servers) EndUnused(ctx context.Context) {
	s.opening.Lock()
	defer s.opening.Unlock()
	s.giveWay(ctx)
	s.endIf(func(running *session) bool {
		return s.users == 0 && (running.isOver() || clock.Since(s.usedAt) >= usualLinger)
	})
}

func (s *Servers) End() {
	s.endIf(func(*session) bool { return true })
}

func (s *Servers) PortsInUse() []uint32 {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.current == nil || !s.current.isShared {
		return nil
	}
	return []uint32{s.current.port}
}

func (s *Servers) DismissLeftover(ctx context.Context) {
	s.own.DismissLeftover(ctx)
}

func (s *Servers) open(ctx context.Context) (*session, func(), error) {
	s.opening.Lock()
	defer s.opening.Unlock()
	s.giveWay(ctx)
	if held, release, isRunning := s.hold(func(*session) bool { return true }); isRunning {
		return held, release, nil
	}
	s.End()
	started, err := s.start(ctx)
	if err != nil {
		return nil, nil, err
	}
	s.mutex.Lock()
	s.current, s.users = started, 0
	s.mutex.Unlock()
	held, release, isRunning := s.hold(func(running *session) bool { return running == started })
	if !isRunning {
		return nil, nil, errUnplugged
	}
	return held, release, nil
}

func (s *Servers) giveWay(ctx context.Context) {
	s.mutex.Lock()
	isPrivate := s.current != nil && !s.current.isShared && s.users == 0
	s.mutex.Unlock()
	if isPrivate && s.hasUsual(ctx) {
		s.endIf(func(*session) bool { return s.users == 0 })
	}
}

func (s *Servers) hasUsual(ctx context.Context) bool {
	ctx, cancel := context.WithTimeout(ctx, dialPatience)
	defer cancel()
	return s.usual.IsThere(ctx)
}

func (s *Servers) start(ctx context.Context) (*session, error) {
	name := rand.Text()[:nameLength]
	if s.hasUsual(ctx) {
		return s.share(ctx, name)
	}
	server, release, err := s.own.Hold(ctx)
	if err != nil {
		return nil, err
	}
	return &session{Server: server, name: name, started: time.Now(), isOver: server.IsEnded, end: release}, nil
}

func (s *Servers) share(ctx context.Context, name string) (*session, error) {
	program, err := s.program(ctx)
	if err != nil {
		return nil, err
	}
	if err := ownserver.Obeys(ctx, program); err != nil {
		return nil, err
	}
	following, err := ownserver.Send(ctx, s.usual, "host:track-devices")
	if err != nil {
		return nil, fmt.Errorf("follow the usual adb server: %w", err)
	}
	if err := s.isOurs(ctx); err != nil {
		return nil, errors.Join(err, following.Close())
	}
	over := make(chan struct{})
	go func() {
		defer close(over)
		_, _ = io.Copy(io.Discard, following)
	}()
	isOver := func() bool {
		select {
		case <-over:
			return true
		default:
			return false
		}
	}
	return &session{Server: s.usual, name: name, isShared: true, port: usual.PortOf(following), isOver: isOver, end: func() { _ = following.Close() }}, nil
}

func (s *Servers) isOurs(ctx context.Context) error {
	version, err := ownserver.Ask(ctx, s.usual, "host:version")
	if err != nil {
		return err
	}
	isOwn, err := s.usual.IsOwn(ctx)
	if err == nil && (!isOwn || version != protocolVersion) {
		return ErrNotOurs
	}
	return err
}

func (s *Servers) hold(isWanted func(running *session) bool) (held *session, release func(), isRunning bool) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	held = s.current
	if held == nil || held.isOver() || !isWanted(held) {
		return nil, nil, false
	}
	s.users++
	return held, sync.OnceFunc(func() { s.release(held) }), true
}

func (s *Servers) release(held *session) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.current == held {
		s.users--
		s.usedAt = time.Now()
	}
}

func (s *Servers) endIf(isWanted func(running *session) bool) {
	s.mutex.Lock()
	ending := s.current
	if ending == nil || !isWanted(ending) {
		s.mutex.Unlock()
		return
	}
	s.current, s.users = nil, 0
	s.mutex.Unlock()
	ending.end()
}

func (s *session) list(ctx context.Context) (Seen, error) {
	listed, err := ownserver.Ask(ctx, s, "host:devices-l")
	return Seen{Server: s.name, Listed: listed}, err
}
