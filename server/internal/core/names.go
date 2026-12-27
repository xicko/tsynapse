package core

import (
	"context"
	"strings"

	"github.com/xicko/tsynapse/server/internal/identity"
)

func ShortName(name string) string {
	label, _, _ := strings.Cut(name, ".")
	if label == "" {
		return name
	}
	return label
}

func (d Device) DisplayName() string {
	if d.OwnName != "" {
		return d.OwnName
	}
	return ShortName(d.Name)
}

func CallerName(ctx context.Context, devices Devices, caller identity.Caller) string {
	if device, err := devices.Find(ctx, caller.DeviceID); err == nil && device.DisplayName() != "" {
		return device.DisplayName()
	}
	return ShortName(caller.DeviceName)
}

func NameOf(ctx context.Context, devices Devices, deviceID string) string {
	if device, err := devices.Find(ctx, deviceID); err == nil {
		return device.DisplayName()
	}
	return deviceID
}
