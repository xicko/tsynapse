package node

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net/url"
	"slices"
	"sync"

	"golang.org/x/sync/errgroup"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node/machine"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type Caller interface {
	Call(ctx context.Context, method string, parameters, result any) error
}

type Executor interface {
	Capability() nodelink.Capability
	Available(ctx context.Context) error
	Handlers(hub Caller) map[string]nodelink.Handler
	Run(ctx context.Context, hub Caller) error
}

type Node struct {
	hub    dialer
	offers []*offer
	checks []*check
	news   chan struct{}
	about  func() nodelink.Machine
	logger *slog.Logger
}

func New(ctx context.Context, settings config.Node, executors []Executor, logger *slog.Logger) (*Node, error) {
	sockets, err := socketAddress(settings.HubURL)
	if err != nil {
		return nil, err
	}
	node := &Node{
		hub:    dialer{address: sockets.JoinPath("/nodes/link").String(), device: settings.HubDevice, tailnet: NewTailnet(settings)},
		news:   make(chan struct{}, 1),
		about:  sync.OnceValue(func() nodelink.Machine { return machine.Read(ctx) }),
		logger: logger,
	}
	for _, executor := range executors {
		if slices.Contains(settings.Capabilities, string(executor.Capability())) {
			node.offers = append(node.offers, newOffer(executor, logger, node.tell))
		} else if unwanted, cares := executor.(optional); cares {
			unwanted.SwitchedOff()
		}
	}
	for _, offer := range node.offers {
		node.checks = append(node.checks, offer.check(ctx))
	}
	for _, check := range node.checks {
		<-check.decided
	}
	return node, nil
}

func (n *Node) tell() {
	select {
	case n.news <- struct{}{}:
	default:
	}
}

func (n *Node) Run(ctx context.Context) error {
	var watching sync.WaitGroup
	for index, offer := range n.offers {
		go offer.follow(ctx, n.checks[index])
		watching.Go(func() { offer.watch(ctx) })
	}
	defer watching.Wait()
	defer n.close()
	KeepLinked(ctx, n.logger, n.connect)
	return nil
}

func (n *Node) close() {
	var group sync.WaitGroup
	for _, offer := range n.offers {
		group.Go(offer.close)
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
	for _, offer := range n.offers {
		maps.Copy(handlers, offer.handlers(hub))
	}
	group, ctx := errgroup.WithContext(ctx)
	runs := &runs{ctx: ctx, group: group, hub: hub, logger: n.logger, restarts: map[nodelink.Capability]context.CancelFunc{}}
	handlers[nodelink.MethodTrust] = runs.trustChanged
	hub.peer = nodelink.NewPeer(connection, "n", handlers, n.logger)

	group.Go(func() error { return hub.peer.Run(ctx) })
	group.Go(func() error {
		announced := &announcer{node: n, hub: hub, run: runs.start}
		return announced.keep(ctx)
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
