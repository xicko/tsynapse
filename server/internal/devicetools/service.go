package devicetools

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	errUnknownTool    = core.AgentRefusalError("The hub does not know this tool. It may run an older version of tsynapse.")
	errBadArguments   = core.AgentRefusalError("The hub cannot read what you asked for.")
	errNoDeviceNamed  = core.AgentRefusalError("Name the device, as list_devices gives it.")
	errUnknownDevice  = core.AgentRefusalError("There is no such device. Look at list_devices.")
	errSeveralDevices = core.AgentRefusalError("Several devices are called that. Use the first name that list_devices gives.")
)

type pace struct {
	lookAgain time.Duration
	giveUp    time.Duration
}

var defaultPace = pace{lookAgain: 2 * time.Second, giveUp: 90 * time.Second}

type Service struct {
	devices   core.Devices
	nodes     core.Nodes
	settings  core.Settings
	audit     core.Audit
	logger    *slog.Logger
	hands     core.DeviceHands
	computers core.Computers
	reader    core.NotificationReader
	rules     core.RuleSuggestions
	movers    Movers
	searches  searches
	now       func() time.Time
	pace      pace
}

type Movers struct {
	Maps      core.Maps
	Locations core.MockLocations
	Held      core.HeldPhones
}

func New(dependencies core.Dependencies, hands core.DeviceHands, computers core.Computers, reader core.NotificationReader, rules core.RuleSuggestions, movers Movers) *Service {
	return &Service{
		devices:   dependencies.Devices,
		nodes:     dependencies.Nodes,
		settings:  dependencies.Settings,
		audit:     dependencies.Audit,
		logger:    dependencies.Logger,
		hands:     hands,
		computers: computers,
		reader:    reader,
		rules:     rules,
		movers:    movers,
		searches:  searches{made: map[uuid.UUID][]time.Time{}},
		now:       dependencies.Now,
		pace:      defaultPace,
	}
}

func (s *Service) Use(ctx context.Context, asked core.DeviceAsk) (core.DeviceAnswer, error) {
	answer, err := s.use(ctx, asked)
	return answer, core.ToldToAgent(err)
}

func (s *Service) use(ctx context.Context, asked core.DeviceAsk) (core.DeviceAnswer, error) {
	switch asked.Tool {
	case nodelink.DeviceList:
		return s.list(ctx, asked)
	case nodelink.DeviceWake:
		var wanted nodelink.DeviceWakeAsk
		if json.Unmarshal(asked.Arguments, &wanted) != nil {
			return core.DeviceAnswer{}, errBadArguments
		}
		return s.wake(ctx, asked, wanted)
	case nodelink.DeviceSend:
		var wanted nodelink.DeviceSendAsk
		if json.Unmarshal(asked.Arguments, &wanted) != nil || wanted.Path == "" || wanted.Files < 0 || wanted.SizeBytes < 0 {
			return core.DeviceAnswer{}, errBadArguments
		}
		return s.send(ctx, asked, wanted)
	case nodelink.DeviceRun:
		var wanted nodelink.DeviceRunAsk
		if json.Unmarshal(asked.Arguments, &wanted) != nil {
			return core.DeviceAnswer{}, errBadArguments
		}
		return s.run(ctx, asked, wanted)
	case nodelink.DeviceNotifications:
		var wanted nodelink.DeviceNotificationsAsk
		if json.Unmarshal(asked.Arguments, &wanted) != nil {
			return core.DeviceAnswer{}, errBadArguments
		}
		return s.read(ctx, asked, wanted)
	case nodelink.DeviceRule:
		var wanted nodelink.DeviceRuleAsk
		if json.Unmarshal(asked.Arguments, &wanted) != nil {
			return core.DeviceAnswer{}, errBadArguments
		}
		return s.propose(ctx, asked, wanted)
	case nodelink.DeviceMock:
		var wanted nodelink.DeviceMockAsk
		if json.Unmarshal(asked.Arguments, &wanted) != nil {
			return core.DeviceAnswer{}, errBadArguments
		}
		return s.mock(ctx, asked, wanted)
	case nodelink.DeviceMockChange:
		var wanted nodelink.DeviceMockChangeAsk
		if json.Unmarshal(asked.Arguments, &wanted) != nil {
			return core.DeviceAnswer{}, errBadArguments
		}
		return s.changeMock(ctx, asked, wanted)
	default:
		return core.DeviceAnswer{}, errUnknownTool
	}
}

func (s *Service) known(ctx context.Context) ([]core.Device, error) {
	all, err := s.devices.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list the devices for an agent: %w", err)
	}
	var shown []core.Device
	for _, device := range all {
		if device.AgentUse != core.AgentsNever && !device.BelongsToOther {
			shown = append(shown, device)
		}
	}
	return shown, nil
}

func (s *Service) named(ctx context.Context, name string) (core.Device, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return core.Device{}, errNoDeviceNamed
	}
	known, err := s.known(ctx)
	if err != nil {
		return core.Device{}, err
	}
	for _, nameOf := range []func(core.Device) string{
		func(device core.Device) string { return device.Name },
		func(device core.Device) string { return core.ShortName(device.Name) },
		core.Device.DisplayName,
	} {
		var found []core.Device
		for _, device := range known {
			if strings.EqualFold(nameOf(device), name) {
				found = append(found, device)
			}
		}
		switch len(found) {
		case 0:
			continue
		case 1:
			return found[0], nil
		default:
			return core.Device{}, errSeveralDevices
		}
	}
	return core.Device{}, errUnknownDevice
}

func mayGoOn(device core.Device, asked core.DeviceAsk, question nodelink.AgentCrewQuestion) bool {
	return device.AgentUse == core.AgentsAllow || isApproved(asked, question)
}

func isApproved(asked core.DeviceAsk, question nodelink.AgentCrewQuestion) bool {
	return asked.Approved != nil && asked.Approved.Title == question.Title && asked.Approved.Text == question.Text
}
