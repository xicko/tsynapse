package identity

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"strings"

	"tailscale.com/client/local"
	"tailscale.com/client/tailscale/apitype"
	"tailscale.com/ipn"
	"tailscale.com/ipn/ipnstate"
)

type Caller struct {
	Login       string
	DisplayName string
	DeviceID    string
	DeviceName  string
	Tags        []string
}

func (c Caller) IsPerson() bool {
	return c.Login != "" && len(c.Tags) == 0
}

type Resolver interface {
	Resolve(ctx context.Context, remoteAddress string) (Caller, error)
}

var ErrUnknownPeer = errors.New("the address does not belong to a tailnet device")

type contextKey struct{}

func WithCaller(ctx context.Context, caller Caller) context.Context {
	return context.WithValue(ctx, contextKey{}, caller)
}

func FromContext(ctx context.Context) (Caller, bool) {
	caller, found := ctx.Value(contextKey{}).(Caller)
	return caller, found
}

type localClient interface {
	WhoIs(ctx context.Context, remoteAddress string) (*apitype.WhoIsResponse, error)
	StatusWithoutPeers(ctx context.Context) (*ipnstate.Status, error)
}

type Tailscale struct {
	client localClient
}

func NewTailscale(client *local.Client) Tailscale {
	return Tailscale{client: client}
}

func (t Tailscale) Resolve(ctx context.Context, remoteAddress string) (Caller, error) {
	response, err := t.client.WhoIs(ctx, remoteAddress)
	if errors.Is(err, local.ErrPeerNotFound) {
		return Caller{}, ErrUnknownPeer
	}
	if err != nil {
		return Caller{}, fmt.Errorf("ask tailscale who is calling: %w", err)
	}
	caller := Caller{
		DeviceID:   string(response.Node.StableID),
		DeviceName: strings.TrimSuffix(response.Node.Name, "."),
		Tags:       response.Node.Tags,
	}
	if !response.Node.IsTagged() {
		caller.Login = response.UserProfile.LoginName
		caller.DisplayName = response.UserProfile.DisplayName
	}
	return caller, nil
}

func (t Tailscale) Addresses(ctx context.Context) ([]netip.Addr, error) {
	status, err := t.client.StatusWithoutPeers(ctx)
	if err != nil {
		return nil, fmt.Errorf("ask tailscale for the addresses of this computer: %w", err)
	}
	return status.TailscaleIPs, nil
}

func (t Tailscale) HasAddress(ctx context.Context, address netip.Addr) (bool, error) {
	own, err := t.Addresses(ctx)
	return slices.Contains(own, address), err
}

type AwayError string

func (a AwayError) Error() string {
	return string(a)
}

const (
	errNotRunning  AwayError = "Tailscale does not run on this computer. Start it and log in there"
	errNotLoggedIn AwayError = "Tailscale is not logged in on this computer. Log in there"
	errNotApproved AwayError = "an administrator of the tailnet has to approve this computer in Tailscale"
	errTurnedOff   AwayError = "Tailscale is turned off on this computer. Connect it"
	errNotReady    AwayError = "Tailscale is not connected on this computer yet"
)

var awayStates = map[string]AwayError{
	ipn.NeedsLogin.String():       errNotLoggedIn,
	ipn.NeedsMachineAuth.String(): errNotApproved,
	ipn.Stopped.String():          errTurnedOff,
}

func (t Tailscale) Standing(ctx context.Context) (string, error) {
	status, err := t.client.StatusWithoutPeers(ctx)
	switch {
	case err == nil:
	case local.IsAccessDeniedError(err), ctx.Err() != nil:
		return "", fmt.Errorf("ask tailscale about this computer: %w", err)
	default:
		return "", errNotRunning
	}
	if status.BackendState != ipn.Running.String() {
		return "", cmp.Or(awayStates[status.BackendState], errNotReady)
	}
	return fmt.Sprint(status.TailscaleIPs), nil
}

func (t Tailscale) Connected(ctx context.Context) error {
	status, err := t.client.StatusWithoutPeers(ctx)
	if err != nil {
		return fmt.Errorf("ask tailscale about this computer: %w", err)
	}
	if status.BackendState != ipn.Running.String() || status.Self == nil || !status.Self.Online {
		return errors.New("tailscale does not reach its servers")
	}
	return nil
}

type Fixed struct {
	Caller Caller
}

func (f Fixed) Resolve(context.Context, string) (Caller, error) {
	return f.Caller, nil
}

type Policy struct {
	Logins []string
	Tags   []string
}

func (p Policy) Allows(caller Caller) bool {
	if len(caller.Tags) > 0 {
		return slices.ContainsFunc(caller.Tags, func(tag string) bool {
			return slices.Contains(p.Tags, tag)
		})
	}
	return caller.Login != "" && slices.ContainsFunc(p.Logins, func(login string) bool {
		return strings.EqualFold(login, caller.Login)
	})
}

func (t Tailscale) Self(ctx context.Context) (id, name string, err error) {
	status, err := t.client.StatusWithoutPeers(ctx)
	if err != nil {
		return "", "", fmt.Errorf("ask tailscale for this device: %w", err)
	}
	if status.Self == nil {
		return "", "", errors.New("tailscale does not know this device")
	}
	name, _, _ = strings.Cut(status.Self.DNSName, ".")
	return string(status.Self.ID), cmp.Or(name, status.Self.HostName), nil
}
