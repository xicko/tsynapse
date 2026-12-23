package wake

import (
	"encoding/binary"
	"net"
	"net/netip"
	"strconv"
	"strings"
)

const everywhere = "00000000"

func parseRouteTable(table string, order binary.ByteOrder, interfaces []networkInterface) []gateway {
	var gateways []gateway
	for line := range strings.Lines(table) {
		fields := strings.Fields(line)
		if len(fields) < 8 || fields[1] != everywhere || fields[7] != everywhere || fields[2] == everywhere {
			continue
		}
		link, listed := linkNamed(interfaces, fields[0])
		stored, err := strconv.ParseUint(fields[2], 16, 32)
		if !listed || err != nil {
			continue
		}
		var address [4]byte
		order.PutUint32(address[:], uint32(stored))
		gateways = append(gateways, gateway{link: link, address: netip.AddrFrom4(address)})
	}
	return gateways
}

func parseNeighbours(table string, interfaces []networkInterface) []neighbour {
	var neighbours []neighbour
	for line := range strings.Lines(table) {
		fields := strings.Fields(line)
		if len(fields) != 6 {
			continue
		}
		address, addressErr := netip.ParseAddr(fields[0])
		hardware, hardwareErr := net.ParseMAC(fields[3])
		link, listed := linkNamed(interfaces, fields[5])
		if addressErr != nil || hardwareErr != nil || !listed || fields[2] == "0x0" {
			continue
		}
		neighbours = append(neighbours, neighbour{link: link, address: address, hardware: hardware})
	}
	return neighbours
}
