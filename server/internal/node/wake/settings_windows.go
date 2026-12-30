package wake

import (
	"context"
	"errors"
	"strconv"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	capabilitiesSize = 76

	onlyPresent     = 0x20000000
	onlyWakeEnabled = 0x08000000

	wakesFromDeviceStates = 0x000000f0
	wakesFromSystemStates = 0x00f00000

	mostDevices       = 4096
	longestDeviceName = 1024
)

var (
	powerLibrary    = windows.NewLazySystemDLL("powrprof.dll")
	getCapabilities = powerLibrary.NewProc("GetPwrCapabilities")
	openDeviceList  = powerLibrary.NewProc("DevicePowerOpen")
	listDevices     = powerLibrary.NewProc("DevicePowerEnumDevices")
	closeDeviceList = powerLibrary.NewProc("DevicePowerClose")
)

type windowsHere struct{}

func readSettings(ctx context.Context, wired *card) []nodelink.WakeCheck {
	return append(windowsChecks(windowsHere{}, wired), checkLogin(TailscaleNeedsSomeoneIn(ctx, "")))
}

func checkLogin(needsSomeone bool) nodelink.WakeCheck {
	if needsSomeone {
		return nodelink.WakeCheck{Name: nodelink.WakeCheckLogin, State: nodelink.WakeCheckLimited}
	}
	return nodelink.WakeCheck{Name: nodelink.WakeCheckLogin, State: nodelink.WakeCheckOK}
}

func obstaclesHere(wired card) []Obstacle {
	return windowsObstacles(windowsHere{}, wired)
}

func (windowsHere) Subkeys(path string) []string {
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, path, registry.ENUMERATE_SUB_KEYS)
	if err != nil {
		return nil
	}
	defer key.Close()
	names, _ := key.ReadSubKeyNames(-1)
	return names
}

func (windowsHere) Text(path, name string) (string, bool) {
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, path, registry.QUERY_VALUE)
	if err != nil {
		return "", false
	}
	defer key.Close()
	text, _, err := key.GetStringValue(name)
	if errors.Is(err, registry.ErrUnexpectedType) {
		number, _, err := key.GetIntegerValue(name)
		return strconv.FormatUint(number, 10), err == nil
	}
	return text, err == nil
}

func (windowsHere) Number(path, name string) (uint64, bool) {
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, path, registry.QUERY_VALUE)
	if err != nil {
		return 0, false
	}
	defer key.Close()
	number, _, err := key.GetIntegerValue(name)
	return number, err == nil
}

func (windowsHere) PowerCapabilities() []byte {
	var capabilities [capabilitiesSize]byte
	if getCapabilities.Find() != nil {
		return nil
	}
	if done, _, _ := getCapabilities.Call(uintptr(unsafe.Pointer(&capabilities))); byte(done) == 0 {
		return nil
	}
	return capabilities[:]
}

func (windowsHere) DevicesThatWake(allowed bool) []string {
	if errors.Join(openDeviceList.Find(), listDevices.Find(), closeDeviceList.Find()) != nil {
		return nil
	}
	if done, _, _ := openDeviceList.Call(0); byte(done) == 0 {
		return nil
	}
	defer func() { _, _, _ = closeDeviceList.Call() }()
	filter := uintptr(onlyPresent)
	if allowed {
		filter |= onlyWakeEnabled
	}
	var names []string
	for index := range uintptr(mostDevices) {
		var name [longestDeviceName]uint16
		size := uint32(unsafe.Sizeof(name))
		done, _, _ := listDevices.Call(
			index,
			filter,
			wakesFromDeviceStates|wakesFromSystemStates,
			uintptr(unsafe.Pointer(&name)),
			uintptr(unsafe.Pointer(&size)),
		)
		if byte(done) == 0 {
			break
		}
		names = append(names, windows.UTF16ToString(name[:]))
	}
	return names
}
