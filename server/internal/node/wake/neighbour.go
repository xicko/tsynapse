package wake

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"slices"
	"time"

	"tailscale.com/client/local"
	"tailscale.com/net/tsaddr"
	"tailscale.com/tailcfg"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	pingAttempts = 5
	pingPause    = time.Second
	pingTimeout  = 3 * time.Second
)

type directPath struct {
	used  netip.Addr
	named []netip.Addr
}

type tailnet struct {
	client *local.Client
}

func (t tailnet) pathTo(ctx context.Context, address netip.Addr) (directPath, error) {
	who, err := t.client.WhoIs(ctx, address.String())
	if err != nil {
		return directPath{}, fmt.Errorf("ask tailscale about a device: %w", err)
	}
	var found directPath
	for _, endpoint := range who.Node.Endpoints {
		found.named = append(found.named, endpoint.Addr().Unmap())
	}
	for attempt := range pingAttempts {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return directPath{}, ctx.Err()
			case <-time.After(pingPause):
			}
		}
		pinging, cancel := context.WithTimeout(ctx, pingTimeout)
		answer, err := t.client.Ping(pinging, address, tailcfg.PingDisco)
		cancel()
		if err != nil || answer.Err != "" {
			continue
		}
		if endpoint, err := netip.ParseAddrPort(answer.Endpoint); err == nil {
			found.used = endpoint.Addr().Unmap()
			return found, nil
		}
	}
	return found, nil
}

func (e *Executor) neighbour(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var request nodelink.WakeLook
	if err := json.Unmarshal(body, &request); err != nil || !tsaddr.IsTailscaleIP(request.Address) {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the address is not one of a device on the tailnet")
	}
	way, err := e.pathTo(ctx, request.Address)
	if err != nil {
		return nil, nodelink.Errorf(nodelink.CodeUnavailable, "%v", err)
	}
	if !way.used.IsValid() || !slices.Contains(way.named, way.used) {
		return nodelink.WakeFound{}, nil
	}
	found, err := e.look(ctx)
	if err != nil {
		return nil, nodelink.Errorf(nodelink.CodeUnavailable, "the networks of this computer cannot be read: %v", err)
	}
	card, err := found.cardAt(way.used)
	if err != nil {
		e.logger.Debug("read the network card of a neighbour", "reason", err)
		return nodelink.WakeFound{}, nil
	}
	return nodelink.WakeFound{Card: &card}, nil
}

func (s survey) cardAt(address netip.Addr) (nodelink.WakeCard, error) {
	for _, own := range s.interfaces {
		if slices.ContainsFunc(own.networks, func(network netip.Prefix) bool { return network.Addr() == address }) {
			return nodelink.WakeCard{}, errors.New("the address is one of this computer")
		}
	}
	var hardware net.HardwareAddr
	var through outlet
	for _, candidate := range s.outlets() {
		if !candidate.address.Masked().Contains(address) {
			continue
		}
		for _, known := range s.neighbours {
			if known.link != candidate.link || known.address != address {
				continue
			}
			if hardware != nil && !bytes.Equal(hardware, known.hardware) {
				return nodelink.WakeCard{}, errors.New("two devices answer at the same address")
			}
			hardware, through = known.hardware, candidate
		}
	}
	if !isBurnedIn(hardware) {
		return nodelink.WakeCard{}, errors.New("no lasting address of a network card is known for it")
	}
	answersFor := slices.ContainsFunc(s.neighbours, func(known neighbour) bool {
		return known.link == through.link && known.address != address && bytes.Equal(known.hardware, hardware)
	})
	if answersFor {
		return nodelink.WakeCard{}, errors.New("one network card answers for several addresses")
	}
	return nodelink.WakeCard{
		MACAddress: hardware.String(),
		Medium:     nodelink.MediumUnknown,
		Address:    netip.PrefixFrom(address, through.address.Bits()),
		Router:     through.router.String(),
	}, nil
}
