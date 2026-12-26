package processes

import (
	"context"
	"fmt"
	"math"
	"net/netip"
	"os"

	"github.com/shirou/gopsutil/v4/net"
)

func listening(ctx context.Context, members []Member) ([]netip.AddrPort, error) {
	own, err := os.Readlink("/proc/self/ns/net")
	if err != nil {
		return nil, fmt.Errorf("find the network of this program: %w", err)
	}
	var places []netip.AddrPort
	for _, member := range members {
		if member.ID < 1 || member.ID > math.MaxInt32 {
			continue
		}
		if network, err := os.Readlink(fmt.Sprintf("/proc/%d/ns/net", member.ID)); err != nil || network != own {
			continue
		}
		connections, err := net.ConnectionsPidWithoutUidsWithContext(ctx, "tcp", int32(member.ID))
		if err != nil {
			continue
		}
		for _, connection := range connections {
			if place, isListening := placeOf(connection); isListening {
				places = append(places, place)
			}
		}
	}
	return places, ctx.Err()
}
