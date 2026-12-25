# Architecture

```mermaid
flowchart LR
  phone[Mobile app] -->|REST and events| hub
  desktop[Desktop app] -->|REST and events| hub
  desktop -.->|runs as a sidecar| node1
  node1[tsyn node, laptop] -->|link| hub[tsyn hub]
  node2[tsyn node, server] -->|link| hub
  hub --> postgres[(Postgres)]
  hub -->|who is calling, which devices exist| tailscaled
  hub -->|push| fcm[FCM and ntfy]
```

There is one server program, `tsyn`, with two main modes.

- **`tsyn hub`** runs once per tailnet. It owns the database, the API and the event stream.
- **`tsyn node`** runs on every computer that should do something: report its battery, mirror its notifications, send wake-on-LAN packets, turn the computer off, drive ADB, open a terminal, run a coding agent or receive files. It dials the hub, so a computer opens no port, except for a file that the hub announced to it.

A third mode, `tsyn news`, belongs to the desktop app. See [Apps](#apps).

Phones are not nodes. The mobile app talks to the hub like any other client. An Android phone can still be the recipient of a file: it [fetches it by itself](#files-for-a-phone).

## How a request travels

1. `httpx` names the request, checks the `Host` and `Origin` headers, and asks Tailscale who is calling. There are no accounts, passwords or tokens. See [security.md](security.md).
2. Huma validates the input against the types in the feature's `api.go`. The same types produce `packages/api/openapi.json`, so the document cannot disagree with the code.
3. The feature's service does the work through its own queries, then publishes an event.
4. Clients that hear the event read the changed resource again over REST. See [realtime.md](realtime.md).

## Server packages

| Package                           | Job                                                                           |
| --------------------------------- | ----------------------------------------------------------------------------- |
| `hub`                             | builds every feature, wires them together, runs them                          |
| `core`                            | the small interfaces features share, plus paging, errors and `coretest` fakes |
| `httpx`                           | router, guards, logging                                                       |
| `identity`                        | the caller, from Tailscale                                                    |
| `database`                        | the pool and migrations; `databasetest.New(t)` gives a test its own database  |
| `events`                          | the event catalogue and the socket that delivers it                           |
| `nodelink`                        | the protocol between hub and node: calls, streams, cancellation               |
| `node`                            | the node process; one folder per capability under `node/`                     |
| `node/idle`                       | when the keyboard or mouse of this computer was last used                     |
| `node/processes`                  | a program with everything it started: finds it, ends it and measures it        |
| `node/throttle`                   | holds agents under a limit, shares it between projects and pauses them        |
| `node/throttle/trial`             | `tsyn try-limit`: tries a limit with a load and prints what it took           |
| `node/heavy`                      | `tsyn heavy`: the queue that lets heavy commands run one at a time            |
| `node/news`                       | `tsyn news`: what is new, for the desktop app                                 |
| `node/update`                     | how a node follows its hub to another version of `tsyn`                       |
| `importer`                        | `tsyn import-tsync`: copies the data of tsync                                 |
| `testphones`                      | which phones agents may use for tests, and which session holds one            |
| `settings`, `devices`, `nodes`, … | one feature each                                                              |
| `care`                            | the list of problems that the hub finds by itself, and the messages about them |
| `status`                          | how the hub is doing: version, disk, database, push, computers, devices       |
| `programs`                        | the feature that gives new computers `tsyn` and the script that installs it   |
| `install`                         | `tsyn install` and `tsyn uninstall`: the node as a service of the user        |
| `installed`                       | where the program of an installed node lies, the one before it and the next one |
| `release`                         | what is signed about a release, and which program fits a computer             |
| `backup`                          | writes, checks and restores backups, and keeps them in a vault                |
| `backups`                         | the feature that makes one every night and sees when that fails               |
| `backuplink`                      | what the hub and a computer that keeps copies say to each other               |
| `hubproof`                        | how a hub proves on a new server that it is the same hub                      |
| `deadline`                        | sends a file and gives up when the other side takes nothing for too long      |
| `filename`                        | makes a name or a folder that somebody else chose safe on every system         |
| `filelock`                        | a lock of the system on a file, free again when the program ends              |
| `logfile`                         | the log of a node that runs as a service                                      |
| `gathering`                       | joins what arrives together, so that one message can tell it                  |
| `notifications/summary`           | what an agent may read of notifications, and what is taken from its answer    |
| `secrecy`                         | finds one-time codes and passwords in a text, for every feature that sends one |
| `webaddress`                      | which web addresses that a person typed the hub calls, and which never        |

**Features do not import each other.** When one needs another, the interface lives in `core` and `hub` connects them. That keeps a feature small enough to read in one sitting and lets several people change different features at once.

`settings` is the smallest complete feature. Copy its shape.

## The import from tsync

`importer/tsync` is the only package that knows the old system, and it can only read. It reads the live MongoDB, the storage folder and Supabase, and turns untidy documents into plain records. `importer` plans each record in memory. With `--apply` it writes the row and a record of its origin in one statement, so a stop between the two is not possible.

The hub cleans up its files directory while the import runs, and the two know nothing of each other. So the hub must never see a row without its content, and content without a row must not look like an orphan:

1. The content is copied to a draft. The hub ignores its name.
2. A symbolic link with the final name leads to the draft. The hub does not count links as content, but finds the content through them.
3. One statement stores the row and the record of its origin.
4. The draft replaces the link.

A run that ends in between leaves a link. The next one gives the draft its name if the row is there, and removes both if not. The guide is [import-tsync.md](import-tsync.md).

## The node link

One WebSocket carries every call in both directions, as JSON frames with an id.

- A **call** is a request and one response.
- A **stream** is a call that also exchanges data frames until either side ends it. Terminals use this.
- Closing a call cancels the handler's context on the other side.
- A reader that falls too far behind loses the stream: 256 frames, or 1 MiB for a terminal and 64 KiB for any other call. A slow reader never blocks the link.
- Each side serves a limited number of requests at once. The limit counts per method, so a full method never holds up another. It is 256 for `terminal.open`, `terminal.join` and `agent.approval`, which stay open for long, and 32 for the rest. A request beyond it gets the error `unavailable`, and the caller may try again.
- Bytes count too: the requests that run and the answers that wait to be written. A method that holds 8 MiB of them takes no more requests until some are gone. For `agent.approval`, `agent.start` and `agent.send` it is 32 MiB.
- A side always goes on reading, also while its own frames wait, so two busy sides cannot block each other. A side that keeps sending requests without reading the answers loses the link.
- A frame waits for its turn as long as the link moves. It is written in pieces of 32 KiB, and each piece has 10 seconds, so a large frame may take as long as it needs on a slow line. If a piece cannot be written, the link ends, so an answer is never lost on a link that stays open.
- When not a single byte arrived for 20 seconds, a side tests the link with the request `link.test`. No side serves that method, so the answer is the error `unknown_method`. The link ends when nothing arrives within 10 seconds after the request was written.
- After sleep the link is tested within 5 seconds, and the answer has 5 seconds. A side knows that it slept when the clock on the wall moved at least 10 seconds further than its own timers.
- A node without a link tries again after 1, 2, 4 and up to 60 seconds, with up to a fifth more by chance, so not all nodes come back in the same moment. It tries within 5 seconds when the computer woke up, when Tailscale connects, or when it gets other addresses, and then starts with short pauses again. `tsyn news` does the same.
- A terminal that somebody looks at must not lose output, so both sides of `terminal.open` and `terminal.join` send at most 64 frames before the other side acknowledges some. A frame of output carries at most 8 KiB, and a node that breaks either limit loses the terminal.

The methods and their types are in `nodelink/methods.go`, and their limits in `nodelink/limits.go`. A node announces what it can do in `node.hello`, and with `node.offer` when that changes. The part of a method name before the dot is its capability, and the hub only calls and answers methods of capabilities it uses that node for. `battery`, `files`, `notifications`, `power` and `wake` are open to every node, the others need [trust](security.md#nodes). `backup` is the only one that a node offers without being told to, and the hub shows it as `offersCopies` instead of as withheld, so that it is a question and not a warning.

**What a computer can do comes and goes by itself.**

- The node looks at everything its owner allowed: when it starts, then after 2, 4 and up to 60 seconds. A disk that is mounted late or a tool that is installed later is found within a minute. The first look is the one that sets things up. Later ones only look for a program or a folder, and what works is not set up again.
- What worked goes off after two failed looks, and agents never while one runs. An update that replaces a program for a moment changes nothing.
- A look that takes more than 5 seconds does not hold up the link. macOS can ask on the screen before it lets a program open a folder, and nobody may be there to answer.
- `unavailable` in both messages names what the owner allowed and does not work, with the reason. `GET /nodes` returns it as `unavailableCapabilities`, and the apps show it.
- When somebody [allows or takes back](security.md#trust-from-the-app) something in the app, the hub changes the open link and tells the node with `node.trust`. The node starts only that part again, so agents that were refused before begin to work. A node that does not know the method links again when it is about agents.
- A new offer changes the open link, so nothing that runs ends. The hub judges [trust](security.md#nodes) again for each one. A hub that does not know `node.offer` hears about the change with the next link.

**Only one node of a computer works at a time.** The hub keeps one link for each device, so two nodes would close each other's link for ever, and the second one would end the agents of the first.

- `node/seat` holds two locks of the system in the settings folder. They are free again when the program ends, also after a crash.
- The installed node wins. It holds `service.lock` for as long as it runs. The node of the desktop app looks every 2 seconds, gives way when it sees that lock, and takes over after the lock was free for 8 seconds, so a restart of the service changes nothing. If it has to give way again within 10 minutes, it waits twice as long the next time.
- The one that waits says who works and for which hub, in its log and in the settings of the desktop app. It does nothing else.
- Nodes of two accounts on one computer do not see each other's locks, and older programs take none. The hub counts when a link takes the place of one that was heard in the last 10 seconds. From the third time within 10 minutes on, `GET /nodes` returns a `problem` for that computer.

**Tools are found in the same places, whoever starts the node.** `node/tools` looks for `adb`, `claude`, `codex`, `tmux` and the command of a terminal:

1. A full path in `TSYN_ADB_PATH`, `TSYN_CLAUDE_PATH` or `TSYN_CODEX_PATH` always wins. For an installed node it goes into the settings file, which a new install keeps.
2. The `PATH` of the node. The install command keeps the one of its shell in `TSYN_NODE_PATH`.
3. Known places: `ANDROID_HOME`, `ANDROID_SDK_ROOT`, the SDK folder of Android Studio, `~/.local/bin`, `~/bin`, Homebrew, Bun, Volta, mise, asdf, WinGet and Snap.
4. On macOS and Linux the `PATH` that the login shell of the account sets. The shell gets no input and 5 seconds. It is asked at most once an hour, and after a minute when a tool that it had named is gone, as after an update of Node.js.

Agents get all these folders at the end of their `PATH`. `claude` and `codex` are also searched where npm, pnpm, nvm, fnm, Scoop and Claude's own installer put them, and the newest version of all that are found is used. On Windows npm installs a `.cmd` file. The node reads which program is behind it and starts that one, never `cmd.exe`, because the arguments contain quotes.

The folders for agents are opened anew for each list and start, so a disk that is missing turns off only itself. `GET /agent-providers` names it in `missing`, and in `problem` why an agent will probably not work: a wrong path, or no login. For the login the node runs `claude auth status` and `codex login status` at most every 10 minutes. Claude Code is asked from version 2.1.317 on, because older ones could sign the user out when such a short command ended.

**Folders and models are picked, not typed.** `GET /agent-folders?nodeId=` lists the Git repositories below the folders for agents, together with the folders of earlier sessions, the last used or changed first. The node looks 4 levels deep, for at most 2 seconds and through at most 20,000 entries, and keeps the answer for a minute. It follows no links, skips hidden folders and `node_modules`, and on a Mac the folders in the home folder that would open a question of macOS. `complete` is false when it could not look at everything. A node that is too old for this still gets the used folders. `GET /agent-providers` names in `models` what Codex lists itself, the short names of Claude Code, and the models of earlier sessions. Every other folder and model can still be typed.

`GET /terminal-folders?nodeId=&prefix=` completes a typed path for a terminal. A terminal may start anywhere, so this looks everywhere the account of the node may look, and only for a person who may open terminals.

**A computer does not fall asleep while it works.** `node/awake` asks every 15 seconds whether an agent works, waits for an answer or still runs something in the background, whether an open terminal had input or output in the last 10 minutes, or whether the content of a file or a copy of a backup is coming in. A transfer that waits for its sender does not count.

- It holds the system awake from the first yes until a minute after the last one: with `caffeinate -i` on macOS, a power request on Windows and `systemd-inhibit --what=idle` on Linux. All three end with the node, also after a crash. The screen may go dark, and a closed lid still means sleep.
- On battery it does so only above 20 percent, and not at all when the battery cannot be read.
- `TSYN_NODE_STAY_AWAKE=false`, `tsyn install --stay-awake false` or the switch in the desktop app turn it off.

**A computer follows the hub to its version.** The hub names its release in the answer to `node.hello`, and with `node.release` when the switch of the computer changes. `node/update` does the rest, and tells the hub with `node.update` how it goes:

1. It asks `GET /programs` for the signed list, checks the signature with the key in `node.env`, and picks the program for this system by the same rule as `install.sh`. `release.ProgramFor` has that rule, and a test runs `install.sh` against it for every system.
2. It downloads to `tsyn.part-…`, goes on where a broken connection stopped, checks the SHA-256 and names the file `tsyn.next`. It needs the size of the file and 64 MiB free.
3. It waits until nothing runs. `Node.Rest` asks every capability what it holds: an open terminal that [ends with the node](#a-shell-that-outlives-its-node), an agent with an open session, a file or a copy on its way.
4. It closes its link and starts `tsyn.next node --settings … --trial` as its child. The service manager notices nothing. When the child was linked for a minute, the parent makes `tsyn` to `tsyn.previous` and `tsyn.next` to `tsyn`. Then both end, and the service manager starts the new program.
5. If the child ends, hangs or does not link, the parent stops it after three starts or 5 minutes and goes on as before. Time in which the parent itself cannot reach the hub does not count. It tries again after an hour, three times for each release.

The program in the place of `tsyn` is therefore always one that has worked. A power cut in the middle starts the old one, and `update.json` beside `node.env` remembers the attempts. Windows cannot replace a program that runs, so there `tsyn.exe` is missing for a moment between two renames. The scheduled task looks for that first and brings `tsyn.previous.exe` back. When the hub goes back, the node takes `tsyn.previous` the same way, without a download. The node of the desktop app, one that was started by hand and one with `--update false` never replace themselves. What protects all this is in [security.md](security.md#updates-of-the-nodes).

**The apps follow the hub too.** `GET /programs` names them in `apps`, and `GET /programs/{name}` serves their files with ranges.

- **They ask first.** "Do you want to update?" is a sheet while the app is open and a notification while it is not. The sheet of both apps is `releases/update-sheet.tsx`, and `update-question.tsx` opens it once for a version: never over another sheet, in a terminal or while somebody types. **Later**, also by closing the sheet, is one day of quiet for that version. Without an answer the app installs after 10 minutes, when nobody uses it. With **Update by itself** off it asks once a day and installs only after a press.
- **Android:** `update/` in the Kotlin module. `Updates` is run by `UpdateWorker`, compares the `versionCode` in the list with its own, and lets `AppDownload` fetch the file into the cache with the retries of the transfers. `Rest` says when nobody needs the app. `AppInstaller` hands the file to a session of Android, which answers to `InstallAnswer`: done, refused, or a question for the owner that becomes a notification. `RestartReceiver` cleans up after the install and starts the services again. A failure is remembered with the SHA-256 for a day. The buttons of the notification reach `UpdateActions`. After a press Android gets the scenario `INSTALL_SCENARIO_FAST`, which leaves the compiling of the app for later. The time from handing over to the restart is kept, and the app names it at the next update.
- **Desktop:** `update/` in the Rust part. `GET /desktop-updates/{os}/{arch}/{bundle}` answers in the form that the updater of Tauri reads, or with 204. `follower.rs` decides when to look, to fetch and to install, `plugin.rs` asks the updater, and `place.rs` decides which address is safe. Before it installs, the app writes `{"rest":true}` to the input of its node, which closes its door like for an update of its own, or names what it holds. The question comes before that, so an open question never closes the door. On macOS the notification has the buttons **Update now** and **Later**, on Linux a click opens the window with the sheet.
- **The way back on a Mac:** the app copies itself to `update/previous` in its settings folder, lets the updater swap the bundle, starts the copy with `--hand-over` and ends. The copy opens the new app and watches a file that the new app holds locked while it runs. If the app does not start within 90 seconds, or ends before it reached the hub, the copy puts the old bundle back and opens it. When the new app reaches the hub it deletes the copy.

**A computer that left the tailnet** stays in `GET /nodes` with `leftTailnet`, because old agent sessions name it. The apps offer it nowhere, and the list of computers has a button to remove it, also for one that was not seen for a week. `DELETE /nodes/{nodeId}` takes back what was allowed in the app and hides the row until the node links again. The row itself stays, because a device that ever ran a node [may not allow others](security.md#trust-from-the-app). The first owner of a trusted name is kept too.

## Mirrored notifications

A device collects its notifications in a queue and hands them over in batches of up to 100: a phone with `POST /devices/{deviceId}/notifications/batch`, a computer with `notifications.mirrorBatch` over the node link. The calls for a single notification stay for older apps and nodes.

- **A lost answer stores nothing twice, however long it takes.** Every queue has an id and gives each notification the next number. The hub locks the row of the queue, passes over numbers that it has settled, and raises the last number in the transaction that stores the rest. The device forgets everything up to `lastSequence` in the answer. The hub forgets a queue after 90 days of silence.
- **One bad notification does not hold up the others.** The hub cuts texts that are too long and answers `refused` for one that it cannot read. If Postgres refuses the batch because of what one of them holds, the hub stores them one by one. For any other failure it stores nothing and answers 503, or `unavailable` on the link.
- **The route takes unknown fields**, unlike all others, so a newer app can say more to an older hub. The body may be compressed with gzip and may expand to 1 MiB.
- **One batch is one event** and one call for push messages.
- **The list is in the order in which notifications were shown.** The id of a notification is a UUIDv7 made from that time, so cursors, indexes and older apps need nothing new. The time is corrected when the clock of the device is more than 30 seconds off. A time in the future or more than 30 days ago counts as the time of arrival. A single call says nothing about its clock, so there the id has the posted time only when that is more than a minute old.
- **The same text within 30 seconds** counts once, unless the device says that it is one message of a conversation.
- **The device and the app are stored once.** `notification_sources` has a row for each device with each app and its name, and a notification has only its number. The number is made from these texts by `notification_source_id`, so it needs no sequence. When its last notification goes, the source goes too.
- **A search reads all notifications,** which takes about 6 ms for the 9,000 of a month and 60 ms for 108,000. An index for parts of words took more room than the notifications themselves, and every dismissal wrote to it.

## Notifications of a phone

The Kotlin module in `apps/mobile/modules/tsynapse-native` keeps its queue in the database `tsynapse-services.db`. Nothing of it depends on the app being open.

- **Notifications wait for up to 14 days and up to 16 MiB**, or 2 MiB while the phone has less than 200 MB of free space. Over the limit, the oldest one leaves of the app that takes the most room. The table `dropped` counts for each app how many were left out, and from when to when. An update of the app changes the tables and keeps what is in them.
- **A single message goes out at once.** What arrives in the next 2 seconds goes out together after them. After a failed attempt the phone only stores for 30 seconds, then for up to 5 minutes, unless the network changes.
- **A new network or the tailnet coming up** starts a delivery after 2 seconds, one for many changes. A hub that is down while the network works is tried for about 5 minutes, then after 5 and 10 more, and after that by the workers that run every 15 minutes. While the phone sleeps, Android decides when any of this happens.
- **A batch holds up to 100 notifications and 256 KiB**, compressed with gzip. After a timeout or a refusal the next one is half as large, down to a single one, and only that one is dropped or moved to the end. A hub that answers 404 or 405 to the batch route is older: it gets single notifications for an hour, with the fields it knows.
- **Each message of a conversation is its own entry**, with its own sender and time. Android itself puts only the last one into the text of a notification. The phone remembers a fingerprint of the last 2,000 messages, so it sends only what was added, also after a restart. Answers of the owner are not sent. When all messages are from the owner, the notification is read like any other.
- **When Android connects the listener again**, the phone looks at everything that is still shown and sends what it has not seen, with its real time. The first time it gets access it sends nothing of what is already there. Work that runs every 15 minutes asks Android for the listener when it is gone.
- **What the owner has dismissed on the phone** before it was sent is marked, so the hub stores it without a push message.
- **The queue belongs to a hub, not to an address.** `GET /me` returns `hubId`, which stays the same when the hub gets another address. After a change of the address the queue waits until the new one has said who it is. If that is another hub, or one too old to say it, the queue is deleted.

## Notifications of a computer

A computer sends its notifications with `notifications.mirrorBatch` over the node link, and one by one with `notifications.mirror` to a hub that does not know batches. The hub treats them like those of a phone: the same block rules, the same check for repeats, the same list and push. The capability `notifications` is off until it is named in `TSYN_NODE_CAPABILITIES`, which the switch in the desktop app does.

| System  | How they are read                                                                                                                                                    |
| ------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Linux   | The node becomes a monitor of the session bus and reads the calls `org.freedesktop.Notifications.Notify` and `org.gtk.Notifications.AddNotification`                   |
| Windows | The node starts the desktop app as `tsynapse read-notifications` and reads its output. It asks `UserNotificationListener` every 5 seconds and says only what is new |
| macOS   | Not possible. No app may read the notifications of another one, and the app says so                                                                                  |

- **The node reads for as long as it runs**, also while the hub is away. Notifications wait for up to 14 days and up to 16 MiB, with the time at which they were shown. When there are more, the oldest one leaves of the app that takes the most room. One app has 200 at once and one more every 2 seconds; above that it loses its own oldest, so a program in a loop does not write to the disk all day.
- **They survive a restart.** What the hub has not taken 5 seconds after it was shown goes to `notifications.jsonl` in `tsynapse-node` in the cache folder of the user, and the rest of the queue when the node stops. While the link works, nothing is written. The file goes away with the last notification in it, when the capability is switched off, when the node links to another hub, and with `tsyn uninstall`. If the disk refuses, the queue stays in memory and the log says so once. A crash loses at most the last seconds.
- **Every start of the node begins a new queue** with its own id. What the file still holds keeps the id and the number it was written with, so a notification that was sent just before a crash is not stored twice, and no number is used for two of them.
- **A computer that starts with a wrong clock** deletes nothing for an hour when its queue comes from the future.
- **A batch holds up to 100 notifications and 256 KiB.** When the hub does not answer within 30 seconds, or cannot read a batch, the next one is half as large, down to a single notification; then only that one is dropped or moves to the end. After a success the batches grow again, up to the size that failed before, and past it only after eight more. A computer sends 5,000 at once and then 5 every second, and the hub answers `unavailable` above 10,000. To an older hub it sends 30 at once and one more every 2 seconds, as before.
- **When reading stops**, for example because the bus restarts or Windows withdraws its consent, the node says why, tries again after 1 second and then up to every minute. What was shown in the meantime is not sent, also not what Windows still has in its list.
- **Never sent:** notifications of tsynapse, tsync and ntfy, also those that a linked phone or a browser shows; transient ones; progress and volume bars; empty ones; and those above 16 MiB, pictures included. On Linux also those with an open file in them and those that go to another program than the one that shows notifications.
- **A notification that changes** is compared with what it showed before. It is not sent when it says the same within 10 minutes, or when it holds a percentage and only its numbers change. The first step of a download is therefore sent, and so is its end. Windows does not say what changed: there a notification counts as changed when an older one of the same app goes away at the same time. The hub also takes two with the same text within 30 seconds for one, like for phones.
- **The hub stops echoes.** It remembers the pushes of the last day in memory. A notification is a duplicate when the title and the text of a push make up at least half of it, or when it comes from the page of the ntfy server.
- **A page in a browser** is shown with its site in `conversation`, so a rule for text can block one site. Nothing else is taken out of a text.
- **Aliases of apps** join copies of an Android app and do not apply here.

### What is pushed

`notifications/announcer.go` decides which of the stored notifications ring on the other devices. The list has all of them.

- **Fresh ones** are pushed one by one, 3 at once and one more every 15 seconds for each device they come from. Fresh means that the device had to keep it for 30 seconds at most. A single one that comes without others may be up to 10 minutes old.
- **What had to wait** longer, and the fresh ones above that limit, are gathered until nothing came for 5 seconds, or for 30 while the device still has more, but at most for a minute. Up to 3 are then pushed one by one. More become one message with the number for each app. What follows within 10 minutes is counted on in the same message. It names up to 3 apps and who wrote there. The first message rings once if something in it is newer than 10 minutes, and everything after it is quiet.
- **One message on several devices** rings once. `notifications/occurrences.go` joins what has the same title and text within 2 minutes, whatever phone or copy of the app shows it. For two apps that never showed the same before it is 10 seconds. A number in brackets in the title, such as "(3 messages)", and signs that nobody sees do not count. A device that shows the same words again with the same app shows another message.
- **Copies of an app need no setup.** The hub remembers in `notification_sharers` which devices show what an app shows, also with another package name, for 7 days after the last time. `TSYN_APP_ALIASES` still joins apps by hand, for the block rules and the names as well, and is applied first.
- **A device that shows the message itself gets no copy,** also when it made no sound there, was dismissed at once or is blocked from there. When other devices usually show the same, the first one waits 3 seconds, so that they can say so. Such a device that says nothing in that time, because it sleeps, gets its copy without a sound. When its own notification comes later, `core.Push.WithdrawFrom` takes the copy away from that device alone. This holds for fresh ones, for a burst and for a summary.
- **After a restart** the hub reads the notifications of the last day before it takes new ones, so it knows what it has told.
- **The list has all of them.** A copy names the first one in `copyOf`, and each names the others in `alsoOn`. The app shows one row with all devices and deletes all of them together, and `tsyn news` shows one message.
- **What the owner had dismissed** on the device it came from is not pushed.
- **A copy is useful for 4 hours.** A phone that was off for longer finds the older ones in the list.

### A summary by an agent

When the owner turned on `sumUpNotifications`, an agent on one of their computers sums up what came while a device was away. `notifications/summed.go` joins it to the message, `notifications/summarizing.go` asks for it, and `notifications/summary` holds the rules for texts, which touch neither the database nor the network.

- **The plain message comes at once.** The summary takes the place of its text later, with the same key and without a sound. When nobody answers within a minute, the plain text stays. When the message was read or swiped away in the meantime, `OnlyIfUnread` in `core.Message` keeps the summary from bringing it back.
- **When:** the device has nothing more to send, something is older than 10 minutes, and at least 10 texts may be sent. At most 4 summaries begin in 24 hours, for all devices together. `notification_summaries` counts them before a text leaves, so a failed one counts, too.
- **Who:** `accounts.WithRoom` asks the connected computers for their limits and names the accounts that have used at most 80 percent of each limit, the emptiest first. A limit for a single model does not count. An account without limits, for example with an API key, is not used, because each question would cost money. When one agent fails, the next one is asked, up to three.
- **What:** the newest texts that were not dismissed, at most 150 and 16 KB, one JSON object in each line with the app, the sender, the chat, the text and the time. [What is never sent](security.md#notifications-that-an-agent-sums-up) is decided on the hub.
- **The answer** is cut to three sentences and 400 characters. The line below it says which agent read how many of them, and what came since.
- **Apps:** `GET /notification-summary-apps` lists the apps that sent something and why one is left out. `PATCH` changes one. The app shows both in its settings, below the switch. The category of an Android app comes from the page of Google Play that the hub reads for its name and icon.

On the computer this is `agent.aside`: one text, one answer, one at a time and 45 seconds at most. It is no session. It is in no list, and nothing of it is stored.

- **Claude Code** runs with the model `haiku`, low effort and its own system prompt. The node reads the `init` event and takes no answer from a process that has a tool.
- **Codex** needs 0.179.0. The thread is started with `isolatedDynamicTools` and no environment, and the node sends the text only after Codex has confirmed that. It takes the smallest model that the account offers, by the names nano, mini and luna, or the usual one.

## Problems

The hub looks after itself every minute. What it finds is in `GET /problems`, in the app under **Settings > Needs attention**, and in a push message that says what to do. It asks nobody and needs no setting.

A feature hands `hub` a `core.Check` for each kind of problem, and `care` decides what becomes of the findings. So a check never sends a message itself and remembers nothing between two looks that the hub must not forget.

- **A check names every subject it looked at**, a device or a part of the hub, also when all is well. `Level` 0 is well, and a higher number is worse. A subject that it no longer names ends without a word: a computer that was switched off, a device that left the tailnet.
- **`Keeps` is the distance from the limit.** A known problem stays up to this level although the finding alone would not start one, so a disk that is just at the limit does not come and go. A check also uses it after a start of the hub, while it cannot say yet that a known problem is over.
- **Two looks in a row** open a problem, and two end it. A finding that is `Sure` opens it at once.
- **Each problem is told once**, again when its level rises, and once more when it is over. One that stays is told again after 7 days, unless the kind is `Once`, whose levels are the reminders. The table `problems` remembers it, so a restart repeats nothing.
- **What is over leaves the phones.** The word that a problem is over replaces the message about it. When several end together, or one ends without a word, the old messages are taken back.
- **A problem that returns within a day** is listed and not told again, unless it is urgent.
- **Several at a time** make one message with their titles. An urgent one always comes alone.
- **Muting** belongs to a kind, with `PATCH /problem-kinds/{kind}`. A muted problem is listed, has no message and does not count for the dot at Settings. The switch for alerts about devices does not matter here, because that is about coming and going.
- **`core.ErrTooEarly`** or any other error of a check changes nothing.

| Kind | Found when |
| --- | --- |
| `key` | the Tailscale key of a device ends in 14 days, 3 days or 1 day, or has ended. That of the hub is urgent, because afterwards the hub cannot send anything. Left out are devices that were not seen for 30 days and keys that ended more than 14 days ago |
| `disk` | the disk of the hub has less than 10 percent free, but at least 5 GB and at most 20 GB, on a small disk a quarter of it. Below 2 GB it is urgent. The hub measures the disk with its files. If the database is on another disk, it does not see that one |
| `files-folder` | the folder for files cannot be opened, or it belongs to another database |
| `push` | A Bark server no longer knows an iPhone. Firebase, ntfy or a Bark server refuses the key of the hub, no message got through for 30 minutes and 5 tries, or the credentials folder holds several keys. Every 6 hours without a message the hub signs in to Google to find out. A device without a token and a message that is refused for its content say nothing about the way |
| `node-link` | a computer has been online for 30 minutes and its node is not linked. A computer that is off is no problem |
| `silent-phone` | an Android phone with battery sync has been online for 2 hours and has not called the hub for 12 hours. When it last called is only in memory, so after a start of the hub the 12 hours begin again |
| `tailnet` | Tailscale on the hub has not told the hub about the devices for 10 minutes |
| `backup` | the last backup failed and there was no good one for 36 hours, or a trial could not restore the newest one |
| `backup-copies` | a computer that is allowed to keep copies of the backups got no new one for 7 days |
| `restarts` | the hub started 3 times in 10 minutes and nobody asked for it. The table `hub_starts` keeps the last 100 starts and why each one ended. It is over after an hour |

## How the hub is doing

`GET /hub/status` has the version, the start, the disk with the files, what takes the room, the size of the database and its largest tables, the last backup, the state of each push way, the linked computers with their versions, and for each device its last request, battery and notifications. The app shows it under **Settings > Hub**.

- **`text` in the answer is made by the hub**, so the button in the app and `hub.sh status` give the same words. It has the names of devices, and no address, login, note or notification.
- **`tsyn status`** asks over the address the hub listens on, like `tsyn health`, but as an ordinary caller. A hub computer with a tag that is not in `TSYN_ALLOWED_TAGS` is refused like any other device, and `hub.sh status` says so.
- **What takes the room** is `storage`, by kind and with the indexes: what a feature has in its tables, the files, what only a backup still holds, and the log of changes that Postgres writes. `status/storage.go` says which table belongs to which kind. A new table without a line there counts as the database itself.
- **The last request of a device and the state of push** are in memory and start again with the hub.
- **The last backup** comes from whoever implements `status.Backups`. Without it the field is absent. `hub.sh status` names the newest file in its folder by itself.
- **The log** names the device and the app of each request, also when it was refused, and the address when Tailscale does not know the caller. Health checks that succeed are left out. A request of more than 2 seconds is a warning, unless it is a socket or moves more than 1 MiB.

## What a device is

Tailscale knows the name of a device and the kind of its system, like `android`. The rest a device says by itself, and the hub keeps it as `facts`: phone, tablet, laptop, desktop or server, the model, the system with its version, the name in its settings and the version of tsynapse.

- **A computer** says it in the greeting of its node, each time the link opens.
- **An Android device** sends `PUT /devices/{deviceId}/facts` with the battery, when something changed and otherwise once a day.
- **A device without tsynapse** has no facts. The app then shows the system that Tailscale names, and its address.

The facts are only shown. Nothing decides by them who may do what, because a device could say anything.

The owner can give each device a name of its own in the app. It is `name` in the config of the device, and `displayName` follows it in every list, push message and notice of a computer. The name on the tailnet, which is also the address, stays as it is.

What Tailscale says about a device, and what the hub does with each field, is in [tailscale-fields.md](tailscale-fields.md).

The app marks the computer that the hub runs on with **Hub** in the list, and says it in the details.

## Places

Two devices are at the same place when they are on the same real network, like the Wi-Fi and the cables of one home. The hub finds that out by itself, once a minute, from the endpoints that Tailscale knows of each device. Nobody types anything. `place` of a device has the id of the place, the address there and the time when it was last there. Wake on LAN picks its helper by it, ADB its computer, and the details show which other devices are there.

**What proves it.** Almost every home has the same private addresses, so they alone prove nothing. Two devices are together when one is in the private network of the other, and one of these is also true:

1. Both have the same router, by its hardware address. A node reports that with its network cards. Different routers are proof against it, whatever else fits.
2. Both have a public IPv6 address in the same /64.
3. Both have the same public IPv4 address.

- **Strangers can share a public IPv4 address** when the provider puts many homes behind one. When the hub sees two routers, or two separate IPv6 networks, behind the same public address and with the same private one, it stops believing the public address there.
- **Addresses of virtual networks make no place.** With the network cards of a computer the hub knows which address is real. Without them it leaves out the usual networks of Docker, Podman, VirtualBox, Parallels, libvirt and macOS, and every address that ends in `.1`, because that is the host of such a network. An address that two devices at one public address both have is left out as well. Tailscale itself never tells its own addresses here.
- **A phone in a network of its provider** often has an address in `10.0.0.0/8`. Such an address counts only when a computer is in the same network.
- **A new public address changes nothing.** Providers change it often. A device that keeps its private address keeps its place, and the others that are there follow. Two groups that claim the same place for 5 minutes, both online, are two places with the same numbers, and the larger one keeps the id.
- **A device that is off keeps its last place**, for 90 days. Its endpoints can be older than what the hub saw itself, so they never replace that. A device that is on and at no known place has none, like a phone on mobile data or a server in a data centre.

**Home is one of these places.** The hub finds out which one, and `place` of each device there has `isHome`. Nobody has to say it.

- **Home is where the hub and a phone are together.** A hub runs on a computer that always stays on, at home or in a data centre, and a phone is never in a data centre. This is found again within a minute when the router changes.
- **For a hub elsewhere** it is the place with a phone and the most computers, on a tie the older one. It stays home while the owner is away, until all devices were gone from it for 90 days.
- **What the owner says wins.** `PATCH /places/{placeId}` gives a place a name and says whether it is home: `yes`, `no`, or `automatic` to give that back to the hub. More than one place can be home, for a guest Wi-Fi or a second router. While a place that the owner chose is in use, the hub looks for no other.
- **A place that all devices left is recognised** when a device comes back to the address that it had there. The hub remembers these addresses only for home and for places with a name or a choice of the owner. Any other place gets a new id.
- **Devices of another login** say nothing about where the home of the hub is.

**What it cannot tell apart:** two homes of the same owner behind one shared public address, with the same numbers, no node and no IPv6. A computer without a node that sends everything through another VPN loses its place after 5 minutes, because its public address is then the one of the VPN. A device that is itself the router has an address that ends in `.1` and is not found without a node.

## Batteries

`charging` means the same on every system: the device has power from outside, also when it is full or held at a limit.

- **A computer** reports through its node when the level changes and every 5 minutes, an Android device every 15 minutes while the app is closed.
- **An iPhone** reports when the app opens, comes back or stays open while the level changes. iOS gives an app no time of its own for this.
- **An Android device that stays silent** is read over ADB with `dumpsys battery`, if it allowed a computer before. Every 15 minutes the hub looks for readings older than 30 minutes. It uses a connection that is open already, and opens one only when the reading is older than 2 hours, because that wakes the device. It never makes a device ask for permission. A device without a battery is asked once a day. These reads are not in the audit log.

## Waking computers

A node with `wake` tells the hub which network cards its computer has, with `wake.cards`. So a computer that is off can be woken although nobody ever typed its MAC address.

- **Only real cards count.** Bridges, tunnels and the cards of Docker, Hyper-V and VPNs have no hardware behind them and are left out. When a real card is part of a bridge or a virtual switch, the card is reported with the network of the bridge.

| System  | Where the cards come from                                                                                                            |
| ------- | ------------------------------------------------------------------------------------------------------------------------------------ |
| Linux   | `/sys/class/net`, only entries with a device. The permanent address comes from the kernel, the one of Wi-Fi from its radio           |
| Windows | `GetIfTable2Ex`, only wired and wireless cards with the mark for hardware, and their permanent address                                |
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

### Whether a computer is ready to wake

While a computer is on, its node reads whether a packet could wake it, at each link and every 15 minutes, and tells the hub with `wake.readiness`. The hub keeps the last answer with its time, also while the computer is off, and sends `device.updated` only when it changed. `wakeReadiness` of a device has the checks in the order in which they should be put right. Each one is `ok`, `missing`, `limited` or `unknown`.

| Check            | System         | What it says                                                       | Where it is read                                                                                     |
| ---------------- | -------------- | ------------------------------------------------------------------ | ---------------------------------------------------------------------------------------------------- |
| `cable`          | all            | A wired card is in use. Only Wi-Fi is `limited` on a Mac           | The cards from above                                                                                 |
| `network-access` | macOS          | "Wake for network access" is on with the power adapter             | `womp` in `pmset -g custom`                                                                          |
| `battery`        | macOS, laptops | It also wakes on battery. `limited` when it does not               | `womp` below "Battery Power"                                                                         |
| `magic-packet`   | Linux, Windows | The card listens for the packet                                    | Linux: `/sys/class/net/<card>/device/power/wakeup`. Windows: `*WakeOnMagicPacket` of the card in the registry, or `*ModernStandbyWoLMagicPacket` on a computer with Modern Standby |
| `may-wake`       | Windows        | "Allow this device to wake the computer" is on                     | `DevicePowerEnumDevices`                                                                             |
| `fast-startup`   | Windows        | Fast Startup is off, so the computer can be woken after a shutdown | `HiberbootEnabled` in the registry, and its policy. It counts only while there is a hibernation file |

- **The node only reads.** It changes no setting and needs no administrator. The app shows the exact place or the command, and the owner changes it.
- **What could not be read is `unknown`, and the computer is then never called ready.** One missing check makes it `not-ready`. A limit is only a note.
- **The firmware is not covered.** No system tells a normal program whether the BIOS or UEFI leaves the card powered. The app says so below the result.
- **Nothing of this decides about a wake.** The hub sends the packets anyway, because a check can be wrong.

### Waking and going on

Where the app needs a computer that is off, one press wakes it and then does what was asked: open a terminal, start agents, send files or open its screen in the remote desktop app of the phone. Where something waits for the computer already, like a session, a request of an agent or a terminal that was open before it slept, the press only wakes it. All of these places use `useWakeThen` in `features/devices/waking`. It follows `lastWake` and the events of the hub, and asks every 5 seconds only while there are no live events. The wish lives in the app only. The hub knows of a wake, not of what comes after it.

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
- **Opening the screen waits in the sheet of the device**, also when it was asked for in a menu or in a session, so that it can be seen and cancelled. It opens as soon as the computer is on. Whether its remote desktop is turned on is not known before.
- **Files and messages do not need the wait.** The hub keeps them for the computer, so "Send" stays beside "Wake and send". The wait only lets files go straight there and not through the hub.

## Turning computers off

A node with `power` tells the hub with `power.offer` what its computer can do of `sleep`, `shut-down`, `restart` and `lock`, and the reason for each one that is missing. It looks once a minute and tells only changes. An old hub does not know the method, and the node then asks no more until the next link.

`POST /devices/{deviceId}/power` asks the node with `power.change`. The node answers first and acts a second later, so the answer arrives before the computer is gone. A lock is different: it is answered when the screen is locked. When something goes wrong after the answer, the node says so with `power.failed`.

| System  | Sleep | Shut down and restart | Lock |
| ------- | ----- | --------------------- | ---- |
| Windows | `SetSuspendState`, not hibernation. Missing when the computer has only Modern Standby, because Windows gives programs no way to start it | `InitiateShutdown` without force, and as a full shutdown without fast start, so that wake-on-LAN has a chance | `LockWorkStation`. A node that was installed with the command runs outside the desktop, so it starts a task once in the session of its user, waits for the lock and deletes the task |
| macOS   | `pmset sleepnow` | Missing. macOS asks on the screen of the Mac before a program may do it | The function of the login window behind Control-Command-Q, called through `osascript` |
| Linux   | `Suspend` of systemd-logind | `PowerOff` and `Reboot` of systemd-logind, only when polkit allows them to this user without a password | `Lock` of the user's desktop sessions, until they say that they are locked |

- **The computer of the hub has none of this.** It always stays on: the hub refuses with 409, sends neither `power` nor `wakeHelp` nor `wakeReadiness` for it, and refuses to wake it.
- **Nobody is logged in.** Sleep, shutdown and restart work all the same on Windows and Linux. A lock is missing then, because there is nothing to lock.
- **A program with unsaved work may stop it.** Windows asks on its own screen and waits. On Linux, programs that hold a block at systemd-logind and those that tell a GNOME, Cinnamon or MATE session about unsaved work are asked before anything ends. Other Linux programs are not asked.
- **Force is always a second request.** The app offers it only after the first one was stopped. On Windows a shutdown that already waits takes no second one, so the node then ends the programs in the session of its user, and the waiting shutdown goes on.
- **The hub keeps the state in memory** as `powerChange` of the device: `leaving` until the link of the node is gone, `gone` until the computer is back, `stayed` when it is still there after a minute, `failed` with the reason of the node. Each change is a `device.updated` event. The same request twice asks the node once.
- **A computer that is gone counts as offline at once**, although Tailscale needs some minutes to notice. It is back when its node links again, or when Tailscale saw it offline and then online. When Tailscale still sees it after 10 minutes, the hub believes Tailscale. A wake that starts in between does not take the late answer of Tailscale for a success.
- **A departure that somebody asked for is not an alert.** The first time that Tailscale sees the computer offline, the hub notes whether a request is behind it, so a later departure is news again. `stayed`, `failed` and a restart of more than 10 minutes bring the alert back.
- **`wakeUp` says before the shutdown whether anything could wake the computer again.** It looks at the known network cards, the nodes that are connected now and the networks and places they share. It is the same word as `wakeHelp.chance`.

## ADB ports

The ADB feature needs one number for each phone. It comes from the first of these that is known:

1. **Typed** in the app, in the config of the device.
2. **Reported by the phone.** The Android app looks when it starts, every 15 minutes and after each change that it made itself. It reports the port that its firewall limits to the tailnet. Otherwise, while Wireless debugging is on, it looks for `_adb-tls-connect._tcp` with mDNS and takes the port only if exactly one is announced from an address of this phone. A port that is open to every network is not reported, because any app could have opened it. The section for wireless ADB lets root check it first.
3. **Found by the hub.** Every 10 minutes the hub tries port 5555 of each Android device that is online and has no other port. This finds a TV or tablet without the app.

`foundAdbPort` in the device says what was found and by whom, also while a typed port hides it.

**Connections open when they are needed.** A command or a PIN connects, and the node closes a connection that it opened itself after 10 minutes without use, because an open one keeps the phone awake. It leaves connections alone that somebody else opened.

**Which computer is used.** Of those that the phone has allowed, the hub takes

1. its own computer, when that one offers `adb`, because it is on whenever the hub is,
2. a computer at the same [place](#places) as the phone,
3. any other.

- The [screen of a phone](#the-screen-of-a-phone) takes the second one before the first, because its video is large.
- Another one takes over while the first is off or fails. The better one is used again for the next command after it is back. A running command or live view stays where it is, because no connection is closed for this.
- The hub waits at most a second for the answer of a better computer while another one is ready, and at most 4 seconds until a better one has connected. One that failed is left alone for 10 minutes.
- A better computer that the phone has not allowed is not tried while another one works. So the phone shows no question for it.

**One computer asks at a time.** A phone has to allow the key of each computer on its screen. The hub remembers which ones it allowed and tries those first. When a phone reports a new port and allows no computer yet, the best trusted one in this order asks at once, while the phone is in the hand of its owner. The app names the computer. A command never makes a second computer ask, only a press on **Try again** does. Phone control connects by itself when it opens, once for each visit, and not while a computer is asking.

**A command has 30 seconds.** The node ends it then and returns what it printed with `timedOut`. The hub waits 5 seconds longer, so the answer still comes. Of a long output the node keeps the first 64 KiB and the end, whole lines only, up to 1 MiB in all. A line in between says how much is missing. A node from before this returns nothing after 30 seconds, and the hub says so.

**A failure has a cause.** The hub reads the answer of adb and sets the `type` of the problem to `urn:tsynapse:adb:` and one of these words. The app chooses the button by it and never reads the sentence.

| Word | Meaning |
| --- | --- |
| `offline` | Tailscale does not see the phone, and it did not answer within 8 seconds |
| `refused` | nothing listens on the port, as after a restart of the phone |
| `silent` | the phone is online, but nothing comes back from the port |
| `unpaired` | the port belongs to Wireless debugging, which does not know the computer |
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

## Terminals

`POST /terminals` starts the login shell of the node's account, which [lives there](#a-terminal-lives-on-its-computer). `GET /terminals/{id}/stream` is its WebSocket, which is not in the OpenAPI document.

- Binary frames are bytes, in both directions. A client sends at most 1 MiB in one frame. The hub sends an empty frame now and then to test the connection.
- A client sends its size as the text frame `{"columns":80,"rows":24}`, from 1 to 1000 each.
- When the shell exits, the hub sends the rest of the output and then the text frame `{"exitCode":0}`. A shell that a signal ended reports 128 plus the signal.
- Every socket starts with a replay of the last 256 KiB, so a client clears its screen when it connects. A replay can come again on the same socket, when a computer was away and printed more than that.
- With `?window=<bytes>`, from 32768 to 1048576, the hub sends at most that many bytes ahead of the client, which reports what it has shown with the text frame `{"acknowledged":4096}`. A browser cannot pause a WebSocket, so without a window a program that prints a lot fills the memory of a phone. The exit code waits for the output before it.
- A socket with a window starts with the text frame `{"replay":{"bytes":4096,"complete":true,"modes":""}}`. That many of the first bytes were sent to an earlier socket, so the client does not answer the questions that programs asked the terminal in them.
- If `complete` is false, the replay starts in the middle of the output. `modes` then holds the escape sequences for what a program had switched on before that: the alternate screen, the mouse, the kind of arrow keys, bracketed paste and the like. The client resets its terminal and writes them first. Colours, the title and a scroll region from before the cut are lost until the program sets them again. `skipped` is the number of bytes before the replay that nobody saw and that are gone.
- A socket with a window gets the text frame `{"node":"away"}` when the computer is not connected, and `{"node":"linked"}` when it is back. The socket stays open. What is typed in between is dropped, because a command that runs hours later would surprise.
- A socket with a window is told how much it may type: the text frame `{"input":1048576}` adds that many bytes. A client keeps the rest of a long paste until there is room. Otherwise its acknowledgements would wait behind the paste, and the hub and the program would wait for each other.
- One socket at a time. A newer one takes over. What the older one sent before is typed first, and nothing it sends later.
- A client that connects again by itself adds `takeover=false`, and then it does not take a terminal that another client shows: the hub closes the socket with 4001. `viewer=<name>`, 1 to 64 letters, digits and hyphens, tells the hub which sockets are of the same client, so a client can always replace the socket it lost.
- Input waits in the hub while the program does not read it. From 1 MiB on, the hub stops reading the socket. A client that keeps to the room it was given never gets there. A new size does not wait behind input.
- A socket that does not answer a test within 2 minutes is lost, unless the program is still taking input from it. That includes an answer the hub cannot read because the input is full.
- A program is held back only while somebody looks and cannot follow. Without a socket it runs on, and the newest 256 KiB are kept.
- A login has at most 32 terminals. `POST /terminals` then answers 409 until one is closed.
- `terminals.updated` tells the apps to read the list again when a terminal opens, ends or is closed, and when its computer goes away or comes back. `ended` marks a terminal whose shell is over but which is still in the list.

| Close code | Meaning                                                       | Client does                          |
| ---------- | ------------------------------------------------------------- | ------------------------------------ |
| 1000       | the shell exited                                              | nothing                              |
| 1008       | a text frame was not valid                                    | fixes the frame                      |
| 4001       | the terminal is open on another socket                        | waits for the person to take it back |
| 4004       | the terminal is gone: closed, left alone, or ended with its node | opens a new one                   |
| any other  | the connection failed, also 1012 when the hub starts again    | connects again                       |

### A terminal lives on its computer

The shell and its newest 256 KiB of output belong to the node (`node/terminal`, `scrollback`). A lost link, a restart of the hub, a closed app or a phone that sleeps ends nothing.

- `terminal.open` with `keepAs`, the id that the hub chose, opens such a terminal. The first frame of the node then has `kept`, the place in the output where the stream goes on. The stream is only a view: when it ends, the shell goes on.
- `terminal.join` takes the terminal up again after a break. The hub says up to where it has the output, and the node goes on there, or at the oldest that it kept, with the modes of the program.
- The hub says with `watched` whether somebody looks. Only then does output cross the link, and only then can a slow reader hold the program back. Otherwise the node keeps the newest and says what runs in front of the shell, which `GET /terminals` returns as `running`.
- The hub stores id, computer, owner and folder in the table `terminals`, and no output. After a restart it lists them as `away` until their computer is back, and joins them again.
- After each new link the node sends its ids with `terminal.sync`. The hub answers which ones to close: those that were closed while the computer was away, and those that it does not know. A node ends its terminals only after such an answer, never because the hub does not answer.

A terminal ends when:

- somebody closes it. For a computer that is away this happens with its next link.
- its shell ends. The exit code waits up to an hour for somebody to see it.
- the node stops, unless the shell [runs in tmux](#a-shell-that-outlives-its-node).
- terminals are turned off on the computer or [taken back in the app](security.md#trust-from-the-app).
- nobody looked at it for an hour while the shell waits at its prompt, or for 24 hours while a program runs. A job in the background counts as a program. The node measures this with the clock on the wall, so the time in which a laptop sleeps counts. The hub gives up a terminal whose computer is away for 24 hours.

**Older versions.** A node that does not know `keepAs` answers without `kept`. Its terminals end with the link and with the hub, and the hub closes them after 24 hours without a socket. A node that keeps terminals behaves like an older one when the hub does not send `keepAs`. If a hub goes back to a version that does not know `terminal.sync`, the node ends what it kept, because nobody could reach it any more.

### A shell that outlives its node

Where `tmux` 3.3 or newer is installed, a new shell runs in a `tmux` that belongs to tsynapse. It then goes on through a restart, an update and a crash of the node, with the same process id. The node decides this when the terminal opens. On Windows, without `tmux`, with an older one, with one whose version cannot be read, or when it does not start, the shell runs as before and ends with the node. So does one that is opened with `withoutTmux`, which is the switch **Go on when the node restarts** in the options of a terminal.

- **A server of its own.** `node/tmux/keeper.go` starts it with the socket `terminals/tmux` in the settings folder and without a configuration. The owner's `tmux`, its settings and its list of sessions are not touched, and our sessions are not in that list. Each terminal is one session with one window, named by the id of the terminal. The server ends with its last session.
- **A terminal waits at most 5 seconds for it.** Then the shell runs without `tmux`, well within the 15 seconds of the hub. A shell that `tmux` starts later is ended, and until that is certain, or for 5 minutes when `tmux` never answers, the next terminals do not wait at all (`starting.go`).
- **It looks like no `tmux` at all.** The node uses the control mode (`tmux -C`). `tmux` then draws nothing and sends the bytes of the program as they are, so the app shows them as before: colours, links, mouse, titles and the text to scroll back to. There is no status line, and no key is taken.
- **The shell gets the environment of a normal terminal.** `tmux` starts `tsyn terminal-shell`, which becomes the shell and gives it exactly those variables, so `TMUX` is not among them.
- **One answer to a question.** A program can ask a terminal for its cursor, its name or its colours. `tmux` answers some of these, and the app would answer again. `questions.go` takes those questions out of the output. Which ones depends on the version of `tmux`. For the colours, `POST /terminals` carries `foreground` and `background`.
- **After a restart** the node lists its sessions before it offers `terminal`, and takes them up. The output from before is gone with the memory of the node, so `restore.go` draws it again from the copy in `tmux`: up to 3,000 lines, the screen, the cursor and the modes. When the program was cut in the middle of a colour code or another sequence, `tmux` hands over the piece it holds (`capture-pane -P`), so the rest does not appear as text. The piece goes through `questions.go` like all output. The place in the output is chosen so that the hub starts its replay again and the app answers no old question. Then `terminal.sync` compares the ids as after every new link.
- **A shell that ended while no node ran** still tells its exit code, and what it left in the background is ended then.
- **Without any node** the server ends each shell 24 hours after the last node was there. The node moves that time on every hour. It does so with a call of its own, because `tmux` forgets a delayed command together with the client that gave it.

What differs from a shell without `tmux`:

- After a restart of the node, text and colours are what `tmux` keeps of them. Links lose their address, pictures are gone, and a line that was wrapped is wrapped again. Without a restart nothing differs.
- **A slow reader does not hold the program back.** `tmux` takes the output of a program faster than the node gets it, and keeps the rest in its memory without a limit. An endless program and a phone that stood still filled 35 MB in a second. So the node lets it drop what waited longer than 2 seconds (`pause-after`), and then draws the screen again from the copy in `tmux`, up to 3,000 lines (`catchUp` in `kept_shell.go`). The reader goes on with the newest output, and a full-screen program looks right. A shell without `tmux` holds the program back and loses nothing.
- `tmux` drops the output that still waits for a slow reader when the shell itself ends. The node then compares the last 3,000 lines with what it got and adds the lines that are missing (`ending.go`). Older lines that did not arrive are gone.
- **The end of the output can be missing when a shell writes much and ends at once,** as after `cat large; exit`. `tmux` before 3.7 closes the terminal when it hears that the shell ended, also when it has not read everything. Only while a pane has a pipe does it look for unread output first. So each shell gets a pipe that leads nowhere (`pipe-pane` in `keeper.go`), one `cat` for each terminal. This makes the loss rare, but does not end it: Linux can say that nothing is left while it still holds output back. With `tmux` 3.4 on a very busy computer 6 of 1,000 shells with 2,500 lines were cut, and most of them without the pipe. The repair in `tmux` itself is newer than 3.8a. A shell without `tmux` shows everything.
- `tmux` on Debian and Ubuntu can miss that a shell ended, because its helper for the login records throws the signal away. The node looks every 2 seconds whether the shell still runs, and lets `tmux` start an empty command when it ended. `tmux` then collects both (`watch` in `guard.go`).
- A program that asks which terminal this is hears `tmux`.
- The colours are those of the app at the time the terminal opened. A later change of the theme is not told to the program. An app or a hub that does not send them leaves `tmux` 3.4 and newer to say that the background is black.
- A shell whose variables are larger than 370 KiB together runs without `tmux`.
- Not tested: macOS asks for access to folders such as Documents in the name of the program that is responsible for a process. While the node that started the shell runs, that should be the node. After a restart it may be `tmux`, and macOS may then ask once more.

### The tmux sessions of a computer

A node that offers `terminal` finds `tmux` like its other tools and lists the sessions of the account's own server, the one that `tmux` without options uses. `node/tmux` runs the program and hands its arguments over as a list, without a shell. Without `tmux`, without a server, on Windows and with an older node the list is empty, and nothing is logged. A `tmux` that is there and does not answer is an error of its own and never an empty list. On a computer with much to do the server of `tmux` closes the output of a finished call late, so the node waits up to 4 seconds for that. A node answers within 12 seconds, the hub waits 15, the app 20.

- `GET /tmux-sessions` asks every connected computer that is trusted with `terminal`: name, windows, what runs in front, last activity, and how many other screens have the session open. `complete` is false when a computer did not answer, and `silentNodeIds` names it. The app then keeps what it last saw there, marked "not answering", until the computer answers or its link ends. It asks every 15 seconds while the page is open, and there is no event.
- One call of `tmux` reads everything. A mark that is random for each call stands between the fields, so a name, a title or a folder cannot pretend to be another field. The text that `tmux` prints for people is never read.
- A session is named by the process id and the start of the server and by its number in it, a window by its number. A name never chooses anything, and an id of a server that ended is `404`.
- `agents` of a window names the known coding agents in its panes, found by the program in front of the pane and not by what is on its screen. `title` is what the program called its pane. The Agents page shows them in a part of its own, without approvals and without a timeline, because the hub did not start them. For the same reason they cannot be named, pinned or archived. The search finds one when its title, its session, its folder and its computer hold all the words. The app looks for that itself, and the texts of such an agent are not searched.
- `POST /terminals` with `tmux` opens a terminal that runs `tmux attach-session` instead of a shell. Closing it, leaving it for an hour or stopping the node only detaches. `terminalIds` names the terminals that show a session already, also one in which somebody typed `tmux attach`, so the app shows that one again instead of opening a second.
- `PATCH /terminals/{id}` shows another window or changes who decides about the size. A session has one current window for everybody, so another window changes on the other screens too.
- `DELETE /tmux-sessions/{nodeId}/{sessionId}` ends a session with everything in it. The app asks first and names what runs there.

**The size of a window.** `tmux` gives a window one size for all screens. A terminal of tsynapse attaches with `ignore-size` while another screen has the same session open, so nothing shrinks there, and takes its own size when it is the only one. The node looks at this when the terminal opens, when somebody starts or stops looking at it, and every 15 seconds while somebody looks. "Fit to this screen" takes the size anyway until the person gives it back or leaves. The flag belongs to the client, so no option and no setting of the owner changes. `tmux` before 3.2 does not know it: the hub then answers 409 with `terminals:would-resize` when another screen has the session open, and the app asks before it goes on.

### A phone, live

`POST /terminals` with `deviceId` instead of `nodeId` shows a phone over ADB: its shell, or what `arguments` name, such as `logcat`. The hub picks the computer, as for a command. From there on it is a terminal like any other, with the same stream, replay and takeover, so it survives a reconnect.

- The node runs `adb` in a pseudo-terminal of its own. The methods are `adb.open`, `adb.join`, `adb.close` and `adb.sync`. They belong to the capability `adb`, so nobody has to be trusted with `terminal`.
- The arguments pass the same allowlist as a command, in the hub and in the node.
- It ends an hour after the last look, whatever runs in it, because an open connection keeps the phone awake. While it is open, the node does not close the connection.
- A computer with an older node answers `older-node`. The app then sends the command in the old way.

### The screen of a phone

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

## Files

File contents live on the hub's disk under `TSYN_FILES_DIR`; Postgres holds the details. Uploads are resumable: create one, append chunks at the offset the hub reports, and the hub checks the SHA-256 before the file appears.

- **One id, one path.** Content is written to `TSYN_FILES_DIR/<id>` from the first byte and never moves. The row decides whether it is an upload or a file, so completing one is a single update.
- **A lost answer starts nothing twice.** A client that sends an `Idempotency-Key` and gets no answer sends the same request again and hears about the upload it already has. A second one would hold room that nobody uses, and an empty file would appear twice.
- **The row is the truth about progress.** A chunk is flushed to disk before its offset and the state of the hash are saved. After a crash, whatever lies past the saved offset is cut off and sent again.
- **An unfinished upload is kept for 7 days after its last byte**, or until its `expiresAt`. Nothing that is arriving is deleted, unless its own `expiresAt` says so. `keepSeconds` counts from the last byte, so a slow upload does not use up the time its file is kept.
- **A chunk that breaks off is kept.** The hub saves the bytes that arrived, also when it stops or when nothing arrives for 30 seconds.
- **One chunk at a time.** A second append waits for the first, then hears the right offset. A first one that brought nothing for 3 seconds ends at once, because its connection is probably gone. `GET /uploads/{uploadId}` ends such a silent one too, so it names every byte that arrived. It waits at most 45 seconds, and at most 8 appends wait per upload. The newest goes first, because an older one often belongs to a connection that is already gone.
- **A download ends** when the client takes less than 64 KiB in 30 seconds or when the hub stops. The client asks for the rest with a range.
- **Space is promised when an upload starts.** The hub counts what unfinished uploads still need and keeps 1 GiB free. `GET /file-space` reports the rest as `availableBytes`. After an hour without progress an upload loses the promise but keeps its content, and goes on if there is still room.
- **Space is taken back when it is needed.** When an upload does not fit, the hub discards uploads that stopped more than a day ago, the one that stopped first before the others, and only as many as it needs. If that would not be enough, it discards none. If it is still not enough, old backups make room, but never the last two good ones. `availableBytes` counts all this space as free, and `unfinishedBytes` says how much unfinished uploads hold.
- **Cleanup** runs at start, then every minute for expired files and every hour for content without a row and rows without content. `TSYN_FILES_DIR/.tsynapse` names the database the directory belongs to. If it does not match, for example because a disk is not mounted, the hub logs an error, removes neither, and answers 503 to new uploads and chunks.
- **Other features keep contents here, too,** through `core.Contents`. Pictures and files for agents lie in the same directory under ids of their own, and their rows belong to `agents`. A feature that does so is a `core.ContentOwner`, so the cleanup, the check of a missing disk and the backups know its contents.
- **After a disk change**, move `.tsynapse` together with the content. If the content is lost for good, delete the files in the app. The hub takes over an empty directory once no file or upload is left.

### Files that are sent together

A folder, and more than 3 files in one step, are one entry in every list: a **group**. It belongs to one sender and to one recipient or none. Its files have a `folder` inside it, and there are no groups in groups.

- **The sender names a group, the hub makes it.** Every `POST /uploads` and `POST /upload-introductions` of the group carries the same `key`, `name` and `count`, and its own `folder`. The hub finds or creates the group by sender and key in the transaction that creates the upload, so there is no group without a file and no request that can be missing. The key of one sender never opens a group of another.
- **`GET /file-entries`** lists files and groups together, newest first or largest first. A file of a group is only in its group there. `GET /files` still lists every file, for older apps, and only those of one group with `groupId`.
- **`count` is what the group has and what still comes.** `arrived` is what the hub has now, and `delivered` what the recipient has. A file that was deleted counts in neither.
- **A group ends with its last file.** The row stays for a week without being listed, so that a late file still finds it. Whoever deletes a group ends it: what is still on its way is refused with 410, so it does not come back piece by piece.
- **`GET /file-groups/{groupId}/content`** is a zip without compression that is written while it is sent. The hub needs no room for it and holds 64 KiB of it at a time. The length is known before the first byte, because the hub writes the same zip without the contents first. So a browser shows how long it takes, and an answer that ends early, for example because a file was deleted, is an error for every client. It cannot go on where it stopped.
- **Several things are deleted in one request** with `POST /file-deletions` and `POST /notification-deletions`, up to 500 at a time, in one transaction. What is already gone is passed over.
- **One message for a group**, when its last file is there. If nothing came for 10 minutes and some are missing, the message says "38 of 40 files", and another one follows when the rest arrives. The hub counts in the row of the group, so a restart changes nothing.
- **On a computer** the files land in a folder with the name of the group. The node writes down which folder that is, so all files of the group end there, also after a restart and when some came straight and some through the hub. A second group with the same name gets a number. A node from before groups puts all files into the one folder.
- **The app makes one group of each folder** and one of the loose files when there are more than 3 (`bundles.ts`). Its transfers have the key of their group, and the list of transfers draws one row for each key, with the speed of all its files together. The Files page asks for `/file-entries` and takes `/files` from a hub that does not know it. The same hub refuses the field `group`, so the app sends the file once more without it.
- **On a phone** each file of a group is a row of its own with the group in it. Pictures and videos go where the others go, the rest to `Download/tsynapse/<group>/<folder>`. The progress notification has one line for a group, and its buttons act on all of it. The end is told once: when no file moves any more, or for a group that comes by itself with its last file. If some are still missing after 10 minutes, a worker tells how many came.
- **A folder chosen on a phone** is read with one permission for the whole folder. The phone gives it back when neither the sheet nor a transfer needs a file of it.
- **`tsyn send`** sends a folder, or more than 3 files, as a group. The key of the group comes from its files, their sizes and times, so the same command goes on after an interruption, and a changed folder is sent as a new group.

### Transfers on Android

`apps/mobile/modules/tsynapse-native` moves the files itself, in `transfers/`. The app only shows the rows of its table and passes on what the person taps. An iPhone, a page and the desktop app use the engine in TypeScript behind the same interface.

- **The row is the truth.** Each step is saved before the next request, so a process that ends in any moment goes on from there. An upload asks the hub for the offset, a download flushes every 64 MiB and reads its part again to know the hash.
- **Something has to hold the engine:** the visible app, a user-initiated job (Android 14 and newer) or a worker. Without one it stops at once and keeps its place. A job that sees no new byte for 10 minutes gives up its time, and Android starts it again after 30 seconds, then later and later. The app that comes to the front, a network that arrives and a check that reaches the hub start it at once.
- **A chunk has up to 64 MiB** and is read from the file while it is sent, with a buffer of 256 KiB. A download is one request from the offset to the end.
- **After a change of the network** a connection that moved nothing for 5 seconds is ended and opened again.
- **More than 100 MB left waits on a metered network.** The files of a group count together. The rule is checked when a transfer starts, before each chunk or request, and when the cost of the network changes. A chunk that is on its way is cut, and one short question to the hub or the computer says how much of it arrived. A waiting transfer takes no lane, so smaller ones overtake it.
- **Two jobs share the work.** One needs any network and ends when nothing may move. The other needs an unmetered network and stays until everything is done, so that Android stops it with the Wi-Fi and starts it again with the next one. Both show the same notification. Older versions of Android have two workers with the same constraints.
- **"Stop" in the list of active apps** pauses everything. The first thing the engine does in a new process is to read why the last one ended.
- **The notification** shows the file or the number of files, percent, speed and time left. It appears after a second and a half, so a small file does not flash. How a transfer ended is told only while the app is not in front. When downloads ended, there is one message for all of them, which opens and shares what arrived.
- **A finished download goes to the folders of the phone:** pictures to Pictures/tsynapse, videos to Movies/tsynapse, the rest to Download/tsynapse. It arrives in the cache first. After its hash was checked it is copied through MediaStore, and other apps see it only once it is complete. That needs no permission, but twice the room for a moment. A file with the same name is never replaced.
- **When the folder does not take a file** that somebody asked for, it stays in the app and can be opened, shared and saved from there. Before Android 10 this is always so, because writing to a shared folder needs a permission for all of them there.

### Files for a phone

An Android phone from version 10 on can be chosen like a computer. The sender uploads to the hub, and the phone fetches the file, also while the app is closed.

1. The phone reports `receivesFiles` with its facts. The switch "Fetch files sent to this phone" in Background services turns it off, and then nobody can choose the phone.
2. When a file for it is complete, the hub sends a push message with nothing but `nudge: files`. The phone shows nothing for it and starts a worker.
3. The worker asks `GET /waiting-files`, gives each file to the engine and tells the hub with `PUT /files/{fileId}/delivery` that it arrived, or why not. It also looks with the battery report every 15 minutes, so a lost push message only costs time.

- **The list of the hub is the truth.** A file leaves it only with a report, so a report that was lost is sent again with the next look. The phone remembers the last 100 files that it took and those that were stopped on it, so none comes twice.
- **The usual rules apply:** three files at a time, and one with more than 100 MB left waits for Wi-Fi.
- **A download that was stopped on the phone** is not started again. The hub hears about it, keeps the file, and the details of the file say so. One that ended with a problem, such as a full phone, is tried again after 6 hours.
- **An older hub** does not know the path or the fact. The phone then reports its facts without the new one and fetches nothing.

### The share sheet of Android

- **Files of any type, text and links** can be shared to tsynapse. Files open the upload sheet with the device chosen last on top, text and links are added to the note that is being written. Where there are agents, a sheet asks first (`features/share/share-sheet.tsx`): the files or the notes, a new agent, or one of the 8 agents that changed last. Nothing is sent before a press. The files wait until the app is unlocked and a hub is known.
- **Files are read where they lie.** Android gives the app a permission for each address. Where it lasts, the upload goes on after a restart. Where the other app gives it only for now, the app makes a copy, as for the file picker.
- **For an agent it becomes a draft.** Text goes behind what is already written in the message field, or into the first prompt of a new agent, and files become attachments there. Words that another app sends together with a picture come along too, but not for the devices. When a share starts the app, it asks the hub for up to 1.5 seconds whether there are agents, and without an answer it goes the way without them, unless this device already started one.
- **Up to 8 devices are in the top row** as sharing shortcuts, for pictures, videos, sound and documents. A press sends the files at once and opens the Files page, where the transfer can be stopped. The app renews the row when the devices change. Text is not offered there, because a note goes to every device.

### Straight to a computer

A file can be for one computer. If that computer runs a node with `files`, the sender gives it the content directly and the hub only introduces them.

| From | To | Way |
|---|---|---|
| any app: phone, browser, desktop | a connected computer that receives files | straight, else through the hub |
| any app | such a computer that is not connected | the hub keeps it until the computer is back or the file expires |
| a page opened over https | a computer | through the hub, because a browser does not let such a page call an http address |
| any device | an Android phone that fetches files | through the hub, which wakes the phone |
| any device | every device | through the hub, and each one takes it by hand |

1. The app sends name, size and SHA-256 to `POST /upload-introductions`. The hub tells the node with `files.expect` who will send what, and answers with the address of the computer, an upload id and two keys. The first key proves the sender, the second one proves the computer.
2. The app asks the computer for the offset and sends chunks, with the same requests that the hub takes for `/uploads/{uploadId}`. After the last chunk the computer compares the hash, gives the file its name and only then answers that all of it arrived.
3. If the app gives up on the straight way, it uploads the file to the hub with the same `Idempotency-Key` and the computer as `recipientId`. The hub nudges the node with `files.look`, and the node asks for waiting files, fetches them and reports the result. The row of the transfer says which way was used.

- **A computer that has the file does not store it twice.** The key of the introduction is also the key of the upload. When only the last answer was lost, the node recognises the file on the hub and reports it as delivered. It remembers finished files for 7 days, also after a restart.
- **The way changes at most once per transfer.** Once the hub is chosen the rest goes there, from the first byte, because the hub has none of the content yet. The computer keeps what it has and fetches only the rest.
- **A break is not the end of the straight way.** After a break the app asks for a new introduction with the same key, and the computer says at which byte it is. While the hub cannot be reached the app only waits, because then it is most likely the phone that has no network.
- **An introduction** that nobody uses ends after a minute, and an upload without progress after 10. Questions about it are not progress. The port is open only in between. What arrived stays for a day, and the next introduction with the same key goes on there.
- **A node goes on after a restart, an update or a crash.** Every 64 MiB, and when a transfer stops, it writes the content to disk and then saves the offset and the state of the hash in a file next to its settings. So a crash costs at most the last 64 MiB. This works for several files at once. If the hidden file has another size or time than the saved one, the node reads it again and compares the hash. If the hash of a continued file is wrong at the end, the node fetches the file once more from the first byte.
- **Leftovers end by themselves.** An unfinished file from the hub is removed 7 days after its last byte, or as soon as the hub does not offer it any more. One that came directly is removed after a day, or earlier when a new file needs the room. When the owner turns receiving off or uninstalls the node, all of them are removed, and the records with them. After a change of the folder, what lies in the old one also ends after that time.
- **Small files overtake large ones.** The node fetches two files at a time: one of up to 64 MiB and one that is larger. In both groups the one with the least left comes first, and the node asks for the list again when the hub nudges it. Two large files still wait for each other.
- **The app gives up on a computer** that has nothing yet at the first failure, and on one that has a part after three introductions without a new byte. For a computer that the hub cannot reach and that has 1 GB or a tenth of the file, it waits 10 minutes. The owner can take the hub at any time.
- **The node takes every waiting file.** The hub offers 100 at a time, and the node asks for the next ones after the last id. A file that cannot be stored after its download is not fetched again for 15 minutes, then twice as long after each failure, up to a day. The reason shows in the details of the file.
- **A file waits for its computer or phone for 30 days**, or for `keepSeconds` if that is longer. `keepSeconds` starts when it was delivered. While it is fetched, the file stays for at least 7 more days. An `expiresAt` that the client names is a fixed limit instead.
- **A file that was never delivered is not deleted in silence.** Every device gets a message a day before and one when it is deleted, with what the computer said the last time. A hub that was off in the meantime sends the first one when it is back and waits another day.
- **A delivered file stays on the hub** as long as the sender asked for, and other devices see it in the list. It sends no push message.
- **The computer says what arrived.** Once a file has its final name, the node prints a message for the desktop app, such as "contract.pdf from phone". It waits 2 seconds for more, and sums up more than three. A node that runs as a service prints nothing. The app gives `TSYN_RECEIVE_DIR` to `tsyn news` as well, which then leaves these files to the node. When the installed node works instead, `tsyn news` tells these files itself: one through the hub as soon as the hub has it, and a direct one from the list below.
- **The hub keeps a list of what computers and phones received**, for 30 days: name, size, sender, recipient, time, and which way it went. It has no content. For a file through the hub the report of the delivery adds the entry. For a direct one the node reports `files.received`, and keeps the report with its record of the file until the hub took it. A report that comes twice adds nothing. `GET /file-arrivals` lists them, and `DELETE /file-arrivals` clears the list.

## Coding agents

A session is one conversation with a coding agent in one folder of one computer. The hub keeps the session, its events and its approvals in Postgres. The node runs the agent's own program and translates.

- **A provider is one file** in `node/agent`: `claude.go` drives `claude --print` with JSON on standard input and output, `codex.go` drives `codex app-server`. To add an agent, implement `provider` and add it to `providers()`.
- **A run** is one process of a session. A message to a session whose process has ended starts the next run with the agent's own resume id. Both sides send the run number, so a late answer from an old run changes nothing. When a message is refused because the next run did not start, its number is never used again. If that run did start behind a broken link, it is stopped at the next reconnect.
- **Events are numbered on the node** and written to a file before they are sent. The hub stores them in one transaction with the session's state, answers with the last number it has, and ignores repeats. After a gap it answers with the older number and the node sends again. The hub gives every event its own sequence without gaps, because it adds some itself.
- **What an agent writes is shown while it writes it, and is not kept.** Claude Code runs with `--include-partial-messages`, and Codex sends such pieces by itself. The node keeps the text that is not finished on a board in memory (`internal/livetext`): the message, what the agent thinks and, from Codex, what a command prints. While somebody has the page open, the hub reads the board through one stream, `agent.watch`, and shares it between all viewers. `GET /agent-sessions/{sessionId}/live` is a socket that passes it on.
- **A reader of the board follows at its own pace.** It remembers how far it has read, and takes what is new since then, the node every 60 ms. A slow viewer therefore gets fewer and longer pieces and ends with the same text. The first frame is a `snapshot` with all open blocks, and one comes again after a lost connection. Then `open`, `text` and `done` follow. `at` counts the bytes before a piece, and the board keeps the last 64 KiB of a message and 16 KiB of anything else.
- **`done` names the stored event that takes the place**, and comes only after that event is stored. Without a `sequence` the text was thrown away, for example because Claude Code asked its model again. A snapshot repeats the last 32 endings, so a viewer that was away for a moment knows what became of its text.
- **A turn can be stopped without ending the agent.** `POST /agent-sessions/{sessionId}/interrupt` becomes the control request `interrupt` for Claude Code and `turn/interrupt` for Codex. What was written until then is stored, requests that wait are withdrawn, and the session becomes `idle`. The next message goes on in the same conversation. An agent that does not stop within 20 seconds is ended, and the next message continues it.
- **Older versions go on without it.** A node that does not know `agent.watch` ends the socket with code 4004, and the app does not ask again in this turn. One that does not know `agent.interrupt` gets the answer `urn:tsynapse:agents:older-node`, and the app offers to end the whole agent.
- **A running session can be changed.** `PATCH /agent-sessions/{sessionId}/settings` takes a model, an effort and a policy, and the hub sends all three with `agent.adjust`. Claude Code gets control requests (`set_model`, `apply_flag_settings`, `set_permission_mode`), Codex gets them with its next `turn/start`. Every later run starts with them, so they outlive the program. What a program refuses or does not know ends it quietly when it rests, and the next message starts it again with the new settings. In the middle of a turn the answer is `urn:tsynapse:agents:only-at-rest`. `begunPolicy` keeps the policy of the start, so the app knows when to ask once more.
- **`auto` is the mode of the program.** Claude Code runs with `--permission-mode auto`, and Codex with `approvalsReviewer: auto_review`. `node/agent/auto.go` holds what both share, `claude_auto.go` and `codex_auto.go` the rest. The policy of a session is the wish, and what the program does can differ: `acting` in a state event names the policy that holds and why (`model`, `program`, `refused`), read from `init`, `status` and the answers of the program. The hub keeps it as `runningPolicy` and `withoutAuto` next to the wish, so a session is in `auto` again as soon as its model or its computer can. A node from before refuses the policy, and then the hub starts the same run with `ask` and keeps `computer` as the reason (`agents/auto.go`). `offers` of an agent has `auto` when its computer and its program know it.
- **The policy of a new session** is the one that the start names. Without one it is `agentPolicyExceptions` of the settings for the computer, then `agentPolicies` for the agent, then `ask`. The app sends what it shows, and leaves it out only when the chosen computers differ. It remembers another choice of the start page on the device until these settings change. A prompt for later gets its policy the same way, when it is planned: `CheckPrompt` answers with it, and the job stores it.
- **The hub shows the settings that the agent really has.** After every change the node writes them into its numbered events, and the answer to `agent.adjust` names the number of that event. The hub takes the settings with the highest number and adds one line to the timeline. When the answer is lost with the link, the event arrives with the next one. A start takes the settings from the hub, so nothing has to be compared then.
- **The model that really runs is told apart from the one that was chosen.** `runningModel` and `runningEffort` of a session come from the agent itself (`node/agent/running.go`), so `opus` is shown as the version behind it. Claude Code names its model at the start of a turn and in each answer, and the messages of a sub-agent do not count. Its effort is in the start too, or the node asks for it with the control request `get_settings`. Codex names both when a thread opens and when its settings change, and the model again when it sends a turn to another one. The node tells only a change. Choosing another model clears both until the agent names them again, another effort clears only the effort, and `none` says that the model has no effort. Without them, as with an older node, the app shows what was chosen.
- **Model and effort can be chosen before the start.** A target takes both, from what `GET /agent-providers` lists for the computer. The app offers an effort only where the agent named some, keeps it for the next start, and takes it over with "Start again".
- **The room of the conversation** comes with the events of the node: the tokens of the last answer and the size of the window that the agent names. The hub keeps the last numbers in the session as `room`. "Make room" is the message `/compact`. Claude Code knows it, and for Codex the node turns it into `thread/compact/start`.
- **The limits of the subscription** are what the agent told the node since the node started. They are in the memory of the node only and come with `GET /agent-providers`. After a turn the node asks Claude Code for them, at most every 5 minutes. Codex sends them by itself.
- **Accounts and their limits have one page.** `POST /agent-account-checks` asks every connected computer over `agent.accounts`, and `GET /agent-accounts` answers at once with what the hub knows (`internal/accounts`).
  - The node starts the program of the agent for a moment and asks it who is logged in and what is used: `initialize` and `get_usage` of Claude Code, `account/read` and `account/rateLimits/read` of Codex. No prompt is sent, hooks are off, no session is stored, and the program runs in the folder for temporary files.
  - A node asks each program at most once a minute. Its answer has an age instead of a time, so a wrong clock changes nothing. When a session tells a limit that changed, the node asks again after 20 seconds and tells the hub by itself over `agent.accountsTold`.
  - An account is the agent with the name and the organization, without upper and lower case. The same account on several computers is one row, and the value that was measured last wins, whichever computer answers last. An account without a name belongs to its computer only.
  - A computer that cannot read the limits keeps the account it had, with the old value and its time. An account that no computer uses any more goes, and a computer that said nothing for 90 days is forgotten.
  - Only what the program told is stored. A limit that is missing was not told, and the app never shows it as 0 %. Once the reset of a limit has passed, the app says that the value is not known until somebody read it again.
  - An older node does not know the method and is named as too old. An older hub does not know the routes, and the app says so. An older hub refuses `agent.accountsTold` once, and the node stops telling it.
- **Commands and skills** come from the agent itself. The node starts its program for a moment in the folder of the session, or in its worktree, asks for the list and ends it, without a prompt, hooks or MCP servers. The list is kept for 2 minutes.
- **Codex gets the skills of the owner.** Claude Code finds what is in `~/.claude/skills` by itself, Codex looks elsewhere. `node/skills` reads the front matter of each `SKILL.md` there, and the node names the chosen ones to Codex with `skills/extraRoots/set` before `thread/start` and `thread/resume` (`node/agent/skills.go`).
  - **Codex gets one folder of links.** It is `agents/skills/<hash>` in the settings folder of the node, and the hash is made of the names and targets of the links. A folder is therefore never changed: another choice is another folder, a resumed session finds its skills under the same path, and two sessions with one choice share it. It goes when its last session ends, and what a crash left goes at the next start. Where links cannot be made, as on Windows without the developer mode, each skill is named by its own folder.
  - **What is left out:** a skill without a description, one with `disable-model-invocation`, one whose name Codex would refuse or already has, and one that holds more skills inside, because Codex would list those too. The app says the reason for each.
  - **The choice is on the hub.** `GET /agent-skills` asks the node with `agent.skills`, and `PATCH /agent-skills` stores only what is off, for each computer (`agent_skills_off`). A new skill is therefore on. The start of a session and the list of its commands carry what is off in `skillsOff`, so a change counts from the next start.
  - **The room** is an estimate from the source of Codex 0.179.0: it keeps 2 percent of a conversation for its list of skills, counts 4 bytes as a token, and shortens the descriptions when the list is larger.
  - **Older versions go on without it.** An older node ignores `skillsOff` and does not know `agent.skills`, and the app says that it needs an update. A Codex without the method works without the skills, and the log of the node has one line about it.
- **Files are found by name on the node** (`node/filelist`), in the worktree of a session that has one: with `git ls-files` in a repository, so what Git ignores is missing, and with a walk elsewhere. A list of up to 3 folders stays in memory. After 10 seconds the old list still answers while the node makes a new one. In 50,000 files a search takes a few milliseconds, and the first one up to half a second when the folder is no repository.
- **A provider says what its computer can do** in `offers`: `settings`, `room`, `commands`, `files` and `queue`. An older node says nothing, and the app then shows nothing to press.
- **The file has a limit.** It holds 10,000 events or 16 MiB per session. When it is full the node stops reading from the agent, which waits. An agent that ends by itself in the meantime is read to its end once there is room. Only a stop can leave out output while the file is full, and the session then says so.
- **A tool and its result are one step.** Both name the same `call`, what kind of step it is (`action`) and one line about it (`about`): the command, the path in the folder of the session, or what was searched for. The result has `changes`, with kind, path, number of lines and diff for each file. They are only on the result, because a refused edit changed nothing. Claude Code reports a patch with line numbers. A helper of it does not, so its diff comes from the arguments and starts with `@@ @@`. `text`, `tool` and `detail` are filled as before, so an app from before shows what it always did. For the events of a node from before, the app takes the kind from the name of the tool, and joins a result only when one tool of that name waits for it.
- **A helper has a timeline of its own.** Claude Code starts helpers with the tool `Agent` (`Task` in older versions), Codex with collaborating threads. The session keeps one event for each, the call that started it, with `helperId`. Its steps, its texts and its answer are read from `/agent-sessions/{sessionId}/helpers/{helperId}/events`, see [Helpers of an agent](#helpers-of-an-agent).
- **The list of tasks is state, not a row of steps.** The node reads it from `TodoWrite`, `TaskCreate`, `TaskUpdate` and `TaskList` of Claude Code and from `turn/plan/updated` of Codex (`node/agent/tasks.go`), and sends either the whole list or only the tasks that changed. The hub puts them together and keeps the list in the session (`agents/tasks.go`), so it outlives the program and the node. `tasks` of a session says how many are done and which one is in work, and the request for one session also has every task. A finished list is gone with the next turn, and a new task after a finished list begins a new one. At most 100 tasks with 300 characters each are kept. The steps of these tools are marked with `isTask` and a hub that knows the mark does not store them. An older hub shows them as before. The node knows only after the result whether it understood a step, so it sends the start together with the result. A result in words that it does not know has no mark: the list keeps what it has, and the step is shown like any other. The own list of a sub-agent stays a step.
- **The hub checks sizes again.** A text is cut at 65 KiB, a tool's arguments at 17 KiB and a prompt at 400 KB, always with a note. A diff has at most 16 KiB for each file and 48 KiB for each event, and says how many lines are missing. A request for an approval is refused above 128 KiB.
- **A message or a start that is sent again counts once.** The app makes an `Idempotency-Key` for what is typed and keeps it with the draft until the hub confirms or the text changes. The hub remembers it for each device, and the same key with something else in it gets a 409. A start answers with the sessions that it made. The hub gives each message an id that a node remembers for the run, so the hub may send it again after a lost answer. A node says in `agent.sync` that it does so (`knowsMessages`). To an older one the hub sends nothing twice, and the app gets the error.
- **A message waits for a computer that is away.** With a key the hub stores it and answers `queued`. After `agent.sync`, and every minute, it delivers what waits in order, one at a time for each session. At most 20 wait in a session. After 24 hours, or when the session cannot continue, the message goes into the session as "Not delivered" with its text, and one push says so. Stopping a session drops what waits for it, except the messages of the queue, and `DELETE` takes one back. Without a key a message to such a computer is refused as before.
- **A message can wait for the end of the turn.** `POST /agent-sessions/{sessionId}/messages` takes `when: after_turn` and needs an `Idempotency-Key`. It uses the same table and the same delivery as a message for a computer that is away, so together at most 20 wait (`agents/queue.go`). While the agent works, or waits for an approval or an answer, the message stays in the hub. When the turn ends as it should, the next one goes out and begins a turn of its own. One that is sent while the agent rests and nothing waits goes out at once. A message for "now" goes before the queue.
- **The queue stops when somebody has to look first.** `held` of `GET /agent-sessions/{sessionId}/messages` says why: the turn or the agent was `stopped`, the turn `failed`, nobody answered a request (`unanswered`), the usage `limit` was reached and the session did not go on by itself, the computer `refused` the message, it is `old` (24 hours), somebody is `editing` it, or the computer is `outdated`. Nothing in the queue is dropped for one of these reasons. `POST …/messages/{messageId}/send` sends one now, and after a turn that ends as it should the rest follows. A turn that was interrupted by a restart goes on first, and the queue comes after it.
- **A session whose queue goes on still works.** Between two turns the node writes down what changed, which can take a second. The hub knows that the next message follows, so it answers with the state `working` in this moment (`agents/sessions_shown.go`). The session therefore stays where it is in the list, is not marked as new, and its page does not fold and unfold. A stop in this moment stops the queue. As soon as the queue waits for somebody, or its computer is away, the session is `idle`. A message that waits is no event, so it is never news on another device.
- **A queued message is changed with its `revision`.** `PATCH …/messages/{messageId}` with another revision gets a 409, so two devices do not overwrite each other, and a message that already went gets a 404. `editing: true` holds it for two minutes, and the app repeats that while the sheet is open. A device that disappears therefore blocks the queue only for a moment.
- **A queued message arrives once.** The hub delivers it with `agent.sendNext`. The node takes it only when the turn is over, answers `unavailable` while the hub does not know its last events, and ignores an id that this run already got. The event of the prompt names the id, so after a restart in the wrong moment the hub learns from the events that the message arrived. An older node does not know the method. The app then says that the computer needs an update, and sends every message at once as before.
- **Pictures and files go ahead of the prompt.** `POST /agent-attachments` takes the bytes of one and answers with its id, and a start or a message names up to 20 ids in `attachments`. The hub finds the type in the content: PNG, JPEG, GIF and WebP up to 10 MB are pictures, everything else is a file of up to 50 MB. An attachment can belong to several sessions, as when one prompt starts three agents. What belongs to none goes after 24 hours, the rest goes when the output of its last session goes. A prompt that names one that is gone gets a 422 of type `attachment-gone`, and nothing is sent.
- **The node fetches them** with `GET /agent-attachments/{attachmentId}/content` before it starts or tells the agent, checks size and SHA-256, and keeps them in `attachments/<session>/<attachment>` in its settings folder. When that fails, the agent gets nothing: the app keeps its draft, and a message that waits is tried again. Such a prompt goes with `agent.startAttached` and `agent.sendAttached`. An older node does not know these methods, so the app hears that the computer needs an update and no text arrives without its picture. `agent.forget` and each `agent.sync` remove the folders of sessions whose output is gone.
- **What the agent gets** is in `node/agent/content.go`. Claude Code gets pictures as image blocks before the text, up to 7.5 MB each and 20 MB together, and Codex gets them as `localImage`. Every other file, and a picture beyond these limits, is named with its path below the text.
- **What changed is compared, not collected.** When a session starts, the node writes the state of its folder as a Git tree into a private Git folder, `changes/<session>` in its settings folder (`node/git`, `node/agent/tracker.go`). `GET /agent-sessions/{sessionId}/changes` compares the folder with it and lists files with their number of lines, so a file that a command made is there too, and one that Git ignores is not. `GET /agent-sessions/{sessionId}/changes/file` gives the diff of one file. The list has at most 1,000 files and a diff at most 200 KB, `unlisted` and `omitted` count the rest, and `nested` names repositories inside the folder, which are left out. `obstacle` says why there is nothing to compare, for example because the folder has no repository or takes more than 8 seconds at the start. An agent then starts all the same.
- **Each turn is kept apart by its two ends** (`node/agent/turns.go`, `node/git/snapshots.go`). The node writes the state of the folder into the same private Git folder when a turn begins and when it ends, and remembers in `turns.json` the two trees, the times, the numbers of files and lines and the first 160 bytes of the message. `GET /agent-sessions/{sessionId}/turns` lists the last 50. `turn` and `after` in the two requests for changes choose one turn, or everything since a turn ended. A turn that is over compares two trees, so its diff stays the same whatever happens in the folder later. The one that runs is compared with the folder. What was changed between two turns is in neither of them, only in the whole list.
- **A snapshot costs little, and is left out where it does not.** Git looks at the dates of all files and stores only what is different, and two equal states are one tree. In a repository of 100,000 files one takes 0.23 to 0.35 seconds, about 2 KB for 20 small new files, and 9 MB once for its own index. In one of 3,000 files it takes 0.03 to 0.16 seconds. A prompt waits at most one second for it. When one took more than half a second, none follows until 20 times that time has passed, so it never costs more than about 5 % of the time. The turns in between are shown as one, `last` names the last of them. When a prompt did not wait, the turn begins at the end of the one before, so a change is rather shown once too often than not at all. After 64 MiB of new states `git prune` removes what no turn needs, and if that is not enough, the older half of the turns goes.
- **A session can have a Git worktree of its own.** `worktreeFrom` in a target names the branch that it begins from, one of `GET /agent-branches`. The hub starts such a session with `agent.startWorktree`, which an older node refuses, so an agent never works in the folder of the owner instead. The node makes `.worktrees/<title>-<id>` in the outermost folder for agents that holds the repository, with the branch `agent-<title>-<id>`, and remembers it for the session (`node/agent/worktrees.go`). `directory` of the session stays the folder that was picked, and `worktree` says where the agent works. Files that are not committed are not in it. `POST /agent-sessions/{sessionId}/remove-worktree` answers with what would be lost and removes nothing, unless there is nothing to lose or `force` is set. The branch stays when it has commits of its own.
- **A new session can go on from an answer** (`agents/forks.go`, `node/agent/forks.go`). It knows everything up to that answer and nothing after it, keeps the agent, model, effort, policy and folder, and the old session stays as it is. When a turn ends well, the node tells with the idle event where its last answer is: the conversation and the turn of Codex, or the message of Claude Code. The hub stores that with the event, and `forkable` says that it is there. `POST /agent-sessions/{sessionId}/forks` takes the `sequence` of the answer and the first message.
  - **The computer is asked first** (`agent.checkFork`, for the app `GET …/fork-points/{sequence}`). When the program no longer has the conversation, when the worktree was removed or when the program is too old, the answer says so, and no session is made. The start has a method of its own, `agent.startForked`, which an older node refuses, so an agent never begins without the conversation instead.
  - **The newest answer needs no stored place**, because it is the end of the conversation. So it also works for sessions from before this existed. The hub holds the old session until the new one has started, so that no message comes in between.
  - **An earlier answer** works with Codex (`thread/fork` with `lastTurnId`), which `fork_earlier` in `offers` says. Claude Code has only `fork`: `claude --resume … --fork-session` branches at the end. The rest is ready behind `forksEarlier` in `node/agent/claude_fork.go`.
  - **Files are not taken back.** The first message carries a short note for the agent, which the timeline leaves out: the conversation is a copy, and the files are as they are now. When the old session has a worktree of its own, the new one gets one too, from the same commit and with the changed and the new files of now. What Git ignores does not come along.
  - **In its project** the new session is an ordinary conversation, also when the old one is the manager or a worker, and the hub chooses it as the manager only when nothing else is there. `forkedFrom` and `forks` link the two.
- **An approval** is stored, pushed and answered within the time the owner chose, 10 minutes to 24 hours and 8 hours at first. Its end is fixed when the request is stored. The hub tells the node how long to wait with `agent.start`, and the node says with each request how long it will. One of an older version says nothing and waits 10 minutes. The request stays open between node and hub while it waits. After a lost link the node asks again with the same id and gets the same request, so an answer given in between counts. The later call replaces the earlier one, and at most 200 calls of a computer wait at the same time.
- **A question and a plan are approvals of another `kind`.** They wait, run out, are pushed, reminded of and taken back like a request for permission. The request of a question has `questions`, each with its choices, and the answer has one entry of `answers` for each of them: the positions of the choices, own words, or both. A yes means answered, a no leaves it to the agent. The plan is the `summary`. A yes approves it, and a no with a reason sends the reason back, so the agent plans again. `node/agent/questions.go` holds what both agents share. The state event that ends such a request has `asked` with the question, the answer and the outcome, and the app draws it as one row.
- **How each agent asks:** the node is the permission host of Claude Code on standard input and output (`--permission-prompt-tool stdio`, `claude_host.go`), which offers `AskUserQuestion` and `ExitPlanMode`. Every other request comes in two ways, through the hook and through the host, as the next point says. Codex sends `item/tool/requestUserInput`, and in its mode `plan` it ends a turn with an item of type `plan`, after which the node asks for the approval (`codex_questions.go`, `codex_plan.go`).
- **A request for permission of Claude Code rings once, whichever way it comes** (`claude_requests.go`). The hook asks at once and gets the answer. A request that reaches only the host waits 5 seconds for its hook. Then it rings like any other, under the same rules, and the answer goes back on standard input. A hook that comes later joins the request that already rings, and one that comes after the answer decides nothing. The two are matched by `tool_use_id` if the hook names one, otherwise by the tool and its input. An answer that the hook got goes to the host, too, when Claude Code still waits after 5 seconds. For `SandboxNetworkAccess` no hook runs, so it rings at once. What cannot be read, and every request in a session that may only read, is refused with a reason.
- **Older versions go on without it.** The hub says in the start that it understands questions (`asks`). Without that the node starts the agents as before, and they ask in their answer. A plan first goes with a method of its own, `agent.startPlanned`, so an older node refuses it instead of starting without the plan. Which agents can do it is `plans` of a provider, and without it the app offers nothing. An app from before shows a question as a request with the whole text, where a no works and a yes gets a 422 that says why.
- **A yes for the session:** the node marks the request for a shell command as `repeatable`. An answer with `forSession` makes the node say yes by itself to the same command in the same folder until the program ends or the policy becomes stricter (`node/agent/repeats.go`). It tells the hub of each use with a line in the timeline. A node or a hub from before does not know the field, so the app offers nothing.
- **Reminders** are pushed after 10 minutes and after an hour, while the computer still waits for the answer, and never in the last minute. The hub stores how far it is before it pushes, so a restart repeats none. An answer takes the request back from the other devices.
- **When nobody answers, the agent stops its turn.** The hub says `expired`, the node answers Claude Code with a no that has `interrupt` and Codex with `cancel`. The node then reports `idle` with the name of the tool, which becomes `unanswered` of the session. An agent that goes on for 20 seconds all the same is ended, and the next message continues the conversation.
- **An agent can end its turn while a request waits.** The hub remembers that, so the session becomes `idle` and not `working` when the last request is answered, expires or is withdrawn.
- **An agent that stands still is told.** Every 30 seconds the hub looks at the agents that should be working. One that said nothing for 20 minutes gets `quietSince` until its next sign of life, and one push. When its computer was away for 5 minutes, that is one push too. Each comes at most once in a turn, also after a restart of the hub. The hub counts only what it saw itself: after its own start, after its own sleep and after a computer is back the time begins again, so a hub that slept blames nobody.
- **After a reconnect** the node says which runs it still has. The hub ends sessions that were lost with a node process, and names the runs that were stopped in the meantime. An idle session stays idle, because a message can resume it, and the hub does not even look at it.
- **An interrupted turn goes on by itself.** When the node is shut down in the middle of a turn, or was lost in a crash, the session is `failed` with `continues: restart`. After the next sync, and after messages that wait, the hub resumes it with a visible prompt and a line in the timeline. It does so within an hour after the interruption and at most twice an hour, so an agent that ends its own node cannot loop. A crash is dated by the last sign of life or the last look at the link. Nothing goes on that the owner stopped, that ended for another reason, or while `agentsGoOn` is off. The push about it is held back for a minute and says that the session goes on.
- **A prompt can be sent later.** A job of the kind `agent_prompt` has a prompt for a new session, or for one that exists, and either one time (`runAt`) or a cron expression. `jobs` knows when, `agents` knows how, and `core.AgentPrompts` is between them (`jobs/prompts.go`, `agents/scheduled.go`). The jobs loop looks 15 seconds after the last look as long as a run is open, and otherwise when the next prompt is due.
- **A planned prompt goes out once.** The run is stored before anything leaves the hub. Its id is the key of the new session, or the id of the message to a session that exists, so every later step can be repeated: after a restart the hub reads in `agent_continuations` how far the run is. The node remembers the runs that it began and refuses a second start of the same one. After its own restart it knows them by the events that it still holds (`node/agent/begun.go`). A node without `KnowsMessages` could begin one twice, so it gets none, and the run says that the computer needs an update.
- **What a planned prompt waits for** is a part of its run: the computer (`whenAway` is `wait` for up to `waitHours`, or `skip`), the end of the turn of its session, or a folder in which another agent may write. `agents/taken_folders.go` holds that last rule. The same folder, one inside it and one around it count as one, a Git worktree is a folder of its own, and an agent that may only read disturbs nobody. A run that waited for too long is `skipped` with the reason.
- **A plan ends by itself.** One time is `done` after its run. A repeated plan ends at `endsAt`, after `mostRuns`, or when 3 runs in a row failed, and any plan for a session ends when that session is deleted (`jobs/ending.go`). `over` of the job says which one it was, and one push tells the owner. Turning the plan on again starts the counting anew. A plan that is done is deleted after 30 days. The text of a prompt with one time is removed from the job as soon as the session has it.
- **A usage limit of the subscription is a wait, not a failure.** The hub sends `goOn` with a start when `agentsGoOn` is on. Claude Code then gets `CLAUDE_CODE_RETRY_WATCHDOG` and waits itself for a reset within 6 hours. Codex, and Claude Code when the reset is further away, end the turn and rest as `idle`. In both cases the event of the node has `waitsUntil`, and the session has `continues: limit` and `continuesAt`. At the reset, plus up to 2 minutes so that several agents do not start together, the hub sends "The usage limit is reset. Go on." to a session that rests. It does so at most 3 times a day, and up to a day later when the computer was away. One push tells of the wait for each computer, agent and reset. A spend limit or missing credits are not reset by themselves, so they stay a failure.
- **Another agent can go on at a usage limit.** `GET /agent-hand-overs` has one rule for each agent: which other one goes on, with which model and with which policy at most. All are off at first, and `handOver` of `PATCH /agent-sessions/{sessionId}` chooses for one session. Once a minute, and when a session reaches its limit, the hub looks at the sessions whose reset is more than 10 minutes away (`agents/hand_over.go`). The node has to report the other agent as signed in on the same computer and not at its own limit. The new session has the same folder or worktree and the narrower one of both policies. `policiesByReach` in `agents/auto.go` is the only order of the policies.
- **The text of a hand-over is put together, not written.** `agents/hand_over_text.go` takes the first prompt, up to 5 later ones, the last 3 answers, the list of tasks and the names of the changed files. It is made when the session starts and is not stored. The timeline has one line in its place.
- **Two agents never share a task at the same time.** The first program is stopped, and the node has to confirm it, before the second one starts. Sessions of one task have the same `chain_id` (`agents/chains.go`). While one of them works, the others wait, also after their reset, and `handOver.waits` says so. When the second one finishes, is stopped or gets no answer, the first one does not go on by itself. When it fails or reaches its own limit, the first one goes on after its reset and hears that the files are different. A task changes hands at most 3 times in 24 hours. After that only the agent that worked last goes on.
- **The morning has one message.** At `morningAt` (07:30 at first, empty for never) in `timeZone` the hub looks at the sessions that a schedule, a hand-over, a restart or the reset of a usage limit started or continued since 18:00 of the day before (`agents/morning.go`). It counts tasks, so a session and the one that took over from it are one. Nothing is sent when nothing ran, or when a device of the owner showed all of it already. `agent_morning` remembers the last day that was told, so a restart does not tell it twice. A hub that was off tells it up to 3 hours later. The phone app says its time zone when it opens, and any other app only as long as the hub knows none. The message opens "While you were away", which reads `GET /agent-morning`. The page is also under **Settings > Agents**, with the time of the message.
- **A computer that comes back without agents** reports no runs, because agents were switched off, the trust was withdrawn or no program is found. A minute later the hub ends its sessions that should be working as `failed`. The minute is there because a node may link before it has looked for its agents. A node with a running agent never takes the capability back by itself.
- **Old output goes by itself.** Every hour the hub removes the events and requests of sessions that did not change for 90 days, or for the time in `agentHistoryDays`, in steps of 5,000 events. `removedThrough` is the last event that is gone. A message can still continue such a session. The row itself goes after a year. Pinned sessions and sessions that work are left alone, and 0 days means that nothing goes. `DELETE /agent-sessions/{sessionId}` removes one with everything at once, but not while it works. A node that still has events for it hears `not_found` and drops them.
- **A session is in one of three places.** `PATCH /agent-sessions/{sessionId}` moves it. A pinned one is on top of the list and never goes because of its age. An archived one is not in the list, only in `GET /agent-sessions?archived=true` and in the search, and its age counts as before. Pinning takes a session out of the archive and archiving takes the pin away. A session that works, or in which messages wait, cannot be archived, and one in the archive is back in the list as soon as somebody sends it a message, also when the message has to wait for its computer. `kept`, the word before the pin, still means the same as `pinned` for older apps, and the app sends it to a hub that knows only that.
- **The name of a session** is made of the agent and the folder until the owner gives it one, at the start or later with `title` in the same request. Nothing else changes a name, and an empty one brings back the first.
- **What was read on one device is not new on another.** `PUT /agent-sessions/{sessionId}/seen` takes the newest event that was on the screen. The hub keeps the highest one as `seenThrough` of the session, never past the last event, and tells the other devices only when it moved. The app sends it half a second after the end of a session was in view, while the agent works at most every 10 seconds, and when the page is left (`sessions/use-looking.ts`). It also remembers it on the device, as before, so a hub that does not know the request loses nothing. A session that no device opened counts as news when it changed after the app was used for the first time.
- **The message field never leaves the page of a session.** The state, the line of the tasks and the message field keep their height. The details, the list of tasks, the conversation and the queue share what is left, and each scrolls in itself when it gets less than it needs (`components/giving-way.tsx`). A request that waits for an answer gives way last. `pnpm check:scrolling` opens a crowded session at 360 px width, also as low as with an open keyboard.
- **Sessions are found by words.** `GET /agent-search` wants every word of the search in the title, the folder, the branch or the computer of a session, or together with these in one prompt or one message of it. Output of tools is not searched. A hit in a text comes with the piece around it and the sequence of its last event, or 0 for the first prompt. Postgres reads the sessions from the last changed one on until a page is full, without an index for it. With 300 sessions of 2,000 events, which are 280 MB, a page of a common word takes under 20 ms and a word that is nowhere 190 to 260 ms, or up to 1.7 seconds when nothing is in memory yet.
- **Ending an agent** ends its whole process tree: the process group, its descendants, and on macOS and Linux also processes that left both but still carry the session's marker in their environment. They get 5 seconds before they are killed. A node that starts again first stops what a crashed one left behind. Windows uses a job object.
- **macOS hides the environment** of its own programs, such as `/bin/sh`, unless System Integrity Protection is off. The node therefore also writes down the processes of an agent while they start, told by the kernel about every fork. A background process is missed only if its shell ends within a few milliseconds. On Linux a process is missed if it empties its environment and leaves both the group and its parent.
- **A computer that cannot start** its session does not fail the request. That session comes back as `failed` with the reason, next to the ones that started.

The app uploads a picture as soon as it is attached (`features/agents/attachments`), so the prompt itself is short. Before that the device makes it smaller: at most 2,000 pixels on the longer side, photos and HEIC as JPEG. A phone uses `expo-image-manipulator`, a browser its canvas. A message cannot be sent while one of its attachments is still on its way or has failed. The draft remembers what is attached. After the page was closed, a phone goes on from its copy, and a browser asks for a file again that had not arrived. When the hub no longer has an attachment of an old draft, the app uploads its copy again before the next try.

The app opens a session at its end: it reads `lastSequence` and asks for the 50 events before it, then only for what comes after the last event it has. Every event, a new socket and the return from the background lead to the same request, so nothing is missing and nothing comes twice. What is older loads when the owner scrolls up. While the socket is away the app asks every few seconds.

While an agent works and its page is in front, the app also has the live socket open. A message that is being written is the last row of the page. When its stored event arrives, the event takes that row, with the same key and in the same drawing, whether `done` came before or after it. If the connection was lost, the event is found by its text. Text that arrives in bursts is shown over about a quarter of a second, word by word. What the agent thinks is one line that can be opened, and the last six lines of a command show below it.

Steps that follow each other are one row (`sessions/timeline-rows.ts`). A row has the number of its first event as its key, or the number where its page starts. A page that loads on the way up therefore never becomes a part of the rows below it, and the reader stays in place. Each page and the line "Since you looked" begin a new row for the same reason. A long answer is several rows, so a phone draws only what is near.

A helper is one row of its own (`features/agents/helpers`), with its newest step, the number of its steps and its time. The app asks for helpers that changed after the last `revision` it has, so a session with hundreds of helpers costs one small answer for each change. A press opens the page of the helper, which uses the same list, the same rows and the same way to load as the session. A prompt in it is drawn as a task from the agent, never as a message of the owner. The line at the end of the session says how many helpers work, also between two turns.

What moves on the page of an agent is told by its data and stops by itself:

- **One sign for a state.** `StateRing` in `packages/ui` turns while something works, closes when it ends and gets a check, a cross or a square in the same drawing. Rings that turn at the same time turn in step. After a second and a half it is a plain picture.
- **Words and numbers roll in their line** (`RollingText`). The new text is in the line at once, for a screen reader and for the layout. Only pictures of the old and the new words move above it.
- **The line at the end** (`live/use-work.ts`) says what the agent does, from the state of the session, the live text and the newest step that runs. At the end of a turn it says how long the turn took, from the events of the turn. A session that ended before it was opened has no line.
- **A row at the end opens its height only while you look** (`sessions/arrivals.ts`). Rows of a page that loads, and more than three rows at once, are drawn at once.
- **An answered request** (`approvals/waiting-card.tsx`) can no longer be pressed from the moment the answer is known. It says what was decided and folds away. The next request is there at once.
- **Nothing turns that nobody sees**: not in another tab or app, not outside of the screen, and not after the turn. With reduced motion only fades are left.

While an agent works and there is something to send, buttons above the message field choose between "Now", "After this turn" and "Later…" (`features/agents/queue`, `features/later`). The device remembers the choice, and an agent that rests always gets a message at once. The queue is in a box above, in its order, with the reason when it does not go on. More than one message, or more than one planned prompt, is one line that opens (`folded-list.tsx`). A queue that is held is open by itself, because it waits for a press. A press on a message opens it to change its text and pictures. When it went out in the meantime, the changed text goes into the message field. A message that was removed can stay there as a draft too.

Below the message field is a line with the model, the effort and the policy, and a ring for the room (`features/agents/steering`). After `/` and `@` a list opens above the field (`features/agents/suggestions`). It lies over the conversation, so nothing moves, and it takes only the space that the keyboard leaves. In a browser the field is a combobox while the list is open: the arrows, Enter, Tab and Escape belong to the list, and the shortcut to send still sends.

The tasks of an agent are one line below the title: how many are done and what is in work (`features/agents/tasks`). It opens to the list and leaves with it. The card in the list of agents has the number too.

The first prompt of a new session has the same list. There is no session yet, so `GET /agent-commands` and `GET /agent-files` take the computer, the agent and the folder that is chosen first in the form. The field is at the top of the page, so the list opens below it, scrolls with it and lies over the rest of the form.

On Android the message field has a microphone (`features/agents/voice`). `dictation.ts` records to a file and hands it to the recognizer of the phone after "Stop". The page shows at once that it becomes text, while the microphone stays on for another half second for the last word. The text goes into the draft at the cursor and is never sent by itself. A recording can have several parts, one for each "Go on". Its state is stored before the microphone starts, with the reason "the app was closed", so after a crash the page shows what is still there without any repair. What the phone does is behind `on-device/engine.ts`, which is empty on the web, on computers and on the iPhone, so there is no button.

While somebody speaks, `live-text.ts` listens beside the recording and shows the words (`live-words.tsx`). It is a second session of the same recognizer with its own capture of the microphone, and the recording does not know about it. Words that may still change are lighter than settled ones. The words are only in memory, so after a restart "…" stands for the earlier parts. `on-device/session.ts` keeps the sessions of the recognizer apart: each one starts when the one before it has ended. `turns.ts` lets files go first, so words of a new recording wait while the file of another message is read. After "Stop" the live session ends before the file is read.

The page "Changes" of a session (`features/agents/changes`) lists the changed files and loads a diff when its row is opened. It asks again when the state of the session changes and every 15 seconds while the agent works. A tap on a line opens a comment. Comments stay on the device, for each session, and go to the agent with the next message as text: file, line, the text of the line and the comment. The hub knows nothing about them, so an old hub and an old node take them too.

Above the list the owner chooses between everything, what is new since they last looked, and each turn. The device remembers for each session the last turn that was over when the page was open. "Since you last looked" is what changed after that turn. It counts anew when the owner comes back to the page, also from another app, and only if a turn ended in the meantime. A comment on a turn says which one, and is marked only there, because the same line has another number in another state of the file.

The text of an answer goes through `AnswerText` in `features/agents/text`. With `live` it takes text that grows. It draws only the last block again, and waits with what it cannot know yet: a line that is only a mark, the head of a table until the line below it, a row of a table and a link until they are complete.

A page that stays open must not fill the memory of the device that would stop the agent. While the page follows the end it keeps 200 to 600 events and drops the oldest, which load again on the way up. While the owner reads further up, nothing is dropped, and from 600 events on the new ones wait. A page that is more than 600 events behind opens at the end again, and one that was left keeps only its last 50 events.

The page asks for `steps=short`, so the input and the output of a tool end after 200 characters. When a step is opened, the app reads that one event whole.

The list of agents asks for `order=updated`, so an old session that just finished is on the first page.

In that order the hub puts the pinned sessions first, so they are on the first page, too, however old they are. The app shows them in a group of their own below the requests that wait for an answer.

The field above the list asks the hub (`features/agents/search`) once typing pauses. A hit in a text opens the session with `at`, the sequence of the event: the timeline then starts at that event, reads 500 from there and goes on in both directions. It has its own entry in the memory of the app, so the end of the session stays as it was. A hub without the search answers 404, and the page says that it needs an update.

### What agents take

`GET /agent-load` asks the connected computers over `agent.load` what their agents take now, and names the project of each session. Nothing is stored, and no event tells of it: the app asks every 3 seconds while its page is open, and less often elsewhere. The code is in `node/processes`, `node/agent/load.go` and `load`.

**What belongs to an agent.** The node starts each agent with its session in the environment (`AGENT_SESSION_ID`). A process counts when it carries that mark, when its parent counts, or when it is in a process group that counted before. So a build that left its group, or whose parent ended, still counts. On Windows a job holds all of them. What an agent asks another service to do, a container of Docker for example, belongs to that service and counts as everything else.

| | Linux | macOS | Windows |
| --- | --- | --- | --- |
| Time of the processor | `/proc/<pid>/stat`, with the time of ended children | `proc_pid_rusage`, with the time of ended children | the counters of the job, which include ended processes |
| Memory | resident without shared | the footprint, as Activity Monitor shows it | the private working set, as Task Manager shows it |

- **A short process counts, too.** A compiler starts thousands that live for less than a look. The system adds the time of an ended child to its parent, and `bill.go` takes that time only once.
- **A share is a mean** between two looks, in percent of the whole computer: 100 is every processor at work. Two looks are at least 0.9 seconds apart, and a question in between gets the same answer. The first question takes half a second. While agents run, the node looks every 10 seconds, so that a short process of a parent that ends is not lost.
- **Everything else** is what the whole computer does, without the agents.
- **What it costs:** a look at 55 processes takes 0.6 ms on Linux, so 10 seconds of measuring cost less than 0.01% of one processor. On a computer without agents nothing is measured.
- **Older versions:** an older node is named as too old, and with an older hub the app says that the hub needs an update.

### The limit for agents

Each computer has one limit for all its agents together, from 0 to 100 percent of its processors. `PUT /agent-load-limits/{nodeId}` stores the choice and tells the computer at once over `agent.limit`. A computer that is away learns it when it links (`agent.limitWanted`) and keeps the last one in `limit.json`, so it holds after a restart also without the hub. `GET /agent-load` tells in `limit` what holds there now. The code is in `load/limits.go`, `node/agent/limit.go` and `node/throttle`.

- **Without a choice the computer chooses:** 70 percent while somebody used the keyboard or the mouse in the last 5 minutes, no limit otherwise. A computer without a screen has no limit. The app says which of the two holds, and *Automatic* goes back to it.
- **At 100** nothing is limited, and agents still have a lower priority than what the owner does.
- **At 0** agents are paused. Nothing is ended: their processes stand still and go on where they were.

| | Linux with systemd | macOS, Linux without it | Windows |
| --- | --- | --- | --- |
| How | one scope for each session in `tsynapse-agents.slice` of the user, `cpu.max` | stops and continues all processes in turns of 100 ms | nested jobs with a hard cap |
| Exact | yes | about, the app says so | yes |
| Priority | `CPUWeight` 10 of 100 | nice 10 | below normal |
| Pause | `cgroup.freeze` | `SIGSTOP`, looked at again every second | suspends each process |

- **Projects share it.** A project is a repository, also from its worktrees, and a folder without one counts for itself. What two projects need is divided evenly while both work, and one gets all of it while the other rests. The kernel divides by weight only when every processor is busy, so `caps.go` gives each project its own cap twice a second. In turns `ledger.go` keeps the account.
- **A build that left its agent** stays under the limit: it is found as for the measuring and brought into the scope of its session. Only what another limit of tsynapse holds stays there, for example when an agent runs `tsyn try-limit` or the tests of the limit. On Linux that work follows the limit it was given, not the one of the agents, and it goes on during a pause.
- **During a pause** the clocks that end a quiet agent stand still, the computer may fall asleep, and the hub does not report a quiet agent. A message waits. A connection of an agent can run out meanwhile. When its turn fails within 3 minutes after the pause, the hub lets it go on as after a restart, at most twice in an hour.
- **`tsyn try-limit`** starts a load for two projects, applies 100, 75, 50, 25, 0 and 50 percent, and prints what was reached and how late a small task beside it was. `tsyn try-limit --limits 50 -- pnpm test` holds a real command at 50. `--turns` uses the way of macOS on Linux. It uses its own slice, so the agents of the computer do not notice.
- `TSYN_NODE_LIMIT_AGENTS=false` in `node.env` turns the limit, the lower priority and the queue off.

### The queue for heavy work

Two full test suites at once make a computer hard to use, and neither is done sooner. An agent runs a heavy command as `tsyn heavy -- <command>`, which waits until no other one runs on this computer, then runs it and gives back its output and its exit code. Whoever starts it says that it is heavy, and nothing is guessed from its name or from what it takes. The node tells each agent about it in the instructions of the session, with the path of the program (`node/agent/heavy.go`). The owner can use it in a terminal, too.

- **The queue is a folder** (`heavy` in the folder of the node, `node/heavy`). Each command holds the lock of its own file, so its place is free when its program ends, also after a crash. It works without the node and the hub.
- **Heavy inside of heavy** does not wait: a command knows from `TSYN_HEAVY_TURN` that it runs in a turn already.
- **A command that never ends** does not hold the others forever. After 30 minutes the next one starts beside it.
- **When the queue cannot be used**, the command says so and runs.
- `GET /agent-load` tells the queue in `heavy`, and the app shows it below the computer. The first 120 characters of a command are shown and never logged.
- With the policy that asks, `tsyn heavy -- pnpm test` is another command than `pnpm test`, so it is asked for once more. That is wanted: a rule that allowed everything behind `tsyn heavy` would allow every command.

### Helpers of an agent

The node tells the steps of a helper apart (`node/agent/claude_helpers.go`, `codex_helpers.go`), and the hub keeps them in `agent_helpers` and `agent_helper_events` (`agents/helpers.go`, `helper_events.go`).

- **On the link** an event of a helper has `helperId`, the name that the agent uses for it. The call that starts one has `helper` with its description, its kind and its task. An event of the kind `helper` has a text of the helper, or its state: `working`, `finished`, `failed` or `stopped`.
- **Claude Code** marks the messages of a helper with `parent_tool_use_id`, and tells of helpers in the background with `task_started` and `task_notification`. The node sets `CLAUDE_CODE_FORWARD_SUBAGENT_TEXT`, because otherwise only the tools of a helper arrive and not what it says. A version that does not know the variable ignores it, and then the answer comes from the result of the call.
- **Codex** gives each helper a thread. `collabAgentToolCall` and `subAgentActivity` say which thread belongs to which helper. Messages of a thread that nobody started are left out.
- **A helper ends in every case.** It ends with its result or its notice. One that is not in the background ends at the latest with the turn. What is left when the program ends, the node restarts, the session is handed over or the agent starts again is `stopped`, with the reason. A late message never brings a helper back. Only another task from the agent does, and it is a `prompt` in the timeline of the helper.
- **What is kept is limited**, because helpers can do many times more than the agent itself. A text, a task or an answer has up to 16 KiB, the arguments and the output of a step 2 KiB, and the diffs of a step 8 KiB. A helper keeps its newest 1,000 events. Above 1 MiB of a helper, an output keeps 200 bytes. Above 4 MiB for a session, the helpers that ended first keep only their last event, which is the answer. `removedThrough` says what is missing. A session has at most 1,000 helpers, and what a further one does is left out. Helpers go with the old output of the session.
- **Helpers never hold the agent up.** When the file of the node is half full, because the hub is away, steps and texts of helpers are left out. Their starts, ends and answers are always kept.
- **Older versions:** a hub from before ignores the new fields, shows the steps between those of the agent as it always did, and drops the texts. A node from before sends no helpers, so its sessions look as before, and so do stored sessions. An app from before shows a helper as a step that the agent took.

A node runs at most 20 agents. An agent that has been idle for 30 minutes is closed until the next message, and its program gets 5 seconds to end by itself. While something still runs in the background, such as a long import or a server for a look from the phone, the program is kept for up to 24 hours. Claude Code reports these tasks itself, and for Codex they are the commands that started and did not end. `background` of the session counts them. When they end with the program, the timeline says so and one push tells of it. The versions of the installed agents are read again after a minute, not for every request.

A push message is sent when a request waits, when a turn ends, and when a session stops or fails, also when it never started. Events that arrive together cause one message. A computer can cause 30 messages at once and one more every 2 seconds, counted separately for requests and for the rest. What is left out is still in the app.

### Projects

A project is what the owner works on, wherever that happens. The list of agents has one card for each project, and one conversation behind it: the manager. The code is in `agents/project*.go` and `node/agent/places.go`.

**How a project is recognised.** The node says what a folder belongs to (`agent.places`), and the hub gives each answer up to two keys:

| Folder | Keys | The same on two computers |
| --- | --- | --- |
| In a Git repository with a remote | the address of the remote, and the folder | yes, by the address |
| In a Git repository without one | the main folder of the repository | no |
| Without Git | the folder itself | no |
| Without Git, with repositories below it | none, each session stays on its own | no |

- **The address** is the one of `origin`, or of the first remote. The node leaves out the login, the port, `.git` and the way (`ssh`, `https`), so `git@example.com:me/shop.git` and `https://token@example.com/me/shop` are both `example.com/me/shop`. A token in an address never leaves the computer. A remote that is a folder is no address.
- **A worktree belongs to its repository,** because the main folder comes from the common Git folder. For a worktree that was deleted, the node looks from the nearest folder that is still there, and only a repository around it counts.
- **The first key that is known decides,** and then the folder has all of its keys. So a repository that gets a remote stays the same project, and two projects that turn out to be one repository are joined by themselves.
- **A folder that holds many repositories is no project.** A session there has its own card, as before, until the owner moves it.
- **The owner wins.** A name, a move, a merge and the choice of a manager are kept, and no later answer of a computer changes them. An empty `projectId` gives a moved session back to its folder.

**What makes a session a manager or a worker.** `role` of a session says it, and only the hub decides it, never a text of an agent:

- **`manager`** is one session of the project. The owner chooses it, or the hub does: a session that the owner started goes before one of a schedule, then one that did not go on from an answer of another, one that did not end, a pinned one, one in the main folder instead of a worktree, and the one that changed last. The choice stays. It moves only when that session is archived, deleted or moved away, when it ended and the owner starts another one in the project, or at a hand-over, when the next agent takes the place of the first.
- **`worker`** is a session that the manager started, or that the owner gave to it. It is not in the list, but on the page of the project. It stays a worker for as long as it exists, unless the owner changes it.
- **No role** has every other conversation that the owner started in the project. It is on the page of the project, too.

**The API.** `GET /agent-projects` lists the projects, pinned ones first and then by the newest change, and `hidden=true` the hidden ones. A project has its manager, what that said last, how many requests wait, how many workers and other conversations it has and how many of them work, and for each computer its folders and how many agents work there. `GET /agent-sessions?projectId=` has all sessions of one.

| Request | What it changes |
| --- | --- |
| `PATCH /agent-projects/{projectId}` | the name, hidden or not, pinned or not (that is its manager), and `managerId` |
| `POST /agent-projects/{projectId}/merge` | puts the project into another one, which keeps its name and its manager |
| `PATCH /agent-sessions/{sessionId}` | `projectId` moves the session, `role` makes it the manager, a worker or neither |
| `POST /agent-sessions` with `asManager` | the new session leads the project, also when its manager still works |

All changes of the arrangement run one after another in one transaction, so a project never has two managers. Afterwards the hub publishes `agent.project.updated` for each project that changed.

**Sessions from before** get their place when the hub starts, first by their path. When a computer connects, the hub asks it for the folders that it has not told yet, and corrects the place. Nobody has to do anything.

**Older versions go on without it.**

- **An older node** does not know `agent.places`. The hub then reads its list of repositories (`agent.folders`) and takes the repository around a folder, without an address. The project of such a computer is therefore on its own until the node is updated, and is joined then.
- **An older app** knows no roles and shows all sessions in one list, as before.
- **An older hub** answers 404, and the app shows a card for each session as before.

**In the app** the code is in `features/agents/projects`. A tap on the card opens the manager, and a tap on the line with the computers opens the page of the project with its workers. A request of a worker is on the list, on that page and in the conversation of the manager. A worker that rests is no news, because its manager looks at it. `ProjectUsage` in the card and on the page shows what the sessions of the project take together. Shares of different computers are never added up: the card names the computers that are used most, and the page has a line for each. Without a running agent, or with an older hub, there is no line.

### The tools of a manager

The node offers the tools to the agent as an MCP server (`node/agent/crew`, with the official Go library), because Claude Code and Codex both speak MCP. It is a page on loopback with a token for each run, like the desk for permissions. The node checks nothing but the token and passes every call to the hub (`agent.crew`). The hub knows from the link which computer asks and from the node which session, and decides alone (`agents/crew*.go`).

| Who | Tools |
| --- | --- |
| Manager | `list_computers`, `list_workers`, `start_worker`, `message_worker`, `read_worker`, `wait_for_workers`, `stop_worker` |
| Worker of a project with a manager | `message_manager` |
| Everyone else, every session that may only read, and one in a folder that holds many repositories | none |

The hub tells the node the role at the start, and again when the owner changes it (`agent.crewRole`), so a session that becomes the manager gets its tools while it runs.

- **Only its own project.** A tool names a computer or a worker, never a folder or a project. The hub takes the folder from what the computer told about this project. When a computer has no session of the project yet, the hub looks for the same repository in the list of folders there. A worker of another project does not exist for the manager.
- **Only where the owner allowed agents.** A computer without that trust is not in the list. One without the repository, or without a program that can work, is in it with the reason.
- **Permissions never grow.** A worker gets the narrowest of the policy of the manager, the one that was asked for, and the one that the owner chose in the settings for that agent and computer, if there is one. The hub looks again before each message, so a manager cannot use a worker that may do more than it. A manager whose plan is not approved starts nobody. A worker asks the owner for its permissions like any other session. No tool answers a request.
- **A worker writes in a worktree of its own,** so two of them never share a folder. Without Git only one of them at a time may change files in the folder. A new branch is only on the computer of the worker until somebody pushes it.
- **A text of an agent is marked by the hub** (`crew_text.go`). It begins with a fixed sentence that says who wrote it, and has `> ` before each line, so no text can end the quote and go on as the owner. The events keep it that way, so an older app shows the marks, too. The app draws it under the name of its sender, and the search does not call it a message of the owner.
- **Messages between agents are passed on at once.** They never wait in the queue of the owner. When the computer is away, or the worker waits for an answer of the owner, the tool says so. A worker that rests goes on with the message, except when the owner stopped it: then only the owner lets it go on.
- **The manager hears of its workers.** When a worker ends its turn, stops, fails, waits in vain for the owner or writes to its manager, the hub keeps a line in `agent_crew_notes`. The news start a turn when the manager rests, and wait when it works, is away, or a message of the owner is on its way. Several are one message, and what `wait_for_workers` already returned is left out. A manager that the owner stopped is not woken.
- **Limits stop loops.** A project has at most 12 workers at work at the same time, and starts at most 30 in an hour. Its agents send each other at most 60 messages in an hour. A message of the owner to the manager starts the counts of the hour anew. At the limit the tool says so, and one push tells the owner about the messages.
- **Push messages.** A request of a worker always reaches the owner. The end of a worker does not when its manager hears it, and neither does a turn of the manager that only took such news while other workers go on. When the manager does not run, is away or waits at its usage limit, a worker is told like any other session.
- **Older versions:** an older node gets no tools, so a manager there has none until its computer is updated. A worker can run there, because a start and a message are the same as before. An older hub tells no role, and the node offers nothing.

### A phone for tests by agents

The owner can mark a phone as **for tests by agents**. No phone is marked at first. While at least one is, every session that may do more than read gets tools for it, over the same MCP server and the same call (`agent.crew`) as the tools of a manager. `testphones` has the rules, `agents` knows the session, and `adb` drives the phone through a node, as for the owner.

| Tool | What it does |
| --- | --- |
| `list_phones` | the phones for tests, and which session holds which |
| `take_phone`, `give_back_phone` | begin and end the use of a phone. `take_phone` can wait up to 4 minutes for one that is taken |
| `look_at_phone` | a picture of the screen and the elements on it |
| `open_app`, `tap`, `type_text`, `swipe`, `press_key` | one step each. The answer is the screen after it |
| `read_app_log` | the last lines in the log of one app |

- **One session holds a phone, and a session holds one phone.** The database keeps this (`test_phone_uses`), so it holds after a restart of the hub and when two sessions ask at the same moment. Actions name no phone, because there is only the one that the session holds.
- **A use has an end:** the session gives the phone back, the session ends, nobody used the phone for 10 minutes, or the owner takes it back. A session that asks for a taken phone hears who has it and since when.
- **The owner takes it back at once.** The call that runs is stopped. That session gets no phone until the owner writes to it, and the phone rests for 10 minutes, so that the next session does not take it out of the hand of the owner. The owner can let agents use it earlier.
- **A picture and names.** Each answer has a JPEG with 1,200 pixels on its longer side and the elements as lines, such as `e7 [button] "Save" #save at 270,1104`. A model taps `e7`, and the hub knows where that was in the last answer. This costs few tokens and hits better than coordinates read from a picture. Where an app names nothing, coordinates in the picture work too.
- **How the screen is read.** `uiautomator dump` fails while something on the screen moves. The node carries the snapshot helper of [agent-device](https://github.com/callstack/agent-device), an app of 57 kB that reads the tree of the accessibility service, and installs it on the phone the first time (`node/adb/look`). Without it a picture still comes, and no elements.
- **Limits:** only letters, digits and signs of ASCII can be typed, because `input text` knows no others. There is no tool to unlock a phone with a PIN. A phone for tests should have none.
- **Older versions:** an older node offers its agents no such tools. One that drives the phone and is older says that it needs an update.

## Apps

`apps/mobile` is an Expo app. Its web export is also the desktop interface: `apps/desktop` is a Tauri shell that shows it, adds what a browser cannot do, and runs `tsyn node` and `tsyn news` beside it. The hub can serve the same export through `TSYN_WEB_DIR`.

The desktop app holds the hub address, the switches for this computer and both programs in Rust. The page gets that state over one channel and changes it with a fixed list of commands. `src/desktop/shell.web.ts` in `apps/mobile` finds those commands only inside the desktop app; in a browser and on a phone everything built on it is absent, so no control is left that does nothing.

`TSYN_NODE_STOP_WITH_INPUT` ties `tsyn node` and `tsyn news` to the program that started them: they end when their standard input closes. The desktop app sets it, so nothing is left behind when the app is killed.

Its notifications come from `tsyn news`, not from the page, because the system stops a hidden page. The program follows the hub's events, but the events only say when to look. It then reads the newest entries of each list and prints what was not there before, as one line of JSON for each message. Every message has a name, such as `note:<id>`, and a line with names under `withdraw` takes messages away. It also looks after every `ready`, so nothing is missed while the socket was closed. After each look it writes the id of the newest entry of each list to `tsynapse/news-<hash of the hub address>.json` in the folder for settings of the user, and the next start goes on from there. The file has no text. The app shows a message unless its window is in front with the page of that message. It writes no text of a message to its log.

A page that nobody looked at for 10 minutes is closed and its memory given back. The app first sends it a `beforeunload` event, and a page that would lose something prevents that event, also while a terminal is open in it. `apps/desktop/src-tauri/src/page.rs` decides when, and `stage.rs` does it.

**A button shows its shape.** A button that shows only words, with or without a small icon, and does one thing has a fill, or the look `outline` of `Button` in `packages/ui`: no fill, and an edge in `$borderButton` that is quiet but visible on the page and on cards. The left end of the outline is in line with what is around it. The look `ghost` is only for rows that open or fold something, titles in a header, and buttons that are only an icon.

**What waits for the hub.** A change that can be repeated without harm is a mutation from `waitForHub` in `apps/mobile/src/changes`: a switch, or the deletion of a note, a notification or a rule. It shows at once, is saved in the storage of the app with the address of its hub, and goes out in order when the hub answers again, also after a restart of the app. A refusal undoes it and says why. Notes that wait have their own list, because they are text that can be edited. Whatever acts on a device at once is never kept.

**Whether Tailscale is on.** `src/hub/tailnet.ts` keeps one answer for the whole app, so that "Tailscale is off" and "the hub does not answer" are two different messages. On Android `tsynapse-native` decides, because it also knows a rooted phone whose Tailscale runs without a VPN. On an iPhone `expo-tailscale-check` decides. It says `NONE` without any network, too, so the app asks for the network before it says that Tailscale is off, and it says nothing before the first answer of the system. Whether all traffic goes through an exit node comes from that package on both systems. The page of the connection, **Settings > Hub** and the Tailscale section of the services on Android say so. A rooted phone without a VPN never shows an exit node. A web page and the desktop app know none of this, and their export is built without the package.

A terminal is drawn by xterm.js in an Expo DOM component: part of the page on the web, a web view with bundled files on a phone. The socket stays on the React Native side and exchanges bytes with the page, which has no address and loads nothing from the network. The app names a window of 256 KiB, confirms what was shown, and starts again from the replay of the hub after each lost connection. What is typed while the connection is lost is not sent later. Only a terminal that the person chooses is taken from another device, never one that the app connects to again by itself.

On Android, `apps/mobile/modules/tsynapse-native` works while the app is closed: it reports the battery, mirrors notifications, moves files and fetches those for the phone, looks for a lost hub and registers the FCM token. It uses the same REST API and has no socket.

On a rooted phone the same module works with root after one yes. `root/` has the shell, the list of its commands and the setup that repairs itself. `upkeep/` looks every 15 minutes whether something is missing: a permission, the notification listener or the port of ADB. Each has a way without root, and the rest of the app does not know which one was taken.

| | With root | Without |
| --- | --- | --- |
| Permissions | Set at the yes, and again after an update that lost them | The owner allows each one in Android |
| Update of the app | `pm install` in the root shell, no dialog | A session of Android, which may ask |
| A listener that Android does not bind any more | Its access is taken and given again | The app asks Android to bind it |
| ADB for the tailnet | Opened, limited and kept open | Not offered |
| Network cards of computers nearby | Read from the table of neighbours | Not looked for |

See [security.md](security.md#root-on-android) for the limits.

## Whether a device still sends

Each batch also says how the device is: `state` (`ok`, `no-access` or `reader-failed`), how many of its queue will never come (`leftOut`), and since when the oldest one waits. A device whose state or count changed sends an empty batch, and at least one every 12 hours. An older hub ignores these fields.

- **`GET /notification-senders`** lists the devices that ever sent one, with their state. The hub counts what was left out over all queues of a device, and starts again at zero when 14 days pass without another one. An app that gets a 404 shows nothing.
- **One push** goes out when a device has not been able to read its notifications for 15 minutes, and then none until it works again. The settings for alerts apply. A device that never sent one is not missed, and neither is a computer where the owner switched the capability off.
- **A device that says nothing at all** gets no push, because the hub cannot tell a phone without the app from one that sleeps. After 26 hours online without a word, the apps say since when nothing was heard.
- **On the phone itself** a card on Devices and Notifications names the most important thing that is missing, with the button that repairs it. The cross hides that one until it was solved and comes back.

## Home screen widgets

The Android app has two: the other devices with their state and battery, and the requests of agents that wait for an answer. They are native, in `widgets/` of `modules/tsynapse-native`, because they have to change while no JavaScript runs.

- **They read the hub** when a push arrives, with the battery report every 15 minutes, when the app goes to the background, after a tap on their button, and when a request expires. A list is read only if its widget is on the home screen.
- **The time in the header is the time of the data.** When the hub cannot be reached, the last list stays and a line says so.
- **Only what they show is stored:** no command of an agent and no reason. The tool and the time that is left are shown, so nobody reads a command over a shoulder.
- **A tap opens the device or the request** the same way as a tap on a push, with the same checks of the ids.
- **The layout follows the exact size.** Rows that do not fit become "4 more", and the smallest size keeps the header.

## Bubbles of agent sessions

On Android 11 and newer a session can float over other apps, with **Open as bubble** in its menu. Android draws the bubble and its window. The app needs no permission to draw over others and no service of its own. The code is in `bubble/` of `modules/tsynapse-native`.

- **Nothing becomes a bubble by itself.** At most 4 sessions are bubbles, and a fifth takes the place of the one that was not used for the longest time. A bubble that the owner drags away is closed: its shortcut goes, and later messages are ordinary notifications again.
- **When Android does not allow bubbles,** the app says so and opens the right page of its settings. Android allows an app none at first. When the owner comes back with the permission, the bubble opens. With root the app sets it at the press.
- **A closed bubble is a notification** with an icon and a dot. There is no socket, no timer and no JavaScript. It changes when a push message about the session arrives, which then replaces the ordinary notification and keeps its channel. When the message was read or answered elsewhere, the dot goes. A request that expires leaves with one job of WorkManager.
- **When the owner allows only chosen conversations,** Android ties the permission to the channel `agents`. A request then also comes as an ordinary notification on `approvals`, so it rings as the owner set it.
- **An open bubble is a small native window** (`BubbleActivity`) made of the views of Android, without React Native. It shows the last 12 messages, the requests that wait and a field for an answer. What the agent did in between is only in the app.
- **It reads the hub while it is on the screen:** the session every 3 seconds while the agent works and every 15 seconds otherwise, events only when there are new ones, and requests only while the session waits. A push message makes it read at once. When it closes, every read is cancelled.
- **An answer goes out once.** The text gets an `Idempotency-Key`, and both are stored before the first attempt. The key stays until the text changes, so "Send" after a lost connection cannot say it twice. The sending does not end with the bubble. What is typed is stored on the phone for up to 30 days.
- **Without a bubble** the notification about the end of a session has a field for an answer, from Android 12 on. It works in the same way.
- **When a session is deleted or archived,** its bubble and its shortcut go: at once on the phone that did it, and on another one with the message that takes the notification back, when the bubble is opened, or when the app comes to the front, at most every 10 minutes.

## Push

A feature calls `core.Push.Send` and goes on. The message waits in memory, and `push` sends it to every device with an FCM token, to every iPhone that is connected through Bark, and to one ntfy topic.

- **The Android app gets data and draws the message itself.** The data has the title, the body, `category`, `key`, `channel` and the ids of what changed, such as `fileId` or `deviceId`. The app opens the screen for that category. Google keeps up to 100 of these for a phone that is offline.
- **The app sends its token again once a day,** so a hub that went back to older data finds the phone without anybody opening the app.
- **A message can only wake the app.** With `nudge` in the data it has no text, and nothing is shown. The app looks for the files that wait for it. Several of them are one, and it has a high priority, because Android otherwise keeps it until the phone is used.
- **An app says what it can show** when it registers its token: `accepts` is `data` or `notification`. Without it the hub sends a notification that the system draws, as it does for iOS. Google keeps only the newest of those for a phone that is offline.
- **Room at Google:** when more than 100 messages wait for a phone, Google throws all of them away. So the hub leaves at most 50 mirrored notifications there for each phone, 70 with the quiet ones. Any further one is sent with a life of 0 seconds: it arrives now or never. If messages were thrown away after all, the app says so once.
- **On the phone** at most 40 messages are shown, because Android refuses new ones above 50. The oldest mirrored ones make room. A mirrored one that was on its way for more than 10 minutes makes no sound, and what has an end, such as a request of an agent, disappears then.
- **What is on the screen makes no message.** The app tells the native part which page is in front and unlocked. A note that arrives while the notes are open counts as read, so it leaves the other devices, too. A request of an agent is left out only where it can be answered. The desktop app does the same with the address of its window.
- **Phones stay quiet while somebody works at a computer.** `tsyn news` looks every 30 seconds when the keyboard or mouse was last used, and while that is less than 2 minutes ago it says so every minute with `PUT /devices/{deviceId}/activity`. The hub remembers it for two and a half minutes, in memory only. During that time everything that the computer shows, too, reaches the phones without a sound: mirrored notifications, notes, files and agents that finished. The feature marks such a message with `OnComputers`. A request of an agent, a job, a device alert, a broadcast and a problem always ring, and so does what comes from that computer itself. The setting `quietWhileInUse` switches it off.
- **Android channels:** the app chooses one by the category of the message: `approvals`, `agents`, `notes`, `files`, `jobs`, `devices`, `mirrored`, `problems`, and `default` for a category that it does not know. What the hub sends as `quiet`, and a mirrored message that is late, goes to `quiet` without a sound. The app creates them, so the owner can silence one kind or let one through Do Not Disturb. Android uses the default channel from the app's manifest when a channel is missing.
- **Each target has its own line.** A slow device or server does not hold up another. A line has two parts: a message that gives way, such as a mirrored notification, goes after all others. At most 128 of them wait, and a newer one pushes the oldest out. 256 other messages always have room beside them.
- **A message has a key** that names its subject, such as `catch-up:<device id>`. A newer message with the same key replaces the one that waits in the hub, the one that waits at Google and the one on the screen. Without a key it replaces nothing.

  | Subject                                | Key                     | Useful for |
  | -------------------------------------- | ----------------------- | ---------- |
  | a request of an agent                  | `approval:<id>`         | until it ends |
  | the end or the silence of an agent     | `session:<id>`          | 24 hours |
  | what agents did by themselves          | `morning`               | 12 hours |
  | a health change                        | `job:<id>`              | 24 hours |
  | a reminder or a day count              | `job:<id>`              | 12 hours |
  | a device that came, went or was added  | `device:<id>`, `devices` for several at once | 1 hour |
  | a note                                 | `note:<id>`             | 24 hours |
  | new files of a device                  | `files:<device id>`     | 24 hours |
  | files that a device has not taken      | `expiring:<device id>`  | until they are deleted, a day |
  | files that no device took in time      | `undelivered:<device id>` | 7 days |
  | a mirrored notification                | `notification:<id>`     | 4 hours |
  | a problem of the hub                   | `problem:<kind>:<subject>`, `problems` for several at once | 3 days |
  | a computer that asks for permission    | `question:<device id>`  | 24 hours |
  | who allowed a computer something       | `trust:<capability>:<device id>` | 24 hours |
  | a summary of late notifications        | `catch-up:<device id>`  | 24 hours |

- **A message has an end.** The hub drops it when it is over, and tells FCM how many seconds are left. Without `ExpiresAt` it is 24 hours, and never later than `EndsAt`, the time when the message has to leave the screen.
- **The token is read again before every attempt.** A renewed token gets the messages that were waiting for the old one. A device that deleted its token or left the tailnet gets none of them. When FCM answers `UNREGISTERED`, the hub deletes the token.
- **Retries:** after a 429, a 5xx or a broken connection the whole line waits, first 10 seconds and then twice as long each time, up to 5 minutes. A longer `Retry-After` counts, up to an hour, and FCM gets a minute after a 429 without one. So one message tests a server that is away, and an outage costs none. A new message that does not give way is tried at once, unless the server named a time. A message that causes four errors of its own (500) goes to the end of the line. What is refused, over or without room is logged without its text.
- **Files ring once.** The first one of a device is told at once. What follows is counted until nothing came for 5 seconds, at most for a minute, and told without a sound in the same message, such as "200 new files from pixel". After 10 minutes without a file the next one rings again.
- **On shutdown** the hub takes messages for one more second, because features send what they gathered, and then sends what is queued, for at most 10 seconds in all. What could not be delivered by then is written to `push_kept` and tried again after the start, with the end it had. Mirrored notifications are not, because the list has them. While the hub runs, messages wait in memory only.
- **ntfy** cannot leave out the device that caused a message, because a topic does not say who listens. It gets the key as `sequence_id`, so its apps replace the older message too. ntfy.sh takes 250 messages a day, so of the mirrored notifications 20 at once and one more every 10 minutes go there. `TSYN_NTFY_MIRRORED` changes that to `all` or `none`.
- **Bark is the way to an iPhone** as long as tsynapse is no app of the App Store. The owner opens the hub in Safari on the iPhone and pastes the address that [Bark](https://github.com/Finb/Bark) shows under **Settings > Push Messages**. Tailscale says which device that is. The hub splits the address into the server and the key, also with a path before the key and with the text of an example behind it.
  - An urgent message is `timeSensitive`, a usual one `active` and a quiet one `passive`. Nothing is `critical`, because that rings in silent mode.
  - The key of a message, shortened as for ntfy, is its `id`, so a newer one replaces it and an answer deletes it. A delete is a silent push for each message. Apple holds those back when they are many, and Bark needs Background App Refresh for them, so a message can stay.
  - After a restart the hub no longer knows what an iPhone shows. It then deletes there what is taken back without knowing, but not copies of notifications that the iPhone does not get.
  - Copies of the notifications of other devices are off for each iPhone, with a switch.
  - The Bark server answers 400 for a key that it does not know, and 500 with the reason of Apple. An iPhone that is no longer known keeps its address, shows it on that page, and is a problem in **Needs attention**. A message that Apple finds too large is not tried again.
- Title and body together are cut to about 3 KB, because FCM refuses messages over 4 KB. For Bark, `<`, `>` and `&` count six bytes each, as its server writes them.

| Setting                            | What                                                 |
| ---------------------------------- | ---------------------------------------------------- |
| `TSYN_FCM_CREDENTIALS_FILE`        | the service account key file of the Firebase project |
| `TSYN_CREDENTIALS_DIR`             | the folder where the hub looks for that key file itself. The image sets it |
| `TSYN_NTFY_URL`, `TSYN_NTFY_TOPIC` | the ntfy server and topic, both or neither           |
| `TSYN_NTFY_TOKEN`                  | an ntfy access token, when the topic needs one       |
| `TSYN_NTFY_MIRRORED`               | mirrored notifications for ntfy: `some`, `all`, `none` |

With none of these set and no iPhone connected through Bark, messages are only kept for computers, and `POST /broadcasts` answers 503.

### What computers show

A computer has no push service. `tsyn news` reads the lists of the hub instead, so it shows notes, files, mirrored notifications, jobs, agents and their requests from where they are.

**What no list has is announced.** A feature marks such a message with `OnlyPushed`: a device that came or went, a problem of the hub, a broadcast, a computer that asks for permission, an agent that is silent, the morning, files that nobody takes. `push` keeps it in `push_announced` until its end, publishes `message.announced`, and lists it in `GET /announcements`, without what the asking device caused itself. A newer message with the same key replaces it. So a computer that was off for a day does not hear of a device that was away for an hour. The settings and the muted problems count before a message is sent, so they count for computers, too. Computers show every message without a sound.

**Requests of agents, and the first 10 other messages, stand alone.** Of what is left, each kind makes one message that quotes the first 5 and opens their page, such as "7 more notes".

### Taking messages back

What was read, answered or deleted on one device leaves the others.

- **A feature names what is over** with `core.Push.Withdraw`: a request that was answered, a note that was deleted, a problem that is gone. A phone names what was opened or swiped away with `POST /devices/{deviceId}/read-messages`. A request of an agent only leaves when it is answered, runs out or is withdrawn, and the hub refuses to take it back because somebody read it.
- **Phones** get the keys in a data message without a text. The hub remembers for 7 days, in memory, which phone got which key, and gathers withdrawals, so a phone hears of up to 60 keys at once.
- **Computers** ask. The hub keeps each key with a new id in `push_withdrawn` for 7 days, publishes `message.withdrawn`, and lists them in `GET /withdrawn-messages`. A computer that slept reads on from the last id it knows. This also works on a hub without Firebase.
- **One message can show several items.** A chat is one message on a phone and one for each line on a computer. The feature names the items in `Shows`. When the phone message is read, the computers hear of every item, and when the last item is read or deleted, the phone message leaves, too. The hub knows this in memory only, so after a restart the lines of an older chat leave one by one.
- **Computers tell, too.** The desktop app passes a click and a closed message to `tsyn news` as a line on its input, and that names the items to the hub with the same route. A closed message counts only while somebody used the computer in the last 2 minutes, because a message that vanishes from an empty room was not read. The same goes for a message that is left out because its page is in front. If the hub is away, the program tries again every 30 seconds.
- **Pages tell, too.** An agent session that rests and was read to its end takes its message back everywhere. The page of notes names the new notes that it shows, in a browser only while somebody uses the page.
- **A deleted or expired file** leaves with its message. A message about several files stays until the last of them is gone, and one about more than 500 stays until it is read.
- **A withdrawal without its message does nothing.** `tsyn news` remembers what was withdrawn for as long as the hub does, so a note that was read while the computer was off is not shown when it is back.
- **A notification that was dismissed on its phone** leaves the computers with `dismissedAt` in the list, so this works with an older hub, too.

What each system lets the desktop app do is in [its README](../apps/desktop/README.md#taking-messages-away).

## Running it

[setup.md](setup.md) is the guide. This is how the parts work together.

- **A release** is one archive with the hub, the web app and `tsyn` for every system, made by `pnpm release` from a commit. `deploy/release` reads from each macOS program which macOS it needs. The programs for macOS 12 come from the same source with the older modules in `server/monterey`. The list of programs is signed with a key that stays outside of the repository, and only the workflow on GitHub builds with `--unsigned`. `--install` sends the archive through `ssh` and runs `hub.sh install` there.
- **The app for macOS may be older than the release,** because only a Mac can build it. `~/tsynapse/macos` holds one with the signed list that it came with, and the hub reads that folder as `TSYN_MAC_APPS_DIR` at each request. `hub.sh install` fills it from the image of the version before when the new release has no app for macOS, and `pnpm release --only-macos` adds a newer one while the hub runs. The hub takes only apps for macOS from there, only when the release has none, and only when both lists are signed with the same key. The updater and the install script get it with its own version, signature and checksum.
- **The hub** runs in Docker on a Linux computer. It shares the network of its host, because it has to see the Tailscale address of every caller, and it asks the Tailscale of the host through its socket. It opens one port, on the Tailscale address only. With `TSYN_LISTEN=tailscale:7420` it finds that address itself, and it ends when the address or the name changes or when Tailscale does not answer for 20 seconds. Docker then starts it again with the present ones.
- **The image of the hub** is made without `docker build`, because each build left about 1.6 GB in the build cache, which all projects on that computer share. `deploy/image.sh` starts the Postgres image, which the hub needs anyway, puts the programs, the web app and the certificates into one folder there and hands it to `docker import`. The settings of the image are in `deploy/image.conf`. After an update only the release that runs and the one before stay. Images that lost their name are found by the label `tsynapse=hub`, so nothing of another project is touched. When Docker cannot remove an old version, the update goes on and the next one tries again.
- **Postgres** has no network. The hub reaches it through a socket in a volume that both share, with a password that the first install makes up.
- **A new computer** gets the install script from the hub, `GET /api/v1/install.sh` or `install.ps1`. The script picks the program by system, processor and version of macOS, checks its SHA-256 and starts `tsyn install`.
- **`tsyn install`** copies the program, writes `node.env` and sets up a systemd user unit, a launchd agent or a scheduled task that runs `tsyn node --settings node.env`. Then it reads the log of the node until the node is linked or 30 seconds are over, 90 on Windows. The node always writes that line, whatever `TSYN_LOG_LEVEL` says. Doing it again updates the program and keeps the settings. When the hub is another device than before, the node loses `terminal`, `agent`, `notifications` and `files` until they are named again.
- **An update** of the hub stops it, saves the data, prepares the database with `tsyn migrate` and then changes the version. When a step fails or is interrupted, `hub.sh` starts the old version again, with the saved data if the new one had already changed the database. A hub refuses a database with a migration that it does not know when the table `breaking_migrations` names it, or when the database lacks a migration that the hub does know. Any other unknown migration only added something, so `hub.sh back` keeps the data.
- **An open page** remembers the release that the first `ready` of the events named. When a later one differs, the page loads itself again, or offers it while something would be lost. A script of a screen that is gone leads to the same, once the hub answers. The apps for the phone and the desktop bring their own files. They look for a new version of themselves instead.
- **A backup** is a tar file: the tables as `COPY` text, the files, and a checksum of each part at the end. Tables and the list of files come from one snapshot. A restore fills a second database with the schema that the backup had, checks everything, migrates it, and only then swaps the databases by name. A backup from an older version works. One from a newer version follows the rule for the database above, and tables and columns that this version does not know are left out and named. So a hub that went back can still restore its own backups, and the newer version adds the tables again when it returns.

### Backups

`backup` writes and reads them, `backups` decides when, and `hub.sh` uses the same code through `tsyn`.

- **What is in one:** `backup.json` with the version and the schema, each table as compressed `COPY` text, and a checksum of each part at the end. A complete file, as `tsyn backup` writes it, also has the content of every file and of every attachment of an agent session. The older format without compression still works.
- **The vault** is `.backups` in `TSYN_FILES_DIR`. A backup there has no contents but a list of them with their SHA-256. `contents/<sha256>` is a hard link to the file of the hub, so it costs nothing until the hub deletes that file, and it is a copy where the disk knows no links. Content of an unfinished upload is left out, because its sender still has it.
- **A name without `.part` means complete.** A backup is written under another name, brought to the disk, read again and compared, and only then renamed. The same goes for each content. What a crash left behind is removed the next time. One lock file keeps the hub and `hub.sh` from working on the vault at once.
- **When:** `backups` looks every 5 minutes, the first time 5 minutes after the start. A backup is due when the last good one is older than the last chosen hour, so a night that the hub was off is made up for. After a failure it tries again after 10 minutes, 30 minutes and then every 2 hours.
- **Checks:** new contents are read again at once and all others once a week, a part each night. A damaged content is set aside, and the next backup saves it again if the hub still has it. A backup that is damaged no longer counts. Once a week the newest one is restored into the database `<name>_trial`, which is deleted again.
- **Room:** a backup leaves at least 512 MiB of the disk free. Uploads leave 1 GiB, so a disk that uploads filled still has room for one. If it does not fit, the oldest ones go, but never the last two good ones, and never the last one from before an update until it is 14 days old.
- **An update** saves into the vault too, so the hub stands still only while the database is copied.

**A second place.** `node/copies` runs on a computer that somebody [allowed](security.md#copies-of-the-backups) to keep copies. It pulls, so a computer that was off for days catches up by itself.

- After each backup the hub calls `backup.look`. The node also looks once an hour. It asks for the newest backup with `backup.newest` and fetches it with `GET /backups/{name}/content`, then with `GET /backup-contents/{checksum}` each content that it lacks. It copies only the newest one, not those it missed.
- **It has a vault like the one of the hub,** in `tsynapse/backups/<id of the hub>` in the settings folder. A restored hub keeps its id, so its copies go on in the same folder. Another hub gets another folder.
- **Whatever stops it costs nothing.** Both routes take an `offset`, and a `.part` stays and is continued after a broken connection or a restart. Each content has to have the SHA-256 that is its name. The backup gets its name last, when all its contents are there, so a copy with a name is complete.
- After a failure it tries again after 10 seconds, 30 seconds and so on up to 2 hours, and from the start of that line when bytes arrived in between.
- **`backup.copied` tells the hub** which backup is complete, or what is wrong. It names contents that arrive damaged. The hub then reads exactly these again, sets them aside if they are broken, and makes a new backup at once.
- The copies are read again like those of the hub, a part each day. The last 14 stay. A computer leaves 5 % of its disk free, at least 2 and at most 5 GB, and gives up older copies before that, but never the last two.
- `tsyn copies --export` puts a backup and its contents together to the complete file that `hub.sh restore` takes.

**A new server** gets that file, and all devices come back without a visit to each one. The database holds the id of the hub, what was allowed to which computer, and the push tokens, and Tailscale gives every device the same id as before. Only the server has another id, and `TSYN_HUB_DEVICE` ties a node to the old one:

1. The hub has an Ed25519 key, made when the first node asks for it and stored in `hub_identity`, so it is in every backup. `GET /hub-proof` signs a challenge together with the Tailscale id of the computer that the hub runs on.
2. A node that is tied to a device asks for this proof after each link and remembers the public key in `hub.json` in its settings folder.
3. When another device answers at the address of the hub, the node asks it for a proof. If the key is the known one and the signed id is the one that Tailscale names for that connection, the node remembers the new device beside the old one and links. [security.md](security.md#nodes) says what this protects from.

`TSYN_HUB_DEVICE` and the settings of the desktop app stay as they are, and `tsyn install` takes the new device for the same hub. The way is in [setup.md](setup.md#a-new-server), and `internal/hub/move_test.go` goes it from the copy to the linked node.

### What the data costs

The hub has to fit on a small server for years, so nothing in the database grows without an end. This is a made-up year with 300 notifications a day from two phones, 30 agents a month, 1,500 files and 10 schedules, two of them every minute:

| Kind | Kept | Rows | Bytes with indexes | Each |
| --- | --- | --- | --- | --- |
| Previews of files | with the file | 885 | 25,100,000 | 28,400 |
| Output of agents | 90 days | 16,500 | 16,300,000 | 990 |
| Notifications | 30 days | 9,000 | 3,250,000 | 360 |
| Audit log | 180 days | 7,200 | 1,380,000 | 190 |
| Runs of schedules | the newest 200 entries | 860 | 700,000 | 810 |

- **Runs that ended the same way are one entry.** The newest 50 runs of a schedule stay as they are. An older one joins the entry before it when both have the same end, the same message and the same reason to start. The entry has the number of runs and the time of the first and the last one, so a failure and the recovery after it stay visible one by one. A health check every minute has 525,600 runs in a year and takes 0.2 MB. With a failure every three days, its 200 entries go back 7 months instead of 200 minutes.
- **The log of changes** of Postgres is limited to 128 MB with `max_wal_size` and rests at 32 to 64 MB. By default it may grow to 1 GB. A large import can pass the limit for a moment, and then Postgres writes its data more often.
- **The logs of the containers** have at most 5 files of 10 MB each, which Docker compresses.
- **What was left as it is:** previews are JPEG already, and Postgres does not compress a row below 2 kB. Names in the audit log repeat, but a table for them would save only 0.3 MB.

To measure again, open **Settings > Hub** for the sizes of the hub itself. Two tests fail when a row takes much more than today, and they print the sizes:

```
go test -run Room -v ./internal/jobs ./internal/notifications
```

## Settings

Every setting is an environment variable that starts with `TSYN_`, read once at start by `config`. A wrong value stops the program with a message that names the variable. A node started with `--settings` reads the same names from that file and ignores the environment.

The node of the desktop app also takes changes while it runs. The app writes one line of JSON to its input, with the capabilities, the folders, the device of the hub, the reader of notifications and whether the computer stays awake (`config.Live`). The node compares each line with what it does and only touches what is different:

- A capability that was turned off ends its own terminals or agents and says why. The link and everything else go on. One that was turned on is offered over the open link.
- When the folders for agents change, only agents in a folder that was taken away end.
- Another folder for received files replaces that part of the node. A file that was on its way from the hub starts again in the new one.
- Another hub or another device behind its address needs a new node.
