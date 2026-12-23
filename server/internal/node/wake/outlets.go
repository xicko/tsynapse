package wake

import (
	"net"
	"net/netip"
	"slices"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type outlet struct {
	link    int
	name    string
	address netip.Prefix
	router  net.HardwareAddr
}

func (s survey) outlets() []outlet {
	var outlets []outlet
	for _, candidate := range s.interfaces {
		if !canBroadcast(candidate.flags) {
			continue
		}
		physical := slices.ContainsFunc(s.cards, func(hardware hardwareCard) bool { return s.carries(hardware, candidate) })
		for _, address := range candidate.networks {
			router := s.routerOf(candidate.index, address)
			if isLocalNetwork(address) && (physical || len(router) > 0) {
				outlets = append(outlets, outlet{link: candidate.index, name: candidate.name, address: address, router: router})
			}
		}
	}
	return outlets
}

func (o outlet) network() nodelink.WakeNetwork {
	return nodelink.WakeNetwork{Prefix: o.address.Masked(), Router: o.router.String()}
}

func (o outlet) broadcast() netip.Addr {
	address := o.address.Addr().As4()
	mask := net.CIDRMask(o.address.Bits(), 32)
	for index := range address {
		address[index] |= ^mask[index]
	}
	return netip.AddrFrom4(address)
}
