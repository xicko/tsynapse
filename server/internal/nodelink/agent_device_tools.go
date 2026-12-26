package nodelink

import "slices"

const (
	DeviceList          = "list_devices"
	DeviceWake          = "wake_device"
	DeviceSend          = "send_file"
	DeviceNotifications = "read_notifications"

	MostNotificationsRead = 20
)

var deviceTools = []string{DeviceList, DeviceWake, DeviceSend, DeviceNotifications}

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

type DeviceNotificationsAsk struct {
	Device string `json:"device,omitempty" jsonschema:"the name of one device, as list_devices gives it. Without it, all devices"`
	App    string `json:"app,omitempty" jsonschema:"the name of an app, or a part of it"`
	Words  string `json:"words,omitempty" jsonschema:"words that are in the sender, in the name of the chat or in the text"`
	Since  string `json:"since,omitempty" jsonschema:"what came at this time or later, such as 2026-01-31T18:30:00+01:00. Without it, what came in 24 hours"`
	Before string `json:"before,omitempty" jsonschema:"what came before this time. An answer names the time to go on from. Without it, until now"`
	Most   int    `json:"most,omitempty" jsonschema:"how many at most, from 1 to 20. Without it, 10"`
}

type AgentRecipient struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Connected bool   `json:"connected,omitempty"`
}
