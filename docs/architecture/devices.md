# Devices

What the hub knows about a device, where it is, and how a computer is woken and shut down. The reasons are in [devices.md](../decisions/devices.md) of the decisions.

## Device information

The list of devices comes from the Tailscale daemon on the computer of the hub, over its local socket. This needs no key for the admin API and no request to a server of Tailscale. Tailscale knows the name, the owner, the operating system and the addresses, but almost nothing about the hardware.

- **Devices report further information** as `facts`, a computer in the handshake of its node and an Android device over REST. It is displayed, and it says what the app there can receive, such as files or copied text. It never affects permissions, because a device could report anything. (`TestWhatADeviceSaysAboutItselfChangesNoRight`)
- **A custom name** (`displayName`) is used in every list and message. The name in the tailnet does not change, because it is the address.
- **The language of a device** (`config.language`) is reported by its app when it differs from the stored one. It only selects the language of the texts that the hub sends to this device. The default is English, also for a language that the hub does not support.
- **A computer with a connected node is online,** regardless of what Tailscale reports. Tailscale can lose the connection to its control server while everything else works.
- **A phone that Tailscale reports as offline is asked by the hub itself,** with a ping of Tailscale, which also goes through a relay (`phones_asked.go`). It is online as long as it answers. The hub asks at once and then every 5 minutes, for up to a day after Tailscale last saw it. Where the phone is, is not taken from this: Tailscale only knows its old addresses then, so it counts there as a phone that is silent.

### Devices of other people

A tailnet can contain devices of people who do not use this hub. The hub does nothing automatically with a device whose owner is not in `TSYN_ALLOWED_LOGINS`: it probes no port, reads no battery level and looks for no network card. Manual actions still work. A tagged device has no owner and never counts as one of them.

## Characters

Each device has a small animated animal, so that devices are easy to tell apart. It is the same wherever a computer is selected or named: with the devices, the agents and the terminals, and when a file is sent. It stands and blinks while the device is online, swings its tail more often while somebody uses it, walks while agents work on it, hops once when one of them has finished its turn, and sleeps while it is offline. While somebody wakes the device, it stretches and yawns. It is only decoration: the state is always available as text and as a dot, and also for screen readers.

- **The hub assigns it** and stores it with the device, so every app shows the same one, also after other devices were added or removed. Two devices only share one if there are not enough. The owner can select another one, or none.
- **Its name is a string, not an enum.** An app shows a fallback picture for an unknown name. A new character needs its sprite sheet and its name in the hub and in the app. A test compares both.
- **A pixel of the sprite is always a whole number of screen pixels,** so the size depends on the screen and is at most the requested one. Small sizes next to a name are smoothed instead.
- **All animations run at the same moment and then stop.** Between two moments no frame is requested. An offline character is a static picture without a timer. Nothing animates outside of the viewport, below another page or tab, in the background, with reduced motion or in battery saver mode.
- **On Android** a release build has the sprites as named resources, and a development build as files. The view (`modules/sprite`) supports both. None of its props may have the name of a style, because React Native would apply it to the layout.

## Places

Two devices are at the same place if they are on the same physical network, such as the Wi-Fi and the cables of one home. The hub detects this from the endpoints that Tailscale knows of each device. It is used to select the helper for Wake-on-LAN, and the node for ADB.

**How it is detected.** Almost every home uses the same private address ranges, so they alone prove nothing. Two devices are at the same place if one is in the private network of the other, and both have the same router (by its MAC address), a public IPv6 address in the same /64, or the same public IPv4 address. Different routers always mean different places. (`TestDevicesOnOneNetworkAreAtOnePlace`, `TestTheSameNumbersElsewhereBecomeAPlaceOfTheirOwn`)

- **Strangers can share a public IPv4 address** if the provider uses CGNAT. If the hub detects signs of that, it ignores this address. (`TestTwoHomesBehindOneCarrierAreTwoPlaces`)
- **Addresses of virtual networks are ignored,** such as those of Docker or a VPN.
- **An offline device keeps its last place.** An online device at no known place has none, like a phone on mobile data.

**Home** is the place with the hub and a phone: a hub can be in a data center, a phone never is. For a hub elsewhere it is the place with a phone and the most computers. A manual choice of the owner overrides this.

**Home, away or unknown** (`GET /presence`) describes where the phone is that the owner carries. Home applies immediately, away only after some minutes. If the internet connection at home seems to have failed, or a phone is silent for long, the result is `unknown`, and each feature has to define what happens then.

**When a whole place goes offline, there is one message,** with the time and the devices, and one when it is back. The hub cannot see the router, so it uses the devices: all are offline, at least two of them went offline within 5 minutes, and one of them is an [always-on computer](operation.md#problems). Without such a computer the devices could simply have been turned off. A computer whose alerts are off does not count, unless its owner set it to always on.

- **The message is sent after 5 minutes,** because a router needs some time to restart.
- **"Now offline" of a single device is delayed by up to 3 minutes** to see whether others follow, and only at a place where this applies. If a node there still responds, the network works, and the message is sent immediately.
- **When the place is back, the message lists the devices that are still offline.** It waits up to 3 minutes for all of them. Computers get 10 minutes to boot before one is reported as offline.
- **Delayed messages are stored** (`device_held_alerts`), so that a restart of the hub neither loses nor repeats them.
- **The place of the hub is excluded.** Without internet access there, the hub reaches nobody. After it was disconnected or off for more than 2 minutes, it reports no place and no computer for the next 3 minutes.
- **It is a separate kind of problem,** so its switch is with the other problems, and the one for device alerts does not affect it. If it is muted, there is no message at all while a place is offline.

**Limitations:** two homes of one owner behind one shared public address with the same address range, no node and no IPv6 look like one. A computer without a node that routes all traffic through another VPN loses its place. A computer and a system inside of it, such as Linux in WSL, are two devices, so if nothing else is online there, its failure looks like that of the place.

## Batteries

`charging` means on every system that the device has external power, also when it is full. `holding` additionally means that the battery is not charging although it is not full, for example because of a charge limit. The battery level of a silent Android device is read over ADB if it has allowed a computer before. It never shows a dialog for this.

**The battery history is kept for 7 days,** from the reports that devices send anyway. A row is stored after a change and once an hour, so that a phone never wakes up for it. Only the owner can read it, because it shows when somebody is awake. When a device stops sharing its battery level, the rows are deleted. (`TestOnlyTheOwnerSeesTheWayOfABattery`)

The app detects fast drops in it: 10 points or more within an hour, and at least one and a half times the usual rate of the battery. For a computer it shows the CPU usage during that time. The battery use of single apps on a phone is not available to other apps on Android and iOS.

**An Android phone also reports its storage and its uptime,** in the same background run as its battery, so that it never wakes up for them. The storage is counted as in the settings of the phone. The hub calculates the start from the uptime, so a wrong clock on the phone does not matter. Only the owner can read both. (`TestAPhoneTellsItsStorageAndSinceWhenItRuns`)

## The state of a computer

The hub asks each connected node once a minute for CPU, memory, disk and temperature. The node returns counters since its start, so that the hub can calculate the average of any period. **Not available is never shown as zero.** Only the owner can read the values, because they show when somebody works there. In WSL and in a virtual machine they are those of that system. (`TestOnlyTheOwnerSeesWhenAComputerIsBusy`)

**Graphics cards are read only while somebody looks at the page,** and at most every 15 seconds, so that a card in a laptop can sleep in between. A card that the system turned off is shown as asleep, and nothing asks it for more, because that would wake it. On Linux the node asks `nvidia-smi` for cards of NVIDIA and reads the files of the driver for those of AMD. On Windows it reads the counters that the Task Manager shows, and on a Mac the registry of its drivers with `ioreg`. A chip of Apple has no memory of its own for graphics, so none is shown. On Linux the driver of Intel tells an ordinary account nothing, so such a card is not available.

On Linux the node only reads the temperature sensor of the CPU, because reading the one of a disk or a graphics card can keep it from sleeping. Many desktop computers with Windows have no readable temperature.

**The history covers 7 days.** The state is stored once a minute and read in intervals, each with the average of its minutes. The free disk space is stored when a computer reports it: once an hour, and within 5 minutes after a change of one percent or when little is left. A longer gap means that the computer was off or offline.

**The process list is only read while somebody looks at it,** and only on a computer that allows terminals. All processes of one program are combined, on macOS all of one app. A program is shown with the name of its file, because its command line can contain private data. macOS only provides the programs of the user that the node runs as. (`TestAProgramIsNamedByItsFileAndNeverByItsArguments`, `TestOnlyAPersonSeesThePrograms`)

**Ending a program needs a confirmation.** The node asks its oldest processes to exit, on Windows by closing their windows, and checks for 3 seconds what is left. Only then does the app offer to force it, with a second confirmation. The node compares the start time of a process right before it ends it, because the system reuses process IDs.

## Programs after a restart

A node records once in 5 minutes what runs on its computer, only on its own disk (`node/comeback`). After a restart it waits 5 minutes, compares, and tells the hub how many programs are missing. The hub creates a problem for it. The names stay on the computer and are read while its owner looks at them, if that computer allows terminals. On Windows a new login of the user counts as the restart. (`TestOnlyTheOwnerSeesAndStartsWhatIsMissing`)

- **What is recorded:** programs that ran for at least 5 minutes before the restart: services, tmux sessions, and processes of the user that listened on a port below 32768. On Linux these are services that are enabled or were started manually, not those that a socket activates, and none of the type `dbus`. On Windows they are automatic services that are not part of Windows. On macOS they are launch agents that are not from Apple.
- **Programs that were closed before the restart** are not reported. There can be up to 5 minutes between the last record and the restart, so a program that was closed in that time is reported by mistake.
- **Agents are excluded,** and so are the servers that they started, because the hub [resumes them](agents.md) automatically.
- **If a list cannot be read** after the restart, nothing is reported for this kind until it can be read.
- **Starting again** is offered for a service that the user may start, and for a tmux session. Its windows open in their folders. The programs in them are not started, because running a command a second time can do harm. A process with a port is only listed.
- **The problem is closed** when everything runs again, when somebody dismisses the rest, or after 7 days.

## Which device is in use

`tsyn news` reports when somebody starts and stops using a computer, and the hub shows it as `inUseSince` of the device. The app shows "In use now" in its row and on its page, there also since when. Two devices can be in use at the same time.

When a file or a page is sent, the device in use is listed first with the same label. The last target of a file stays selected.

- **Only the current state.** The hub keeps it in memory, without a history and without any detail about the activity. Only the owner of the device can read it. (`TestOnlyItsOwnerSeesThatADeviceIsInUse`)
- **In use** means keyboard or mouse input within the last 2 minutes, an unlocked session, and that this user session is in the foreground. Locking the screen ends it immediately. On Linux only GNOME reports the last input. On another desktop a computer counts as in use until the desktop reports to `logind` that it is idle, and as unknown if it never does.
- **Input from another computer does not count.** macOS only counts its own keyboards and mice. On Windows and Linux a remote session is not in use. Input that a program generates in the session itself cannot be distinguished there.
- **A phone only reports it after its owner enabled that,** with a switch on its page. It then means a screen that is on and unlocked for more than 3 seconds. Android provides this while the app may read notifications, otherwise it only counts while the app is open. An iPhone does not report it.
- **A phone that is controlled remotely is not in use.** The hub ends the state with the first command or when its screen is opened elsewhere, and ignores reports of the phone until a minute after that.
- **A phone in use only silences the other phones with [Ring where I am](push.md#sending).** It sends `phonesRing`, so that the hub can distinguish it from a computer, which silences them by default.
- **The state expires** if it is not repeated, for a computer after some minutes, for a phone after 10, so a phone sends almost nothing.
- **It uses events instead of polling where possible.** The system reports a lock. The last input is only read when the result can have changed.

## Waking computers

A node reports the network cards of its computer and their networks, so that a computer can be woken when it is off, without entering a MAC address.

- **Only physical cards count,** with their permanent address. A randomized Wi-Fi address changes and is rejected. A manually entered address always wins.
- **Nodes on the same network send the packet,** and the app shows before the press which one it is. If none is available, all other computers try, and the app shows the one that was there last.
- **A computer without a node** is found by a trusted node on the same network, or by a rooted phone. A result only counts if Tailscale reached the computer directly at that address. So a virtual machine never gets the address of its host.
- **macOS asks before a program may use the local network.** The node opens a socket as soon as it is connected, so that the dialog appears while somebody is there.
- **Whether a computer is ready to wake** is checked while it is on, and nothing is changed. A value that could not be read is `unknown`, and then the computer is never shown as ready. No system reports whether the BIOS or UEFI keeps the card powered.
- **The hub reports the result.** It repeats the packet for a minute and waits until Tailscale sees the computer. It also reports whether a computer on the same network sent the packet, because only then did it certainly arrive.
- **"Wake and …" belongs to the open page,** not to the hub. It is cancelled after 5 minutes, when the page is closed or the request changes, so nothing starts without a user who sees it.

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

The hub stores the list of installed programs of each computer that allows terminals, so that it is available when a computer breaks. It is updated once a week, and is kept if a package manager does not respond or the disk was wiped.

- **Only names are transferred,** and the node and the hub both validate their format. A Brewfile is Ruby code, and a list can contain a URL with credentials.
- **tsynapse installs nothing.** *Set up like another computer* writes a file there and types one command into a terminal. The owner reads it, presses Enter and enters the password there. (`the chosen programs become a command that waits in a terminal`)
- **The same page takes over projects, settings and folders** from any computer with tsynapse, also from another system. It lists only what is missing. Each group has its own button. On a computer, a clone, a synced folder and a looser policy [need the phone](../security-of-agents.md#what-a-computer-needs-the-phone-for).
  - Projects are [cloned from their Git address](projects.md#on-another-computer), below the first folder for agents.
  - Settings are the limit for agents and the policy of new sessions on that computer.
  - Synced folders get the new computer as one more place, at the same path in its home folder, or below `~/Synced`.
- **Logins, passwords and keys are never copied.** Skills, MCP servers and `CLAUDE.md` are not in the list either, because they can hold a key.
- **What a computer offers is chosen before it is there.** "Add a computer" can write the capabilities and the folders for agents of another one into the command. Only folders in the home folder come along, as `~/…`, and `tsyn install` makes them. The hub still uses nothing of it before the owner allows it.

## Device tools for agents

A session that is not read-only has tools to list devices, wake one, send a file to one, run one command on another computer, suggest a [rule](rules.md), and set a [mock location](phone-control.md#mock-locations) on an Android phone. The setting `agentUse` of a device is `ask` (the default), `allow` or `never`. A command, a rule and a mock location need permission also with `allow` and in `auto`.

- **The hub decides that a permission is needed, and the node of the agent requests it,** like any other request of the session. An approval applies to exactly this request. For a command the owner can extend it to the same command until the process of the session ends.
- **The owner is only asked if the action can work.** Otherwise the agent gets the error immediately.
- **A mock location of an agent lasts at most 60 minutes and has at most 20 stops.** It ends with the session, and when the agent gives the phone back. (`TestAMockLocationOfAnAgentEndsWithItsSession`)
- **Claude Code has a default timeout of 5 minutes for a tool,** and Codex uses the one in its settings. The node configures a longer one for this server in both, because an answer may take hours.

## NFC tags

A person holds the unlocked phone on a sticker, and the hub wakes a computer, runs a job or starts [rules](rules.md). The sticker only contains a code and the package name of the app, so Android opens it without a dialog. Waking and jobs use `core.Actions`. Rules receive each tap from the tag itself. A tag that starts an agent asks to unlock the app first. A tag without a custom name is named after its action, one that only starts rules is a "Sticker", in the language of the reader, like a [rule](rules.md). A browser can neither write nor read tags.
