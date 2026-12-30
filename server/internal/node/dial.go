package node

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"slices"
	"time"

	"github.com/coder/websocket"
	"github.com/danielgtaylor/huma/v2"
	"tailscale.com/client/local"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/node/succession"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	dialTimeout  = 10 * time.Second
	thisComputer = "localhost"
)

type tailnet interface {
	Resolve(ctx context.Context, remoteAddress string) (identity.Caller, error)
	Addresses(ctx context.Context) ([]netip.Addr, error)
}

var (
	errAnotherDevice = errors.New("another computer answers at the address of the hub")
	errLoginRefused  = errors.New("the hub does not allow the Tailscale login of this computer. Add it to TSYN_ALLOWED_LOGINS there, or its tag to TSYN_ALLOWED_TAGS")
)

type opener func(ctx context.Context, network, address string) (net.Conn, error)

type dialer struct {
	address string
	device  string
	folder  string
	tailnet tailnet
	open    opener
}

func newDialer(settings config.Node, address string, tailnet tailnet) dialer {
	return dialer{
		address: address,
		device:  settings.HubDevice,
		folder:  settings.StateDir,
		tailnet: tailnet,
		open:    besideOtherVPNs(tailnet),
	}
}

func (d dialer) agrees(device string) bool {
	return d.device == "" || d.device == device || succession.Read(d.folder, d.device).IsAt(device)
}

func (d dialer) dial(ctx context.Context) (*websocket.Conn, string, error) {
	var device string
	d.open = steadily(d.open)
	client := d.client(0, func(recognized string) { device = recognized })
	connection, response, err := websocket.Dial(ctx, d.address, &websocket.DialOptions{HTTPClient: client})
	if response != nil && response.Body != nil {
		defer func() { _ = response.Body.Close() }()
	}
	if err != nil && isLoginRefused(response) {
		return nil, "", errLoginRefused
	}
	if err != nil {
		return nil, "", fmt.Errorf("reach the hub: %w", err)
	}
	return connection, device, nil
}

func isLoginRefused(response *http.Response) bool {
	if response == nil || response.StatusCode != http.StatusForbidden {
		return false
	}
	var problem huma.ErrorModel
	return json.NewDecoder(response.Body).Decode(&problem) == nil && problem.Type == core.ProblemType(core.LoginRefused)
}

func steadily(open opener) opener {
	return func(ctx context.Context, network, address string) (net.Conn, error) {
		connection, err := open(ctx, network, address)
		if err == nil {
			nodelink.Steady(connection)
		}
		return connection, err
	}
}

func (d dialer) client(idle time.Duration, reached func(device string)) *http.Client {
	return &http.Client{
		Transport: &http.Transport{
			DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
				connection, err := d.open(ctx, network, address)
				if err != nil {
					return nil, err
				}
				device, err := d.recognize(ctx, connection.LocalAddr(), connection.RemoteAddr())
				if err != nil {
					return nil, errors.Join(err, connection.Close())
				}
				reached(device)
				return connection, nil
			},
			DisableCompression:    true,
			DisableKeepAlives:     idle == 0,
			IdleConnTimeout:       idle,
			ResponseHeaderTimeout: dialTimeout,
			TLSHandshakeTimeout:   dialTimeout,
		},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

func (d dialer) recognize(ctx context.Context, local, remote net.Addr) (string, error) {
	device, err := d.deviceAt(ctx, local, remote)
	if err != nil {
		return "", err
	}
	if !d.agrees(device) {
		return "", errAnotherDevice
	}
	return device, nil
}

func tailnetClient(settings config.Node) *local.Client {
	return &local.Client{Socket: settings.TailscaleSocket, UseSocketOnly: settings.TailscaleSocket != ""}
}

func (d dialer) deviceAt(ctx context.Context, here, there net.Addr) (string, error) {
	near, err := netip.ParseAddrPort(here.String())
	if err != nil {
		return "", fmt.Errorf("read the address of this computer: %w", err)
	}
	far, err := netip.ParseAddrPort(there.String())
	if err != nil {
		return "", fmt.Errorf("read the address of the hub: %w", err)
	}
	if far.Addr().Unmap().IsLoopback() {
		return thisComputer, nil
	}
	ctx, cancel := context.WithTimeout(ctx, dialTimeout)
	defer cancel()
	own, err := d.tailnet.Addresses(ctx)
	if err != nil {
		return "", err
	}
	if !slices.Contains(own, near.Addr().Unmap()) {
		return "", fmt.Errorf("%s is not reached through Tailscale, is it connected?", far.Addr())
	}
	hub, err := d.tailnet.Resolve(ctx, there.String())
	if errors.Is(err, identity.ErrUnknownPeer) {
		return "", fmt.Errorf("%s is not a device on the tailnet", far.Addr())
	}
	return hub.DeviceID, err
}
