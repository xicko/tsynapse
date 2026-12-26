package adb

import (
	"context"
	"encoding/json"
	"net/netip"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	listTimeout    = 10 * time.Second
	connectTimeout = 20 * time.Second

	listHeader = "List of devices attached"
	stateReady = "device"
)

var (
	deviceLine = regexp.MustCompile(`^(\S+(?: \(\d+\)\S*)?)\s+(no permissions|\S+)(.*)$`)
	modelField = regexp.MustCompile(`\smodel:(\S+)`)
	plugField  = regexp.MustCompile(`\stransport_id:(\d+)`)
)

func (e *Executor) devices(ctx context.Context, _ json.RawMessage, _ *nodelink.Stream) (any, error) {
	if !e.isSimulated && !e.phones.IsRunning() {
		return nodelink.ADBDevices{Devices: []nodelink.ADBDevice{}}, nil
	}
	devices, err := e.list(ctx)
	if err != nil {
		return nil, err
	}
	return nodelink.ADBDevices{Devices: devices}, nil
}

func (e *Executor) connect(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var request nodelink.ADBConnect
	if err := json.Unmarshal(body, &request); err != nil {
		return nil, errInvalidRequest
	}
	if address, err := netip.ParseAddrPort(request.Serial); err != nil || address.Port() == 0 {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the serial must be an address and a port")
	}
	return e.connectTo(ctx, request.Serial)
}

func (e *Executor) ConnectTo(ctx context.Context, serial string) error {
	device, err := e.connectTo(ctx, serial)
	if err == nil && device.State != stateReady {
		return nodelink.Errorf(nodelink.CodeUnavailable, "the device is %s", device.State)
	}
	return err
}

func (e *Executor) connectTo(ctx context.Context, serial string) (nodelink.ADBDevice, error) {
	defer e.connections.hold(serial)()
	device, found, err := e.find(ctx, serial)
	if err != nil {
		return nodelink.ADBDevice{}, err
	}
	if found && device.State == stateReady {
		e.connections.opened(serial)
		return device, nil
	}
	if found {
		if _, err := e.control(ctx, listTimeout, "disconnect", serial); err != nil {
			return nodelink.ADBDevice{}, err
		}
	}
	attempt, err := e.control(ctx, connectTimeout, "connect", serial)
	if err != nil {
		return nodelink.ADBDevice{}, err
	}
	device, found, err = e.find(ctx, serial)
	if err != nil {
		return nodelink.ADBDevice{}, err
	}
	if !found {
		return nodelink.ADBDevice{}, nodelink.Errorf(nodelink.CodeUnavailable, "adb could not connect: %s", reason(attempt.Output))
	}
	e.connections.opened(serial)
	return device, nil
}

func (e *Executor) find(ctx context.Context, serial string) (nodelink.ADBDevice, bool, error) {
	devices, err := e.list(ctx)
	if err != nil {
		return nodelink.ADBDevice{}, false, err
	}
	index := slices.IndexFunc(devices, func(device nodelink.ADBDevice) bool {
		return device.Serial == serial || device.Cable != "" && nodelink.OnCable(device.Cable) == serial
	})
	if index < 0 {
		return nodelink.ADBDevice{}, false, nil
	}
	return devices[index], true, nil
}

func (e *Executor) list(ctx context.Context) ([]nodelink.ADBDevice, error) {
	result, err := e.control(ctx, listTimeout, "devices", "-l")
	if err != nil {
		return nil, err
	}
	if result.ExitCode != 0 {
		return nil, nodelink.Errorf(nodelink.CodeUnavailable, "adb could not list its devices")
	}
	return parseDevices(result.Output), nil
}

func parseDevices(output string) []nodelink.ADBDevice {
	devices := []nodelink.ADBDevice{}
	_, listed, _ := strings.Cut(output, listHeader)
	for line := range strings.Lines(listed) {
		fields := deviceLine.FindStringSubmatch(strings.TrimSpace(line))
		if fields == nil || fields[1] == "*" {
			continue
		}
		device := nodelink.ADBDevice{Serial: fields[1], State: fields[2]}
		if model := modelField.FindStringSubmatch(fields[3]); model != nil {
			device.Model = strings.ReplaceAll(model[1], "_", " ")
		}
		if plugged := plugField.FindStringSubmatch(fields[3]); plugged != nil && isOnCable(device.Serial) {
			device.Cable = plugged[1]
		}
		devices = append(devices, device)
	}
	return devices
}

func isOnCable(serial string) bool {
	return !strings.Contains(serial, ":") && !strings.HasPrefix(serial, "emulator-") && !strings.Contains(serial, "._adb")
}

func reason(output string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(output), "\n")
	if index := strings.LastIndex(line, ": "); index >= 0 {
		return strings.TrimSpace(line[index+2:])
	}
	return "the device did not answer"
}
