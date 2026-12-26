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
- **On Android** a released app has its pictures as resources with a name, and a development build as files. The view (`modules/sprite`) opens both.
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

On Linux the node reads only the sensor of the processor, because reading the one of a disk or a graphics card can keep it from sleeping. Many desktop computers with Windows have no temperature to read.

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

A session that may do more than read has tools to list devices, wake one, send a file to one, and run one command on another computer. `agentUse` of a device says `ask` (the default), `allow` or `never`. A command always asks, also with `allow` and in `auto`.

- **The hub decides that it has to ask, and the computer of the agent asks,** as for any other request of the session. A yes counts for exactly this question.
- **Nobody is asked in vain:** what cannot work is said to the agent before the owner hears of it.
- **Claude Code gives up a silent tool after 5 minutes by itself,** and Codex after the limit in its settings. The node sets a longer one for this server in both, because an answer may take hours.

## NFC tags

A person holds the unlocked phone on a sticker, and the hub wakes a computer or runs a job. The sticker has only a code and the name of the app, so Android opens it without a question. What a tag does is one of the actions in `core.Actions`. A tag for a prompt asks for the lock of the app first. An iPhone and the web can neither write nor tap.
