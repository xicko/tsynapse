package logins

import (
	"net/netip"
	"regexp"
	"strconv"
	"time"
)

const (
	failuresWithin = 10 * time.Minute
	enoughFailures = 5
	mostNear       = 1000
)

var (
	failedLine = regexp.MustCompile(`^(?:Connection (?:closed|reset) by|Disconnect(?:ed from|ing)) (?:authenticating|invalid) user (?:.* )?(\S+) port (\d+)(?:: .*)?(?: \[preauth\])?$`)

	tailscaleAddresses = netip.MustParsePrefix("100.64.0.0/10")
)

func failureIn(message string) (netip.AddrPort, bool) {
	found := failedLine.FindStringSubmatch(message)
	if found == nil {
		return netip.AddrPort{}, false
	}
	address, err := netip.ParseAddr(found[1])
	if err != nil {
		return netip.AddrPort{}, false
	}
	port, err := strconv.ParseUint(found[2], 10, 16)
	if err != nil {
		return netip.AddrPort{}, false
	}
	return netip.AddrPortFrom(address.Unmap().WithZone(""), uint16(port)), true
}

func isNear(address netip.Addr) bool {
	return address.IsPrivate() || address.IsLoopback() || address.IsLinkLocalUnicast() || tailscaleAddresses.Contains(address)
}

type attempts struct {
	at   []time.Time
	told int
}

type failures struct {
	near    map[netip.Addr]*attempts
	counted map[netip.AddrPort]time.Time
	tell    func(address netip.Addr, at time.Time)
}

func newFailures(tell func(address netip.Addr, at time.Time)) *failures {
	return &failures{near: map[netip.Addr]*attempts{}, counted: map[netip.AddrPort]time.Time{}, tell: tell}
}

func (f *failures) add(from netip.AddrPort, at time.Time) {
	if last, isCounted := f.counted[from]; isCounted && at.Sub(last) < failuresWithin {
		return
	}
	f.counted[from] = at
	if !isNear(from.Addr()) {
		f.tell(netip.Addr{}, at)
		return
	}
	made, isKnown := f.near[from.Addr()]
	if !isKnown {
		if len(f.near) == mostNear {
			return
		}
		made = &attempts{}
		f.near[from.Addr()] = made
	}
	made.add(at)
	if len(made.at) < enoughFailures {
		return
	}
	for _, untold := range made.at[made.told:] {
		f.tell(from.Addr(), untold)
	}
	made.told = len(made.at)
}

func (a *attempts) add(at time.Time) {
	var over int
	for over < len(a.at) && at.Sub(a.at[over]) > failuresWithin {
		over++
	}
	a.at, a.told = append(a.at[over:], at), max(0, a.told-over)
}

func (f *failures) forget(before time.Time) {
	for from, at := range f.counted {
		if at.Before(before) {
			delete(f.counted, from)
		}
	}
	for address, made := range f.near {
		if made.at[len(made.at)-1].Before(before) {
			delete(f.near, address)
		}
	}
}
