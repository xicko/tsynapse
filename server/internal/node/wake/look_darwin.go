package wake

import (
	"context"
	"fmt"
	"net/netip"
	"os/exec"
	"syscall"

	routing "golang.org/x/net/route"

	"github.com/xicko/tsynapse/server/internal/printed"
)

func look(ctx context.Context) (survey, error) {
	interfaces, err := systemInterfaces()
	if err != nil {
		return survey{}, fmt.Errorf("list the network interfaces: %w", err)
	}
	ports, err := printed.Answer(exec.CommandContext(ctx, "/usr/sbin/networksetup", "-listallhardwareports"))
	if err != nil {
		return survey{}, fmt.Errorf("list the network cards: %w", err)
	}
	details, err := printed.Answer(exec.CommandContext(ctx, "/sbin/ifconfig", "-v"))
	if err != nil {
		return survey{}, fmt.Errorf("read what kind the network cards are: %w", err)
	}
	table, err := routing.FetchRIB(syscall.AF_INET, routing.RIBTypeRoute, 0)
	if err != nil {
		return survey{}, fmt.Errorf("read the routes: %w", err)
	}
	messages, err := routing.ParseRIB(routing.RIBTypeRoute, table)
	if err != nil {
		return survey{}, fmt.Errorf("understand the routes: %w", err)
	}
	gateways, neighbours := readRoutes(messages)
	return survey{
		cards:      parseHardwarePorts(string(ports), string(details), interfaces),
		interfaces: interfaces,
		gateways:   gateways,
		neighbours: neighbours,
	}, nil
}

func readRoutes(messages []routing.Message) ([]gateway, []neighbour) {
	var gateways []gateway
	var neighbours []neighbour
	for _, message := range messages {
		found, isRoute := message.(*routing.RouteMessage)
		if !isRoute || len(found.Addrs) <= syscall.RTAX_NETMASK {
			continue
		}
		destination, isAddress := found.Addrs[syscall.RTAX_DST].(*routing.Inet4Addr)
		if !isAddress {
			continue
		}
		address := netip.AddrFrom4(destination.IP)
		switch next := found.Addrs[syscall.RTAX_GATEWAY].(type) {
		case *routing.Inet4Addr:
			if address.IsUnspecified() && isEmptyMask(found.Addrs[syscall.RTAX_NETMASK]) {
				gateways = append(gateways, gateway{link: found.Index, address: netip.AddrFrom4(next.IP)})
			}
		case *routing.LinkAddr:
			if len(next.Addr) == macAddressLength {
				neighbours = append(neighbours, neighbour{link: found.Index, address: address, hardware: next.Addr})
			}
		}
	}
	return gateways, neighbours
}

func isEmptyMask(mask routing.Addr) bool {
	bits, isAddress := mask.(*routing.Inet4Addr)
	return !isAddress || netip.AddrFrom4(bits.IP).IsUnspecified()
}
