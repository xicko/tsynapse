# Control of Android phones

How commands, a shell and the screen of a phone work over ADB, the Android Debug Bridge. The reasons are in [phones.md](../decisions/phones.md) of the decisions.

## ADB ports

The hub needs one port for each phone. It uses the first one that is known: the port that somebody entered, the one that the phone reports, or 5555 if the hub finds it open. A phone only reports a port that its firewall limits to the tailnet, or the one of Wireless debugging. A port that the hub found by probing never receives a PIN, text, a live view or the screen, because another app could answer there. When an entered or reported port becomes known, the hub connects once automatically, so that Android shows its dialog then.

- **Connections are opened on demand** and closed after 10 minutes, because an open connection keeps the phone awake.
- **Which node is used:** a node that the phone has already allowed is preferred. Among equal ones, first the one on the computer of the hub, then one at the same [place](devices.md#places) as the phone, then any other. For the screen the node at the same place is preferred, because video needs much bandwidth.
- **Only one node connects at a time.** The key of each computer has to be allowed on the screen of the phone. A command never causes a dialog for a second computer.
- **A command that may have run is never repeated.** It has a timeout of 30 seconds.
- **`adb devices` does not show these phones,** because the node uses its own ADB server. If a terminal or an agent needs one, run `adb connect <address>:<port>`. That starts the default server, which [every user on the computer can use](../security.md#phones-over-adb) until `adb kill-server`.
- **A phone on a cable needs no port.** `adb devices` only shows a serial number, which a phone could fake. So the phone sends a random token of the hub back over Tailscale, and Tailscale identifies the device. This is valid for an hour and until the cable is unplugged. The cable is not used without Tailscale on the phone, before Android 10 and with an older node.
- **Only one ADB server can use a cable.** If the default server runs and belongs to the user of the node, the node uses it. If it belongs to another user or has another version, the cable is not used. If none runs, the node starts its own server while it needs the phone. During that time `adb devices` in a terminal does not show the phone. The terminal can use it again within a minute after that.
- **Nodes only look for cables on demand:** when the list of phones opens, when the page of a phone without a port opens, or when such a phone is used. There is no polling. A port that was found by probing is used immediately. Only a PIN, text, a live view and the screen look for the cable first.
- **Errors have a machine-readable cause** in the `type` of the problem (`urn:tsynapse:adb:…`). The app uses it to select its button and never parses the message.

**Wireless debugging needs pairing.** The user enters the 6 digits and the port of the dialog "Pair device with pairing code", and the selected node runs `adb pair`. The page behind that dialog shows a second port, which cannot be used for pairing. `adb` prints the same error for a wrong code and for a closed port. The owner removes a pairing on the phone.

**On the phone itself nobody has to enter a port** (Android 11 and newer, **Settings > This phone > Background services > Wireless debugging**). Android closes the dialog when somebody leaves it, so the 6 digits are entered in a notification. The app finds the port of the dialog with mDNS and only accepts one that belongs to an address of this phone. The section is hidden while root has opened a port, because that needs no code.

**When Wireless debugging went off, the pages say so and open its page on that phone.** Android turns it off when it restarts or changes Wi-Fi. The app on the phone watches the switch and reports it at once, or within 15 minutes when Android had ended the app. It does not report it while it may use root, because it can open a port itself then. The hub only keeps this for a phone that has allowed a computer before, so other phones are not offered for phone control. The phone stays in the lists meanwhile. On the phone itself the button opens the page of Android. Elsewhere it sends the phone a message that opens it (`POST /devices/{deviceId}/wireless-debugging`). The hub withdraws the message when the phone reports that it is on again, and the page connects with the new port. Without the app on the phone, or without its push messages, the button says that no message can be sent.

**From Android 17 on, the app cannot read whether Wireless debugging or the developer options are on.** Android answers 0 for `development_settings_enabled` and `adb_enabled` to every app, and newer builds also for `adb_wifi_enabled`. So from SDK 37 on, only a 1 counts and a 0 means unknown. Then the app looks for its own announcement on the network for 4 seconds, in the report of every 15 minutes, when the switch moves and when somebody asks. It does not look while no ADB runs on the phone, because then Wireless debugging is off for certain. When it finds nothing, the hub says that Wireless debugging is off or has a new port. The page of Android opens directly, also when the developer options may be missing.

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
- **The phone shows that it is controlled,** also when [scrcpy runs by hand](operation.md#who-watches-or-controls-a-screen).
- **One viewer at a time.** The socket closes with 4001 if the screen was opened elsewhere, and with 4004 if the view has ended.

## Mock locations

A device or an agent gives an Android phone another location, or a route along which it moves. All apps of the phone then see that place. It needs no root.

```
app or agent  -- PUT /devices/{id}/mock-location -->  hub  -- sealed push, NUDGE -->  phone
                                                      hub  <-- GET, then POST /report --  phone
```

- **The hub keeps one state for each phone** (`internal/mocklocations`): the route, the speed, how many meters were travelled at one moment, and when it ends. Everybody calculates the position from that, so no position is ever sent. Go, Kotlin and TypeScript follow the same rule, and `testdata/movement.json` has examples that all three have to meet.
- **`now` in the answer is the clock of the hub.** A client takes the difference to its own clock into account.
- **A change of the speed, a pause or a resume continues from the same place.** The hub writes down how far the phone is, and raises `revision`. (`TestAPhoneNeverJumpsWhenSomethingChanges`)
- **It always ends,** after an hour if nobody says otherwise and after a day at the latest. The phone ends it by itself, also without a connection. Then the hub forgets the route. (`TestAMockLocationEndsAndItsRouteIsForgotten`)
- **A phone that does not answer within 60 seconds has failed,** and does not begin when it hears of it later. The hub, the agent and the phone get the same answer. (`TestAPhoneThatDoesNotAnswerHasFailed`)
- **A report about an older revision than the last one is ignored.** (`TestTheHubAllowsItOnceOverADB`)
- **A phone that has not heard of a change may still do what it was told before.** `phoneRevision` is what it carried out last, and `mayLastUntil` the latest time at which it can still have another location. A stop or a shorter time does not make that earlier, only the phone does when it confirms. Until then a stopped phone stays in the list, and leaves it by itself. (`TestAPhoneThatHasNotHeardOfAStopStaysInTheList`, `TestAShorterTimeThatThePhoneMissedIsNotOverYet`, `TestASecondStopNeverShortensHowLongThePhoneMayGoOn`)
- **Android wants tsynapse chosen as the app for mock locations.** When the phone says that it is not before it began, and a trusted computer reaches the phone over ADB, the hub allows it with one fixed command and asks the phone again for the newest revision, once for each start. The phone keeps tsynapse as this app afterwards. (`TestTheHubAllowsItOnceOverADB`, `TestAPhoneThatStillSaysNoHasFailed`)
- **When the owner takes this right away while it runs, it ends,** and the hub does not ask over ADB. The phone remembers for each `firstRevision` that it has set a location, and says so as `hasBegun`, because its report `running` can get lost. The hub then answers `taken-away` instead of `not-allowed`. (`a report says whether this start has begun, also after a restart of the app`, `TestARightThatIsTakenAwayWhileItRunsStaysAway`, `TestARightThatIsTakenAwayAfterALostReportStaysAway`)
- **A computer needs the approval of a phone** to start or change one, and none to stop it. See [What a computer needs the phone for](../security-of-agents.md#what-a-computer-needs-the-phone-for).

**The map** (`internal/maps`) comes through the hub, so a phone or a browser asks no other server. The tiles are from [OpenFreeMap](https://openfreemap.org), the places from [Nominatim](https://nominatim.org) and the routes from the [OSRM of FOSSGIS](https://routing.openstreetmap.de/about.html).

- **The hub asks for places and for routes at most once a second each,** keeps the answers for a day, and names the sources in each answer. An app asks for a place when a person submits the words, never while they type. The two servers can be replaced or turned off in the [settings](../settings.md). (`TestAPlaceIsAskedForOnce`, `TestAServerCanBeTurnedOff`)
- **Tiles are kept on the disk,** at most 100 MB, and until 30 days after the last look. The hub removes old ones once a day. (`TestTheKeptMapStaysSmall`, `TestOldPartsOfTheMapGoWithoutALook`)

### The page with the map

`features/mock-location` in `apps/mobile` is one page for each Android phone. It works on the phone itself, on every other device and in a browser.

- **The same map everywhere.** [MapLibre GL JS](https://maplibre.org) draws it as a [DOM component](https://docs.expo.dev/guides/dom-components/), so only this page loads it. Version 5 stays until Safari 16.4 is the oldest supported one, because version 6 needs it.
- **Every part of the map comes through the connection to the hub.** The library asks a protocol of its own (`hub://map/`), and the app fetches the part. The map never sees the address of the hub.
- **The worker of the library is a file of our own in the web build** (`scripts/bring-map-worker.mjs`), because the desktop app allows no script from elsewhere. On a phone the page has no server of its own, so it carries the same file as text (`bundler/map-worker-text.js`). The release stops when that text is missing. When the worker does not start, the page says that it could not load the map.
- **While something runs on the phone, the page says so and has Stop,** also while somebody draws another route. After a stop or a change it says when the phone has not confirmed yet. (`what runs on the phone can be stopped while somebody draws`, `a phone that has not heard of the stop may go on, and the page says until when`)
- **The route that a person draws stays in the page,** also after **Stop**, when the hub has forgotten it. It is never written to the device. Only the part of the map that was last in sight is.
- **The page calculates the position like the hub and the phone,** and meets the same examples in `testdata/movement.json`.

### On the phone

Android has test providers, which one app may use after the owner selected it under **Developer options > Select mock location app**. The app of tsynapse uses them (`mocklocation` in `modules/tsynapse-native`), and nothing that only a changed Android could do. Android marks such a location as a mock, and the app does nothing to hide that.

- **The push message only says that there is something new.** The phone then reads the state from the hub, begins, changes or ends, and answers with the revision that it carried out. When the hub does not answer, it asks again as soon as it has a connection.
- **A foreground service sets the position each second,** for `gps`, `network` and `fused`, until the end. It computes the position with the clock of the hub: it takes the time that the state came with, and counts on from there with the time since the phone started. So nobody moves the phone by changing its clock. The rule is the one in `server/internal/mocklocations/testdata/movement.json`. (`a phone moves as the shared examples say`)
- **Apps that ask Google Play services get the mock too,** from the same three providers, so the app needs no library of Google. Tried on a phone with Android 17, with updates, the last and the current location. The locations of Google had no mark of a mock there, although those of Android had it. After the end it took Google up to 8 seconds to give the real place again.
- **The processor stays awake while the phone moves.** At one point, in a pause and at the end of a route a sleeping phone may sleep, but only when an alarm can end the mock location to the minute. Android 12 and later allow the app such an alarm once it may work without battery limits, and then no further permission is needed. Without that the service keeps the processor awake until the end.
- **Test providers stay when the app dies,** because they belong to Android. The app therefore removes them at every end, and at each start of its process when nothing is running, also after its data was cleared. An alarm that also goes off in Doze ends a mock location whose service is gone. Without the exact alarm that can take up to an hour longer. (`it ends at its end, also when Android had stopped the app`, `after its data was cleared the app still gives the real location back`)
- **After Android stopped the app it goes on,** if it is not over, and asks the hub whether it still counts. After **Stop** in the list of active apps, a restart of the phone or an update of the app it does not go on. An update by itself waits until the end. (`it goes on after Android stopped the app, but not after a restart of the phone`, `stopped in the list of active apps of Android, it does not go on`)
- **A hub that does not know the phone any more, or refuses it, ends it too.** (`a hub that does not know the phone any more ends it, as does one that refuses it`)
- **Stop in the notification works without the hub.** The hub hears it later, and before that the phone takes nothing new from it. (`the notification says who started it, and Stop works without the hub`, `a change that arrives after a stop here does not begin it again`)
- **The answers when it cannot begin** are `not-allowed`, `location-off` and `other`. With **Use root** the app first tries to allow itself, but not when the right was taken away while this start ran. (`it says why it cannot begin`, `with root it allows itself at a start, but not what was taken away while it ran`)

What Android does not let the app do: when the owner selects another app for mock locations while one runs, Android does not let tsynapse remove its own any more. The phone then shows a notification that says how to end it. After **Force stop** nothing of the app runs until it is opened again. When the app is uninstalled while one runs, nobody is left to remove it. In all three cases a restart of the phone removes the mock location. (`when the right is taken away meanwhile, the phone says what is left and gives it back later`)

## Test phones for agents

The owner can turn on **For tests by agents** for a phone. It is off by default. Sessions that are not read-only then have tools to reserve it, install a build, look at it and control it.

- **One session reserves a phone, and a session reserves one phone.** The reservation ends when the phone is given back, when the session ends, after 10 minutes without use, or immediately when the owner takes it back.
- **Each response contains a screenshot and the UI elements with short names.** An agent taps `e7` instead of coordinates from a screenshot.
- **`uiautomator dump` fails during animations.** So the node installs the snapshot helper of [agent-device](https://github.com/callstack/agent-device) on the phone the first time.
- **No tool uninstalls an app,** because its data would be lost, and none unlocks a phone. A test phone should have no PIN.
- `input text` only supports ASCII.

**A simulated phone:** a node on Linux with Docker, `adb` and the image of [apksim](https://github.com/aglose/apksim) provides each session with its own Android, up to 4 at the same time.

- **To set it up,** run `docker pull` with the image name in `node/simulated/docker.go`, 1.8 GB. The node detects it automatically.
- **A build stays on that computer.** The hub only passes its path, and the node checks the folder as for every file of an agent. Otherwise 50 MB would be sent to the hub and back. (`TestABuildForASimulatedPhoneStaysOnItsComputer`)
- **One container runs one app,** which needs native libraries for the CPU of the computer, mostly `x86_64`.
- **Its shell supports no pipes and no `if`,** and the pickers for files and permissions are not in the screenshot, so there are tools for both.
- **What it cannot test:** push, root, the notification listener, background work, battery, sleep and performance. A web view stays blank.
