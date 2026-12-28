# Devices

What the hub knows about a device, where it is, and how a computer is woken and shut down. The reasons are in [devices.md](../decisions/devices.md) of the decisions.

## Device information

The list of devices comes from the Tailscale daemon on the computer of the hub, over its local socket. This needs no key for the admin API and no request to a server of Tailscale. Tailscale knows the name, the owner, the operating system and the addresses, but almost nothing about the hardware.

- **The rest a device says by itself** as `facts`, a computer in the greeting of its node and an Android device over REST. They are shown, and they say what the app there can take, such as files or copied texts. Nothing decides by them who may do what, because a device could say anything.
- **A name of its own** (`displayName`) is used in every list and message. The name on the tailnet stays, because it is the address.
- **Its language** (`config.language`) is told by the app that runs on it, whenever the app shows another one than the hub knows. It only decides in which language the hub writes to this device. Without it, and for a language that the hub does not have, that is English.
- **A computer with a connected node is online,** whatever Tailscale says. Tailscale can lose its line to its own server while everything else goes on.

### Devices of other people

A tailnet can contain devices of people who do not use this hub. The hub does nothing automatically with a device whose owner is not in `TSYN_ALLOWED_LOGINS`: it probes no port, reads no battery level and looks for no network card. Manual actions still work. A tagged device has no owner and never counts as one of them.

## Characters

Each device has a small animated animal, so that devices are easy to tell apart. It is the same wherever a computer is selected or named: with the devices, the agents and the terminals, and when a file is sent. It stands and blinks while the device is online, swings its tail more often while somebody uses it, walks while agents work on it, hops once when one of them has finished its turn, and sleeps while it is offline. While somebody wakes the device, it stretches and yawns. It is only decoration: the state is always available as text and as a dot, and also for screen readers.

- **The hub gives it** and keeps it with the device, so every app shows the same one, also after another device came or left. No two devices share one while there are enough. The owner can choose another, or none.
- **Its name is text, not a fixed list.** An app shows the picture of the kind for a name that it does not know. A new character needs its picture and its name in the hub and in the app. A test compares the two.
- **One with more in its picture is goofy** (`goofy.ts`), so far the chinchilla. It sleeps in one of five poses, chosen by the second in which the device was last seen, so every screen shows the same one and nothing is stored. At rest it makes a short move now and then, but only where it is large: a small one beside a name stays calm, because a list can show it twenty times.
- **Sharp at every size:** a pixel of the picture is always a whole number of pixels of the screen, so the size follows the screen and is at most the wanted one. A small one beside a name is drawn smooth instead, because whole steps would change its size too much.
- **All move in one short moment, then stand still.** Between two moments nothing asks for a frame. One that is offline is a single picture without a timer. Nothing moves out of view, below another page or tab, in the background, with fewer animations or in the power saver of a phone.
- **On Android** a released app has its pictures as resources with a name, and a development build as files. The view (`modules/sprite`) opens both. No property of it may have the name of a style, because React Native would move the view by it.

## Places

Two devices are at the same place if they are on the same physical network, such as the Wi-Fi and the cables of one home. The hub detects this from the endpoints that Tailscale knows of each device. It is used to select the helper for Wake-on-LAN, and the node for ADB.

**How it is detected.** Almost every home uses the same private address ranges, so they alone prove nothing. Two devices are at the same place if one is in the private network of the other, and both have the same router (by its MAC address), a public IPv6 address in the same /64, or the same public IPv4 address. Different routers always mean different places.

- **Strangers can share a public IPv4 address** if the provider uses CGNAT. If the hub detects signs of that, it ignores this address.
- **Addresses of virtual networks are ignored,** such as those of Docker or a VPN.
- **An offline device keeps its last place.** An online device at no known place has none, like a phone on mobile data.

**Home** is the place with the hub and a phone: a hub can be in a data center, a phone never is. For a hub elsewhere it is the place with a phone and the most computers. A manual choice of the owner overrides this.

**Home, away or unknown** (`GET /presence`) describes where the phone is that the owner carries. Home applies immediately, away only after some minutes. If the internet connection at home seems to have failed, or a phone is silent for long, the result is `unknown`, and each feature has to define what happens then.

**A whole place that goes offline is one message,** with the time and the devices in it, and one when it is back. The hub sees no router, so it goes by its devices: all are gone, at least two of them left within 5 minutes, and one is a computer that [should be on](operation.md#problems). Without such a computer nobody knows if they were only turned off. One whose alerts are off proves nothing, unless its owner said that it is always on.

- **The message is sent after 5 minutes,** because a router needs some time to restart.
- **"Now offline" of a single device is delayed by up to 3 minutes** to see whether others follow, and only at a place where this applies. If a node there still responds, the network works, and the message is sent immediately.
- **When the place is back, the message lists the devices that are still offline.** It waits up to 3 minutes for all of them. Computers get 10 minutes to boot before one is reported as offline.
- **Delayed messages are stored** (`device_held_alerts`), so that a restart of the hub neither loses nor repeats them.
- **The place of the hub is excluded.** Without internet access there, the hub reaches nobody. After it was disconnected or off for more than 2 minutes, it reports no place and no computer for the next 3 minutes.
- **It is a separate kind of problem,** so its switch is with the other problems, and the one for device alerts does not affect it. If it is muted, there is no message at all while a place is offline.

**Limitations:** two homes of one owner behind one shared public address with the same address range, no node and no IPv6 look like one. A computer without a node that routes all traffic through another VPN loses its place. A computer and a system inside of it, such as Linux in WSL, are two devices, so if nothing else is online there, its failure looks like that of the place.

## Batteries

`charging` means on every system that the device has external power, also when it is full. `holding` additionally means that the battery is not charging although it is not full, for example because of a charge limit. An iPhone can only report while the app is open. The battery level of a silent Android device is read over ADB if it has allowed a computer before. It never shows a dialog for this.

**The battery history is kept for 7 days,** from the reports that devices send anyway. A row is stored after a change and once an hour, so that a phone never wakes up for it. Only the owner can read it, because it shows when somebody is awake. When a device stops sharing its battery level, the rows are deleted.

The app detects fast drops in it: 10 points or more within an hour, and at least one and a half times the usual rate of the battery. For a computer it shows the CPU usage during that time. The battery use of single apps on a phone is not available to other apps on Android and iOS.

## The state of a computer

The hub asks each connected node once a minute for CPU, memory, disk and temperature. The node returns counters since its start, so that the hub can calculate the average of any period. **Not available is never shown as zero.** Only the owner can read the values, because they show when somebody works there. In WSL and in a virtual machine they are those of that system.

On Linux the node only reads the temperature sensor of the CPU, because reading the one of a disk or a graphics card can keep it from sleeping. Many desktop computers with Windows have no readable temperature.

**The history covers 7 days.** The state is stored once a minute and read in intervals, each with the average of its minutes. The free disk space is stored when a computer reports it: once an hour, and within 5 minutes after a change of one percent or when little is left. A longer gap means that the computer was off or offline.

**The largest programs are read only while somebody looks,** and only on a computer that allows terminals. All processes of one program count together, on macOS all of one app. A program has the name of its file, because its title can hold what it was started with. macOS tells only about the programs of the account that the node runs with.

**Ending a program needs a confirmation.** The node asks its oldest processes to exit, on Windows by closing their windows, and checks for 3 seconds what is left. Only then does the app offer to force it, with a second confirmation. The node compares the start time of a process right before it ends it, because the system reuses process IDs.

## Programs after a restart

A computer notes once in 5 minutes what runs on it, only on its own disk (`node/comeback`). After a restart, on Windows after each login, it waits 5 minutes, compares, and tells the hub how much is missing. The hub makes a problem of it. The names stay on the computer and are read while its owner looks.

- **What counts** ran for at least 5 minutes before the restart: services, tmux sessions, and programs of the account that held a port below 32768. On Linux these are services that start by themselves or by hand, not those that a socket starts, and none of the type `dbus`. On Windows they start by themselves and are no part of Windows. On macOS they are agents that are not from Apple.
- **What was closed before** is not missed. Between the last look and the restart are up to 5 minutes, so one that was closed in that time is named too much.
- **Agents are not in it,** and neither are the servers that they started, because the hub [goes on with them](agents.md) by itself.
- **A list that cannot be read** after the restart says nothing about its kind until it can be read.
- **Starting again** is there for a service that the account may start, and for a tmux session. Its windows open in their folders. What ran in them does not start, because a command line can do harm the second time. A program with a port is only named.
- **It ends** when all runs again, when somebody leaves the rest off, or after 7 days.

## Which device is in use

`tsyn news` reports when somebody starts and stops using a computer, and the hub shows it as `inUseSince` of the device. The app shows "In use now" in its row and on its page, there also since when. Two devices can be in use at the same time.

When a file or a page is sent, the device in use is listed first with the same label. The last target of a file stays selected.

- **Only that, and only now.** The hub keeps it in memory, without a history and without what is done there. Only the owner of the device reads it.
- **In use** means a key or the mouse within the last 2 minutes, an open lock, and the screen in front of this account. A lock ends it at once. On Linux only GNOME says when the last key was. On another desktop a computer counts as in use until the desktop tells `logind` that it rests, and as unknown when it never does.
- **Input from another computer does not count.** macOS counts only what its own keyboards and mice do. On Windows and Linux a session that is shown elsewhere is not in use. What a program types into the session itself cannot be told apart there.
- **A phone says it only after its owner turned that on,** with a switch on its own page. It then means a screen that is on and unlocked for more than 3 seconds. Android tells the app so while the app may read notifications, otherwise it counts only while the app is open. An iPhone does not say it.
- **A phone that is controlled from elsewhere is not in use.** The hub ends it with the first command or when its screen opens elsewhere, and does not believe the phone until a minute after the end.
- **A phone in use quiets the other phones only with [Ring where I am](push.md#how-a-message-goes-out).** It says `phonesRing`, so the hub can tell it from a computer, which quiets them by itself.
- **Silence is not use.** A device that does not say it again is forgotten, a computer after some minutes, a phone after 10, so a phone sends nearly nothing.
- **It waits instead of asking.** The system tells about a lock. The last input is read only when the answer can have changed.

## Waking computers

A node reports the network cards of its computer and their networks, so that a computer can be woken when it is off, without entering a MAC address.

- **Only real cards count,** with their permanent address. A private Wi-Fi address changes and is refused. A typed address always wins.
- **Nodes on the same network send,** and the app says before the press who that is. When nobody there can, all other computers try, and the app names the one that was there last.
- **A computer without a node** is found by a trusted neighbour, or by a rooted phone. An answer counts only when Tailscale reached the computer directly at that address. So a virtual machine never gets the card of its host.
- **macOS asks before a program may use the local network.** The node opens a socket as soon as it is linked, so that the question comes while somebody is there.
- **Whether a computer is ready to wake** is read while it is on, and nothing is changed. What could not be read is `unknown`, and then it is never called ready. No system tells whether the BIOS or UEFI leaves the card powered.
- **The hub says how it ended.** It repeats the signal for a minute and waits until Tailscale sees the computer. It also says whether a computer on the same network sent it, because only that one is sure to have reached it.
- **"Wake and …" is a wish of the open page,** not of the hub. It ends after 5 minutes, when the page is left, or when what was asked changes, so nothing starts that nobody looks at.

## Turning computers off

| System | Limitations |
| --- | --- |
| Windows | No sleep on computers with only Modern Standby, because Windows has no API for it. A shutdown is a full one, without Fast Startup, because many cards only wake from that |
| macOS | Only sleep and lock. For a shutdown macOS shows a dialog on the screen of the Mac |
| Linux | What polkit allows for this user without a password |

- **Not available for the computer of the hub,** because nothing could wake it again.
- **A program with unsaved work can block it.** Forcing it always needs a second request.
- **An expected shutdown causes no alert.** A computer that announced it counts as offline immediately, although Tailscale needs some minutes to notice.

## Installed programs

The hub remembers which programs each computer has that allows terminals, so that the list is there on the day a computer breaks. It asks once a week, and a list is not lost when a manager does not answer or the disk was wiped.

- **Only names are transferred,** and the node and the hub both validate their format. A Brewfile is Ruby code, and a list can contain a URL with credentials.
- **tsynapse installs nothing.** *Set up like another computer* writes a file there and types one command into a terminal. The owner reads it, presses Enter and enters the password there.

## Device tools for agents

A session that may do more than read has tools to list devices, wake one, send a file to one, run one command on another computer, and suggest a [rule](rules.md). `agentUse` of a device says `ask` (the default), `allow` or `never`. A command and a rule ask also with `allow` and in `auto`.

- **The hub decides that it has to ask, and the computer of the agent asks,** as for any other request of the session. A yes counts for exactly this question. For a command the owner can also say that it counts for the same one until the program of the session ends.
- **Nobody is asked in vain:** what cannot work is said to the agent before the owner hears of it.
- **Claude Code gives up a silent tool after 5 minutes by itself,** and Codex after the limit in its settings. The node sets a longer one for this server in both, because an answer may take hours.

## NFC tags

A person holds the unlocked phone on a sticker, and the hub wakes a computer, runs a job or starts [rules](rules.md). The sticker has only a code and the name of the app, so Android opens it without a question. Waking and jobs go through `core.Actions`. Rules hear of each tap from the tag itself. A tag for a prompt asks for the lock of the app first. A tag without a name of its own is called after what it does, and one that only starts rules is a sticker, in the language of who reads it, as a [rule](rules.md) is. An iPhone and the web can neither write nor tap.
