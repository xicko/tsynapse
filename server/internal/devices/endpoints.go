package devices

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/netip"
	"slices"

	"tailscale.com/client/local"

	"github.com/xicko/tsynapse/server/internal/devices/store"
)

const usualNetworkBits = 24

var (
	publicIPv6   = netip.MustParsePrefix("2000::/3")
	carrierRange = netip.MustParsePrefix("100.64.0.0/10")
	largestRange = netip.MustParsePrefix("10.0.0.0/8")
	usualRanges  = []netip.Prefix{
		netip.MustParsePrefix("192.168.0.0/16"),
		netip.MustParsePrefix("172.16.0.0/12"),
		largestRange,
	}

	virtualNetworks = []netip.Prefix{
		netip.MustParsePrefix("10.0.2.0/24"),
		netip.MustParsePrefix("10.37.129.0/24"),
		netip.MustParsePrefix("10.88.0.0/16"),
		netip.MustParsePrefix("10.211.55.0/24"),
		netip.MustParsePrefix("192.168.56.0/24"),
		netip.MustParsePrefix("192.168.64.0/24"),
		netip.MustParsePrefix("192.168.65.0/24"),
		netip.MustParsePrefix("192.168.122.0/24"),
	}
)

func (s *Service) endpointsOf(ctx context.Context, address netip.Addr) ([]netip.AddrPort, error) {
	who, err := s.dependencies.Tailnet.WhoIs(ctx, address.String())
	if errors.Is(err, local.ErrPeerNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("ask tailscale where a device is: %w", err)
	}
	return who.Node.Endpoints, nil
}

type home struct {
	address netip.Addr
	network netip.Prefix
	router  string
	onCard  bool
	sure    bool
}

func (h home) shares(other home) bool {
	return h.address != other.address &&
		(h.sure || other.sure) &&
		(h.network.Contains(other.address) || other.network.Contains(h.address))
}

type whereabouts struct {
	public []netip.Addr
	links  []netip.Addr
	homes  []home
}

func readEndpoints(endpoints []netip.AddrPort, cards []store.DeviceCard, isPhone bool) whereabouts {
	var found whereabouts
	var private []netip.Addr
	for _, endpoint := range endpoints {
		address := endpoint.Addr().Unmap()
		switch {
		case address.Is4() && address.IsPrivate():
			private = withAddress(private, address)
		case isPublicIPv4(address):
			found.public = withAddress(found.public, address)
		case publicIPv6.Contains(address):
			found.links = withAddress(found.links, address)
		}
	}
	found.homes = homesOnCards(private, cards)
	if len(found.homes) == 0 {
		found.homes = likelyHomes(private, isPhone)
	}
	return found
}

func isPublicIPv4(address netip.Addr) bool {
	return address.Is4() && address.IsGlobalUnicast() && !address.IsPrivate() && !carrierRange.Contains(address)
}

func withAddress(known []netip.Addr, address netip.Addr) []netip.Addr {
	if slices.Contains(known, address) {
		return known
	}
	return append(known, address)
}

func homesOnCards(private []netip.Addr, cards []store.DeviceCard) []home {
	var homes []home
	for _, card := range cards {
		if slices.Contains(private, card.Address) {
			homes = append(homes, home{address: card.Address, network: card.Network, router: card.RouterMacAddress.String(), onCard: true, sure: true})
		}
	}
	return homes
}

func likelyHomes(private []netip.Addr, isPhone bool) []home {
	var homes []home
	for _, address := range private {
		if isVirtual(address) {
			continue
		}
		mayBeCarrier := isPhone && largestRange.Contains(address)
		homes = append(homes, home{address: address, network: networkAround(address), sure: !mayBeCarrier})
	}
	slices.SortStableFunc(homes, func(first, second home) int {
		return cmp.Compare(rankOf(first.address), rankOf(second.address))
	})
	return homes
}

func isVirtual(address netip.Addr) bool {
	parts := address.As4()
	belongsToHost := parts[3] == 1
	isDocker := parts[0] == 172 && parts[1] >= 17 && parts[1] <= 31 && parts[2] == 0
	return belongsToHost || isDocker || slices.ContainsFunc(virtualNetworks, func(network netip.Prefix) bool { return network.Contains(address) })
}

func rankOf(address netip.Addr) int {
	return slices.IndexFunc(usualRanges, func(usual netip.Prefix) bool { return usual.Contains(address) })
}

func networkAround(address netip.Addr) netip.Prefix {
	return netip.PrefixFrom(address, usualNetworkBits).Masked()
}

func shareLink(first, second []netip.Addr) bool {
	const linkBits = 64
	return slices.ContainsFunc(first, func(own netip.Addr) bool {
		link := netip.PrefixFrom(own, linkBits)
		return slices.ContainsFunc(second, func(theirs netip.Addr) bool { return theirs != own && link.Contains(theirs) })
	})
}
