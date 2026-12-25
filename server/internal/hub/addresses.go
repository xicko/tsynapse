package hub

import (
	"net"
	"net/netip"
	"strings"

	"tailscale.com/net/tsaddr"
)

const usualWebPort = "80"

func (h *Hub) answerAt(listeners []net.Listener) {
	addresses := []string{}
	for _, listener := range listeners {
		at, err := netip.ParseAddrPort(listener.Addr().String())
		if err == nil && tsaddr.IsTailscaleIP(at.Addr()) {
			addresses = append(addresses, "http://"+at.String())
		}
	}
	h.answers.Store(&addresses)
}

func (h *Hub) addresses() []string {
	if known := h.answers.Load(); known != nil {
		return *known
	}
	return []string{}
}

func ownOrigins(names []string, listen string) []string {
	_, port, err := net.SplitHostPort(listen)
	if err != nil {
		return nil
	}
	var origins []string
	for _, name := range names {
		if name != "" {
			origins = append(origins, originAt(name, port))
		}
	}
	return origins
}

func originAt(name, port string) string {
	host := net.JoinHostPort(name, port)
	if port == usualWebPort {
		host = strings.TrimSuffix(host, ":"+port)
	}
	return "http://" + host
}
