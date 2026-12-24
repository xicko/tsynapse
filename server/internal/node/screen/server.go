package screen

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"sync"
	"time"
)

const (
	startPatience = 5 * time.Second
	dialPause     = 20 * time.Millisecond
	stopPatience  = time.Second

	socketFile = "unix"
)

var errServerStopped = errors.New("the adb server of the screen stopped")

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

type ownServer struct {
	address address
	end     context.CancelFunc
	ended   chan struct{}
}

func startServer(ctx context.Context, program, folder string) (*ownServer, error) {
	chosen, err := chooseAddress(folder)
	if err != nil {
		return nil, fmt.Errorf("choose where the adb server of the screen listens: %w", err)
	}
	life, end := context.WithCancel(context.WithoutCancel(ctx))
	server := &ownServer{address: chosen, end: end, ended: make(chan struct{})}
	server.dismissLeftover(ctx)
	command := exec.CommandContext(life, program)
	command.Args = append(command.Args, "-L", chosen.socket(), "server", "nodaemon")
	command.Env = append(os.Environ(), "ADB_BURST_MODE=1", "ADB_USB=0", "ADB_MDNS=0")
	if err := command.Start(); err != nil {
		end()
		server.tidy()
		return nil, fmt.Errorf("start the adb server of the screen: %w", err)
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

func (s *ownServer) Dial(ctx context.Context) (net.Conn, error) {
	return (&net.Dialer{}).DialContext(ctx, s.address.network, s.address.path)
}

func (s *ownServer) wait(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, startPatience)
	defer cancel()
	for {
		connection, err := s.Dial(ctx)
		if err == nil {
			return connection.Close()
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("wait for the adb server of the screen: %w", err)
		case <-s.ended:
			return errServerStopped
		case <-time.After(dialPause):
		}
	}
}

func (s *ownServer) stop() {
	s.end()
	<-s.ended
	s.tidy()
}

func (s *ownServer) dismissLeftover(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, stopPatience)
	defer cancel()
	if connection, err := send(ctx, s, "host:kill"); err == nil {
		_ = connection.Close()
	}
	s.removeSocket()
}

func (s *ownServer) removeSocket() {
	if s.address.network == socketFile {
		_ = os.Remove(s.address.path)
	}
}

func (s *ownServer) tidy() {
	s.removeSocket()
	if s.address.folder != "" {
		_ = os.Remove(s.address.folder)
	}
}

type servers struct {
	program func(ctx context.Context) (string, error)
	folder  string

	mutex   sync.Mutex
	running *ownServer
	users   int
}

func (s *servers) hold(ctx context.Context) (Server, func(), error) {
	program, err := s.program(ctx)
	if err != nil {
		return nil, nil, err
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.running != nil && s.running.isEnded() {
		s.running = nil
	}
	if s.running == nil {
		if s.running, err = startServer(ctx, program, s.folder); err != nil {
			s.running = nil
			return nil, nil, err
		}
		s.users = 0
	}
	held := s.running
	s.users++
	return held, sync.OnceFunc(func() { s.release(held) }), nil
}

func (s *servers) release(held *ownServer) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.running != held {
		return
	}
	s.users--
	if s.users == 0 {
		held.stop()
		s.running = nil
	}
}

func (s *ownServer) isEnded() bool {
	select {
	case <-s.ended:
		return true
	default:
		return false
	}
}
