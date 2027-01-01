# Devices

What would tell too much about the owner, or stop, wake or open the wrong thing, when somebody changed it by mistake. How it all works is in [devices.md](../architecture/devices.md) of the architecture.

## What the hub learns

| Decision | Why |
| --- | --- |
| A new small thing that a node can say belongs to a capability that exists: its network cards to `wake`, its programs to `terminal`. The state of a computer needs none | Every installed node names its capabilities one by one, so a new one stays off after an update |
| The hub names to a node only networks that this node reported | The hardware address of a router can be looked up and shows where somebody lives. Every computer on the tailnet may link as a node |
| A place is a random id with the private address of each device there. The public address is only compared in memory | Whoever reads the database or a backup should not learn where the owner lives |
| Whether the owner is at home comes from the places, not from the location of the phone or the name of its Wi-Fi | A location in the background needs a permission that reaches far, and Android ties the name of the Wi-Fi to the same one |
| The hub does nothing automatically to a device whose owner may not use it | In the tailnet of a company, a hub that tries port 5555 of every phone looks like a port scan |
| On Linux the node reads the sensors of the processor itself, and on Windows it keeps one connection to WMI | `gopsutil` (4.26) reads every sensor, which can wake a graphics card or a disk each minute. `wmi.Query` (1.2.4) sets up everything anew for each question, and its tests name a loss of memory on Windows 10 |

## Waking and turning off

| Decision | Why |
| --- | --- |
| The network card of a sleeping computer is believed only when Tailscale just used that address directly. A rooted phone reads this from the connections of the kernel | Two networks often use the same addresses, so an answer at the address alone could come from another device |
| Whether a card can wake its computer is read from `device/power/wakeup` on Linux, and from the registry and `DevicePowerEnumDevices` on Windows | The node has no rights of an administrator. The kernel answers `ethtool` only with `CAP_NET_ADMIN`, and the WMI class is closed to a normal user |
| `power` is on for a new installation only. The default for settings without it stays off | An update never turns something on. A computer that others can suddenly turn off would surprise its owner |
| Wake and Sleep never share a place | One row turned from Wake into Sleep when the computer came online, so a second tap on Wake sent it back to sleep |
| Windows shuts down fully, without fast start, and never with `shutdown.exe /t` | Many network cards do not wake a computer from fast start. With a waiting time above 0, `shutdown.exe` closes programs by force |
| On a Mac the lock uses `SACLockScreenImmediate` and `com.apple.sessionagent.screenIsLocked`, which Apple does not document | The documented ways need the permission for accessibility, only turn the screen off, or need a separate run loop. The node says so when they are gone |

## The camera of a computer

| Decision | Why |
| --- | --- |
| Each picture is a JPEG of its own, without H.264 or WebRTC | Most USB cameras already give it, every web view shows it, and after a dropped picture nothing has to be repaired. 640 × 360 at 10 a second needs about 0.2 MB/s |
| On macOS and Windows the desktop app reads the camera, not the node | macOS gives the permission to an app. An installed node on Windows does not run in the session of the person, so it can show no message there |
| Linux uses `go4vl` (0.8.3), not `webcam` of blackjack (0.6.2) | `webcam` keeps the camera busy for every program after a failed start, and hides why it failed. It is 350 KB smaller |
| A camera that gives only raw data is not offered | It needs libcamera, which is a library in C, and the node is built without C for every system |
| The camera never changes to a smaller size while somebody looks | Each change turns the camera off and on, and the light with it. The node makes the picture smaller instead |
| The desktop app and the node prove that they know a key, and do not send it | After the node has ended, another account can wait on its port. A token in the first request would give it the way in, and the pictures |
| A computer needs a phone for each look, also where computers may approve | A program on that computer could otherwise look at every camera of the owner without anybody knowing |
| A view belongs to one device, not to the login | Another program with the login of the owner could otherwise look along without a question on the phone |

## A device in a hand

| Decision | Why |
| --- | --- |
| A list for sending keeps the order with which it opened | The order would change while a finger comes down, and the file would go to another device |
| Another device can only turn the app lock of a phone on, never off | Turning it off from elsewhere would open a phone that somebody holds |
| The access of a lost phone is taken from the device, not from its login. Computers cannot lose theirs, and no device gives up its own | Taking the login away would shut out every device of the owner. This way somebody with an unlocked phone cannot lock the owner out |
| Phones without access are refused at one place before every route. Ringing still reaches them | A check in each module would be forgotten in the next one. Ringing is needed most then, and shows only the name of the device that looks for the phone |
