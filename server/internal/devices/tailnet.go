package devices

import (
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"strings"
	"time"

	"tailscale.com/ipn/ipnstate"

	"github.com/xicko/tsynapse/server/internal/devices/store"
)

const (
	runningState  = "Running"
	mullvadSuffix = ".mullvad.ts.net"
)

func readTailnet(status *ipnstate.Status, online isOnline, now time.Time) ([]store.Device, error) {
	if status.BackendState != runningState {
		return nil, fmt.Errorf("tailscale is not running, its state is %q", status.BackendState)
	}
	if status.Self == nil || status.Self.ID == "" {
		return nil, errors.New("tailscale does not know this computer yet")
	}
	if !status.Self.Online {
		return nil, errors.New("tailscale is not connected to its control server")
	}
	devices := []store.Device{toStored(status, status.Self, online, now)}
	seen := map[string]bool{devices[0].ID: true}
	for _, key := range status.Peers() {
		device := toStored(status, status.Peer[key], online, now)
		if seen[device.ID] || !isDevice(status.Peer[key], device) {
			continue
		}
		seen[device.ID] = true
		devices = append(devices, device)
	}
	return devices, nil
}

func isDevice(peer *ipnstate.PeerStatus, device store.Device) bool {
	return device.ID != "" && !peer.ShareeNode && !strings.HasSuffix(device.Name, mullvadSuffix)
}

func toStored(status *ipnstate.Status, peer *ipnstate.PeerStatus, online isOnline, now time.Time) store.Device {
	device := store.Device{
		ID:         string(peer.ID),
		Name:       strings.TrimSuffix(peer.DNSName, "."),
		Hostname:   peer.HostName,
		Os:         peer.OS,
		Addresses:  append([]netip.Addr{}, peer.TailscaleIPs...),
		Tags:       []string{},
		Online:     online(peer),
		LastSeenAt: storedTime(peer.LastSeen),
		JoinedAt:   storedTime(peer.Created),
		IsExitNode: peer.ExitNodeOption,

		OfferedNetworks: offeredNetworks(peer),
	}
	if device.Name == "" {
		device.Name = peer.HostName
	}
	if peer.IsTagged() {
		device.Tags = peer.Tags.AsSlice()
	} else {
		device.OwnerLogin = status.User[peer.UserID].LoginName
	}
	if device.Online {
		device.LastSeenAt = storedTime(now)
	}
	if peer.KeyExpiry != nil {
		device.KeyExpiresAt = storedTime(*peer.KeyExpiry)
	}
	device.KeyExpired = peer.Expired || (device.KeyExpiresAt != nil && !device.KeyExpiresAt.After(now))
	return device
}

func offeredNetworks(peer *ipnstate.PeerStatus) []netip.Prefix {
	offered := []netip.Prefix{}
	if peer.PrimaryRoutes == nil {
		return offered
	}
	for _, network := range peer.PrimaryRoutes.All() {
		if network.Bits() > 0 {
			offered = append(offered, network)
		}
	}
	slices.SortFunc(offered, netip.Prefix.Compare)
	return offered
}

func storedTime(value time.Time) *time.Time {
	if value.IsZero() {
		return nil
	}
	value = value.UTC().Truncate(time.Microsecond)
	return &value
}

func sameDevice(stored, observed store.Device) bool {
	return stored.Name == observed.Name &&
		stored.Hostname == observed.Hostname &&
		stored.Os == observed.Os &&
		stored.OwnerLogin == observed.OwnerLogin &&
		stored.Online == observed.Online &&
		slices.Equal(stored.Addresses, observed.Addresses) &&
		slices.Equal(stored.Tags, observed.Tags) &&
		slices.Equal(stored.OfferedNetworks, observed.OfferedNetworks) &&
		stored.IsExitNode == observed.IsExitNode &&
		sameTime(stored.JoinedAt, observed.JoinedAt) &&
		sameTime(stored.KeyExpiresAt, observed.KeyExpiresAt) &&
		stored.KeyExpired == observed.KeyExpired &&
		(observed.Online || observed.LastSeenAt == nil || sameTime(stored.LastSeenAt, observed.LastSeenAt))
}

func sameTime(first, second *time.Time) bool {
	if first == nil || second == nil {
		return first == second
	}
	return first.Equal(*second)
}
