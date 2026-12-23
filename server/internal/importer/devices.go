package importer

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"math"
	"net"
	"slices"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"tailscale.com/ipn/ipnstate"

	"github.com/xicko/tsynapse/server/internal/importer/store"
	"github.com/xicko/tsynapse/server/internal/importer/tsync"
)

const (
	reasonNoDevice = "the device is not on the tailnet any more, or tsynapse does not know it yet"
	unknownDevice  = "unknown"
	addressBytes   = 6
)

type directory struct {
	stable map[string]string
	known  map[string]bool
}

func (d directory) current(id string) (string, bool) {
	target := d.nameOf(id)
	return target, d.known[target]
}

func (d directory) nameOf(id string) string {
	if id == "" {
		return unknownDevice
	}
	if target, found := d.stable[id]; found {
		return target
	}
	return id
}

type deviceConfig struct {
	batterySync bool
	alerts      bool
	macAddress  net.HardwareAddr
	adbPort     *int32
}

func (r *run) loadDevices(ctx context.Context, queries *store.Queries) error {
	ids, err := queries.ListDeviceIDs(ctx)
	if err != nil {
		return err
	}
	if len(ids) == 0 {
		return errNotReady
	}
	r.devices = directory{stable: map[string]string{}, known: map[string]bool{}}
	for _, id := range ids {
		r.devices.known[id] = true
	}
	rows, err := queries.ListDeviceConfigs(ctx)
	if err != nil {
		return err
	}
	r.configs = map[string]deviceConfig{}
	for _, row := range rows {
		r.configs[row.DeviceID] = deviceConfig{
			batterySync: row.BatterySyncEnabled, alerts: row.AlertsEnabled, macAddress: row.MacAddress, adbPort: row.AdbPort,
		}
	}
	return nil
}

func (r *run) matchDevices(ctx context.Context) error {
	status, err := r.Tailnet.Status(ctx)
	if err != nil {
		return fmt.Errorf("ask Tailscale for the devices: %w", err)
	}
	peers := []*ipnstate.PeerStatus{status.Self}
	for _, peer := range status.Peer {
		peers = append(peers, peer)
	}
	for _, peer := range peers {
		if peer != nil && peer.NodeID != 0 && peer.ID != "" {
			r.devices.stable[strconv.FormatInt(int64(peer.NodeID), 10)] = string(peer.ID)
		}
	}
	for source, target := range r.Options.Devices {
		if !r.devices.known[target] {
			return fmt.Errorf("--device %s=%s: tsynapse has no device with the id %s", source, target, target)
		}
		r.devices.stable[source] = target
	}
	return nil
}

func (o old) devices() []string {
	named := maps.Clone(o.senders)
	for _, id := range o.muted() {
		named[id] = true
	}
	for _, item := range o.configs {
		named[item.ID] = true
	}
	for _, item := range o.rules {
		named[item.DeviceID] = true
	}
	for _, item := range o.files {
		named[item.DeviceID] = true
	}
	delete(named, "")
	return slices.Sorted(maps.Keys(named))
}

func (r *run) checkDevices(found old) error {
	named := found.devices()
	r.unmatched = slices.DeleteFunc(slices.Clone(named), func(id string) bool {
		_, current := r.devices.current(id)
		return current
	})
	r.matched = len(named) - len(r.unmatched)
	if r.Options.Apply && len(named) > 0 && r.matched == 0 {
		return errNoDevice
	}
	return nil
}

func (r *run) takeConfig(ctx context.Context, item tsync.DeviceConfig) (verdict, error) {
	wanted, notes := deviceConfig{batterySync: true, alerts: true}, []string{}
	if item.BatterySync != nil {
		wanted.batterySync = *item.BatterySync
	}
	if item.MACAddress != "" {
		address, err := parseAddress(item.MACAddress)
		if err != nil {
			notes = append(notes, "the MAC address cannot be read and was left out")
		}
		wanted.macAddress = address
	}
	if port := item.ADBPort; port != nil {
		if *port < 1 || *port > math.MaxUint16 {
			notes = append(notes, "the port for adb is not possible and was left out")
		} else {
			wanted.adbPort = new(int32(*port))
		}
	}
	decision, err := r.fillConfig(ctx, kindDevices, item.ID, wanted)
	if decision.reason == "" {
		decision.notes = notes
	}
	return decision, err
}

func (r *run) takeMuted(ctx context.Context, id string) (verdict, error) {
	return r.fillConfig(ctx, kindMuted, id, deviceConfig{batterySync: true})
}

func (r *run) fillConfig(ctx context.Context, kind, id string, wanted deviceConfig) (verdict, error) {
	target, known := r.devices.current(id)
	if !known {
		return skipped(reasonNoDevice), nil
	}
	present, stored := r.configs[target]
	if !stored {
		present = deviceConfig{batterySync: true, alerts: true}
	}
	filled, changed := present.filledFrom(wanted)
	if r.queries == nil {
		r.configs[target] = filled
		if changed {
			return verdict{outcome: outcomeImported}, nil
		}
		return verdict{outcome: outcomePresent}, nil
	}
	outcome, err := r.queries.ImportDeviceConfig(ctx, store.ImportDeviceConfigParams{
		Kind:               kind,
		SourceID:           id,
		DeviceID:           target,
		BatterySyncEnabled: wanted.batterySync,
		AlertsEnabled:      wanted.alerts,
		MacAddress:         wanted.macAddress,
		AdbPort:            wanted.adbPort,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return skipped(reasonNoDevice), nil
	}
	return verdict{outcome: outcome}, err
}

func (c deviceConfig) filledFrom(wanted deviceConfig) (filled deviceConfig, changed bool) {
	filled = c
	filled.batterySync = c.batterySync && wanted.batterySync
	filled.alerts = c.alerts && wanted.alerts
	if c.macAddress == nil {
		filled.macAddress = wanted.macAddress
	}
	if c.adbPort == nil {
		filled.adbPort = wanted.adbPort
	}
	changed = filled.batterySync != c.batterySync || filled.alerts != c.alerts ||
		(c.macAddress == nil) != (filled.macAddress == nil) || (c.adbPort == nil) != (filled.adbPort == nil)
	return filled, changed
}

func parseAddress(text string) (net.HardwareAddr, error) {
	digits := strings.Map(func(letter rune) rune {
		if strings.ContainsRune(":-. ", letter) {
			return -1
		}
		return letter
	}, strings.TrimSpace(text))
	if len(digits) != 2*addressBytes {
		return nil, errors.New("not a MAC address")
	}
	pairs := make([]string, 0, addressBytes)
	for index := 0; index < len(digits); index += 2 {
		pairs = append(pairs, digits[index:index+2])
	}
	address, err := net.ParseMAC(strings.Join(pairs, ":"))
	if err != nil {
		return nil, err
	}
	if !slices.ContainsFunc(address, func(part byte) bool { return part != 0 }) {
		return nil, errors.New("an empty MAC address")
	}
	return address, nil
}
