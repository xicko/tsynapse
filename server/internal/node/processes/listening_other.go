//go:build !linux

package processes

import (
	"context"
	"fmt"
	"net/netip"
	"slices"

	"github.com/shirou/gopsutil/v4/net"
)

func listening(ctx context.Context, members []Member) ([]netip.AddrPort, error) {
	connections, err := net.ConnectionsWithContext(ctx, "tcp")
	if err != nil {
		return nil, fmt.Errorf("list the open ports: %w", err)
	}
	var places []netip.AddrPort
	shared := map[uint16]bool{}
	for _, connection := range connections {
		place, isListening := placeOf(connection)
		if !isListening {
			continue
		}
		if slices.ContainsFunc(members, func(member Member) bool { return member.ID == int(connection.Pid) }) {
			places = append(places, place)
		} else {
			shared[place.Port()] = true
		}
	}
	return slices.DeleteFunc(places, func(place netip.AddrPort) bool { return shared[place.Port()] }), nil
}
