package sites

import (
	"context"
	"fmt"
	"log/slog"
	"maps"
	"net"
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	mostDoors     = 5
	closesAfter   = 30 * time.Minute
	closesAtLast  = 12 * time.Hour
	looksAgain    = time.Minute
	pathLimit     = 2000
	usualHostName = "localhost"
)

var (
	errNotServed = nodelink.Errorf(nodelink.CodeNotFound, "the agent no longer runs a page on this port")
	errStopping  = nodelink.Errorf(nodelink.CodeUnavailable, "the computer is stopping")
	errNoDoor    = nodelink.Errorf(nodelink.CodeUnavailable, "the computer cannot listen on its Tailscale address")
)

type tailnet interface {
	Resolve(ctx context.Context, remoteAddress string) (identity.Caller, error)
	HasAddress(ctx context.Context, address netip.Addr) (bool, error)
}

type Places func(ctx context.Context) ([]netip.AddrPort, error)

type Wish struct {
	SessionID string
	Port      uint16
	Path      string
	DeviceID  string
	Address   netip.Addr
	Places    Places
	Ended     <-chan struct{}
}

type view struct {
	sessionID string
	port      uint16
	deviceID  string
}

type Keeper struct {
	tailnet tailnet
	logger  *slog.Logger
	idle    time.Duration
	longest time.Duration
	looks   time.Duration
	clock   func() time.Time

	mutex   sync.Mutex
	closed  bool
	doors   map[view]*door
	cookies map[view]*cookies
}

func NewKeeper(own tailnet, logger *slog.Logger) *Keeper {
	return &Keeper{tailnet: own, logger: logger, idle: closesAfter, longest: closesAtLast, looks: looksAgain, clock: clock.Now, doors: map[view]*door{}, cookies: map[view]*cookies{}}
}

func (k *Keeper) Open(ctx context.Context, wish Wish) (string, error) {
	if _, err := placeOf(ctx, wish.Places, wish.Port); err != nil {
		return "", err
	}
	path := localPath(wish.Path)
	if !wish.Address.IsValid() {
		here := url.URL{Scheme: "http", Host: net.JoinHostPort(usualHostName, strconv.Itoa(int(wish.Port)))}
		return here.String() + path, nil
	}
	own, err := k.tailnet.HasAddress(ctx, wish.Address)
	if err != nil {
		return "", fmt.Errorf("check the address of this computer: %w", err)
	}
	if !own {
		return "", nodelink.Errorf(nodelink.CodeUnavailable, "the computer does not have the address %s any more", wish.Address)
	}
	opened, err := k.doorFor(ctx, wish)
	if err != nil {
		return "", err
	}
	select {
	case <-wish.Ended:
		k.CloseSession(wish.SessionID)
		return "", errNotServed
	default:
		return opened.invitation(path), nil
	}
}

func (k *Keeper) doorFor(ctx context.Context, wish Wish) (*door, error) {
	k.mutex.Lock()
	defer k.mutex.Unlock()
	if k.closed {
		return nil, errStopping
	}
	wanted := view{sessionID: wish.SessionID, port: wish.Port, deviceID: wish.DeviceID}
	if known := k.doors[wanted]; known != nil && known.address.Addr() == wish.Address {
		known.press()
		return known, nil
	}
	k.drop(wanted)
	for len(k.doors) >= mostDoors {
		k.drop(k.longestUnused())
	}
	set := k.cookies[wanted]
	if set == nil {
		set = &cookies{}
	}
	opened, err := k.openDoor(ctx, wish, set)
	if err != nil {
		k.logger.Warn("open a running page for a device", "error", err)
		return nil, errNoDoor
	}
	k.doors[wanted], k.cookies[wanted] = opened, set
	k.watch(wanted, opened)
	return opened, nil
}

func (k *Keeper) watch(watched view, opened *door) {
	opened.timer = time.AfterFunc(min(k.looks, opened.staysFor()), func() {
		k.mutex.Lock()
		defer k.mutex.Unlock()
		if k.doors[watched] != opened {
			return
		}
		if opened.staysFor() > 0 {
			k.watch(watched, opened)
			return
		}
		k.drop(watched)
	})
}

func (k *Keeper) longestUnused() view {
	var found view
	var earliest time.Time
	for candidate, opened := range k.doors {
		if used := opened.lastUsed(); earliest.IsZero() || used.Before(earliest) {
			found, earliest = candidate, used
		}
	}
	return found
}

func (k *Keeper) drop(dropped view) {
	if opened := k.doors[dropped]; opened != nil {
		delete(k.doors, dropped)
		opened.close()
	}
}

func (k *Keeper) Close(sessionID string, port uint16) {
	k.closeAll(func(candidate view) bool { return candidate.sessionID == sessionID && candidate.port == port })
}

func (k *Keeper) CloseSession(sessionID string) {
	k.closeAll(func(candidate view) bool { return candidate.sessionID == sessionID })
	k.mutex.Lock()
	defer k.mutex.Unlock()
	maps.DeleteFunc(k.cookies, func(candidate view, _ *cookies) bool { return candidate.sessionID == sessionID })
}

func (k *Keeper) CloseDevice(deviceID string) {
	k.closeAll(func(candidate view) bool { return candidate.deviceID == deviceID })
}

func (k *Keeper) Shut() {
	k.mutex.Lock()
	k.closed = true
	k.mutex.Unlock()
	k.closeAll(func(view) bool { return true })
}

func (k *Keeper) closeAll(isMeant func(candidate view) bool) {
	k.mutex.Lock()
	defer k.mutex.Unlock()
	for candidate := range k.doors {
		if isMeant(candidate) {
			k.drop(candidate)
		}
	}
}

func (k *Keeper) IsLookedAt(sessionID string, within time.Duration) bool {
	k.mutex.Lock()
	defer k.mutex.Unlock()
	for candidate, opened := range k.doors {
		if candidate.sessionID == sessionID && opened.unusedFor() < within {
			return true
		}
	}
	return false
}

func (k *Keeper) OpenPorts(sessionID, deviceID string) map[uint16]bool {
	k.mutex.Lock()
	defer k.mutex.Unlock()
	ports := map[uint16]bool{}
	for candidate := range k.doors {
		if candidate.sessionID == sessionID && candidate.deviceID == deviceID {
			ports[candidate.port] = true
		}
	}
	return ports
}

func placeOf(ctx context.Context, places Places, port uint16) (netip.AddrPort, error) {
	listed, err := places(ctx)
	if err != nil {
		return netip.AddrPort{}, err
	}
	at := slices.IndexFunc(listed, func(place netip.AddrPort) bool { return place.Port() == port })
	if at < 0 {
		return netip.AddrPort{}, errNotServed
	}
	return reachable(listed[at]), nil
}

func reachable(place netip.AddrPort) netip.AddrPort {
	switch place.Addr() {
	case netip.IPv4Unspecified():
		return netip.AddrPortFrom(netip.AddrFrom4([4]byte{127, 0, 0, 1}), place.Port())
	case netip.IPv6Unspecified():
		return netip.AddrPortFrom(netip.IPv6Loopback(), place.Port())
	default:
		return place
	}
}

func localPath(written string) string {
	parsed, err := url.Parse(written)
	if err != nil || len(written) > pathLimit || !strings.HasPrefix(parsed.Path, "/") || strings.HasPrefix(parsed.Path, "//") {
		return "/"
	}
	kept := url.URL{Path: parsed.Path, RawPath: parsed.RawPath, RawQuery: parsed.RawQuery, Fragment: parsed.Fragment, RawFragment: parsed.RawFragment}
	return kept.String()
}
