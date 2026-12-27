package ownserver

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"slices"
	"sync"
	"time"
)

const (
	startPatience = 5 * time.Second
	dialPause     = 20 * time.Millisecond
	stopPatience  = time.Second
)

var (
	errStopped = errors.New("the adb server of tsynapse stopped")

	onlyCables  = []string{"ADB_MDNS=0", "ADB_LOCAL_TRANSPORT_MAX_PORT=0"}
	onlyNetwork = append([]string{"ADB_USB=0"}, onlyCables...)
)

type Server struct {
	address address
	limits  []string
	end     context.CancelFunc
	ended   chan struct{}
}

func start(ctx context.Context, program, folder, name string, limits, environment []string) (*Server, error) {
	if err := Obeys(ctx, program); err != nil {
		return nil, err
	}
	dismissLeftovers(ctx, folder, name)
	chosen, err := chooseAddress(folder, name)
	if err != nil {
		return nil, fmt.Errorf("choose where the adb server of tsyn listens: %w", err)
	}
	if err := chosen.keep(); err != nil {
		chosen.tidy()
		return nil, fmt.Errorf("keep where the adb server of tsyn listens: %w", err)
	}
	life, end := context.WithCancel(context.WithoutCancel(ctx))
	server := &Server{address: chosen, limits: limits, end: end, ended: make(chan struct{})}
	command := exec.CommandContext(life, program)
	command.Args = append(command.Args, "-L", chosen.listening(), "server", "nodaemon")
	command.Env = slices.Concat(os.Environ(), limits, environment)
	if err := command.Start(); err != nil {
		end()
		chosen.tidy()
		return nil, fmt.Errorf("start the adb server of tsyn: %w", err)
	}
	go func() {
		defer close(server.ended)
		_ = command.Wait()
	}()
	if err := server.wait(ctx); err != nil {
		server.stop()
		return nil, err
	}
	return server, nil
}

func (s *Server) Socket() string {
	return s.address.reached()
}

func (s *Server) Environment() []string {
	return append([]string{"ADB_SERVER_SOCKET=" + s.Socket()}, s.limits...)
}

func (s *Server) Dial(ctx context.Context) (net.Conn, error) {
	return s.address.Dial(ctx)
}

func (s *Server) wait(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, startPatience)
	defer cancel()
	for {
		connection, err := s.Dial(ctx)
		if err == nil {
			err = connection.Close()
			if s.IsEnded() {
				return errStopped
			}
			return err
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("wait for the adb server of tsyn: %w", err)
		case <-s.ended:
			return errStopped
		case <-time.After(dialPause):
		}
	}
}

func (s *Server) stop() {
	s.end()
	<-s.ended
	s.address.tidy()
}

type Servers struct {
	program     func(ctx context.Context) (string, error)
	folder      string
	name        string
	limits      []string
	environment []string
	lingers     bool

	mutex   sync.Mutex
	running *Server
	users   int
}

func New(folder, name string, program func(ctx context.Context) (string, error), environment ...string) *Servers {
	return &Servers{program: program, folder: folder, name: name, limits: onlyNetwork, environment: environment}
}

func NewLingering(folder, name string, program func(ctx context.Context) (string, error)) *Servers {
	servers := New(folder, name, program)
	servers.lingers = true
	return servers
}

func NewForCables(folder, name string, program func(ctx context.Context) (string, error)) *Servers {
	servers := New(folder, name, program)
	servers.limits = onlyCables
	return servers
}

func (s *Servers) IsRunning() bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.running != nil
}

func (s *Servers) Hold(ctx context.Context) (*Server, func(), error) {
	program, err := s.program(ctx)
	if err != nil {
		return nil, nil, err
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.running != nil && s.running.IsEnded() {
		s.end()
	}
	if s.running == nil {
		if s.running, err = start(ctx, program, s.folder, s.name, s.limits, s.environment); err != nil {
			s.running = nil
			return nil, nil, err
		}
		s.users = 0
	}
	held := s.running
	s.users++
	return held, sync.OnceFunc(func() { s.release(held) }), nil
}

func (s *Servers) EndUnless(isNeeded func() bool) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.running != nil && s.users == 0 && !isNeeded() {
		s.end()
	}
}

func (s *Servers) DismissLeftover(ctx context.Context) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.running == nil {
		dismissLeftovers(ctx, s.folder, s.name)
	}
}

func (s *Servers) End() {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.running != nil {
		s.end()
	}
}

func (s *Servers) end() {
	s.running.stop()
	s.running = nil
}

func (s *Servers) release(held *Server) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.running != held {
		return
	}
	s.users--
	if s.users == 0 && !s.lingers {
		s.end()
	}
}

func (s *Server) IsEnded() bool {
	select {
	case <-s.ended:
		return true
	default:
		return false
	}
}
