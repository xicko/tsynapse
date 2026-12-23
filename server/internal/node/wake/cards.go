package wake

import (
	"bytes"
	"context"
	"net"
	"net/netip"
	"slices"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type hardwareCard struct {
	name    string
	medium  nodelink.CardMedium
	address net.HardwareAddr
	links   []int
}

type networkInterface struct {
	index    int
	name     string
	flags    net.Flags
	address  net.HardwareAddr
	networks []netip.Prefix
}

type gateway struct {
	link    int
	address netip.Addr
}

type neighbour struct {
	link     int
	address  netip.Addr
	hardware net.HardwareAddr
}

type survey struct {
	cards      []hardwareCard
	interfaces []networkInterface
	gateways   []gateway
	neighbours []neighbour
}

type localNetwork struct {
	address netip.Prefix
	router  net.HardwareAddr
}

type card struct {
	name     string
	medium   nodelink.CardMedium
	address  net.HardwareAddr
	networks []localNetwork
}

func readCards(ctx context.Context) ([]card, error) {
	found, err := look(ctx)
	if err != nil {
		return nil, err
	}
	return found.usable(), nil
}

func (s survey) usable() []card {
	var cards []card
	for _, hardware := range s.cards {
		if !isBurnedIn(hardware.address) {
			continue
		}
		if networks := s.networksOf(hardware); len(networks) > 0 {
			cards = append(cards, card{name: hardware.name, medium: hardware.medium, address: hardware.address, networks: networks})
		}
	}
	return cards
}

func (s survey) networksOf(hardware hardwareCard) []localNetwork {
	var found []localNetwork
	for _, candidate := range s.interfaces {
		if !s.carries(hardware, candidate) || !canBroadcast(candidate.flags) {
			continue
		}
		for _, address := range candidate.networks {
			if isLocalNetwork(address) {
				found = append(found, localNetwork{address: address, router: s.routerOf(candidate.index, address)})
			}
		}
	}
	slices.SortStableFunc(found, func(a, b localNetwork) int { return min(len(b.router), 1) - min(len(a.router), 1) })
	return found
}

func (s survey) carries(hardware hardwareCard, candidate networkInterface) bool {
	if slices.Contains(hardware.links, candidate.index) {
		return true
	}
	return len(candidate.address) > 0 && slices.ContainsFunc(s.interfaces, func(own networkInterface) bool {
		return slices.Contains(hardware.links, own.index) && bytes.Equal(own.address, candidate.address)
	})
}

func (s survey) routerOf(link int, address netip.Prefix) net.HardwareAddr {
	for _, router := range s.gateways {
		if router.link != link || !address.Masked().Contains(router.address) {
			continue
		}
		for _, known := range s.neighbours {
			if known.link == link && known.address == router.address {
				return known.hardware
			}
		}
	}
	return nil
}

func canBroadcast(flags net.Flags) bool {
	return flags&net.FlagUp != 0 && flags&net.FlagLoopback == 0 && flags&net.FlagBroadcast != 0
}

func isLocalNetwork(address netip.Prefix) bool {
	return address.Addr().Is4() && address.Bits() <= 30 && address.Addr().IsGlobalUnicast()
}

func isBurnedIn(address net.HardwareAddr) bool {
	const group, chosenLocally = 1, 2
	return len(address) == macAddressLength &&
		address[0]&(group|chosenLocally) == 0 &&
		!bytes.Equal(address, make(net.HardwareAddr, macAddressLength))
}

func systemInterfaces() ([]networkInterface, error) {
	listed, err := net.Interfaces()
	if err != nil {
		return nil, err
	}
	interfaces := make([]networkInterface, 0, len(listed))
	for _, found := range listed {
		current := networkInterface{index: found.Index, name: found.Name, flags: found.Flags, address: found.HardwareAddr}
		addresses, err := found.Addrs()
		if err != nil {
			continue
		}
		for _, address := range addresses {
			if prefix, err := netip.ParsePrefix(address.String()); err == nil {
				current.networks = append(current.networks, prefix)
			}
		}
		interfaces = append(interfaces, current)
	}
	return interfaces, nil
}

func linkNamed(interfaces []networkInterface, name string) (int, bool) {
	for _, found := range interfaces {
		if found.name == name {
			return found.index, true
		}
	}
	return 0, false
}
