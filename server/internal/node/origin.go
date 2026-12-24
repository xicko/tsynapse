package node

import (
	"context"
	"net"
	"net/netip"
	"slices"

	"tailscale.com/net/tsaddr"
)

func besideOtherVPNs(tailnet tailnet) opener {
	return func(ctx context.Context, network, address string) (net.Conn, error) {
		ctx, cancel := context.WithTimeout(ctx, dialTimeout)
		defer cancel()
		dialer := net.Dialer{}
		host, port, err := net.SplitHostPort(address)
		if err != nil {
			return nil, err
		}
		candidates := onTailnet(addressesOf(ctx, host))
		if len(candidates) == 0 {
			return dialer.DialContext(ctx, network, address)
		}
		own, err := tailnet.Addresses(ctx)
		if err != nil {
			return nil, err
		}
		from, to, found := matching(own, candidates)
		if !found {
			return dialer.DialContext(ctx, network, address)
		}
		dialer.LocalAddr = net.TCPAddrFromAddrPort(netip.AddrPortFrom(from, 0))
		return dialer.DialContext(ctx, network, net.JoinHostPort(to.String(), port))
	}
}

func addressesOf(ctx context.Context, host string) []netip.Addr {
	if address, err := netip.ParseAddr(host); err == nil {
		return []netip.Addr{address}
	}
	addresses, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil {
		return nil
	}
	return addresses
}

func onTailnet(addresses []netip.Addr) []netip.Addr {
	var found []netip.Addr
	for _, address := range addresses {
		if plain := address.Unmap(); tsaddr.IsTailscaleIP(plain) {
			found = append(found, plain)
		}
	}
	slices.SortStableFunc(found, func(a, b netip.Addr) int { return a.BitLen() - b.BitLen() })
	return found
}

func matching(own, candidates []netip.Addr) (from, to netip.Addr, found bool) {
	for _, candidate := range candidates {
		same := func(address netip.Addr) bool { return address.BitLen() == candidate.BitLen() }
		if at := slices.IndexFunc(own, same); at >= 0 {
			return own[at], candidate, true
		}
	}
	return netip.Addr{}, netip.Addr{}, false
}
