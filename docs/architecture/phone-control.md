# Control of Android phones

How commands, a shell and the screen of a phone work over ADB. The reasons are in [phones.md](../decisions/phones.md) of the decisions.

## ADB ports

The hub needs one port for each phone. It takes the first that is known: the one that somebody typed, the one that the phone reports, or 5555 when the hub finds it open. A phone reports only a port that its firewall limits to the tailnet, or the one of Wireless debugging. A port that the hub only found by trying gets no PIN, no text, no live view and no screen, because another app could answer there. When a reported or typed port is first known, the hub connects once by itself, so Android asks its question then.

- **Connections open when they are needed** and are closed after 10 minutes, because an open one keeps the phone awake.
- **Which computer:** one that the phone has allowed goes before one that it has not. Among equals, first the one of the hub, then one at the same [place](devices.md#places) as the phone, then any other. For the screen the one at the same place comes first, because video is large.
- **One computer asks at a time.** A phone has to allow the key of each computer on its screen. A command never makes a second computer ask.
- **A command that may have run is never repeated.** It has 30 seconds.
- **`adb devices` does not show these phones,** because the node has an ADB server of its own. A terminal or an agent that needs one runs `adb connect <address>:<port>`. That starts the usual server, which [every account on the computer can use](../security.md#phones-over-adb) until `adb kill-server`.
- **A phone on a cable needs no port.** `adb devices` shows only a serial number, which a phone could make up. So the phone sends a random word of the hub back over Tailscale, and Tailscale names the device. This counts for an hour and for one plug. Without Tailscale on the phone, before Android 10 and with an older node the cable is not used.
- **Only one ADB server can hold a cable.** When the usual one runs and belongs to the account of the node, the node goes through it. When it belongs to another account or speaks another version, the cable is not used. When none runs, the node starts one of its own for the time of use. While that one runs, `adb devices` in a terminal does not show the phone. The terminal gets it within a minute, unless the node is using it.
- **Computers look for cables only when somebody needs one,** so when the choice of phones opens, when the page of a phone without a port opens, or when such a phone is used. Never on a timer. A port that the hub only found by trying is used at once, and only a PIN, a text, a live view and the screen look for the cable first.
- **A failure has a cause,** a fixed word in the `type` of the problem (`urn:tsynapse:adb:…`). The app chooses its button by it and never reads the sentence.

**Wireless debugging needs pairing.** The user enters the 6 digits and the port of the dialog "Pair device with pairing code", and the selected node runs `adb pair`. The page behind that dialog shows a second port, which cannot be used for pairing. `adb` prints the same error for a wrong code and for a closed port. The owner removes a pairing on the phone.

**On the phone itself nobody has to enter a port** (Android 11 and newer, **Settings > This phone > Background services > Wireless debugging**). Android closes the dialog when somebody leaves it, so the 6 digits are entered in a notification. The app finds the port of the dialog with mDNS and only accepts one that belongs to an address of this phone. The section is hidden while root has opened a port, because that needs no code.

## Live view

`POST /terminals` with `deviceId` opens a phone over ADB: its shell, or a command such as `logcat`. After that it is a normal [terminal](terminals.md), but with the capability `adb`. It ends an hour after somebody last looked at it, whatever runs in it.

## The screen of a phone

```
phone                      node                              hub                     app
scrcpy server  -- ADB -->  node/screen  -- adb.screen -->  screens  -- socket -->  features/remote/screen
```

- **The phone** runs the server of [scrcpy](https://github.com/Genymobile/scrcpy), which is embedded in `tsyn`. It only runs while somebody looks and changes no setting.
- **The node** runs its own ADB server during that time. It forwards the video without decoding it, and only forwards control messages that it knows.
- **Low latency has priority.** The app acknowledges what it received. If the connection is too slow, the node drops frames instead of queueing them, and adapts the quality.
- **One viewer at a time.** The socket closes with 4001 if the screen was opened elsewhere, and with 4004 if the view has ended.

## Test phones for agents

The owner can mark a phone as **for tests by agents**. No phone is marked by default. Sessions that are not read-only then have tools to reserve it, install a build, look at it and control it.

- **One session reserves a phone, and a session reserves one phone.** The reservation ends when the phone is given back, when the session ends, after 10 minutes without use, or immediately when the owner takes it back.
- **Each response contains a screenshot and the UI elements with short names.** An agent taps `e7` instead of coordinates from a screenshot.
- **`uiautomator dump` fails during animations.** So the node installs the snapshot helper of [agent-device](https://github.com/callstack/agent-device) on the phone the first time.
- **No tool uninstalls an app,** because its data would be lost, and none unlocks a phone. A test phone should have no PIN.
- `input text` only supports ASCII.

**A simulated phone:** a node on Linux with Docker, `adb` and the image of [apksim](https://github.com/aglose/apksim) provides each session with its own Android, up to 4 at the same time.

- **To set it up,** run `docker pull` with the image name in `node/simulated/docker.go`, 1.8 GB. The node detects it automatically.
- **A build stays on that computer.** The hub only passes its path, and the node checks the folder as for every file of an agent. Otherwise 50 MB would be sent to the hub and back.
- **One container runs one app,** which needs native libraries for the CPU of the computer, mostly `x86_64`.
- **Its shell supports no pipes and no `if`,** and the pickers for files and permissions are not in the screenshot, so there are tools for both.
- **What it cannot test:** push, root, the notification listener, background work, battery, sleep and performance. A web view stays blank.
