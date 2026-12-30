package onlookers

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"slices"
	"strings"
	"time"

	"github.com/shirou/gopsutil/v4/process"

	"github.com/xicko/tsynapse/server/internal/node/adb/ownserver"
	"github.com/xicko/tsynapse/server/internal/node/adb/usual"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	serverOfScrcpy  = "com.genymobile.scrcpy.Server"
	shownByTsynapse = "tsynapse-screen-"
	onlyWatches     = "control=false"

	askAddresses  = "shell:ip -o addr show"
	longestAnswer = 64 << 10
	askPatience   = 5 * time.Second
)

type shownPhone struct {
	serial      string
	onlyWatches bool
	since       time.Time
}

type phones struct {
	list  func(ctx context.Context) ([]shownPhone, error)
	ask   func(ctx context.Context, serial string) ([]netip.Addr, error)
	known map[string][]netip.Addr
}

func newPhones() *phones {
	return &phones{list: listShown, ask: askUsual(usual.Find()), known: map[string][]netip.Addr{}}
}

func (p *phones) look(ctx context.Context) ([]nodelink.ScreenView, error) {
	shown, err := p.list(ctx)
	if err != nil {
		return nil, err
	}
	known := map[string][]netip.Addr{}
	var views []nodelink.ScreenView
	var failure error
	for _, one := range shown {
		addresses := p.known[one.serial]
		if len(addresses) == 0 {
			if addresses, err = p.addressesOf(ctx, one.serial); err != nil {
				failure = errors.Join(failure, err)
				continue
			}
		}
		known[one.serial] = addresses
		views = append(views, nodelink.ScreenView{Way: nodelink.WayScrcpy, Phone: addresses, OnlyWatches: one.onlyWatches, Since: one.since})
	}
	p.known = known
	return views, failure
}

func (p *phones) addressesOf(ctx context.Context, serial string) ([]netip.Addr, error) {
	if place, err := netip.ParseAddrPort(serial); err == nil && !place.Addr().IsLoopback() {
		return []netip.Addr{place.Addr().Unmap().WithZone("")}, nil
	}
	ctx, cancel := context.WithTimeout(ctx, askPatience)
	defer cancel()
	return p.ask(ctx, serial)
}

func listShown(ctx context.Context) ([]shownPhone, error) {
	running, err := process.ProcessesWithContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("list the programs: %w", err)
	}
	var shown []shownPhone
	for _, one := range running {
		name, err := one.NameWithContext(ctx)
		if err != nil || strings.TrimSuffix(strings.ToLower(name), ".exe") != "adb" {
			continue
		}
		arguments, err := one.CmdlineSliceWithContext(ctx)
		if err != nil {
			continue
		}
		phone, isShown := shownBy(arguments)
		if !isShown {
			continue
		}
		if began, err := one.CreateTimeWithContext(ctx); err == nil {
			phone.since = time.UnixMilli(began)
		}
		shown = append(shown, phone)
	}
	return shown, nil
}

func shownBy(arguments []string) (shownPhone, bool) {
	command := strings.Join(arguments, " ")
	if !strings.Contains(command, serverOfScrcpy) || strings.Contains(command, shownByTsynapse) {
		return shownPhone{}, false
	}
	at := slices.Index(arguments, "-s")
	if at < 0 || at+1 >= len(arguments) {
		return shownPhone{}, false
	}
	return shownPhone{serial: arguments[at+1], onlyWatches: slices.Contains(strings.Fields(command), onlyWatches)}, true
}

func askUsual(server ownserver.Dialer) func(ctx context.Context, serial string) ([]netip.Addr, error) {
	return func(ctx context.Context, serial string) ([]netip.Addr, error) {
		connection, err := ownserver.Send(ctx, server, "host:transport:"+serial)
		if err != nil {
			return nil, fmt.Errorf("reach a phone that is shown here: %w", err)
		}
		defer func() { _ = connection.Close() }()
		defer ownserver.CloseWith(ctx, connection)()
		return addressesFrom(connection)
	}
}

func addressesFrom(phone net.Conn) ([]netip.Addr, error) {
	if err := ownserver.Request(phone, askAddresses); err != nil {
		return nil, fmt.Errorf("ask a phone for its addresses: %w", err)
	}
	answer, err := io.ReadAll(io.LimitReader(phone, longestAnswer))
	if err != nil {
		return nil, fmt.Errorf("read the addresses of a phone: %w", err)
	}
	var found []netip.Addr
	for line := range strings.Lines(string(answer)) {
		fields := strings.Fields(line)
		if len(fields) < 4 || !strings.HasPrefix(fields[2], "inet") {
			continue
		}
		network, _, _ := strings.Cut(fields[3], "/")
		address, err := netip.ParseAddr(network)
		if err == nil && address.IsGlobalUnicast() && len(found) < nodelink.MostPhoneAddresses {
			found = append(found, address)
		}
	}
	if len(found) == 0 {
		return nil, errNoAddress
	}
	return found, nil
}

var errNoAddress = errors.New("a phone that is shown here has no address")
