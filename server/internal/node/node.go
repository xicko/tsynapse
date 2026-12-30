package node

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"slices"
	"sync"

	"golang.org/x/sync/errgroup"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node/comeback"
	"github.com/xicko/tsynapse/server/internal/node/logins"
	"github.com/xicko/tsynapse/server/internal/node/lookout"
	"github.com/xicko/tsynapse/server/internal/node/machine"
	"github.com/xicko/tsynapse/server/internal/node/onlookers"
	"github.com/xicko/tsynapse/server/internal/node/room"
	"github.com/xicko/tsynapse/server/internal/node/vitals"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/poke"
	"github.com/xicko/tsynapse/server/internal/version"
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
	context context.Context
	tailnet Network
	news    chan struct{}
	about   func() nodelink.Machine
	disks   *room.Watcher
	logins  *logins.Keeper
	views   *onlookers.Keeper
	before  *comeback.Keeper
	vitals  *vitals.Meter
	lookout *lookout.Keeper
	logger  *slog.Logger
	address string
	release string

	adapting sync.Mutex
	begun    bool
	finished bool

	mutex    sync.Mutex
	settings config.Node
	hub      dialer
	offers   []*offer
	linkedTo string
	unlink   context.CancelCauseFunc
	methods  map[string]nodelink.Capability
	upkeep   Upkeep
	door     door
}

func New(ctx context.Context, settings config.Node, executors []Executor, logger *slog.Logger) (*Node, error) {
	sockets, err := socketAddress(settings.HubURL)
	if err != nil {
		return nil, err
	}
	tailnet := NewTailnet(settings)
	node := &Node{
		context:  ctx,
		tailnet:  tailnet,
		news:     make(chan struct{}, 1),
		about:    sync.OnceValue(func() nodelink.Machine { return machine.Read(ctx) }),
		disks:    room.New(),
		logins:   logins.New(logger),
		views:    onlookers.New(logger),
		before:   comeback.New(settings.StateDir, logger),
		vitals:   vitals.New(logger),
		logger:   logger,
		address:  settings.HubURL,
		release:  cmp.Or(settings.Release, version.Current()),
		settings: settings,
		hub:      newDialer(settings, sockets.JoinPath("/nodes/link").String(), tailnet),
		methods:  map[string]nodelink.Capability{},
	}
	node.lookout = lookout.New(lookout.Surroundings{AskHub: node.askHub, Connected: tailnet.Connected}, lookout.DefaultPace, logger)
	for _, executor := range executors {
		for method := range executor.Handlers(nil) {
			node.methods[method] = executor.Capability()
		}
		if settings.Allows(string(executor.Capability())) {
			node.offers = append(node.offers, node.offer(executor, false))
		} else if unwanted, cares := executor.(optional); cares {
			unwanted.SwitchedOff()
		}
	}
	for _, offer := range node.offers {
		offer.first = offer.check()
	}
	for _, offer := range node.offers {
		<-offer.first.decided
	}
	return node, nil
}

type followsRestarts interface {
	FollowRestarts(before *comeback.Keeper)
}

type followsDisks interface {
	FollowDisks(disks *room.Watcher)
}

func (n *Node) offer(executor Executor, isNew bool) *offer {
	if follows, cares := executor.(followsRestarts); cares {
		follows.FollowRestarts(n.before)
	}
	if follows, cares := executor.(followsDisks); cares {
		follows.FollowDisks(n.disks)
	}
	made := newOffer(n.context, executor, n.logger, n.tell)
	made.isNew = isNew
	return made
}

func (n *Node) tell() {
	poke.Send(n.news)
}

func (n *Node) current() []*offer {
	n.mutex.Lock()
	defer n.mutex.Unlock()
	return slices.Clone(n.offers)
}

func (n *Node) find(capability nodelink.Capability) *offer {
	for _, offer := range n.current() {
		if offer.capability() == capability {
			return offer
		}
	}
	return nil
}

func (n *Node) Busy() string {
	for _, offer := range n.current() {
		if working, canBeBusy := offer.executor.(busy); canBeBusy {
			if reason := working.Busy(); reason != "" {
				return reason
			}
		}
	}
	return ""
}

func (n *Node) Run(ctx context.Context) error {
	n.begin()
	var watching sync.WaitGroup
	watching.Go(func() { n.logins.Run(ctx) })
	watching.Go(func() { n.views.Run(ctx) })
	watching.Go(func() { n.lookout.Run(ctx) })
	watching.Go(func() { n.before.Run(ctx) })
	watching.Go(func() {
		n.disks.FindWhatGrew(ctx, func() bool { return n.find(nodelink.CapabilityTerminal) != nil })
	})
	KeepLinked(ctx, n.tailnet, n.logger, n.connect)
	watching.Wait()
	n.adapting.Lock()
	defer n.adapting.Unlock()
	n.finished = true
	n.finish()
	return nil
}

func (n *Node) begin() {
	n.adapting.Lock()
	defer n.adapting.Unlock()
	n.begun = true
	for _, offer := range n.current() {
		offer.begin()
	}
}

func (n *Node) finish() {
	var group sync.WaitGroup
	for _, offer := range n.current() {
		group.Go(func() {
			offer.end(nil)
			offer.close()
			offer.group.Wait()
		})
	}
	group.Wait()
}

func (n *Node) connect(ctx context.Context) error {
	n.mutex.Lock()
	hub := n.hub
	n.mutex.Unlock()
	connection, device, err := hub.dial(ctx)
	if errors.Is(err, errAnotherDevice) {
		if err := n.follow(ctx, hub); err != nil {
			return err
		}
		connection, device, err = hub.dial(ctx)
	}
	if err != nil {
		return err
	}
	ctx, unlink := context.WithCancelCause(ctx)
	defer unlink(nil)
	if !n.meet(device, unlink) {
		return errors.Join(errAnotherDevice, connection.CloseNow())
	}
	n.lookout.Linked()
	defer n.lookout.Unlinked()
	reached := &link{device: device}
	group, ctx := errgroup.WithContext(ctx)
	runs := &runs{ctx: ctx, group: group, hub: reached, logger: n.logger, restarts: map[nodelink.Capability]context.CancelFunc{}}
	handlers := n.handlers(reached)
	handlers[nodelink.MethodTrust] = runs.trustChanged
	handlers[nodelink.MethodRelease] = n.releaseChanged
	handlers[nodelink.MethodVitals] = n.vitals.Answer
	handlers[nodelink.MethodLookout] = n.lookout.Take
	handlers[nodelink.MethodHubLeaves] = n.lookout.HubLeaves
	reached.peer = nodelink.NewPeer(connection, "n", handlers, n.logger)
	reports := &updateReports{upkeep: n.upkeep, hub: reached, greeted: make(chan struct{}), logger: n.logger}
	disks := &diskReports{hub: reached, look: n.disks.Look, greeted: make(chan struct{}), logger: n.logger}
	seen := &loginReports{hub: reached, logins: n.logins, greeted: make(chan struct{}), logger: n.logger}
	views := &viewReports{hub: reached, views: n.views, greeted: make(chan struct{}), logger: n.logger}
	away := &awayReports{hub: reached, lookout: n.lookout, greeted: make(chan struct{})}
	missing := &missingReports{hub: reached, keeper: n.before, greeted: make(chan struct{}), logger: n.logger}

	var ended error
	group.Go(func() error {
		ended = reached.peer.Run(ctx)
		return ended
	})
	group.Go(func() error {
		n.remember(ctx, hub, device)
		return nil
	})
	group.Go(func() error {
		announced := &announcer{node: n, hub: reached, run: runs.start, reports: reports, disks: disks, logins: seen, views: views, missing: missing, away: away}
		return announced.keep(ctx)
	})
	group.Go(func() error { return reports.keep(ctx) })
	group.Go(func() error { return disks.keep(ctx) })
	group.Go(func() error { return seen.keep(ctx) })
	group.Go(func() error { return views.keep(ctx) })
	group.Go(func() error { return away.keep(ctx) })
	group.Go(func() error { return missing.keep(ctx) })
	defer reports.end()
	if err := group.Wait(); !errors.Is(err, nodelink.ErrDisconnected) {
		return err
	}
	return ended
}

func (n *Node) meet(device string, unlink context.CancelCauseFunc) bool {
	n.mutex.Lock()
	defer n.mutex.Unlock()
	if !n.hub.agrees(device) {
		return false
	}
	n.linkedTo, n.unlink = device, unlink
	return true
}

func (n *Node) isAgreed(device string) bool {
	n.mutex.Lock()
	defer n.mutex.Unlock()
	return n.hub.agrees(device)
}

func (n *Node) handlers(hub Caller) map[string]nodelink.Handler {
	handlers := map[string]nodelink.Handler{}
	for method, capability := range n.methods {
		handlers[method] = func(ctx context.Context, body json.RawMessage, stream *nodelink.Stream) (any, error) {
			offer := n.find(capability)
			if offer == nil || !n.isAgreed(HubOf(hub)) {
				return nil, turnedOff(capability)
			}
			visiting, isOpen := n.door.enter()
			if !isOpen {
				return nil, errResting
			}
			defer visiting.leave()
			return offer.serve(visiting.within(ctx), hub, method, body, stream)
		}
	}
	return handlers
}

func turnedOff(capability nodelink.Capability) error {
	return nodelink.Errorf(nodelink.CodeUnavailable, "%s is turned off on this computer", capability)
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
