//go:build !linux

package processes

import (
	"context"
	"fmt"
	"math"
	"net/netip"
	"slices"
	"strings"
	"syscall"

	"github.com/shirou/gopsutil/v4/net"
)

const listens = "LISTEN"

func listening(ctx context.Context, members []Member) (listeners, error) {
	connections, err := net.ConnectionsWithContext(ctx, "tcp")
	if err != nil {
		return listeners{}, fmt.Errorf("list the open ports: %w", err)
	}
	var found listeners
	for _, connection := range connections {
		if place, isListening := placeOf(connection); isListening {
			found.add(place, slices.ContainsFunc(members, func(member Member) bool { return member.ID == int(connection.Pid) }))
		}
	}
	return found, nil
}

func placeOf(connection net.ConnectionStat) (place netip.AddrPort, isListening bool) {
	if connection.Status != listens || connection.Laddr.Port == 0 || connection.Laddr.Port > math.MaxUint16 {
		return netip.AddrPort{}, false
	}
	written := strings.Trim(connection.Laddr.IP, "[]")
	if written == "*" {
		written = netip.IPv4Unspecified().String()
		if connection.Family == syscall.AF_INET6 {
			written = netip.IPv6Unspecified().String()
		}
	}
	address, err := netip.ParseAddr(written)
	if err != nil {
		return netip.AddrPort{}, false
	}
	return netip.AddrPortFrom(address.Unmap(), uint16(connection.Laddr.Port)), true
}
