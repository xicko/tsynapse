package crew

import "github.com/xicko/tsynapse/server/internal/nodelink"

const deviceWords = "You can see the devices of the owner with list_devices and wake one that is off with wake_device, for example a computer that your task needs. " +
	"The owner may be asked first, and can take a long time to answer. When the owner says no, do not ask again. " +
	"Use a device only when your task needs it."

var deviceTools = []tool{
	looking[nothing](nodelink.DeviceList, "List devices", "Lists the devices of the owner: what they are called, whether they are on, their battery, and whether the owner is asked before you do something with one."),
	acting[nodelink.DeviceWakeAsk](nodelink.DeviceWake, "Wake a device", "Wakes a computer of the owner that is off or asleep, and waits up to 90 seconds until it is on."),
}
