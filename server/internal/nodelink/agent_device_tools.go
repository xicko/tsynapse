package nodelink

import "slices"

const (
	DeviceList = "list_devices"
	DeviceWake = "wake_device"
	DeviceSend = "send_file"
)

var deviceTools = []string{DeviceList, DeviceWake, DeviceSend}

func IsDeviceTool(name string) bool {
	return slices.Contains(deviceTools, name)
}

type DeviceWakeAsk struct {
	Device string `json:"device" jsonschema:"the name of the device, as list_devices gives it"`
}

type DeviceSendAsk struct {
	Device    string `json:"device"`
	Path      string `json:"path"`
	Files     int    `json:"files,omitempty"`
	SizeBytes int64  `json:"sizeBytes"`
}

type AgentRecipient struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Connected bool   `json:"connected,omitempty"`
}
