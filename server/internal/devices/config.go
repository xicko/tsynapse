package devices

import (
	"context"
	"fmt"
	"net"
	"strings"
	"unicode"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/devices/store"
	"github.com/xicko/tsynapse/server/internal/identity"
)

func (s *Service) changeConfig(ctx context.Context, input *UpdateDeviceConfigInput) (DeviceConfig, error) {
	macAddress, err := parseMACAddress(input.Body.MACAddress)
	if err != nil {
		return DeviceConfig{}, err
	}
	whyNotMore, err := s.whyNotMore(ctx, input.Body.AgentUse)
	if err != nil {
		return DeviceConfig{}, err
	}
	if caller, _ := identity.FromContext(ctx); (input.Body.AlertsEnabled != nil || input.Body.AlwaysOn != nil) && !caller.IsPerson() {
		return DeviceConfig{}, huma.Error403Forbidden("only a person can change the alerts, and this device has no owner")
	}
	refused := false
	var previous, updated DeviceConfig
	err = pgx.BeginFunc(ctx, s.dependencies.Database, func(transaction pgx.Tx) error {
		queries := s.queries.WithTx(transaction)
		locked, err := queries.LockDevice(ctx, input.DeviceID)
		if err != nil {
			return fmt.Errorf("lock a device: %w", err)
		}
		if locked == 0 {
			return core.ErrNotFound
		}
		row, err := queries.GetDevice(ctx, input.DeviceID)
		if err != nil {
			return fmt.Errorf("read a device: %w", err)
		}
		previous = toConfig(row)
		applyConfig(&row, input, macAddress)
		updated = toConfig(row)
		if updated == previous {
			return nil
		}
		if refused = whyNotMore != "" && givesAgentsMore(previous.AgentUse, updated.AgentUse); refused {
			return huma.Error403Forbidden(whyNotMore)
		}
		if !updated.BatterySyncEnabled {
			if err := queries.ForgetBatteryLevels(ctx, input.DeviceID); err != nil {
				return fmt.Errorf("forget how a battery went: %w", err)
			}
		}
		return queries.StoreDeviceConfig(ctx, store.StoreDeviceConfigParams{
			DeviceID:           input.DeviceID,
			BatterySyncEnabled: row.BatterySyncEnabled,
			AlertsEnabled:      row.AlertsEnabled,
			MacAddress:         row.MacAddress,
			AdbPort:            row.AdbPort,
			Name:               row.OwnName,
			AgentUse:           row.AgentUse,
			AlwaysOn:           row.AlwaysOn,
			Character:          row.Character,
			Language:           row.Language,
		})
	})
	if refused {
		s.recordAgentUse(ctx, input.DeviceID, updated.AgentUse, core.Refused)
	}
	if err != nil {
		return DeviceConfig{}, fmt.Errorf("change a device config: %w", err)
	}
	if updated != previous {
		s.publishUpdate(input.DeviceID)
	}
	if updated.AgentUse != previous.AgentUse {
		s.recordAgentUse(ctx, input.DeviceID, updated.AgentUse, core.Succeeded)
	}
	return updated, nil
}

func parseMACAddress(text *string) (net.HardwareAddr, error) {
	if text == nil || *text == "" {
		return nil, nil
	}
	address, err := net.ParseMAC(*text)
	if err != nil {
		return nil, huma.Error422UnprocessableEntity("the MAC address must use one separator, like 00:00:5e:00:53:01")
	}
	return address, nil
}

func applyConfig(row *store.GetDeviceRow, input *UpdateDeviceConfigInput, macAddress net.HardwareAddr) {
	if name := input.Body.Name; name != nil {
		row.OwnName = storedName(*name)
	}
	if enabled := input.Body.BatterySyncEnabled; enabled != nil {
		row.BatterySyncEnabled = *enabled
	}
	if enabled := input.Body.AlertsEnabled; enabled != nil {
		row.AlertsEnabled = *enabled
	}
	if use := input.Body.AgentUse; use != nil {
		row.AgentUse = *use
	}
	if chosen := input.Body.AlwaysOn; chosen != nil {
		row.AlwaysOn = storedAlwaysOn(*chosen)
	}
	if character := input.Body.Character; character != nil {
		row.Character = *character
	}
	if tag := input.Body.Language; tag != nil {
		row.Language = *tag
	}
	if input.Body.MACAddress != nil {
		row.MacAddress = macAddress
	}
	if input.Body.ADBPort != nil {
		row.AdbPort = storedPort(*input.Body.ADBPort)
	}
}

func storedName(name string) *string {
	words := strings.FieldsFunc(name, func(character rune) bool {
		return unicode.IsSpace(character) || unicode.IsControl(character)
	})
	if len(words) == 0 {
		return nil
	}
	return new(strings.Join(words, " "))
}

func storedPort(port int) *int32 {
	if port <= 0 || port > 65535 {
		return nil
	}
	return new(int32(port))
}

func toConfig(row store.GetDeviceRow) DeviceConfig {
	config := DeviceConfig{
		BatterySyncEnabled: row.BatterySyncEnabled,
		AlertsEnabled:      row.AlertsEnabled,
		MACAddress:         row.MacAddress.String(),
		AgentUse:           row.AgentUse,
		AlwaysOn:           shownAlwaysOn(row.AlwaysOn),
		Character:          row.Character,
		Language:           row.Language,
	}
	if row.OwnName != nil {
		config.Name = *row.OwnName
	}
	if row.AdbPort != nil {
		config.ADBPort = int(*row.AdbPort)
	}
	return config
}
