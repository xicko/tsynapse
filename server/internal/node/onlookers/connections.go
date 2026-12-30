package onlookers

import (
	"net/netip"
	"strconv"
	"strings"
)

const enoughForAPicture = 64 << 10

type connection struct {
	port uint16
	from netip.Addr
	sent int64
}

func (c connection) showsPictures() bool { return c.sent >= enoughForAPicture }

func connectionsOfMac(printed string) []connection {
	const local, remote, state, sent, columns = 3, 4, 5, 7, 8
	var open []connection
	for line := range strings.Lines(printed) {
		fields := strings.Fields(line)
		if len(fields) < columns || !strings.HasPrefix(fields[0], "tcp") || fields[state] != "ESTABLISHED" {
			continue
		}
		here, isHere := placeOnMac(fields[local])
		there, isThere := placeOnMac(fields[remote])
		bytes, err := strconv.ParseInt(fields[sent], 10, 64)
		if isHere && isThere && err == nil {
			open = append(open, connection{port: here.Port(), from: plain(there.Addr()), sent: bytes})
		}
	}
	return open
}

func placeOnMac(printed string) (netip.AddrPort, bool) {
	dot := strings.LastIndexByte(printed, '.')
	if dot < 0 {
		return netip.AddrPort{}, false
	}
	address, err := netip.ParseAddr(printed[:dot])
	port, portErr := strconv.ParseUint(printed[dot+1:], 10, 16)
	return netip.AddrPortFrom(address, uint16(port)), err == nil && portErr == nil
}

func connectionsOfLinux(printed string) []connection {
	const local, remote, columns = 2, 3, 4
	var open []connection
	for line := range strings.Lines(printed) {
		fields := strings.Fields(line)
		if len(fields) < columns {
			continue
		}
		here, isHere := placeOnLinux(fields[local])
		there, isThere := placeOnLinux(fields[remote])
		if !isHere || !isThere {
			continue
		}
		found := connection{port: here.Port(), from: plain(there.Addr())}
		for _, field := range fields[columns:] {
			if number, isSent := strings.CutPrefix(field, "bytes_acked:"); isSent {
				found.sent, _ = strconv.ParseInt(number, 10, 64)
			}
		}
		open = append(open, found)
	}
	return open
}

func placeOnLinux(printed string) (netip.AddrPort, bool) {
	colon := strings.LastIndexByte(printed, ':')
	host, _, _ := strings.Cut(printed[:max(colon, 0)], "%")
	address, err := netip.ParseAddr(strings.Trim(host, "[]"))
	port, portErr := strconv.ParseUint(printed[colon+1:], 10, 16)
	return netip.AddrPortFrom(address, uint16(port)), err == nil && portErr == nil
}

func plain(address netip.Addr) netip.Addr { return address.Unmap().WithZone("") }
