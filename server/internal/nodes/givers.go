package nodes

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
)

const (
	giversSetting   = "TSYN_TRUST_FROM"
	controlledPhone = "tsynapse controls this phone from another device, so a program there could allow this in your place. Try again a minute after that ends"
)

var phoneSystems = []string{"android", "ios"}

func isPhone(device core.Device) bool {
	return slices.Contains(phoneSystems, strings.ToLower(device.OS))
}

type givers struct {
	group      string
	devices    []string
	manyLogins bool
}

func newGivers(settings config.Hub) givers {
	return givers{
		group:      settings.TrustFrom.Group,
		devices:    settings.TrustFrom.Devices,
		manyLogins: len(settings.AllowedLogins) > 1,
	}
}

func (g givers) areNobody() bool {
	return g.group == config.TrustFromNone
}

func (g givers) areKnownByID() bool {
	return len(g.devices) > 0
}

func (s *Service) WhyNotGiver(ctx context.Context, caller identity.Caller) (string, error) {
	from := s.trust.from
	switch {
	case len(caller.Tags) > 0 || caller.Login == "" || caller.DeviceID == "":
		return "only a person can allow this, and this device has no owner", nil
	case from.areNobody():
		return fmt.Sprintf("%s=none on the hub turns this off", giversSetting), nil
	}
	isForTests, err := s.testPhones.IsTestPhone(ctx, caller.DeviceID)
	if err != nil {
		return "", err
	}
	switch {
	case isForTests:
		return "this phone is for tests by agents, so an agent could allow this in your place. Turn that off first, or use another phone", nil
	case s.dependencies.Devices.IsControlled(caller.DeviceID):
		return controlledPhone, nil
	case from.areKnownByID():
		if !slices.Contains(from.devices, caller.DeviceID) {
			return fmt.Sprintf("%s on the hub does not name this device", giversSetting), nil
		}
		return "", nil
	case from.group == config.TrustFromAny:
		return "", nil
	case from.group == "" && from.manyLogins:
		return fmt.Sprintf("several people may use this hub, so %s on the hub has to name the devices that may allow this", giversSetting), nil
	}
	return s.whyNotPhone(ctx, caller.DeviceID)
}

func (s *Service) whyNotPhone(ctx context.Context, deviceID string) (string, error) {
	device, err := s.dependencies.Devices.Find(ctx, deviceID)
	if errors.Is(err, core.ErrNotFound) {
		device, err = core.Device{}, nil
	}
	if err != nil {
		return "", fmt.Errorf("find the device that wants to allow something: %w", err)
	}
	if !isPhone(device) {
		return fmt.Sprintf("only a phone or tablet can allow this. %s on the hub changes that", giversSetting), nil
	}
	isNode, err := s.queries.HasLinked(ctx, deviceID)
	if err != nil {
		return "", fmt.Errorf("find out if a device is a node: %w", err)
	}
	if isNode {
		return fmt.Sprintf("this device is a computer of this hub itself. %s on the hub can name it", giversSetting), nil
	}
	return "", nil
}
