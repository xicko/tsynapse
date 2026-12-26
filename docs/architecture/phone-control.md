# Control of Android phones

How commands, a shell and the screen of a phone work over ADB. The reasons are in [phones.md](../decisions/phones.md) of the decisions.

## ADB ports

The hub needs one port for each phone. It takes the first that is known: the one that somebody typed, the one that the phone reports, or 5555 when the hub finds it open. A phone reports only a port that its firewall limits to the tailnet, or the one of Wireless debugging. A port that the hub only found by trying gets no PIN and no text, because another app could answer there.

- **Connections open when they are needed** and are closed after 10 minutes, because an open one keeps the phone awake.
- **Which computer:** first the one of the hub, then one at the same [place](devices.md#places) as the phone, then any other. For the screen the one at the same place comes first, because video is large.
- **One computer asks at a time.** A phone has to allow the key of each computer on its screen. A command never makes a second computer ask.
- **A command that may have run is never repeated.** It has 30 seconds.
- **`adb devices` does not show these phones,** because the node has an ADB server of its own. A terminal or an agent that needs one runs `adb connect <address>:<port>`. That starts the usual server, which [every account on the computer can use](../security.md#phones-over-adb) until `adb kill-server`.
- **A phone on a cable needs no port.** `adb devices` shows only a serial number, which a phone could make up. So the phone sends a random word of the hub back over Tailscale, and Tailscale names the device. This counts for an hour and for one plug. Without Tailscale on the phone, before Android 10 and with an older node the cable is not used.
- **Only one ADB server can hold a cable.** When the usual one runs and belongs to the account of the node, the node goes through it. Otherwise it starts one of its own for the time of use. While that one runs, `adb devices` in a terminal does not show the phone. The terminal gets it within a minute, unless the node is using it.
- **Computers look for cables only when somebody needs one,** so when the choice of phones opens, when the page of a phone without a port opens, or when such a phone is used. Never on a timer. A port that the hub only found by trying is used at once, and only a PIN, a text, a live view and the screen look for the cable first.
- **A failure has a cause,** a fixed word in the `type` of the problem (`urn:tsynapse:adb:…`). The app chooses its button by it and never reads the sentence.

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

- The hub picks the best trusted computer that the phone does not know yet, and the app names it. For a second computer the owner does it again.
- The computer runs `adb pair` with the Tailscale address of the phone. When nobody answers there, a computer in the same network as the phone tries its address in that network. The hub knows both from its [places](devices.md#places). A wrong code is never tried a second time.
- `adb` prints the same line for a wrong code and for a port where nobody listens. So the computer looks after a failure whether anything answers there. The window stays open after a wrong code, and the same code still works.
- Wireless debugging has a second port, on the page before that window. It lets in paired computers and does not pair. The hub knows it from the phone and says so when somebody types it.
- The owner takes the pairing back on the phone, under Paired devices. That can also take away the permission that the computer has over a cable.
- A paired computer counts as allowed. When the phone stops knowing it, the hub notices with the next connection and offers to pair again.

**A phone on a cable needs no port.** USB debugging has to be on, and the phone has to allow the computer once. Then commands, apps, the shell and the screen go over the cable, before any port. The app says "Connected through Mac, by cable".

- `adb devices` shows only a serial number, and a phone could make that up. So the phone proves over Tailscale which device it is: the hub makes a random word and has the phone send it back with `nc` in `adb shell` (`POST /adb/cable-proofs`). Tailscale names the device behind that connection.
- The proof counts for an hour, and only while the phone stays plugged in: `adb` gives each plug a new number, and the node reports it in `cable`. The hub then calls the phone `cable:<number>`, and the node runs `adb -t <number>`. When a computer links again, its proofs are forgotten. A phone that did not answer is asked again after 20 seconds at the earliest. `GET /adb/connections` waits at most a second for a proof.
- When the phone has no port, a command waits for the proof. Otherwise it takes the port, and the proof is made beside it for the next command.
- Without Tailscale on the phone there is no proof, and the cable is not used. The same is true before Android 10, which has no `nc`, for a computer with an older node, and for a hub that listens on no tailnet address.
- A phone that proved itself stays reachable over the cable when it goes offline in Tailscale, until the hour is over.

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
| `no-computer`, `older-node` | no linked computer can run ADB, or its version cannot do this |
| `unfinished` | adb did not finish what the hub asked for |
| `still-locked`, `lock-unknown`, `lock-screen-hidden` | how unlocking ended |

- When several computers fail, the most telling cause wins: a refusal says more than silence.
- A phone that Tailscale calls offline is still tried once, on one computer, because Tailscale can be late.
- When adb says that the phone is gone before anything reached it, the hub connects again and repeats the command once. A command that may have run is never repeated.

**Unlocking reads the lock screen again after Enter**, up to 4 times. It succeeds only when the lock screen is gone, also when it was gone before.

**Apps.** `GET /devices/{deviceId}/apps` lists the apps with an icon in the launcher and those that somebody installed, the ones used last first. The names come from notifications and from the icons that the hub has. Nothing is looked up on the internet, because that would tell a stranger which apps are installed. `POST /devices/{deviceId}/apps/{package}/actions` opens, stops, shows or uninstalls one.

## A phone, live

`POST /terminals` with `deviceId` shows a phone over ADB: its shell, or a command such as `logcat`. From there on it is a [terminal](terminals.md) like any other, but under the capability `adb`. It ends an hour after the last look, whatever runs in it.

## The screen of a phone

```
phone                      node                              hub                     app
scrcpy server  -- ADB -->  node/screen  -- adb.screen -->  screens  -- socket -->  features/remote/screen
```

- **On the phone** runs the server part of [scrcpy](https://github.com/Genymobile/scrcpy), which `tsyn` carries inside. The node writes it to `/data/local/tmp` for the time of the view. It ends when its ADB connection ends, for whatever reason, and takes its file with it. It changes no setting: it reports activity instead of a longer screen timeout. A phone that slept when the view began goes back to sleep.
- **On the node** `node/screen` runs an ADB server of its own while somebody looks, passes the packets of scrcpy on without decoding them, and lets through only the messages that it knows: keys, text, touches, scrolling, back, paste and turning the screen. A phone on a cable goes through the usual ADB server of the computer, because only one server can hold a cable.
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

The owner can mark a phone as **for tests by agents**. No phone is marked at first. Sessions that may do more than read then get tools to take it, install a build, look at it and act on it.

- **One session holds a phone, and a session holds one phone.** The use ends when it is given back, when the session ends, after 10 minutes without use, or when the owner takes it back, at once and with one press.
- **Each answer is a picture and the elements with short names.** An agent taps `e7` and not a coordinate read from a picture.
- **`uiautomator dump` fails while something on the screen moves.** So the node installs the snapshot helper of [agent-device](https://github.com/callstack/agent-device) on the phone the first time.
- **No tool uninstalls an app,** because its data would be lost, and none unlocks a phone. A phone for tests should have no PIN.
- `input text` knows only ASCII.

**A simulated phone:** a computer on Linux with Docker, `adb` and the image of [apksim](https://github.com/aglose/apksim) gives each of its sessions an Android of its own, up to 4 at once.

- **To set it up,** run `docker pull` with the name of the image in `node/simulated/docker.go`, 1.8 GB. The node finds it by itself.
- **One container runs one app,** which needs libraries for the processor of the computer, mostly `x86_64`.
- **Its shell knows no pipes and no `if`,** and the pickers for files and permissions are not in the picture, so there are tools for both.
- **What it cannot prove:** push, root, the notification listener, work in the background, battery, sleep and speed. A web view stays blank.
