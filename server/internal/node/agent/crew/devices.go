package crew

import "github.com/xicko/tsynapse/server/internal/nodelink"

type FileToSend struct {
	Path   string `json:"path" jsonschema:"the file or the folder, inside the folder that you work in"`
	Device string `json:"device" jsonschema:"the name of the device, as list_devices gives it"`
	Again  bool   `json:"again,omitempty" jsonschema:"true sends it although the device got the same file before"`
}

const deviceWords = "You can see the devices of the owner with list_devices and wake one that is off with wake_device, for example a computer that your task needs. " +
	"With send_file you put a file or a folder on one, for example a report or an app that you built and the owner wants there. " +
	"With run_command you run one command on another computer, for example a build that needs its system. The owner is asked for each one. " +
	"With propose_rule you suggest what the hub does by itself from then on, for example wake a computer when the phone comes home. Do it when the owner asks for that. " +
	"With mock_location an Android phone tells its apps another place or a way that you name, for example to test an app. " +
	"The owner may be asked first, and can take a long time to answer. When the owner says no, do not ask again. " +
	"Use a device only when your task needs it."

var deviceTools = []tool{
	looking[nothing](nodelink.DeviceList, "List devices", "Lists the devices of the owner: what they are called, whether they are on, their battery, and whether the owner is asked before you do something with one."),
	acting[nodelink.DeviceWakeAsk](nodelink.DeviceWake, "Wake a device", "Wakes a computer of the owner that is off or asleep, and waits up to 90 seconds until it is on."),
	acting[FileToSend](nodelink.DeviceSend, "Send a file", "Sends a file or a folder to a device of the owner. It has to be inside the folder that you work in. A device that is off gets it when it is on again."),
	acting[nodelink.DeviceRunAsk](nodelink.DeviceRun, "Run a command on another computer", "Runs one command on another computer of the owner, after a yes, and gives its exit code and the end of its output. "+
		"It gets no input, ends after at most 10 minutes and ends with your turn. The folder is one on that computer, and your files are not there unless you sent them. "+
		"Run what belongs on your own computer yourself. For a task of its own on another computer, a manager starts a worker instead."),
	acting[nodelink.DeviceRuleAsk](nodelink.DeviceRule, "Suggest a rule", "Suggests a rule: when this happens, do that. The owner reads it as one sentence and turns it on with a yes. "+
		"When something in it does not exist, you are told what there is. Something that a rule cannot do needs a job or a task of your own."),
	acting[nodelink.DeviceMockAsk](nodelink.DeviceMock, "Set a mock location", "Gives an Android phone of the owner a mock location, or a way along which it moves, and waits up to 3 minutes until the phone does it. All apps of the phone see that place instead of the real one. "+
		"The owner is asked first, with the places as you wrote them, and the hub searches for them after the yes. For a phone that you hold for tests nobody is asked, unless somebody else set a mock location there. It ends by itself after its time, when you give the phone back and when this session ends."),
	acting[nodelink.DeviceMockChangeAsk](nodelink.DeviceMockChange, "Change a mock location", "Changes the speed of the mock location that you started on a phone, pauses it, resumes it or stops it."),
}
