# Control of Android phones

How commands, a shell and the screen of a phone work over ADB.

## ADB ports

The ADB feature needs one number for each phone. It comes from the first of these that is known:

1. **Typed** in the app, in the config of the device.
2. **Reported by the phone.** The Android app looks when it starts, every 15 minutes and after each change that it made itself. It reports the port that its firewall limits to the tailnet. Otherwise, while Wireless debugging is on, it looks for `_adb-tls-connect._tcp` with mDNS and takes the port only if exactly one is announced from an address of this phone. A port that is open to every network is not reported, because any app could have opened it. The section for wireless ADB lets root check it first.
3. **Found by the hub.** Every 10 minutes the hub tries port 5555 of each Android device that is online and has no other port. This finds a TV or tablet without the app.

`foundAdbPort` in the device says what was found and by whom, also while a typed port hides it.

**Connections open when they are needed.** A command or a PIN connects, and the node closes a connection that it opened itself after 10 minutes without use, because an open one keeps the phone awake. It leaves connections alone that somebody else opened.

**Which computer is used.** Of those that the phone has allowed, the hub takes

1. its own computer, when that one offers `adb`, because it is on whenever the hub is,
2. a computer at the same [place](devices.md#places) as the phone,
3. any other.

- The [screen of a phone](#the-screen-of-a-phone) takes the second one before the first, because its video is large.
- Another one takes over while the first is off or fails. The better one is used again for the next command after it is back. A running command or live view stays where it is, because no connection is closed for this.
- The hub waits at most a second for the answer of a better computer while another one is ready, and at most 4 seconds until a better one has connected. One that failed is left alone for 10 minutes.
- A better computer that the phone has not allowed is not tried while another one works. So the phone shows no question for it.

**One computer asks at a time.** A phone has to allow the key of each computer on its screen. The hub remembers which ones it allowed and tries those first. When a phone reports a new port and allows no computer yet, the best trusted one in this order asks at once, while the phone is in the hand of its owner. The app names the computer. A command never makes a second computer ask, only a press on **Try again** does. Phone control connects by itself when it opens, once for each visit, and not while a computer is asking.

**Wireless debugging needs pairing.** Its port lets in only computers that were paired once. The app takes the 6 digits and the port of the window "Pair device with pairing code" (`POST /devices/{id}/adb/pair`).

- `GET` on the same path lists the trusted computers, the best one first and those that the phone already knows last. The app names the first one before the press and lets the owner choose another. The hub pairs exactly the named one, or says that it cannot. For a second computer the owner does it again.
- The computer runs `adb pair` with the Tailscale address of the phone. When nobody answers there and the computer is in the same network as the phone, it tries the address in that network. The hub knows both from its [places](devices.md#places). When another computer is in that network, the hub names it, and the owner decides. A wrong code is never tried a second time.
- `adb` prints the same line for a wrong code and for a port where nobody listens. So the computer looks after a failure whether anything answers there. The window stays open after a wrong code, and the same code still works. An `adb` before version 30 cannot pair, and the app says on which computer it is too old.
- Wireless debugging has a second port, on the page before that window. It lets in paired computers and does not pair. The hub knows it from the phone and says so when somebody types it.
- The owner takes the pairing back on the phone, under Paired devices. That can also take away the permission that the computer has over a cable.
- A paired computer counts as allowed. When the phone stops knowing it, the hub notices with the next connection and offers to pair again.

**A command has 30 seconds.** The node ends it then and returns what it printed with `timedOut`. The hub waits 5 seconds longer, so the answer still comes. Of a long output the node keeps the first 64 KiB and the end, whole lines only, up to 1 MiB in all. A line in between says how much is missing. A node from before this returns nothing after 30 seconds, and the hub says so.

**A failure has a cause.** The hub reads the answer of adb and sets the `type` of the problem to `urn:tsynapse:adb:` and one of these words. The app chooses the button by it and never reads the sentence.

| Word | Meaning |
| --- | --- |
| `offline` | Tailscale does not see the phone, and it did not answer within 8 seconds |
| `refused` | nothing listens on the port, as after a restart of the phone |
| `silent` | the phone is online, but nothing comes back from the port |
| `unpaired` | the port belongs to Wireless debugging, which does not know the computer |
| `wrong-code`, `not-pairing`, `other-port` | pairing: the phone did not take the code, nobody answers on that port, or it is the port that ADB itself answers on |
| `not-allowed` | a computer waits for the prompt on the phone |
| `not-ready` | adb lists the phone, but not as ready |
| `no-port`, `unconfirmed-port` | the port is missing, or the hub only found it by trying |
| `no-computer`, `older-node`, `older-adb` | no linked computer can run ADB, or the version of its tsyn or of its `adb` cannot do this |
| `unfinished` | adb did not finish what the hub asked for |
| `still-locked`, `lock-unknown`, `lock-screen-hidden` | how unlocking ended |

- When several computers fail, the most telling cause wins: a refusal says more than silence.
- A phone that Tailscale calls offline is still tried once, on one computer, because Tailscale can be late.
- When adb says that the phone is gone before anything reached it, the hub connects again and repeats the command once. A command that may have run is never repeated.

**Unlocking reads the lock screen again after Enter**, up to 4 times. It succeeds only when the lock screen is gone, also when it was gone before.

**Apps.** `GET /devices/{deviceId}/apps` lists the apps with an icon in the launcher and those that somebody installed, the ones used last first. The names come from notifications and from the icons that the hub has. Nothing is looked up on the internet, because that would tell a stranger which apps are installed. `POST /devices/{deviceId}/apps/{package}/actions` opens, stops, shows or uninstalls one.

## A phone, live

`POST /terminals` with `deviceId` instead of `nodeId` shows a phone over ADB: its shell, or what `arguments` name, such as `logcat`. The hub picks the computer, as for a command. From there on it is a terminal like any other, with the same stream, replay and takeover, so it survives a reconnect.

- The node runs `adb` in a pseudo-terminal of its own. The methods are `adb.open`, `adb.join`, `adb.close` and `adb.sync`. They belong to the capability `adb`, so nobody has to be trusted with `terminal`.
- The arguments pass the same allowlist as a command, in the hub and in the node.
- It ends an hour after the last look, whatever runs in it, because an open connection keeps the phone awake. While it is open, the node does not close the connection.
- A computer with an older node answers `older-node`. The app then sends the command in the old way.

## The screen of a phone

`POST /screens` with `deviceId` and a `quality` shows the screen of a phone and lets the caller use it. The answer has an `id`, and `/screens/{id}/stream` is the WebSocket for the pictures and the touches.

```
phone                      node                              hub                     app
scrcpy server  -- ADB -->  node/screen  -- adb.screen -->  screens  -- socket -->  features/remote/screen
```

- **On the phone** runs the server part of [scrcpy](https://github.com/Genymobile/scrcpy), which `tsyn` carries inside. The node writes it to `/data/local/tmp` for the time of the view. It ends when its ADB connection ends, for whatever reason, and takes its file with it. It changes no setting: it reports activity instead of a longer screen timeout. A phone that slept when the view began goes back to sleep.
- **On the node** `node/screen` runs an ADB server of its own while somebody looks, passes the packets of scrcpy on without decoding them, and lets through only the messages that it knows: keys, text, touches, scrolling, back, paste and turning the screen.
- **On the hub** `screens` keeps the view in memory only. A view waits 20 seconds for its first socket and 10 seconds for a lost one. A socket that closes by itself ends it at once. A login can look at 4 screens.
- **In the app** the picture is a DOM component, as the terminal is. `player.ts` takes WebCodecs or Media Source Extensions and loads only the one that it needs.

**One slow part slows nobody else.** The app acknowledges each byte that arrived. When more than about 0.6 seconds of video is under way, the node drops pictures instead of queueing them, says so with `{"skipped":true}`, and asks the phone for a full picture when there is room again. Nothing waits in the node or the hub, so what you see is never old.

**The quality follows the line.** Each picture carries the time when it was made. The app compares it with the time when it arrives. When pictures come more than 250 ms later than the fastest ones for two seconds, or some were dropped, it asks for a quality that the line can carry. After 12 calm seconds it tries the next better one, and waits twice as long after each try that failed. It never asks for more pixels than its window has. **Quality** in the app sets it by hand.

**A finger stays on its run.** A new quality starts a second run of scrcpy. The node changes over at its first picture, but not while a finger is down. It converts touches that were still meant for the old size.

| Frame | From the app | From the hub |
|---|---|---|
| binary | one control message of scrcpy | one packet of scrcpy with its header. An empty one every 5 seconds says that the socket lives |
| text | `acknowledged`, `quality`, `dark`, `again` for a full picture | `skipped`, or `problem` with the reason before the socket closes |

The socket closes with 4001 when it was opened elsewhere and with 4004 when the view is over.

## A phone for tests by agents

The owner can mark a phone as **for tests by agents**. No phone is marked at first. While at least one is, every session that may do more than read gets tools for it, over the same MCP server and the same call (`agent.crew`) as the tools of a manager. `testphones` has the rules, `agents` knows the session, and `adb` drives the phone through a node, as for the owner.

| Tool | What it does |
| --- | --- |
| `list_phones` | the phones for tests, and which session holds which |
| `take_phone`, `give_back_phone` | begin and end the use of a phone. `take_phone` can wait up to 4 minutes for one that is taken |
| `install_app` | puts an APK from the computer of the agent on the phone, over the build that is there |
| `look_at_phone` | a picture of the screen and the elements on it |
| `open_app`, `tap`, `type_text`, `swipe`, `press_key` | one step each. The answer is the screen after it |
| `pick_file` | gives a file of the computer of the agent to an app on a simulated phone that asks for one |
| `answer_permission` | allows or denies the permission that an app on a simulated phone asks for |
| `read_app_log` | the last lines in the log of one app |

- **One session holds a phone, and a session holds one phone.** The database keeps this (`test_phone_uses`), so it holds after a restart of the hub and when two sessions ask at the same moment. Actions name no phone, because there is only the one that the session holds.
- **A use has an end:** the session gives the phone back, the session ends, nobody used the phone for 10 minutes, or the owner takes it back. A session that asks for a taken phone hears who has it and since when.
- **The owner takes it back at once.** The call that runs is stopped. That session gets no phone until the owner writes to it, and the phone rests for 10 minutes, so that the next session does not take it out of the hand of the owner. The owner can let agents use it earlier.
- **In the app** the switch is with the other settings of the phone, behind a warning and the lock of the device. A device that may not mark a phone shows why. The page of the phone and the session show that an agent uses it, each with a button that takes it back at once.
- **A picture and names.** Each answer has a JPEG with 1,200 pixels on its longer side and the elements as lines, such as `e7 [button] "Save" #save at 270,1104`. A model taps `e7`, and the hub knows where that was in the last answer. This costs few tokens and hits better than coordinates read from a picture. Where an app names nothing, coordinates in the picture work too.
- **How a build gets on the phone.** The agent names a file on its computer. That computer may be another one than the computer that reaches the phone, so the hub passes the file on in parts of 256 kB (`agent.readBuild`, `adb.install`), with at most 8 of them on the way. The hub stores nothing. The computer of the phone keeps the file in a private folder until `adb install -r -d -t` has ended. The data of the app stays. An APK may have up to 500 MB, and a bundle (`.aab`) is refused.
- **When Android refuses a build,** the node sends only the code, such as `INSTALL_FAILED_UPDATE_INCOMPATIBLE`, and the hub says in words what to do. No tool uninstalls an app, because its data would be lost.
- **How the screen is read.** `uiautomator dump` fails while something on the screen moves. The node carries the snapshot helper of [agent-device](https://github.com/callstack/agent-device), an app of 57 kB that reads the tree of the accessibility service, and installs it on the phone the first time (`node/adb/look`). Without it a picture still comes, and no elements.
- **Limits:** only letters, digits and signs of ASCII can be typed, because `input text` knows no others. There is no tool to unlock a phone with a PIN. A phone for tests should have none.
- **Older versions:** an older node offers its agents no such tools. One that drives the phone and is older says that it needs an update.

### A simulated phone

One real phone is not enough for many agents at once. A computer on Linux that has Docker, `adb` and the image of [apksim](https://github.com/aglose/apksim) gives each of its sessions an Android of its own. `list_phones` shows it as `simulated`, and the same tools work on it.

- **It is found by itself.** The node looks for the image every 5 minutes and tells the hub (`agent.simulates`). It never fetches the image, which has 1.8 GB: `docker pull` with the name in `node/simulated/docker.go` does, and then every session on this computer has the phone. Nobody marks it, because it holds nothing of the owner.
- **`install_app` starts it.** One container runs one app, so there is nothing to see before a build is there. The first build takes about 15 seconds, the next one goes over it with `adb install` in a few. The app needs libraries for the processor of the computer, mostly `x86_64`, and the node says so before it starts anything.
- **When the app ends, the container ends,** and `read_app_log` still shows why.
- **Its screen is read with its own `uiautomator dump`,** which always answers here. The helper for real phones would run inside the process of the app and leave 8 threads there with each look, until the phone has none left. The price: headings are texts, and lists do not say that they go on.
- **The picker for photos and files is not in the picture.** The simulator only writes to its log that an app waits. The node reads this with each look, the agent hears it, and `pick_file` answers (`agent.pickSimulated`): the node copies the file to `/sdcard/Download` of the phone and names it to the simulator. Without a file the picker closes. A real phone shows its picker, so there the agent taps.
- **Neither is the question for a permission.** It works the same way: the agent hears for what the app asks, and `answer_permission` answers (`agent.permitSimulated`).
- **Its shell is no real shell.** It knows no functions, no `if` and no pipes, so the scripts for a real phone fail there. The hub sends words (`agent.doSimulated`), and the node quotes each of them. Only `input` and `am` are allowed.
- **Limits:** 4 phones at once on a computer, and none while less than 2 GB of its memory is free. Each has at most 1.5 GB and two processors. An app such as ours needs about 520 MB at rest.
- **It ends** like the use of a real phone, and also when the node ends. If the hub is away, the node ends it after 15 minutes without use. What an earlier run left is removed at the next start.
- **What it cannot prove:** push, because there are no Play Services, root, the notification listener, work in the background, battery, sleep and speed. A web view stays blank. The agent is told so when it takes the phone.
- **In the app** the session shows it, with a button to stop it. There is no live view yet.
