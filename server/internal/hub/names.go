package hub

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"slices"
	"strings"

	"tailscale.com/client/local"
	"tailscale.com/ipn/ipnstate"

	"github.com/xicko/tsynapse/server/internal/config"
)

func (h *Hub) ownNames(ctx context.Context) ([]string, error) {
	self, err := thisDevice(ctx, h.tailnet)
	if err != nil {
		return nil, err
	}
	full := strings.ToLower(strings.TrimSuffix(self.DNSName, "."))
	short, _, _ := strings.Cut(full, ".")
	names := []string{full, short}
	for _, address := range self.TailscaleIPs {
		names = append(names, address.String())
	}
	return names, nil
}

func thisDevice(ctx context.Context, tailnet *local.Client) (*ipnstate.PeerStatus, error) {
	status, err := tailnet.StatusWithoutPeers(ctx)
	if err != nil {
		return nil, fmt.Errorf("ask tailscale about this computer: %w", err)
	}
	if status.Self == nil {
		return nil, errors.New("tailscale is not signed in")
	}
	if len(status.Self.TailscaleIPs) == 0 {
		return nil, errors.New("tailscale has no address yet, is it connected?")
	}
	return status.Self, nil
}

func isOnOwnAddress(settings config.Hub) bool {
	return strings.HasPrefix(settings.Listen, config.OwnTailnetAddress+":")
}

func listenAddresses(ctx context.Context, settings config.Hub, tailnet *local.Client) ([]string, error) {
	if !isOnOwnAddress(settings) {
		return []string{settings.Listen}, nil
	}
	_, port, err := net.SplitHostPort(settings.Listen)
	if err != nil {
		return nil, err
	}
	self, err := thisDevice(ctx, tailnet)
	if err != nil {
		return nil, err
	}
	own := slices.SortedStableFunc(slices.Values(self.TailscaleIPs), func(a, b netip.Addr) int { return a.BitLen() - b.BitLen() })
	addresses := make([]string, len(own))
	for index, address := range own {
		addresses[index] = net.JoinHostPort(address.String(), port)
	}
	return addresses, nil
}
