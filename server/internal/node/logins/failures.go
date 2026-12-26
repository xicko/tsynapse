package logins

import (
	"net/netip"
	"regexp"
	"slices"
	"strconv"
	"time"
)

const (
	failuresWithin = 10 * time.Minute
	enoughFailures = 5
	mostNear       = 1000
	shortestCut    = 390
)

var (
	wrongPassword = regexp.MustCompile(`^Failed (?:password|keyboard-interactive/pam) for .* from (\S+) port (\d+) ssh2$`)
	gaveUp        = regexp.MustCompile(`^(?:Connection (?:closed|reset) by|Disconnected from) (?:authenticating|invalid) user (?:.* )?(\S+) port (\d+)(?: \[preauth\])?$`)
	anyPassword   = regexp.MustCompile(`^Failed (?:password|keyboard-interactive/pam) for `)
	anyEnd        = regexp.MustCompile(`^(?:Connection (?:closed|reset) by|Disconnect(?:ed from|ing)) (?:authenticating|invalid) user `)
	sentAway      = regexp.MustCompile(`^Disconnecting `)
	anySource     = regexp.MustCompile(`(\S+) port (\d+)`)

	tailscaleAddresses = netip.MustParsePrefix("100.64.0.0/10")
)

type failure struct {
	sources    []netip.AddrPort
	isPassword bool
}

func failureIn(message string, isTrimmed bool) (failure, bool) {
	isPassword := anyPassword.MatchString(message)
	if !isPassword && !anyEnd.MatchString(message) {
		return failure{}, false
	}
	if isTrimmed || len(message) >= shortestCut {
		return failure{isPassword: isPassword}, true
	}
	if found := wrongPassword.FindStringSubmatch(message); found != nil {
		from, isKnown := sourceIn(found)
		return failure{sources: []netip.AddrPort{from}, isPassword: true}, isKnown
	}
	if found := gaveUp.FindStringSubmatch(message); found != nil {
		from, isKnown := sourceIn(found)
		return failure{sources: []netip.AddrPort{from}}, isKnown
	}
	if !sentAway.MatchString(message) {
		return failure{}, false
	}
	var ended failure
	for _, found := range anySource.FindAllStringSubmatch(message, -1) {
		from, _ := sourceIn(found)
		ended.sources = append(ended.sources, from)
	}
	return ended, true
}

func sourceIn(found []string) (netip.AddrPort, bool) {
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

type source struct {
	address netip.Addr
	isFew   bool
}

var (
	outside    = source{}
	aFewNearby = source{isFew: true}
)

func (s source) counted() source {
	if s.isFew {
		return aFewNearby
	}
	return s
}

type attempts struct {
	at   []time.Time
	told int
}

func (a *attempts) last() time.Time {
	return a.at[len(a.at)-1]
}

type failures struct {
	near    map[netip.Addr]*attempts
	counted map[netip.AddrPort]time.Time
	tell    func(from source, at time.Time)
}

func newFailures(tell func(from source, at time.Time)) *failures {
	return &failures{near: map[netip.Addr]*attempts{}, counted: map[netip.AddrPort]time.Time{}, tell: tell}
}

func (f *failures) add(seen failure, at time.Time) {
	if !seen.isPassword && slices.ContainsFunc(seen.sources, func(from netip.AddrPort) bool { return f.isCounted(from, at) }) {
		return
	}
	if len(seen.sources) != 1 || !seen.sources[0].IsValid() {
		f.tell(outside, at)
		return
	}
	from := seen.sources[0]
	f.counted[from] = at
	if !isNear(from.Addr()) {
		f.tell(outside, at)
		return
	}
	f.addNear(from.Addr(), at)
}

func (f *failures) isCounted(from netip.AddrPort, at time.Time) bool {
	last, isKnown := f.counted[from]
	return isKnown && at.Sub(last) < failuresWithin
}

func (f *failures) addNear(address netip.Addr, at time.Time) {
	made, isKnown := f.near[address]
	if !isKnown {
		if len(f.near) == mostNear {
			f.forgetQuietest()
		}
		made = &attempts{}
		f.near[address] = made
	}
	var over int
	for over < len(made.at) && at.Sub(made.at[over]) > failuresWithin {
		over++
	}
	f.leave(address, made, over)
	made.at = append(made.at, at)
	if len(made.at) < enoughFailures {
		return
	}
	for _, untold := range made.at[made.told:] {
		f.tell(source{address: address}, untold)
	}
	made.told = len(made.at)
}

func (f *failures) leave(address netip.Addr, made *attempts, count int) {
	for _, at := range made.at[min(made.told, count):count] {
		f.tell(source{address: address, isFew: true}, at)
	}
	made.at, made.told = made.at[count:], max(0, made.told-count)
}

func (f *failures) forgetQuietest() {
	var quietest netip.Addr
	var last time.Time
	for address, made := range f.near {
		if !quietest.IsValid() || made.last().Before(last) {
			quietest, last = address, made.last()
		}
	}
	f.drop(quietest)
}

func (f *failures) drop(address netip.Addr) {
	made := f.near[address]
	f.leave(address, made, len(made.at))
	delete(f.near, address)
}

func (f *failures) forget(before time.Time) {
	for from, at := range f.counted {
		if at.Before(before) {
			delete(f.counted, from)
		}
	}
	for address, made := range f.near {
		if made.last().Before(before) {
			f.drop(address)
		}
	}
}
