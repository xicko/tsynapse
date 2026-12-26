package nodelink

import "slices"

const (
	DeviceList = "list_devices"
	DeviceWake = "wake_device"
)

var deviceTools = []string{DeviceList, DeviceWake}

func IsDeviceTool(name string) bool {
	return slices.Contains(deviceTools, name)
}

type DeviceWakeAsk struct {
	Device string `json:"device" jsonschema:"the name of the device, as list_devices gives it"`
}
