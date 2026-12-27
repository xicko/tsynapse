package nodelink

import "slices"

const (
	DeviceList          = "list_devices"
	DeviceWake          = "wake_device"
	DeviceSend          = "send_file"
	DeviceRun           = "run_command"
	DeviceNotifications = "read_notifications"
	DeviceRule          = "propose_rule"

	MostNotificationsRead = 20
)

var deviceTools = []string{DeviceList, DeviceWake, DeviceSend, DeviceRun, DeviceNotifications, DeviceRule}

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

type DeviceRuleAsk struct {
	When        string       `json:"when" jsonschema:"what starts it: home, away, device-on, device-off, message, problem, job-done, job-failed, agent-done or tag. home and away: a phone of the owner comes home or leaves. tag: a phone is held on an NFC tag"`
	Device      string       `json:"device,omitempty" jsonschema:"for home, away, device-on and device-off: the device, as list_devices gives it. For agent-done: the computer, or none for every computer"`
	Words       string       `json:"words,omitempty" jsonschema:"for message: words that a notification has to contain"`
	Problem     string       `json:"problem,omitempty" jsonschema:"for problem: what the hub finds, such as a full disk. None for every problem. You are told what there is"`
	Job         string       `json:"job,omitempty" jsonschema:"for job-done and job-failed: the name of the job"`
	Tag         string       `json:"tag,omitempty" jsonschema:"for tag: the name of the tag"`
	Do          []DeviceDeed `json:"do" jsonschema:"one to three things to do, in this order"`
	Name        string       `json:"name,omitempty" jsonschema:"a short name. Without it, the rule is named after what it does"`
	MostPerHour int32        `json:"mostPerHour,omitempty" jsonschema:"how often it runs in an hour at most, up to 60. Without it, 6"`
}

type DeviceDeed struct {
	Kind   string `json:"kind" jsonschema:"wake, ring, run-job, message, start-agent, pause-agents or resume-agents. start-agent: a new agent without a folder gets a task and asks the owner before it does something"`
	Device string `json:"device,omitempty" jsonschema:"for wake: the computer. For ring: the phone, which needs Android. For start-agent: the computer, or none for the one that it is about, or one with room"`
	Job    string `json:"job,omitempty" jsonschema:"for run-job: the name of the job. A job can be a prompt for an agent"`
	Text   string `json:"text,omitempty" jsonschema:"for message: what the owner reads. For start-agent: its task, as one would write it to an agent. It is told what happened"`
}

type AgentRecipient struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Connected bool   `json:"connected,omitempty"`
}
