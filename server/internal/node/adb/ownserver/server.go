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

	socketFile = "unix"
)

var (
	errStopped = errors.New("the adb server of tsyn stopped")

	onlyNetwork = []string{"ADB_USB=0", "ADB_MDNS=0", "ADB_LOCAL_TRANSPORT_MAX_PORT=0"}
)

type address struct {
	network string
	path    string
	folder  string
}

func (a address) socket() string {
	if a.network == socketFile {
		return "localfilesystem:" + a.path
	}
	return "tcp:" + a.path
}

type Server struct {
	address address
	end     context.CancelFunc
	ended   chan struct{}
}

func start(ctx context.Context, program, folder, name string, environment []string) (*Server, error) {
	if err := obeys(ctx, program); err != nil {
		return nil, err
	}
	chosen, err := chooseAddress(folder, name)
	if err != nil {
		return nil, fmt.Errorf("choose where the adb server of tsyn listens: %w", err)
	}
	life, end := context.WithCancel(context.WithoutCancel(ctx))
	server := &Server{address: chosen, end: end, ended: make(chan struct{})}
	server.dismissLeftover(ctx)
	command := exec.CommandContext(life, program)
	command.Args = append(command.Args, "-L", chosen.socket(), "server", "nodaemon")
	command.Env = slices.Concat(os.Environ(), onlyNetwork, environment)
	if err := command.Start(); err != nil {
		end()
		server.tidy()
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
	return s.address.socket()
}

func (s *Server) Environment() []string {
	return append([]string{"ADB_SERVER_SOCKET=" + s.Socket()}, onlyNetwork...)
}

func (s *Server) Dial(ctx context.Context) (net.Conn, error) {
	return (&net.Dialer{}).DialContext(ctx, s.address.network, s.address.path)
}

func (s *Server) wait(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, startPatience)
	defer cancel()
	for {
		connection, err := s.Dial(ctx)
		if err == nil {
			return connection.Close()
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
	s.tidy()
}

func (s *Server) dismissLeftover(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, stopPatience)
	defer cancel()
	if connection, err := Send(ctx, s, "host:kill"); err == nil {
		_ = connection.Close()
	}
	s.removeSocket()
}

func (s *Server) removeSocket() {
	if s.address.network == socketFile {
		_ = os.Remove(s.address.path)
	}
}

func (s *Server) tidy() {
	s.removeSocket()
	if s.address.folder != "" {
		_ = os.Remove(s.address.folder)
	}
}

type Servers struct {
	program     func(ctx context.Context) (string, error)
	folder      string
	name        string
	environment []string
	lingers     bool

	mutex   sync.Mutex
	running *Server
	users   int
}

func New(folder, name string, program func(ctx context.Context) (string, error), environment ...string) *Servers {
	return &Servers{program: program, folder: folder, name: name, environment: environment}
}

func NewLingering(folder, name string, program func(ctx context.Context) (string, error)) *Servers {
	servers := New(folder, name, program)
	servers.lingers = true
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
	if s.running != nil && s.running.isEnded() {
		s.end()
	}
	if s.running == nil {
		if s.running, err = start(ctx, program, s.folder, s.name, s.environment); err != nil {
			s.running = nil
			return nil, nil, err
		}
		s.users = 0
	}
	held := s.running
	s.users++
	return held, sync.OnceFunc(func() { s.release(held) }), nil
}

func (s *Servers) EndUnused() {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.running != nil && s.users == 0 {
		s.end()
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

func (s *Server) isEnded() bool {
	select {
	case <-s.ended:
		return true
	default:
		return false
	}
}
