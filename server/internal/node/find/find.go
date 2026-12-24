package find

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"time"

	"tailscale.com/ipn/ipnstate"
)

const (
	usualPort   = "7420"
	answerLimit = 2 * time.Second
	atOnce      = 32
	longest     = 64 << 10
)

var ErrNotConnected = errors.New("tailscale is not connected on this computer")

type Tailnet interface {
	Status(ctx context.Context) (*ipnstate.Status, error)
}

type Hub struct {
	Name    string `json:"name"`
	Address string `json:"address"`
}

type Finder struct {
	tailnet Tailnet
	port    string
	client  *http.Client
}

func New(tailnet Tailnet) Finder {
	return Finder{tailnet: tailnet, port: usualPort, client: &http.Client{
		Timeout:       answerLimit,
		Transport:     &http.Transport{DisableKeepAlives: true},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

func (f Finder) Hubs(ctx context.Context) ([]Hub, error) {
	status, err := f.tailnet.Status(ctx)
	if err != nil {
		return nil, fmt.Errorf("ask tailscale for the devices: %w", err)
	}
	if status.Self == nil || !status.Self.Online {
		return nil, ErrNotConnected
	}
	candidates := f.candidates(status)
	answered := make([]bool, len(candidates))
	turns := make(chan struct{}, atOnce)
	var asked sync.WaitGroup
	for index, candidate := range candidates {
		asked.Go(func() {
			turns <- struct{}{}
			defer func() { <-turns }()
			answered[index] = f.isHub(ctx, candidate.Address)
		})
	}
	asked.Wait()
	hubs := []Hub{}
	known := map[string]bool{}
	for index, candidate := range candidates {
		if answered[index] && !known[candidate.device] {
			known[candidate.device] = true
			hubs = append(hubs, candidate.Hub)
		}
	}
	return hubs, ctx.Err()
}

type candidate struct {
	Hub
	device string
	at     netip.Addr
}

func (f Finder) candidates(status *ipnstate.Status) []candidate {
	devices := []*ipnstate.PeerStatus{status.Self}
	for _, device := range status.Peer {
		if device.Online && !device.ShareeNode && (device.UserID == status.Self.UserID || device.IsTagged()) {
			devices = append(devices, device)
		}
	}
	var candidates []candidate
	for _, device := range devices {
		for _, address := range device.TailscaleIPs {
			found := Hub{Name: nameOf(device), Address: "http://" + net.JoinHostPort(address.String(), f.port)}
			candidates = append(candidates, candidate{Hub: found, device: string(device.ID), at: address})
		}
	}
	slices.SortFunc(candidates, func(a, b candidate) int {
		return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.device, b.device), a.at.Compare(b.at))
	})
	return candidates
}

func nameOf(device *ipnstate.PeerStatus) string {
	name, _, _ := strings.Cut(device.DNSName, ".")
	return cmp.Or(name, device.HostName)
}

func (f Finder) isHub(ctx context.Context, address string) bool {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address+"/api/v1/settings", nil)
	if err != nil {
		return false
	}
	response, err := f.client.Do(request)
	if err != nil {
		return false
	}
	defer func() { _ = response.Body.Close() }()
	var settings struct {
		AlertsEnabled *bool `json:"alertsEnabled"`
	}
	err = json.NewDecoder(io.LimitReader(response.Body, longest)).Decode(&settings)
	return err == nil && response.StatusCode == http.StatusOK && settings.AlertsEnabled != nil
}
