# Phones

What would open a phone to others, or take it out of the hands of its owner, when somebody changed it by mistake. How a phone is controlled is in [phone-control.md](../architecture/phone-control.md) of the architecture.

## ADB

| Decision | Why |
| --- | --- |
| ADB subcommands are allowed by name, not refused by name | `adb` has many subcommands and options that act on the node, and some run another command after them. A list of refused names would miss the next one |
| The hub sends no PIN and no text to a port that it only found by trying 5555 | ADB proves the computer to the phone, but not the phone to the computer. A port that is typed, limited by the firewall of the phone or announced by it is one that somebody vouches for |
| A connection opens on use, and the node closes it after 10 quiet minutes. A live view of a phone ends after an hour without a look | An open connection keeps the phone awake, and each computer that connects makes the phone ask |
| Recent commands stay on the device where they were typed | They can hold something private, and the hub never stores what goes to a shell |
| The list of apps has the names that the hub knows from notifications, and otherwise the package | A lookup in a store would tell it every installed app |
| Pairing names the one computer before the code is typed, and each code pairs only that one | That computer has a shell on the phone afterwards |

## Servers of ADB and cables

| Decision | Why |
| --- | --- |
| Phones go through an ADB server of the node's own, on a socket file that only its user can open, without USB. The node never starts the usual one | The usual server has the key of the owner and asks nobody, so every account on the computer could use a phone. A USB device chooses its serial, and can take the address of a phone |
| For a phone on a cable the node uses the usual server when one of its own account runs, and otherwise one with USB for the time of use | Only one server can hold a USB device. Ending the usual one would take the phone away from Android Studio |
| A phone on a cable has the name of its plug: a random name of the server and the number of the plug | The phone chooses its serial, and `adb` counts plugs from 1 again in each new server, so an old proof could count for another phone |
| A phone on a cable proves itself with a word that it sends to the hub over Tailscale. Without the proof the cable is not used | What a phone says over the cable can be made up, and the owner types a PIN into what they see |
| The usual server that an older version left running is ended once, and only when nothing uses it | Nobody can tell who started it. Android Studio, `logcat` and scrcpy keep a connection to it |
| The node talks to its server with about 100 lines of our own | `adb forward` would open a port that every program on the computer can use. `gadb` (0.1.0) cannot open a socket of the phone by name |

## Root

| Decision | Why |
| --- | --- |
| Root is used after one confirmation, for fixed commands with checked values: this app, the port of ADB, and Tailscale | The limit is what root may do, not how often the owner is asked |
| ADB opens on a fixed port that only the tailnet reaches, not with the wireless debugging of Android 11 | That one needs Wi-Fi and takes a new port each time, and every network the phone is on can reach it. See [security.md](../security.md#wireless-adb-on-a-rooted-phone) |
| The limit for ADB is in the `mangle` table before routing, not in `INPUT` | Android clears `INPUT` each time its network service starts, while ADB keeps listening |
| The Magisk module is built from this repository, and its SHA-256 is fixed in the code | A download would only be as safe as the account that offers it |
| The app never installs its module next to another one that opens ADB | Two modules would fight over one setting at every start |
| What the owner turns off in the settings of Android stays off, also with root. Only what an update turned off is turned on again | The app sets itself up, it does not overrule the owner |
| The app checks each step without root, and opens the root shell only when something is missing | A check every 15 minutes would start `su` each time, and Magisk shows a message for each start |
| The root shell is a small one of our own, not libsu (6.0.0) | libsu falls back to an ordinary shell when root is refused, has no limit of time for one command, and keeps its shell for good |
| Tailscale is started again at most once in 30 minutes, with a longer pause each time that it was in vain, and only after other computers of the tailnet were asked | When another computer answers, the hub is what is down. Otherwise Tailscale would be ended all night for nothing |
| Tailscale is brought back with its own command, not with "Always-on VPN" of Android | That would bring it back after **Disconnect**, and take the place of another VPN |
| A Tailscale from a module is started only when there is exactly one such module that is not turned off. A daemon without an address is left alone | Somebody turned it off or logged out, and a start would work against that |

## Mock locations

| Decision | Why |
| --- | --- |
| Nobody reports the position. The hub keeps how far the phone was at one moment, and everybody calculates the rest | A report each second costs battery, and would be a history of places |
| It always has an end, and the phone keeps it without a connection | A forgotten mock location leaves navigation, weather and alarms at the wrong place |
| The map comes through the hub, not straight from its servers | Otherwise they would see the address of every phone and browser. The content policy of the web app stays closed |
| The hub thins out a long route with 40 lines of its own | `orb` (0.15.0) does it too, and brings the driver of MongoDB and Protocol Buffers along |
| An agent asks for each mock location, also with `allow` | The owner allowed waking and files. A wrong place reaches all apps of the phone |
| The owner sees the words of an agent, and the hub searches after the approval. So the request has no length of the way | A search before it would send the words of an agent to a server on the internet without the owner |

## The screen, and agents on a phone

| Decision | Why |
| --- | --- |
| The server part of scrcpy (5.2) is embedded unchanged, and a test compares its SHA-256 with the published one | It runs with the rights of ADB on the phone |
| The messages of scrcpy and the boxes of the video are our own code | `@yume-chan/scrcpy` (2.3.0) knows servers up to 3.3.3. `jmuxer` (2.1.4) ran 120 ms behind, and `tinyh264` needs WebAssembly, which our content policy refuses |
| The ADB server for a screen runs with `ADB_BURST_MODE=1` | Without it ADB waits for an answer after every piece. At 200 ms to the phone, the pictures came in 4 heaps a second |
| Agents use the snapshot helper of `agent-device` (0.22.14), not the program | The program drives ADB by itself, so two places would decide about a phone |
| Whether an agent may use a phone is asked once, when the owner marks the phone, and not at each tap | Nobody reads the hundredth question of a test. The mark is on a phone that is meant for this |
| Agents get no tool that uninstalls an app | It deletes the data of the app for good, and the agent could name any app |

## Stickers and tiles

| Decision | Why |
| --- | --- |
| An NFC sticker holds only a random code, and the hub knows what it does | A lost or copied sticker tells nothing |
| With a lock on the app, a tile and a widget only open it | Whoever finds the phone unlocked would otherwise run what the lock is for |
