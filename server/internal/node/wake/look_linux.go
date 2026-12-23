package wake

import (
	"context"
	"encoding/binary"
	"fmt"
	"net"
	"os"
	"syscall"
)

const permanentAddress = 54

func look(context.Context) (survey, error) {
	interfaces, err := systemInterfaces()
	if err != nil {
		return survey{}, fmt.Errorf("list the network interfaces: %w", err)
	}
	routes, err := os.ReadFile("/proc/net/route")
	if err != nil {
		return survey{}, fmt.Errorf("read the routes: %w", err)
	}
	neighbours, err := os.ReadFile("/proc/net/arp")
	if err != nil {
		return survey{}, fmt.Errorf("read the neighbours: %w", err)
	}
	return survey{
		cards:      parseNetworkClass(os.DirFS("/sys/class/net"), permanentAddresses()),
		interfaces: interfaces,
		gateways:   parseRouteTable(string(routes), binary.NativeEndian, interfaces),
		neighbours: parseNeighbours(string(neighbours), interfaces),
	}, nil
}

func permanentAddresses() map[int]net.HardwareAddr {
	addresses := map[int]net.HardwareAddr{}
	table, err := syscall.NetlinkRIB(syscall.RTM_GETLINK, syscall.AF_UNSPEC)
	if err != nil {
		return addresses
	}
	messages, err := syscall.ParseNetlinkMessage(table)
	if err != nil {
		return addresses
	}
	for _, message := range messages {
		if message.Header.Type != syscall.RTM_NEWLINK || len(message.Data) < syscall.SizeofIfInfomsg {
			continue
		}
		link := int(binary.NativeEndian.Uint32(message.Data[4:]))
		attributes, err := syscall.ParseNetlinkRouteAttr(&message)
		if err != nil {
			continue
		}
		for _, attribute := range attributes {
			if attribute.Attr.Type == permanentAddress && len(attribute.Value) == macAddressLength {
				addresses[link] = attribute.Value
			}
		}
	}
	return addresses
}
