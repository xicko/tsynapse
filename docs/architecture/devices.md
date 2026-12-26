# Devices

What the hub knows about a device, where it is, and how a computer is woken and turned off. The reasons are in [devices.md](../decisions/devices.md) of the decisions.

## What a device is

The list comes from the Tailscale on the computer of the hub, over its local socket: no key for the admin API, and no question to a server of Tailscale. Tailscale knows the name, the owner, the kind of system and the addresses. About the computer behind another device it tells next to nothing.

- **The rest a device says by itself** as `facts`, a computer in the greeting of its node and an Android device over REST. They are only shown. Nothing decides by them who may do what, because a device could say anything.
- **A name of its own** (`displayName`) is used in every list and message. The name on the tailnet stays, because it is the address.
- **A computer with a connected node is online,** whatever Tailscale says. Tailscale can lose its line to its own server while everything else goes on.

### Devices of other people

The owner can give each device a name of its own in the app. It is `name` in the config of the device, and `displayName` follows it in every list, push message and notice of a computer. The name on the tailnet, which is also the address, stays as it is.

What Tailscale says about a device, and what the hub does with each field, is in [tailscale-fields.md](../tailscale-fields.md).

The app marks the computer that the hub runs on with **Hub** in the list, and says it in the details.

## Characters

Each device has a small animal, so that devices are told apart at a glance. It stands still and blinks while the device is online, walks while agents work on it, and sleeps while it is offline. It is only decoration: the state is always there as text and as a dot, and a screen reader hears the same as without it.

- **The hub gives it** (`devices/characters.go`) in the transaction that stores the tailnet, to each device that has none. It takes the first one that no device has. One that a removed device had comes later, and when all are taken, the least used one is shared. Its name stays in `character` in the config of the device, so every app shows the same one, also after another device came or left.
- **The owner chooses another** in the details of the device, or `none` for the picture of its kind. The same one may stand for two devices then. The sheet says which device has it already.
- **A name is text, not a fixed list.** An app shows the picture of the kind for a name that it does not know. With an older hub the field is missing, and the app shows no choice.
- **The pictures** are in `apps/mobile/assets/characters`: 4 x 3 cells of 64 x 64 pixels with at most 32 colours. The first row is online, the second working, the third offline. A new character needs its picture, a line in `features/devices/characters/characters.ts` and one in `characters.go`. A test compares the two.
- **On Android** a released app has its pictures as resources with a name, and a development build as files. The view (`modules/sprite`) opens both. No property of it may have the name of a style: React Native moves a view with a property `start`, whatever the view means by it.
- **Sharp at every size:** a pixel of the picture is always a whole number of pixels of the screen, so the size follows the screen and is at most the wanted one.
- **All move in one short moment, then stand still.** Time goes in steps of 160 ms, and 24 steps are a round. In steps 1 to 8 the characters blink, move the tail or walk, and in the rest of the round nothing changes (`poses.ts`, checked by a test). One timer in a browser, and one for each picture on a phone, wakes only when another cell comes. A device that is offline is a single picture without a timer.
- **Nothing moves** outside the visible part, in the background or with fewer animations, nor on a phone in the power saver.

## Devices of other people

A tailnet can hold devices of people who do not use this hub. `belongsToOther` of a device is true when it has an owner whose login is not in `TSYN_ALLOWED_LOGINS`. A device with a tag has no owner, so it never counts as one.

- **Nothing happens to such a device by itself.** The hub does not try its ADB port, does not make it ask whether it allows ADB, does not read its battery over ADB, and lets no node or phone look for its network card. A port that the hub found before is forgotten.
- **What somebody does by hand still works.** A typed ADB port or MAC address is used when a command, a PIN or a wake is asked for.
- **The app lists them last**, under "Other people", with the owner. They do not count as online or offline.

A hub that allows only tags knows no person, so there every device with an owner belongs to somebody else. A hub for development has no logins, and there no device does.

## Places

Two devices are at the same place when they are on the same real network, like the Wi-Fi and the cables of one home. The hub finds that out by itself from the endpoints that Tailscale knows of each device. Waking picks its helper by it, and ADB its computer.

**What proves it.** Almost every home has the same private addresses, so they alone prove nothing. Two devices are together when one is in the private network of the other, and both have the same router (by its hardware address), a public IPv6 address in the same /64, or the same public IPv4 address. Different routers are proof against it, whatever else fits.

- **Strangers can share a public IPv4 address** when the provider puts many homes behind one. When the hub sees signs of that, it stops believing this address.
- **Addresses of virtual networks make no place,** such as those of Docker or a VPN.
- **A device that is off keeps its last place.** One that is on and at no known place has none, like a phone on mobile data.

**Home** is the place where the hub and a phone are together: a hub can stand in a data centre, a phone never does. For a hub elsewhere it is the place with a phone and the most computers. What the owner says wins.

**Home, away or unknown** (`GET /presence`) says where the phone is that the owner carries. Home counts at once, away only after some minutes. When it looks as if the internet at home failed, or a phone is silent for long, the answer is `unknown`, and whoever uses it has to say what happens then.

**What it cannot tell apart:** two homes of one owner behind one shared public address with the same numbers, no node and no IPv6. A computer without a node that sends everything through another VPN loses its place.

## Batteries

`charging` means on every system that the device has power from outside, also when it is full. `holding` says beside it that the battery rests although it is not full, for example at a limit. An iPhone can report only while the app is open. An Android device that stays silent is read over ADB, if it allowed a computer before, and is never made to ask.

## The state of a computer

The hub asks each linked computer once a minute how busy, full and warm it is. The node answers with sums since its start, so the hub can make the mean of any time. **Not available is never zero.** Only the owner reads the numbers, because they show when somebody works there. In WSL and in a virtual machine they are those of that system.

- **The node counts, the hub divides.** The answer has sums since the start of the node: the time that the processor worked and rested, and the bytes of the network. The share is the difference of two answers, so two people who look at once do not disturb each other, and the number of a minute is the mean of the whole minute, not of one moment. After a new start of the node the first answer has no share.
- **Only the owner of the computer reads it,** like its [place](#places). The numbers show when somebody works there. Everybody else gets 403, see [security](../security.md#nodes).
- **Not available is never zero.** What a system does not say is missing in the answer, in the list and in the database.
- **Now:** `GET /devices/{deviceId}/vitals` asks the computer. An answer younger than a second is given again. The first question after a pause of more than 2 minutes takes a second longer, because the hub needs two answers. An older node does not know the method: 409 `vitals:too-old`.
- **Before:** `GET /devices/{deviceId}/vital-history` has one entry for each minute, for up to a day at once. A minute in which the computer was off or not linked is missing. The table `device_vitals` keeps 7 days, and at most 200,000 minutes of all computers together.

|             | Linux                                                                       | macOS                   | Windows                                                                          |
| ----------- | --------------------------------------------------------------------------- | ----------------------- | -------------------------------------------------------------------------------- |
| Network     | cards with a device in `/sys/class/net`                                     | interfaces named `en`   | cards with hardware                                                              |
| Temperature | `hwmon` in `/sys/class`, and `thermal` when the processor has nothing there | the sensors of the chip | the counter `Thermal Zone Information`, which many desktop computers do not have |

- **Network** leaves out what only passes traffic on: tunnels, bridges, containers. Their bytes would count twice.
- **Temperature** is that of the warmest sensor of the processor, never of a disk or a battery. A thermal zone of the board counts only after its number has changed once, because some boards report the same number for ever. Below 0 °C and above 130 °C a sensor is broken. On Linux the node opens no other sensor, because reading the one of a disk or a graphics card can keep it from sleeping. macOS answers for all sensors of the chip at once, and the node takes those of the processor.
- **In WSL and in a virtual machine** the numbers are those of that system: its share of the memory, its uptime, and no temperature.

## Waking computers

A node tells the hub which network cards its computer has and in which networks, so a computer that is off can be woken although nobody typed an address.

- **Only real cards count.** Bridges, tunnels and the cards of Docker, Hyper-V and VPNs have no hardware behind them and are left out. When a real card is part of a bridge or a virtual switch, the card is reported with the network of the bridge.

| System  | Where the cards come from                                                                                                               |
| ------- | --------------------------------------------------------------------------------------------------------------------------------------- |
| Linux   | `/sys/class/net`, only entries with a device. The permanent address comes from the kernel, the one of Wi-Fi from its radio              |
| Windows | `GetIfTable2Ex`, only wired and wireless cards with the mark for hardware, and their permanent address                                  |
| macOS   | `networksetup -listallhardwareports` and `ifconfig -v`, only Ethernet and Wi-Fi. This is the real address, not the private one of Wi-Fi |

- **An address that somebody chose is refused**, by the node and by the hub. Private Wi-Fi addresses and those of virtual machines are chosen by software and change.
- **The node looks at every link and every 5 minutes**, and sends its cards when something changed or an hour has passed. The hub keeps up to 8 cards of a computer, also while it is off, and forgets one that was not seen for 90 days. An old hub does not know the method, and the node then asks no more until the next link.
- **A typed address always wins.** It stays in the config of the device, and what was found is stored beside it. Without a typed one the hub wakes the best 4 cards: wired before wireless, and one with a router before one without.
- **The hub picks the nodes that share the network of the computer.** With its cards a node also reports its networks, each with the hardware address of the router. Two homes often use the same addresses, but not the same router. A node that reports no network that fits still counts when it is at the same [place](#places), unless its router is another one. When no node shares the network, every node sends into all of its networks, and the app says that the packets may not have arrived.
- **The app says before the press who will send the packets**, or why nobody can. `wakeHelp` of a computer has the chance and the ids of the helpers, from the same rules as the wake itself. It changes when a node connects, leaves or moves to another network.
- **When nobody on the network of the computer can send, `lastBeside` names the one that was there last**, and when. So the owner knows which computer to turn on. It comes from the cards that computers report and from the [places](#places). `stillThere` is true when that computer is on and only its node does not answer. A phone is never named, and only the owner reads it.
- **A packet into a virtual network does not count.** A node sends only through a real card, or through an interface that has a router behind it, like the one of a container.
- **One press repeats the packets every 5 seconds for a minute**, because a sleeping card can miss one. The hub then watches the tailnet for up to 3 minutes and shows for an hour how it ended. It continues after a restart. The minute of rest between two presses starts only when something was sent.
- **A computer without a node is found by a neighbour.** The hub asks each trusted node once an hour about computers that are online and have no address yet. The node pings the computer through Tailscale and reads the address from its table of neighbours. It answers only when Tailscale reached the computer directly on the same network, at an address that the computer itself told Tailscale, and when that card answers for no other address. So a virtual machine never gets the address of its host. What a computer reports about itself replaces it.
- **A rooted phone finds neighbours, too.** At most once an hour it asks `GET /devices/{id}/neighbours` which computers have no address, pings each one that is on the same Wi-Fi through Tailscale, and reads the table of neighbours with root. Tailscale does not tell other programs on Android which way it takes. So the phone looks into the connections of the kernel for one between itself and the port of Tailscale on that computer, and believes a card only then. `PUT` on the same path brings the result. An older hub does not know the path, and the phone asks again an hour later.
- **macOS asks before a program may use the local network.** The node opens a socket when it starts, without sending anything, so the question comes while somebody is at the computer. If it was refused, waking fails and says where to allow it.

### A tile that wakes a computer

One tile in the quick settings of Android wakes one computer (`tiles` in the native module).

- **The owner chooses the computer on its page** with "Tile in the quick settings". From Android 13 on, Android then offers to add the tile. Before that, the app says how to add it by hand. The choice stays on the phone, and another hub starts without one.
- **It finds the only one by itself.** Without a choice the tile takes the computer that can be woken, when there is exactly one and it belongs to the owner. With several it says "Choose one", and the press opens the devices.
- **It says how the computer is** (from Android 10 on): "On", "Off", "Waking", "Did not wake", "Cannot be woken" or "Hub is away". It asks the hub when the quick settings are open, and every 4 seconds while the computer wakes. Otherwise it asks nothing.
- **A press wakes a computer that is off.** One that is on is not woken, and one that cannot be woken needs a reason, so the press opens its page there.
- **On a locked phone the press asks to unlock first.** The lock of the app is not asked, because the tile shows and opens nothing of it.

### Whether a computer is ready to wake

While a computer is on, its node reads whether a packet could wake it, at each link and every 15 minutes, and tells the hub with `wake.readiness`. The hub keeps the last answer with its time, also while the computer is off, and sends `device.updated` only when it changed. `wakeReadiness` of a device has the checks in the order in which they should be put right. Each one is `ok`, `missing`, `limited` or `unknown`.

| Check            | System         | What it says                                                       | Where it is read                                                                                                                                                                   |
| ---------------- | -------------- | ------------------------------------------------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `cable`          | all            | A wired card is in use. Only Wi-Fi is `limited` on a Mac           | The cards from above                                                                                                                                                               |
| `network-access` | macOS          | "Wake for network access" is on with the power adapter             | `womp` in `pmset -g custom`                                                                                                                                                        |
| `battery`        | macOS, laptops | It also wakes on battery. `limited` when it does not               | `womp` below "Battery Power"                                                                                                                                                       |
| `magic-packet`   | Linux, Windows | The card listens for the packet                                    | Linux: `/sys/class/net/<card>/device/power/wakeup`. Windows: `*WakeOnMagicPacket` of the card in the registry, or `*ModernStandbyWoLMagicPacket` on a computer with Modern Standby |
| `may-wake`       | Windows        | "Allow this device to wake the computer" is on                     | `DevicePowerEnumDevices`                                                                                                                                                           |
| `fast-startup`   | Windows        | Fast Startup is off, so the computer can be woken after a shutdown | `HiberbootEnabled` in the registry, and its policy. It counts only while there is a hibernation file                                                                               |

- **The node only reads.** It changes no setting and needs no administrator. The app shows the exact place or the command, and the owner changes it.
- **What could not be read is `unknown`, and the computer is then never called ready.** One missing check makes it `not-ready`. A limit is only a note.
- **The firmware is not covered.** No system tells a normal program whether the BIOS or UEFI leaves the card powered. The app says so below the result.
- **Nothing of this decides about a wake.** The hub sends the packets anyway, because a check can be wrong.

### Waking and going on

Where the app needs a computer that is off, one press wakes it and then does what was asked: open a terminal, start agents, send files or open its screen in a remote desktop app. Where something waits for the computer already, like a session, a request of an agent or a terminal that was open before it slept, the press only wakes it. All of these places use `useWakeThen` in `features/devices/waking`. It follows `lastWake` and the events of the hub, and asks every 5 seconds only while there are no live events. The wish lives in the app only. The hub knows of a wake, not of what comes after it.

| What happens                                                              | How the wish ends                                                                        |
| ------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- |
| The computer and what is needed on it answer                              | The app does what was asked, once. It does not matter who or what turned the computer on |
| Another press, or somebody else already woke it                           | The press joins the wake that runs. No second one is sent                                |
| "Cancel", or the page is left or the sheet is closed                      | It ends without a word. The computer still wakes up                                      |
| Something that was asked is changed, like the task or the folder          | It ends and asks for another press. What was typed stays                                 |
| The hub says that the computer did not come                               | It ends with the reason of the hub                                                       |
| The computer is on, but its node or its agent does not answer in a minute | It ends and says what is missing                                                         |
| The app comes back from the background within 5 minutes of the press      | It goes on                                                                               |
| It comes back later                                                       | Nothing starts. The app says whether the computer is on and asks for another press       |

- **A computer that is off is offered only when a wake makes sense**: the hub knows its address and it is not the computer of the hub.
- **An agent starts on a computer that is off as it did last time**, with the program and the folders of the last start or of its newest session. The app cannot ask such a computer for more. One that was never used is woken first and then chosen.
- **The link to a remote desktop uses the kind of address that reaches the hub now**, IPv4 or IPv6. So it goes on working beside [a VPN that takes the IPv4 addresses](../architecture.md#apps), without a question. Whether the remote desktop app takes an IPv6 address is up to that app.
- **The desktop app offers a screen only when a program there opens it.** It asks the system at the start and each time its window comes to the front, so a program that was just installed counts at once. A browser cannot know this and offers none. `apps/desktop/src-tauri/src/screen.rs` does it:

  | Desktop app on | Screen of Windows                                     | Screen of a Mac                              |
  | -------------- | ----------------------------------------------------- | -------------------------------------------- |
  | macOS          | `rdp://`, for example with Microsoft's Windows App    | `vnc://`, which Screen Sharing opens         |
  | Windows        | `mstsc.exe /v:<address>:3389`, a part of Windows      | `vnc://`, when a program for it is installed |
  | Linux          | `rdp://<address>`, when a program for it is installed | `vnc://`, when a program for it is installed |

- **Opening the screen waits in the sheet of the device**, also when it was asked for in a menu or in a session, so that it can be seen and cancelled. It opens as soon as the computer is on. Whether its remote desktop is turned on is not known before.
- **Files and messages do not need the wait.** The hub keeps them for the computer, so "Send" stays beside "Wake and send". The wait only lets files go straight there and not through the hub.

## Turning computers off

| System | What stands in the way |
| --- | --- |
| Windows | No sleep with only Modern Standby, because Windows gives programs no way to start it. A shutdown is a full one, without fast start, because many cards wake only from that |
| macOS | Only sleep and lock. For a shutdown macOS asks on the screen of the Mac |
| Linux | What polkit allows to this user without a password |

`POST /devices/{deviceId}/power` asks the node with `power.change`. The node answers first and acts a second later, so the answer arrives before the computer is gone. A lock is different: it is answered when the screen is locked. When something goes wrong after the answer, the node says so with `power.failed`.

| System  | Sleep                                                                                                                                    | Shut down and restart                                                                                         | Lock                                                                                                                                                                                 |
| ------- | ---------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Windows | `SetSuspendState`, not hibernation. Missing when the computer has only Modern Standby, because Windows gives programs no way to start it | `InitiateShutdown` without force, and as a full shutdown without fast start, so that wake-on-LAN has a chance | `LockWorkStation`. A node that was installed with the command runs outside the desktop, so it starts a task once in the session of its user, waits for the lock and deletes the task |
| macOS   | `pmset sleepnow`                                                                                                                         | Missing. macOS asks on the screen of the Mac before a program may do it                                       | The function of the login window behind Control-Command-Q, called through `osascript`                                                                                                |
| Linux   | `Suspend` of systemd-logind                                                                                                              | `PowerOff` and `Reboot` of systemd-logind, only when polkit allows them to this user without a password       | `Lock` of the user's desktop sessions, until they say that they are locked                                                                                                           |

- **The computer of the hub has none of this.** It always stays on: the hub refuses with 409, sends neither `power` nor `wakeHelp` nor `wakeReadiness` for it, and refuses to wake it.
- **Nobody is logged in.** Sleep, shutdown and restart work all the same on Windows and Linux. A lock is missing then, because there is nothing to lock.
- **A program with unsaved work may stop it.** Windows asks on its own screen and waits. On Linux, programs that hold a block at systemd-logind and those that tell a GNOME, Cinnamon or MATE session about unsaved work are asked before anything ends. Other Linux programs are not asked.
- **Force is always a second request.** The app offers it only after the first one was stopped. On Windows a shutdown that already waits takes no second one, so the node then ends the programs in the session of its user, and the waiting shutdown goes on.
- **The hub keeps the state in memory** as `powerChange` of the device: `leaving` until the link of the node is gone, `gone` until the computer is back, `stayed` when it is still there after a minute, `failed` with the reason of the node. Each change is a `device.updated` event. The same request twice asks the node once.
- **A computer with a connected node counts as online**, whatever Tailscale says. `devices/online.go` decides it once, when the hub reads the list of Tailscale, so the list, the alerts, the places, waking and the checks agree. Tailscale on a computer can lose its line to its own server while everything else goes on, and then calls it offline. After 5 minutes of that the device has `lostLine`, and its page says that a restart of Tailscale helps. A computer that said it leaves is the exception: from then on only Tailscale counts.
- **A computer that is gone counts as offline at once**, although Tailscale needs some minutes to notice. It is back when its node links again, or when Tailscale saw it offline and then online. When Tailscale still sees it after 10 minutes, the hub believes Tailscale. A wake that starts in between does not take the late answer of Tailscale for a success.
- **A departure that somebody asked for is not an alert.** The first time that Tailscale sees the computer offline, the hub notes whether a request is behind it, so a later departure is news again. `stayed`, `failed` and a restart of more than 10 minutes bring the alert back.
- **`wakeUp` says before the shutdown whether anything could wake the computer again.** It looks at the known network cards, the nodes that are connected now and the networks and places they share. It is the same word as `wakeHelp.chance`.

## Installed programs

The hub remembers which programs each computer has, so that the list is there on the day a computer breaks. The app shows it under **Devices**, _Installed programs_.

- **Once a week, asked by the hub.** Every 15 minutes the hub looks which connected computers with `terminal` have no list of the last 7 days, and asks one after the other with `terminal.packages`. _Read again_ in the app asks at once. The answer is stored for the computer that was asked, so no computer can write the list of another one.
- **What each system tells:**

| Manager             | Read from                                                                                                                   | Left out                                                                      |
| ------------------- | --------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------- |
| Homebrew            | the receipts in `Cellar` and `Caskroom`, on macOS and Linux                                                                 | what only came along with another program                                     |
| App Store           | the receipts of the programs in `/Applications` and in the folders there, and `mdls` for the number that installs one again |                                                                               |
| None, only on macOS | the names of the other programs in the same folders                                                                         | what the App Store or a cask of Homebrew brought, Safari, and hidden programs |
| winget              | `winget export`                                                                                                             | every source except `winget` and `msstore`                                    |
| apt                 | `apt-mark showmanual` and `dpkg-query`                                                                                      | what the installer of the system brought, and packages that every Debian has  |

- **Only names.** The node and the hub both compare each name with the form that its package manager allows (`nodelink/packages.go`) and drop everything else: a path, an address, a version. A list has at most 2,000 names for each manager.
- **Without a package manager** nothing can install a program again, so its name only reminds the owner. The node sends these as the manager `none`, and the API has them apart as `others`. An app that does not know them would otherwise show a list without a title. Which programs a cask brought stands in its receipt.
- **Gentle.** A program that is asked runs with low priority, without a terminal and without an input, so it can ask for no password, and all of them together are stopped after 4 minutes. The first `winget export` after a start took a minute on a real computer, later ones 15 to 20 seconds. `winget` gets no yes to an agreement. When it needs one for the Microsoft Store, only its own source is read, and the list says so.
- **A list is never lost to a mistake.** When a manager does not answer, its last good list stays, with the reason. When a manager is gone from the computer, for example after the disk was wiped, its list stays for 90 days.
- **A computer that did not answer** is asked again after a day, and so is one on which a package manager gave nothing. One that is off, or whose `tsyn` is too old, is asked at the next look.
- **A computer that is gone** keeps its list for a year after its last answer, or until the owner lets the hub forget it. `GET /package-lists` names every computer with a list, also those that left the tailnet.

### A new computer like an old one

_Set up like another computer_, on the page with the programs, takes the list of a computer with the same system. Everything is ticked that the new computer does not have. For that the app asks the new computer anew when the page opens. A list from before its disk was wiped does not count as installed. What came to the old computer without a package manager stands below as _Install by hand_. A program that the new computer has from anywhere under the same name is left out.

- **The node writes the file, and nothing starts.** `POST /devices/{deviceId}/package-files` takes the ticked names. The node (`node/packages/set_up.go`) writes them into `set-up` in its settings folder and answers with one line for the shell. The app opens a terminal with [that line typed](terminals.md#a-line-that-waits-for-enter). The owner reads it, presses Enter and gives the password there.

| Manager                | File          | Line                                                                                                                                                         |
| ---------------------- | ------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Homebrew and App Store | `Brewfile`    | `brew bundle install --no-upgrade --file=…`, with the whole path of `brew`, because a new shell may not know it yet                                          |
| winget                 | `winget.json` | `winget import --ignore-unavailable --no-upgrade -i …`. Without the first option one lost program stops all others                                           |
| apt                    | `apt.txt`     | `sudo apt-get update && sudo xargs -o -a … -n 1 apt-get install -y`. One program at a time, because one that this system does not have would stop all others |

- **It can be started again.** What is there already is passed over, and the file is replaced as a whole.
- **Without Homebrew** the answer is 409 `packages:no-manager`, and the app offers a terminal with the command of Homebrew's own installer.
- **An app of the App Store** needs its number. Those without one are named, to get them by hand.

## The devices of the owner for agents

A session that may do more than read has tools to list devices, wake one, send a file to one, and run one command on another computer. `agentUse` of a device says `ask` (the default), `allow` or `never`. A command always asks, also with `allow` and in `auto`.

| Tool                 | What it does                                                                                                    |
| -------------------- | --------------------------------------------------------------------------------------------------------------- |
| `list_devices`       | name, system, on or off, when it was last seen, battery, whether it takes files, and what agents may do with it |
| `wake_device`        | wakes a device that is off, and waits up to 90 seconds until it is on                                           |
| `send_file`          | sends a file or a folder of the session to a device, in the way of `tsyn send`                                  |
| `run_command`        | runs one command on another computer, and gives the exit code and the end of the output                         |
| `read_notifications` | shows [notifications of the devices](notifications.md#an-agent-that-reads-them), when the owner turned it on    |

- **One setting for each device,** `agentUse` in its config: with `ask`, which is the default, agents see it and the owner is asked before each use. With `allow` nobody is asked, except for a command. With `never` the device does not exist for them, and [a device of another person](#devices-of-other-people) never does.
- **The hub says when to ask, and the computer asks.** The answer of the hub to a tool can be a question. The node then asks the owner with it, like for any other request of the session, and calls the tool again with the id of that request. The hub does it only when this session got a yes to exactly this question. So a request rings once, waits as long as every other one, and is asked in each policy, also in `auto`.
- **A file goes from the computer of the agent, not through the tool.** The node packs what lies at the path and tells the hub its place in the folder, the size and the number of files. The owner is asked with these. After the yes the hub answers with the device, and the node sends as `tsyn send` does: straight to a computer when that works, else through the hub, where a device that is off fetches it later. What is sent is the list of files from before the question. A file whose size or time changed since then is not sent.
- **A command runs in the node of the other computer,** by `terminal.run`, only where the owner allows a terminal. It gets no shell, no input and the environment of a new terminal, and its output is one text of at most the last 64 KiB. The hub first lets that computer look whether the folder and the program are there, and asks the owner with the full path of the folder. Then it runs for 2 minutes, or up to 10 when the agent says so. It ends earlier when the turn is stopped, the program of the agent ends or a link breaks: the request ends on both links, and the node ends everything that the command started, first gently and after 2 seconds with force. What a command leaves running after its own end stays, on Windows it ends with it.
- **A yes for the session** is kept on the computer of the agent, like for its own commands, together with the id of the request. The node shows this id to the hub again, and the hub still compares computer, folder and command.
- **Nobody is asked in vain.** A device that is on already, that cannot be woken or that takes no files, and a file outside the folder, is said to the agent before the owner hears of it.
- **A tool may take as long as an answer,** up to 24 hours. By themselves, Claude Code gives up a silent call to an MCP server after 5 minutes, and Codex after the limit in its settings. The node sets a longer one for this server in both. Every call to the hub still ends after 5 minutes, and one that runs a command after 12.
- **Older versions:** an older node offers its agents no such tools, and an older hub gives none. The app shows the setting only when the hub knows it.

## NFC tags

A person holds the unlocked phone on a sticker, and the hub wakes a computer or runs a job. The sticker has only a code and the name of the app, so Android opens it without a question. What a tag does is one of the actions in `core.Actions`. A tag for a prompt asks for the lock of the app first. An iPhone and the web can neither write nor tap.
