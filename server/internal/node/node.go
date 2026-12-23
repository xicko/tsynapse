package node

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net/url"
	"runtime"
	"slices"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/version"
)

const helloTimeout = 10 * time.Second

type Caller interface {
	Call(ctx context.Context, method string, parameters, result any) error
}

type Executor interface {
	Capability() nodelink.Capability
	Available(ctx context.Context) error
	Handlers(hub Caller) map[string]nodelink.Handler
	Run(ctx context.Context, hub Caller) error
}

type watcher interface {
	Watch(ctx context.Context)
}

type closer interface {
	Close()
}

type optional interface {
	SwitchedOff()
}

type Node struct {
	hub       dialer
	executors []Executor
	logger    *slog.Logger
}

func New(ctx context.Context, settings config.Node, executors []Executor, logger *slog.Logger) (*Node, error) {
	sockets, err := socketAddress(settings.HubURL)
	if err != nil {
		return nil, err
	}
	node := &Node{
		hub:    dialer{address: sockets.JoinPath("/nodes/link").String(), device: settings.HubDevice, tailnet: NewTailnet(settings)},
		logger: logger,
	}
	for _, executor := range executors {
		if !slices.Contains(settings.Capabilities, string(executor.Capability())) {
			if unwanted, cares := executor.(optional); cares {
				unwanted.SwitchedOff()
			}
			continue
		}
		if err := executor.Available(ctx); err != nil {
			logger.Warn("a capability is off", "capability", executor.Capability(), "reason", err)
			continue
		}
		node.executors = append(node.executors, executor)
	}
	return node, nil
}

func (n *Node) Run(ctx context.Context) error {
	watching := n.watch(ctx)
	defer watching.Wait()
	defer n.close()
	KeepLinked(ctx, n.logger, n.connect)
	return nil
}

func (n *Node) watch(ctx context.Context) *sync.WaitGroup {
	var group sync.WaitGroup
	for _, executor := range n.executors {
		if running, watches := executor.(watcher); watches {
			group.Go(func() { running.Watch(ctx) })
		}
	}
	return &group
}

func (n *Node) close() {
	var group sync.WaitGroup
	for _, executor := range n.executors {
		if running, holds := executor.(closer); holds {
			group.Go(running.Close)
		}
	}
	group.Wait()
}

func (n *Node) connect(ctx context.Context) error {
	connection, device, err := n.hub.dial(ctx)
	if err != nil {
		return err
	}
	hub := &link{device: device}
	handlers := map[string]nodelink.Handler{}
	hello := nodelink.Hello{Version: version.Current(), OS: runtime.GOOS, Arch: runtime.GOARCH, Capabilities: []nodelink.Capability{}}
	for _, executor := range n.executors {
		hello.Capabilities = append(hello.Capabilities, executor.Capability())
		maps.Copy(handlers, executor.Handlers(hub))
	}
	hub.peer = nodelink.NewPeer(connection, "n", handlers, n.logger)

	group, ctx := errgroup.WithContext(ctx)
	group.Go(func() error { return hub.peer.Run(ctx) })
	group.Go(func() error {
		greeting, cancel := context.WithTimeout(ctx, helloTimeout)
		defer cancel()
		if err := hub.Call(greeting, nodelink.MethodHello, hello, nil); err != nil {
			return fmt.Errorf("greet the hub: %w", err)
		}
		ReportLinked(n.logger, device, hello.Capabilities)
		for _, executor := range n.executors {
			group.Go(func() error { return executor.Run(ctx, hub) })
		}
		return nil
	})
	return group.Wait()
}

type link struct {
	peer   *nodelink.Peer
	device string
}

func (l *link) Hub() string {
	return l.device
}

func HubOf(caller Caller) string {
	if known, isNamed := caller.(interface{ Hub() string }); isNamed {
		return known.Hub()
	}
	return ""
}

func (l *link) Call(ctx context.Context, method string, parameters, result any) error {
	return l.peer.Call(ctx, method, parameters, result)
}

func socketAddress(hubURL string) (*url.URL, error) {
	parsed, err := url.Parse(hubURL)
	if err != nil {
		return nil, fmt.Errorf("TSYN_HUB_URL: %w", err)
	}
	switch parsed.Scheme {
	case "http":
		parsed.Scheme = "ws"
	case "https":
		parsed.Scheme = "wss"
	default:
		return nil, errors.New("TSYN_HUB_URL must start with http:// or https://")
	}
	return parsed.JoinPath("/api/v1"), nil
}
