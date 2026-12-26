package screen

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/netip"
	"sync"

	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/node/adb/ownserver"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	mostViews = 4

	inUse = "somebody looks at the screen of a phone"
)

var (
	errInvalidRequest = nodelink.Errorf(nodelink.CodeInvalid, "the request is not valid")
	errUnknownPhone   = nodelink.Errorf(nodelink.CodeInvalid, "the serial must be an address and a port, or name a phone on a cable")
	errTooMany        = nodelink.Errorf(nodelink.CodeUnavailable, "this computer already shows the screens of %d phones", mostViews)
)

type HoldCable func(server string) (holder ownserver.Dialer, release func(), err error)

type Screens struct {
	logger  *slog.Logger
	servers *ownserver.Servers
	cables  HoldCable

	mutex sync.Mutex
	open  int
}

func New(folder string, program func(ctx context.Context) (string, error), holdCable HoldCable, logger *slog.Logger) *Screens {
	return &Screens{logger: logger, servers: ownserver.New(folder, "screen", program, "ADB_BURST_MODE=1"), cables: holdCable}
}

func (s *Screens) Handlers(node.Caller) map[string]nodelink.Handler {
	return map[string]nodelink.Handler{nodelink.MethodADBScreen: s.show}
}

func (s *Screens) Run(ctx context.Context, _ node.Caller) error {
	s.servers.DismissLeftover(ctx)
	return nil
}

func (s *Screens) Busy() string {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.open > 0 {
		return inUse
	}
	return ""
}

func (s *Screens) Holds() string { return s.Busy() }

func (s *Screens) TurnOff() {}

func (s *Screens) Close() {}

func (s *Screens) show(ctx context.Context, body json.RawMessage, stream *nodelink.Stream) (any, error) {
	var request nodelink.ScreenOpen
	if err := json.Unmarshal(body, &request); err != nil || !request.Quality.Valid() {
		return nil, errInvalidRequest
	}
	address, err := netip.ParseAddrPort(request.Serial)
	cable, isOnCable := nodelink.CableIn(request.Serial)
	if !isOnCable && (err != nil || address.Port() == 0) {
		return nil, errUnknownPhone
	}
	if !s.enter() {
		return nil, errTooMany
	}
	defer s.leave()
	server, release, err := s.serverFor(ctx, cable, isOnCable)
	if err != nil {
		return nil, err
	}
	defer release()
	shown := phone{server: server, address: request.Serial, plug: cable.Transport}
	if err := shown.connect(ctx); err != nil {
		return nil, err
	}
	if err := stream.Send(ctx, nodelink.ScreenOutput{Accepted: true}); err != nil {
		return nil, err
	}
	return nil, newView(shown, stream, s.logger).show(ctx, request.Quality, request.Dark)
}

func (s *Screens) serverFor(ctx context.Context, cable nodelink.Cable, isOnCable bool) (server ownserver.Dialer, release func(), err error) {
	if isOnCable {
		return s.cables(cable.Server)
	}
	return s.servers.Hold(ctx)
}

func (s *Screens) enter() bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.open == mostViews {
		return false
	}
	s.open++
	return true
}

func (s *Screens) leave() {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.open--
}
