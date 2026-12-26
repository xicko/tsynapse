package processes

import (
	"cmp"
	"context"
	"net/netip"
	"slices"
	"strings"
	"syscall"

	"github.com/shirou/gopsutil/v4/net"
)

const listens = "LISTEN"

func Listening(ctx context.Context, members []Member) ([]netip.AddrPort, error) {
	if len(members) == 0 {
		return nil, nil
	}
	places, err := listening(ctx, members)
	slices.SortFunc(places, func(a, b netip.AddrPort) int {
		return cmp.Or(cmp.Compare(a.Port(), b.Port()), a.Addr().Compare(b.Addr()))
	})
	return slices.Compact(places), err
}

func placeOf(connection net.ConnectionStat) (place netip.AddrPort, listening bool) {
	if connection.Status != listens || connection.Laddr.Port == 0 || connection.Laddr.Port > 1<<16-1 {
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
