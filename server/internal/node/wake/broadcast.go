package wake

import (
	"context"
	"fmt"
	"net"
	"net/netip"
)

const discardPort = 9

type route struct {
	source      netip.Addr
	destination netip.AddrPort
}

func systemRoutes() ([]route, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("list the network interfaces: %w", err)
	}
	var routes []route
	for _, candidate := range interfaces {
		if addresses, err := candidate.Addrs(); err == nil {
			routes = append(routes, broadcastRoutes(candidate.Flags, addresses)...)
		}
	}
	return routes, nil
}

func broadcastRoutes(flags net.Flags, addresses []net.Addr) []route {
	if flags&net.FlagUp == 0 || flags&net.FlagLoopback != 0 || flags&net.FlagBroadcast == 0 {
		return nil
	}
	var routes []route
	for _, address := range addresses {
		prefix, err := netip.ParsePrefix(address.String())
		if err != nil || !prefix.Addr().Is4() || prefix.Bits() > 30 {
			continue
		}
		routes = append(routes, route{
			source:      prefix.Addr(),
			destination: netip.AddrPortFrom(broadcastAddress(prefix), discardPort),
		})
	}
	return routes
}

func broadcastAddress(prefix netip.Prefix) netip.Addr {
	address := prefix.Addr().As4()
	mask := net.CIDRMask(prefix.Bits(), 32)
	for index := range address {
		address[index] |= ^mask[index]
	}
	return netip.AddrFrom4(address)
}

func sendPackets(ctx context.Context, target route, packets [][]byte) error {
	dialer := net.Dialer{LocalAddr: net.UDPAddrFromAddrPort(netip.AddrPortFrom(target.source, 0))}
	connection, err := dialer.DialContext(ctx, "udp4", target.destination.String())
	if err != nil {
		return fmt.Errorf("open a socket: %w", err)
	}
	defer func() { _ = connection.Close() }()
	for _, packet := range packets {
		if _, err := connection.Write(packet); err != nil {
			return fmt.Errorf("send a packet: %w", err)
		}
	}
	return nil
}
