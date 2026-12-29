package coretest

import (
	"context"
	"net/netip"
	"sync"

	"tailscale.com/client/local"
	"tailscale.com/client/tailscale/apitype"
	"tailscale.com/ipn/ipnstate"
	"tailscale.com/tailcfg"
)

type Tailnet struct {
	Value     *ipnstate.Status
	Endpoints map[string][]string
	Err       error
	Reachable map[string]bool

	mutex  sync.Mutex
	asked  []string
	pinged []string
}

func (t *Tailnet) Status(context.Context) (*ipnstate.Status, error) {
	return t.Value, nil
}

func (t *Tailnet) WhoIs(_ context.Context, remoteAddress string) (*apitype.WhoIsResponse, error) {
	t.mutex.Lock()
	t.asked = append(t.asked, remoteAddress)
	t.mutex.Unlock()
	if t.Err != nil {
		return nil, t.Err
	}
	named, found := t.Endpoints[remoteAddress]
	if !found {
		return nil, local.ErrPeerNotFound
	}
	node := &tailcfg.Node{}
	for _, endpoint := range named {
		node.Endpoints = append(node.Endpoints, netip.MustParseAddrPort(endpoint))
	}
	return &apitype.WhoIsResponse{Node: node}, nil
}

func (t *Tailnet) Ping(_ context.Context, address netip.Addr, _ tailcfg.PingType) (*ipnstate.PingResult, error) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.pinged = append(t.pinged, address.String())
	if !t.Reachable[address.String()] {
		return nil, context.DeadlineExceeded
	}
	return &ipnstate.PingResult{IP: address.String()}, nil
}

func (t *Tailnet) TakePinged() []string {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	taken := t.pinged
	t.pinged = nil
	return taken
}

func (t *Tailnet) TakeAsked() []string {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	taken := t.asked
	t.asked = nil
	return taken
}
