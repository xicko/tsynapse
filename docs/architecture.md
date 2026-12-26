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
- **`tsyn node`** runs on every computer that should do something: report its battery, mirror its notifications, send wake-on-LAN packets, turn the computer off, drive ADB, open a terminal, run a coding agent, receive files or keep folders equal. It dials the hub, so a computer opens no port, except for a file that the hub announced to it.

A third mode, `tsyn news`, belongs to the desktop app. See [Apps](#apps).

Phones are not nodes. The mobile app talks to the hub like any other client. An Android phone can still be the recipient of a file: it [fetches it by itself](architecture/files.md#files-for-a-phone).

Each larger part has a file of its own:

| File | About |
| --- | --- |
| [node-link.md](architecture/node-link.md) | the link between hub and computers, updates of `tsyn` and the apps |
| [devices.md](architecture/devices.md) | what a device is, places, batteries, waking computers and turning them off, the programs on them, and what agents may do with a device |
| [notifications.md](architecture/notifications.md) | notifications that come from phones and computers |
| [push.md](architecture/push.md) | messages that the hub sends, widgets and bubbles |
| [clipboard.md](architecture/clipboard.md) | what is copied on one device and pasted on another |
| [files.md](architecture/files.md) | uploads, bundles, previews, transfers to computers and phones, the search on every computer, and files that somebody asks for |
| [folders.md](architecture/folders.md) | folders that stay equal on several computers |
| [terminals.md](architecture/terminals.md) | terminals and `tmux` |
| [phone-control.md](architecture/phone-control.md) | ADB, commands, the screen of a phone, and a phone for tests by agents |
| [agents.md](architecture/agents.md) | sessions of coding agents, their limits and the queue for heavy work |
| [agent-pages.md](architecture/agent-pages.md) | how the app shows a session and takes messages |
| [shown-pages.md](architecture/shown-pages.md) | HTML pages and pictures that an agent shows in the chat |
| [projects.md](architecture/projects.md) | projects, and agents that lead others |
| [left-for-the-owner.md](architecture/left-for-the-owner.md) | questions, things to try and things to do that agents leave to the owner |
| [operation.md](architecture/operation.md) | installation, updates, backups and what the hub notices by itself |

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
| `node/room` | how much room the disks of this computer have, in WSL also the drive of Windows |
| `node/processes`                  | a program with everything it started: finds it, ends it and measures it        |
| `node/throttle`                   | holds agents under a limit, shares it between projects and pauses them        |
| `node/throttle/trial`             | `tsyn try-limit`: tries a limit with a load and prints what it took           |
| `node/heavy`                      | `tsyn heavy`: the queue that lets heavy commands run one at a time            |
| `node/clipboard`                  | `tsyn copy` and `tsyn paste`: shares a text of this computer and reads the latest one |
| `node/running`                    | runs a command for `tsyn heavy` and `tsyn tell` and gives back its exit code  |
| `node/tell`                       | `tsyn tell`: reports to the hub that a command has ended                      |
| `node/filesearch`                 | asks this computer's own list of files, or walks through the home folder      |
| `node/filerequests`               | sends a file of this computer that somebody asks for, with `node/send`        |
| `node/packages`                   | reads which programs the package managers installed, and writes a list for them |
| `node/news`                       | `tsyn news`: what is new, for the desktop app                                 |
| `node/update`                     | how a node follows its hub to another version of `tsyn`                       |
| `importer`                        | `tsyn import-tsync`: copies the data of tsync                                 |
| `testphones`                      | which phones agents may use for tests, and which session holds one            |
| `devicetools`                     | what agents may see of the owner's devices and do with them                   |
| `actions`                         | what a tag can do, and later other things that act by themselves: one list    |
| `tags`                            | NFC tags: what each one does, and what happens when a phone taps it           |
| `settings`, `devices`, `nodes`, … | one feature each                                                              |
| `filesearch`                      | the feature that searches one computer for files by name, and keeps nothing   |
| `folders`, `node/folders`         | which folders are kept equal on which computers, and the program that does it |
| `filerequests`                    | the feature that asks a computer to send a file                               |
| `packages`                        | the feature that remembers the programs of each computer and sets up another |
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
| `secrecy`                         | tells whether a text holds a one-time code, a key or a password, for every part that must leave such a text out |
| `filelock`                        | a lock of the system on a file, free again when the program ends              |
| `logfile`                         | the log of a node that runs as a service                                      |
| `gathering`                       | joins what arrives together, so that one message can tell it                  |
| `notifications/summary`           | what an agent may read of notifications, and what is taken from its answer    |
| `secrecy`                         | finds one-time codes and passwords in a text, for every feature that sends one |
| `webaddress`                      | which web addresses that a person typed the hub calls, and which never        |

**Features do not import each other.** When one needs another, the interface lives in `core` and `hub` connects them. That keeps a feature small enough to read in one sitting and lets several people change different features at once.

`settings` is the smallest complete feature. Copy its shape.

## Apps

`apps/mobile` is an Expo app. Its web export is also the desktop interface: `apps/desktop` is a Tauri shell that shows it, adds what a browser cannot do, and runs `tsyn node` and `tsyn news` beside it. The hub can serve the same export through `TSYN_WEB_DIR`.

The desktop app holds the hub address, the switches for this computer and both programs in Rust. The page gets that state over one channel and changes it with a fixed list of commands. `src/desktop/shell.web.ts` in `apps/mobile` finds those commands only inside the desktop app; in a browser and on a phone everything built on it is absent, so no control is left that does nothing.

`TSYN_NODE_STOP_WITH_INPUT` ties `tsyn node` and `tsyn news` to the program that started them: they end when their standard input closes. The desktop app sets it, so nothing is left behind when the app is killed.

Its notifications come from `tsyn news`, not from the page, because the system stops a hidden page. The program follows the hub's events, but the events only say when to look. It then reads the newest entries of each list and prints what was not there before, as one line of JSON for each message. Every message has a name, such as `note:<id>`, and a line with names under `withdraw` takes messages away. It also looks after every `ready`, so nothing is missed while the socket was closed. After each look it writes the id of the newest entry of each list to `tsynapse/news-<hash of the hub address>.json` in the folder for settings of the user, and the next start goes on from there. The file has no text. The app shows a message unless its window is in front with the page of that message. It writes no text of a message to its log.

A page that nobody looked at for 10 minutes is closed and its memory given back. The app first sends it a `beforeunload` event, and a page that would lose something prevents that event, also while a terminal is open in it. `apps/desktop/src-tauri/src/page.rs` decides when, and `stage.rs` does it.

**A button shows its shape.** A button that shows only words, with or without a small icon, and does one thing has a fill, or the look `outline` of `Button` in `packages/ui`: no fill, and an edge in `$borderButton` that is quiet but visible on the page and on cards. The left end of the outline is in line with what is around it. The look `ghost` is only for rows that open or fold something, titles in a header, and buttons that are only an icon.

**What waits for the hub.** A change that can be repeated without harm is a mutation from `waitForHub` in `apps/mobile/src/changes`: a switch, or the deletion of a note, a notification or a rule. It shows at once, is saved in the storage of the app with the address of its hub, and goes out in order when the hub answers again, also after a restart of the app. A refusal undoes it and says why. Notes that wait have their own list, because they are text that can be edited. A message to an agent waits too, for at most 24 hours: the page of the session shows it, *Take back* puts it into the field again, and it goes out with the `Idempotency-Key` of its first attempt, so it arrives once. One that the hub refuses, or that is too old, comes back into the field. Whatever else acts on a device at once is never kept.

**The way to the hub.** The address in the settings names the hub: the saved lists, drafts, transfers and codes for other devices belong to it, and it never changes by itself. Beside it `src/hub/hub-route.ts` keeps the address that is used now. The hub names all of its tailnet addresses in `GET /me`. When a request or a socket has no answer after 2.5 seconds, fails, or the events are silent for two heartbeats, the app opens a new socket to every address at once, as Happy Eyeballs (RFC 8305) does. It changes when the same hub answers at another address and the present one stays silent for one more second. Reads that wait go on there and sockets open again. A change that was on its way is sent there once more when it has an `Idempotency-Key`, because the hub counts it once. One that broke at once waits for this search first. Any other change fails with a message, because it may have arrived. The app starts at the address that answered last. All of this is in the page, so it is the same in the desktop app, a browser and on a phone. A browser loads the script of each screen from the address of the page, which may be dead by then. So `scripts/fetch-screens-early.mjs` lets the page fetch all of them when it is idle, about 1 MB for each release. Safari does not do that, and no browser can load the page itself again from a dead address. The updater of the desktop app [asks the same addresses](architecture/node-link.md#updates-of-the-apps) by itself. `tsyn` has [its own way](decisions/computers.md) past such a VPN, and the services of the Android app keep the address from the settings, because Android runs one VPN at a time.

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

## Settings

Every setting is an environment variable that starts with `TSYN_`, read once at start by `config`. A wrong value stops the program with a message that names the variable. A node started with `--settings` reads the same names from that file and ignores the environment.

The node of the desktop app also takes changes while it runs. The app writes one line of JSON to its input, with the capabilities, the folders, the device of the hub, the reader of notifications and whether the computer stays awake (`config.Live`). The node compares each line with what it does and only touches what is different:

- A capability that was turned off ends its own terminals or agents and says why. The link and everything else go on. One that was turned on is offered over the open link.
- When the folders for agents change, only agents in a folder that was taken away end.
- Another folder for received files replaces that part of the node. A file that was on its way from the hub starts again in the new one.
- Another hub or another device behind its address needs a new node.
