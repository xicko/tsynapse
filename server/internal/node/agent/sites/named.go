package sites

import (
	"net/netip"
	"regexp"
	"slices"
	"strconv"
	"sync"
)

var localAddress = regexp.MustCompile(`(?:^|http://|\x1b\[[\d;]*m|[^\w@/.:-])(?:localhost|127\.0\.0\.1|0\.0\.0\.0|\[::1?\]):(?:\x1b\[[\d;]*m)*(\d{2,5})\b`)

type Named struct {
	mutex sync.Mutex
	ports map[uint16]bool
}

func (n *Named) Read(text string) {
	found := localAddress.FindAllStringSubmatch(text, -1)
	if len(found) == 0 {
		return
	}
	n.mutex.Lock()
	defer n.mutex.Unlock()
	if n.ports == nil {
		n.ports = map[uint16]bool{}
	}
	for _, match := range found {
		if port, err := strconv.ParseUint(match[1], 10, 16); err == nil {
			n.ports[uint16(port)] = true
		}
	}
}

func (n *Named) PortsOf(places []netip.AddrPort) []uint16 {
	n.mutex.Lock()
	defer n.mutex.Unlock()
	var ports []uint16
	for _, place := range places {
		if n.ports[place.Port()] {
			ports = append(ports, place.Port())
		}
	}
	slices.Sort(ports)
	return slices.Compact(ports)
}
