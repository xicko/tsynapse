# Devices

What the hub knows about a device, where it is, and how a computer is woken and turned off. The reasons are in [devices.md](../decisions/devices.md) of the decisions.

## What a device is

The list comes from the Tailscale on the computer of the hub, over its local socket: no key for the admin API, and no question to a server of Tailscale. Tailscale knows the name, the owner, the kind of system and the addresses. About the computer behind another device it tells next to nothing.

- **The rest a device says by itself** as `facts`, a computer in the greeting of its node and an Android device over REST. They are only shown. Nothing decides by them who may do what, because a device could say anything.
- **A name of its own** (`displayName`) is used in every list and message. The name on the tailnet stays, because it is the address.
- **Its language** (`config.language`) is told by the app that runs on it, whenever the app shows another one than the hub knows. It only decides in which language the hub writes to this device. Without it, and for a language that the hub does not have, that is English.
- **A computer with a connected node is online,** whatever Tailscale says. Tailscale can lose its line to its own server while everything else goes on.

### Devices of other people

A tailnet can hold devices of people who do not use this hub. The hub does nothing by itself to a device whose owner is not in `TSYN_ALLOWED_LOGINS`: it tries no port, reads no battery, looks for no network card and does not keep where the device is. What somebody does by hand still works. A device with a tag has no owner and never counts as one of them.

## Characters

Each device has a small animal, so that devices are told apart at a glance. It is the same one wherever a computer is picked or named: with the devices, the agents and the terminals, and when a file is sent. It stands and blinks while the device is online, swings its tail more often while somebody uses it, walks while agents work on it, hops once when one of them has finished its turn, and sleeps while it is offline. While somebody wakes the device it stirs, stretches and yawns. It is only decoration: the state is always there as text and as a dot, and a screen reader hears the same as without it.

- **The hub gives it** and keeps it with the device, so every app shows the same one, also after another device came or left. No two devices share one while there are enough. The owner can choose another, or none.
- **Its name is text, not a fixed list.** An app shows the picture of the kind for a name that it does not know. A new character needs its picture (4 x 4 cells of 64 x 64 pixels: standing, walking, sleeping, and a row with a crouch, a leap, a stretch and a yawn) and its name in the hub and in the app. A test compares the two.
- **One with more in its picture is goofy** (`goofy.ts`), so far the chinchilla. Five more rows of cells hold four other poses to sleep in and four short moves. Offline it sleeps in one of its five poses, chosen by the second in which the device was last seen: the same on every screen and in the Android widget until the device is back, without anything to store. At rest, online and neither in use nor at work, it does one of its moves once in 3 to 5 minutes, in the same short moment as all others, and only where it is large: a small one beside a name stays calm, because a list can show it twenty times. The move in which it comes too close fills its whole picture, so it is only on the page of the device. A message about a device shows the curled pose, because it says nothing about when the device went.
- **Sharp at every size:** a pixel of the picture is always a whole number of pixels of the screen, so the size follows the screen and is at most the wanted one. A small one beside a name is drawn smooth instead, because whole steps would make it 18 to 43 points wide.
- **All move in one short moment, then stand still.** Between two moments nothing asks for a frame. One that is offline is a single picture without a timer. Nothing moves out of view, below another page or tab, in the background, with fewer animations or in the power saver of a phone.
- **On Android** a released app has its pictures as resources with a name, and a development build as files. The view (`modules/sprite`) opens both. No property of it may have the name of a style, because React Native would move the view by it.

## Places

Two devices are at the same place when they are on the same real network, like the Wi-Fi and the cables of one home. The hub finds that out by itself from the endpoints that Tailscale knows of each device. Waking picks its helper by it, and ADB its computer.

**What proves it.** Almost every home has the same private addresses, so they alone prove nothing. Two devices are together when one is in the private network of the other, and both have the same router (by its hardware address), a public IPv6 address in the same /64, or the same public IPv4 address. Different routers are proof against it, whatever else fits.

- **Strangers can share a public IPv4 address** when the provider puts many homes behind one. When the hub sees signs of that, it stops believing this address.
- **Addresses of virtual networks make no place,** such as those of Docker or a VPN.
- **A device that is off keeps its last place.** One that is on and at no known place has none, like a phone on mobile data.

**Home** is the place where the hub and a phone are together: a hub can stand in a data centre, a phone never does. For a hub elsewhere it is the place with a phone and the most computers. What the owner says wins.

**Home, away or unknown** (`GET /presence`) says where the phone is that the owner carries. Home counts at once, away only after some minutes. When it looks as if the internet at home failed, or a phone is silent for long, the answer is `unknown`, and whoever uses it has to say what happens then.

**A whole place that goes offline is one message,** with the time and the devices in it, and one when it is back. The hub sees no router, so it goes by its devices: all are gone, at least two of them left within 5 minutes, and one is a computer that [should be on](operation.md#problems). Without such a computer nobody knows if they were only turned off.

- **The message comes after 5 minutes,** because a router needs a few to start again.
- **"Now offline" of a single device waits up to 3 minutes** for others to follow, and only at a place where that can happen. When a node there still answers, the network works, and it is told at once.
- **When it is back, the message names who is still off.** It waits up to 3 minutes for all. Computers get 10 minutes to start before one is reported as gone.
- **What is held back is stored** (`device_held_alerts`), so a restart of the hub loses no message and repeats none.
- **The place of the hub is left out.** Without internet there the hub reaches nobody. After it was cut off or turned off itself for more than 2 minutes, it blames no place and no computer for the next 3.
- **It is a problem of its own,** so its switch is with the other problems, and the one for alerts of devices does not reach it. Who mutes it hears nothing while a place is offline.

**What it cannot tell apart:** two homes of one owner behind one shared public address with the same numbers, no node and no IPv6. A computer without a node that sends everything through another VPN loses its place. A computer and a system inside of it, such as Linux in WSL, are two devices, so when nothing else is on there, its failure looks like that of the place.

## Batteries

`charging` means on every system that the device has power from outside, also when it is full. `holding` says beside it that the battery rests although it is not full, for example at a limit. An iPhone can report only while the app is open. An Android device that stays silent is read over ADB, if it allowed a computer before, and is never made to ask.

**The way of a battery is kept for 7 days,** from what the devices report anyway. There is a row when something changed and one after an hour, so a phone never wakes up for it. Only the owner reads it, because it shows when somebody is up. When a device no longer shares its battery, the rows go.

The app looks for falls in it: 10 points or more within an hour, and at least one and a half times what the battery usually loses. For a computer it says how busy the processor was meanwhile. What a program on a phone used is not known, because Android and iOS do not tell it to an app.

## The state of a computer

The hub asks each linked computer once a minute how busy, full and warm it is. The node answers with sums since its start, so the hub can make the mean of any time. **Not available is never zero.** Only the owner reads the numbers, because they show when somebody works there. In WSL and in a virtual machine they are those of that system.

On Linux the node reads only the sensor of the processor, because reading the one of a disk or a graphics card can keep it from sleeping. Many desktop computers with Windows have no temperature to read.

**The history goes back 7 days.** The state is kept once a minute and read in steps, each the mean of its minutes. The room on the disks is kept when a computer tells it: once an hour, within 5 minutes when a hundredth of a disk came or went or when little is left. A longer silence means that the computer was off or away.

**The largest programs are read only while somebody looks:** the ten that hold the most memory, and up to ten others that keep the processor busiest. All processes of one program count together, on macOS all of one app. A program has the name of its file, because its title can hold what it was started with. macOS tells only about the programs of the account that the node runs with.

**A program ends after a question.** The node asks its oldest processes to end, on Windows by closing their windows, and looks for 3 seconds what is left. Only then the app offers force, with a second question. The node compares when a process began right before it ends it, because the system gives the id of an ended one to another.

## What did not come back

A computer notes once in 5 minutes what runs on it, only on its own disk (`node/comeback`). After a restart it waits 5 minutes, compares, and tells the hub how much is missing. The hub makes a problem of it. The names stay on the computer and are read while its owner looks.

- **What counts** ran for at least 5 minutes before the restart: services, tmux sessions, and programs of the account that held a port below 32768. On Linux these are services that start by themselves or by hand, not those that a socket or the bus starts. On Windows they start by themselves and are no part of Windows. On macOS they are agents that are not from Apple.
- **What was closed before** is not missed. Between the last look and the restart are up to 5 minutes, so one that was closed in that time is named too much.
- **Agents are not in it,** and neither are the servers that they started, because the hub [goes on with them](agents.md) by itself.
- **A list that cannot be read** after the restart says nothing about its kind until it can be read.
- **Starting again** is there for a service that the account may start, and for a tmux session. Its windows open in their folders. What ran in them does not start, because a command line can do harm the second time. A program with a port is only named.
- **It ends** when all runs again, when somebody leaves the rest off, or after 7 days.

## Which device is in use

`tsyn news` says when somebody begins and stops using its computer, and the hub shows it as `inUseSince` of the device. The app says "In use now" on its row and its page, there also since when. Two devices can be in use at once.

Where a file or a page is sent, the device in use stands first with the same words. The last target of a file stays chosen.

- **Only that, and only now.** The hub keeps it in memory, without a history and without what is done there. Only the owner of the device reads it.
- **In use** means a key or the mouse within the last 2 minutes, an open lock, and the screen in front of this account. A lock ends it at once.
- **Input from another computer does not count.** macOS counts only what its own keyboards and mice do. On Windows and Linux a session that is shown elsewhere is not in use. What a program types into the session itself cannot be told apart there.
- **A phone says it only after its owner turned that on,** with a switch on its own page. It then means a screen that is on and unlocked for more than 3 seconds. Android tells the app so while the app may read notifications, otherwise it counts only while the app is open. An iPhone does not say it.
- **A phone that is controlled from elsewhere is not in use.** The hub ends it with the first command or when its screen opens elsewhere, and does not believe the phone until a minute after the end.
- **A phone in use does not quiet the other phones.** It says so with `phonesRing`. Only a computer quiets them.
- **Silence is not use.** A computer says it again every 2 minutes, and the hub forgets it 30 seconds after that. A phone says it again after 9 minutes and is forgotten after 10, so it sends nearly nothing.
- **It waits instead of asking.** The system tells about a lock. The last input is read only when the answer can have changed: once in 2 minutes while somebody is there, every 10 seconds while nobody is and the screen is open. When the system does not say it, the next look is a minute later.

## Waking computers

A node tells the hub which network cards its computer has and in which networks, so a computer that is off can be woken although nobody typed an address.

- **Only real cards count,** with their permanent address. A private Wi-Fi address changes and is refused. A typed address always wins.
- **Nodes on the same network send,** and the app says before the press who that is. When nobody there can, it names the computer that was there last.
- **A computer without a node** is found by a trusted neighbour, or by a rooted phone. An answer counts only when Tailscale reached the computer directly at that address. So a virtual machine never gets the card of its host.
- **macOS asks before a program may use the local network.** The node opens a socket at its start, so that the question comes while somebody is there.
- **Whether a computer is ready to wake** is read while it is on, and nothing is changed. What could not be read is `unknown`, and then it is never called ready. No system tells whether the BIOS or UEFI leaves the card powered.
- **"Wake and …" is a wish of the open page,** not of the hub. It ends when the page is left, or when what was asked changes, so nothing starts that nobody looks at.

## Turning computers off

| System | What stands in the way |
| --- | --- |
| Windows | No sleep with only Modern Standby, because Windows gives programs no way to start it. A shutdown is a full one, without fast start, because many cards wake only from that |
| macOS | Only sleep and lock. For a shutdown macOS asks on the screen of the Mac |
| Linux | What polkit allows to this user without a password |

- **The computer of the hub has none of this.** Nothing could wake it again.
- **A program with unsaved work may stop it.** Force is always a second request.
- **A departure that somebody asked for is not an alert,** but only this one. A computer that said it leaves counts as offline at once, although Tailscale needs some minutes to notice.

## Installed programs

The hub remembers which programs each computer has, so that the list is there on the day a computer breaks. It asks once a week, and a list is not lost when a manager does not answer or the disk was wiped.

- **Only names travel,** and the node and the hub both check their form. A Brewfile is Ruby, and a list can hold an address with a login.
- **Nothing is installed by tsynapse.** *Set up like another computer* writes a file there and types one line into a terminal. The owner reads it, presses Enter and gives the password there.

## The devices of the owner for agents

A session that may do more than read has tools to list devices, wake one, send a file to one, run one command on another computer, and suggest a [rule](rules.md). `agentUse` of a device says `ask` (the default), `allow` or `never`. A command and a rule always ask, also with `allow` and in `auto`.

- **The hub decides that it has to ask, and the computer of the agent asks,** as for any other request of the session. A yes counts for exactly this question.
- **Nobody is asked in vain:** what cannot work is said to the agent before the owner hears of it.
- **Claude Code gives up a silent tool after 5 minutes by itself,** and Codex after the limit in its settings. The node sets a longer one for this server in both, because an answer may take hours.

## NFC tags

A person holds the unlocked phone on a sticker, and the hub wakes a computer, runs a job or starts [rules](rules.md). The sticker has only a code and the name of the app, so Android opens it without a question. What a tag does is one of the actions in `core.Actions`. A tag for a prompt asks for the lock of the app first. A tag without a name of its own is called after what it does, in the language of who reads it, as a [rule](rules.md) is. An iPhone and the web can neither write nor tap.
