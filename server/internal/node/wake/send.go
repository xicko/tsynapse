package wake

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"slices"
	"syscall"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	discardPort = 9
	macSystem   = "darwin"
	macRefusal  = "macOS does not let tsyn use the local network. Allow tsyn under System Settings > Privacy & Security > Local Network"
)

func (e *Executor) send(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var request nodelink.WakeSend
	if err := json.Unmarshal(body, &request); err != nil {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the wake request is not valid")
	}
	packets, err := magicPackets(request)
	if err != nil {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "%v", err)
	}
	found, err := e.look(ctx)
	if err != nil {
		return nil, nodelink.Errorf(nodelink.CodeUnavailable, "the networks of this computer cannot be read: %v", err)
	}
	var failures []error
	sent := false
	for _, target := range found.outlets() {
		if len(request.Networks) > 0 && !slices.Contains(request.Networks, target.network()) {
			continue
		}
		if err := e.sendInto(ctx, target, packets); err != nil {
			failures = append(failures, err)
			continue
		}
		sent = true
	}
	failed := errors.Join(failures...)
	switch {
	case sent:
		if failed != nil {
			e.logger.Warn("send wake-on-LAN packets into every network", "error", failed)
		}
		return nodelink.WakeSent{}, nil
	case failed != nil:
		return nil, nodelink.Errorf(nodelink.CodeUnavailable, "%s", e.explain(failed))
	case len(request.Networks) > 0:
		return nodelink.WakeSent{Absent: true}, nil
	default:
		return nil, nodelink.Errorf(nodelink.CodeUnavailable, "this computer is on no network that can carry a wake-on-LAN packet")
	}
}

func (e *Executor) sendInto(ctx context.Context, target outlet, packets [][]byte) error {
	connection, err := e.open(ctx, target)
	if err != nil {
		return fmt.Errorf("open %s: %w", target.name, err)
	}
	defer func() { _ = connection.Close() }()
	for _, packet := range packets {
		if _, err := connection.Write(packet); err != nil {
			return fmt.Errorf("send through %s: %w", target.name, err)
		}
	}
	return nil
}

func (e *Executor) explain(err error) string {
	if e.system == macSystem && errors.Is(err, syscall.EHOSTUNREACH) {
		return macRefusal
	}
	return fmt.Sprintf("the wake-on-LAN packet could not be sent: %v", err)
}

func (e *Executor) askForLocalNetwork(ctx context.Context) {
	if e.system != macSystem {
		return
	}
	found, err := e.look(ctx)
	if err != nil {
		return
	}
	for _, target := range found.outlets() {
		if err := e.sendInto(ctx, target, nil); err != nil {
			e.logger.Warn("prepare to wake other computers", "error", e.explain(err))
			return
		}
	}
}

func openBroadcast(ctx context.Context, target outlet) (net.Conn, error) {
	dialer := net.Dialer{LocalAddr: net.UDPAddrFromAddrPort(netip.AddrPortFrom(target.address.Addr(), 0))}
	return dialer.DialContext(ctx, "udp4", netip.AddrPortFrom(target.broadcast(), discardPort).String())
}
