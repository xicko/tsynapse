package nodelink

import "slices"

const (
	DeviceList          = "list_devices"
	DeviceWake          = "wake_device"
	DeviceSend          = "send_file"
	DeviceRun           = "run_command"
	DeviceNotifications = "read_notifications"

	MostNotificationsRead = 20
)

var deviceTools = []string{DeviceList, DeviceWake, DeviceSend, DeviceRun, DeviceNotifications}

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

type DeviceRunAsk struct {
	Device  string   `json:"device" jsonschema:"the name of the computer, as list_devices gives it"`
	Folder  string   `json:"folder,omitempty" jsonschema:"where the command runs on that computer. Without it, the home folder"`
	Command []string `json:"command" jsonschema:"the program and its arguments, each on its own. No shell reads them, so for a pipe give sh, -c and the line"`
	Seconds int      `json:"seconds,omitempty" jsonschema:"how long the command may take, up to 600. Without it, 120"`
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
