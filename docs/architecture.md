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
  hub -->|push| fcm[FCM, Bark and ntfy]
```

There is one server program, `tsyn`. The desktop app carries it without the hub, which the build tag `nohub` leaves out.

- **`tsyn hub`** runs once per tailnet. It owns the database, the API and the event stream.
- **`tsyn node`** runs on every computer that should do something. It dials the hub. A computer opens a port only on its Tailscale address and only on demand: for a direct file transfer, for a web page that an agent runs, and for synced folders.
- **`tsyn news`** tells the desktop app what is new, also while its page is closed.
- **`tsyn deliver`** sends files of the desktop app to phones and downloads files for it. It runs only while one is on its way.

Phones are not nodes. The mobile app talks to the hub like any other client.

Each larger part has a page: what it is made of, what it promises, and what other programs demand of it. What a function does is in the code, and `pnpm map <word>` finds the folders, pages and documents of a part. Why something was chosen is in [decisions.md](decisions.md), and what must stay safe in [security.md](security.md) and [security-of-agents.md](security-of-agents.md).

| Page                                                        | About                                                                                  |
| ----------------------------------------------------------- | -------------------------------------------------------------------------------------- |
| [words.md](words.md)                                        | which word the app uses for each thing, and which one the code uses                    |
| [places.md](architecture/places.md)                         | which page a part of the app belongs to, and whether it is a sheet, a menu or a screen |
| [node-link.md](architecture/node-link.md)                   | the link between hub and computers, updates of `tsyn` and the apps                     |
| [devices.md](architecture/devices.md)                       | devices, places, waking and turning off                                                |
| [rules.md](architecture/rules.md)                           | actions that the hub runs when something happens                                       |
| [saved-commands.md](architecture/saved-commands.md)         | what a saved command does while its computer is away                                   |
| [notifications.md](architecture/notifications.md)           | notifications that come from phones and computers                                      |
| [push.md](architecture/push.md)                             | messages that the hub sends, widgets and bubbles                                       |
| [clipboard.md](architecture/clipboard.md)                   | what is copied on one device and pasted on another                                     |
| [panel.md](architecture/panel.md)                           | the small window beside the icon of the desktop app                                    |
| [files.md](architecture/files.md)                           | uploads and their way to a device, the search on every computer                        |
| [folders.md](architecture/folders.md)                       | synced folders                                                                         |
| [terminals.md](architecture/terminals.md)                   | terminals and `tmux`                                                                   |
| [phone-control.md](architecture/phone-control.md)           | ADB, the screen of a phone, and phones for tests by agents                             |
| [agents.md](architecture/agents.md)                         | sessions of coding agents, their limits and the queue for heavy work                   |
| [agent-pages.md](architecture/agent-pages.md)               | how the app shows a session and takes messages                                         |
| [shown-pages.md](architecture/shown-pages.md)               | pages and pictures that an agent shows, and web pages that it runs                     |
| [projects.md](architecture/projects.md)                     | projects, and agents that lead others                                                  |
| [left-for-the-owner.md](architecture/left-for-the-owner.md) | what agents leave to the owner                                                         |
| [operation.md](architecture/operation.md)                   | installation, backups and how the hub monitors itself                                  |

## How a request travels

1. `httpx` names the request, checks the `Host` and `Origin` headers, and asks Tailscale who is calling. There are no accounts, passwords or tokens.
2. Huma validates the input against the types in the feature's `api.go`. The same types produce `packages/api/openapi.json`, so the document cannot disagree with the code.
3. The feature's service does the work through its own queries, then publishes an event.
4. Clients that hear the event read the changed resource again over REST. See [realtime.md](realtime.md).

To follow one, read `httpx`, then the `api.go`, `service.go` and `queries.sql` of its feature. `settings` is the smallest complete feature. Copy its shape.

## The server

The code is in `server/internal`, one folder for each part.

- **Features of the hub** have the names of what they do, such as `devices`, `files` or `agents`, each with its routes, tables and tests. **They do not import each other.** When one needs another, the interface lives in `core` and `hub` connects them. That keeps a feature small enough to read in one sitting and lets several people change different features at once.
- **The node** is `node`. Each capability has a folder below it, such as `adb`, `agent`, `files` or `terminal`. The other folders are helpers, or belong to another command of `tsyn`.
- **Between both** are `nodelink` (the protocol) and `linkcontract` (its description, which is compared with the last release).

Names that do not say what is inside:

| Package                                              | Job                                                                                                      |
| ---------------------------------------------------- | -------------------------------------------------------------------------------------------------------- |
| `accounts`, `load`                                   | the usage limits of the accounts of coding agents, and the limit for agents on a computer                |
| `vitals`, `packages`                                 | CPU, memory, disk and temperature of a computer, and the programs that are installed on it               |
| `programs`, `release`, `installed`                   | downloads of `tsyn` and the apps, the signature of a release, and where the installed binary is          |
| `backup`, `backups`, `backuplink`                    | one backup, the schedule of backups, and their copies on other computers                                 |
| `lockedpage`, `papers`                               | shows an HTML file without network access, and finds the title of a document                             |
| `wording`, `gathering`                               | texts of the hub in the language of the reader, and one message for many events                          |
| `care`, `security`, `audit`                          | problems that the hub detects, what happened to a device that matters for its security, and who did what |
| `lookout`, `node/lookout`                            | which computer watches over the hub, and how that one tells the phones when the hub is away              |
| `apptrials`                                          | which phone tries a new Android app before the others                                                    |
| `devicetools`, `testphones`                          | what an agent may do with devices, and which phones it may use for tests                                 |
| `actions`                                            | the list of what an NFC tag or a rule can do                                                             |
| `hubproof`, `node/succession`                        | how a hub proves on a new server that it is the same one, and how a node believes it                     |
| `livetext`, `scrollback`                             | the text that an agent is still writing, and the last output of a terminal                               |
| `secrecy`                                            | finds one-time codes, keys and passwords in a text that must not leave                                   |
| `node/seat`, `node/bell`                             | lets only one node work on a computer, and asks a running one for its active work                        |
| `node/straight`, `node/room`                         | the port for direct file transfers, and the free disk space                                              |
| `node/comeback`, `node/leftovers`, `node/unfinished` | programs after a restart, finished worktrees, and work that was never pushed                             |
| `node/throttle`, `node/heavy`                        | holds agents under a limit, and lets heavy commands wait for each other                                  |
| `node/agent/crew`                                    | gives an agent the tools of tsynapse                                                                     |

Folders that end in `test`, `apart` and `until` are only for tests. Folders named `store` are generated by sqlc.

## Apps

`apps/mobile` is an Expo app. Its web export is also the desktop interface: `apps/desktop` is a Tauri shell that shows it, adds what a browser cannot do, and runs `tsyn node`, `tsyn news` and `tsyn deliver` beside it. The hub can serve the same export through `TSYN_WEB_DIR`.

- **The desktop app** holds the hub address, the switches for this computer and the programs in Rust. The page finds the commands for them only inside the desktop app. Elsewhere everything built on them is absent, so no control is left that does nothing. The programs end when their standard input closes, so nothing is left behind when the app is killed.
- **On Android** `apps/mobile/modules/tsynapse-native` works while the app is closed: battery, notifications, files, updates. It uses the same REST API and has no socket.
- **On a rooted phone** the same module uses root after one confirmation. Every such feature also works without root, and the rest of the app does not know which one was taken.
- **A terminal** is drawn by xterm.js in an Expo DOM component. The socket stays on the React Native side, and the page of the terminal loads nothing from the network.

What every screen can rely on:

- **The address in the settings names the hub.** Saved lists, drafts and transfers belong to it, and it never changes automatically. Beside it the app keeps the address that is used now, and changes to another one that the hub named when the present one is silent.
- **A change that can be repeated without harm waits for the hub** (`waitForHub` in `src/changes`), also after a restart of the app. A message to an agent waits for at most 24 hours. Whatever else acts on a device at once is never kept.
- **"Tailscale is off" and "the hub does not answer" are two messages.** `src/hub/tailnet.ts` has the one answer for the whole app. A web page and the desktop app cannot know it.
- **A button shows its shape,** see [components.md](components.md).

## Settings

Every setting is an environment variable that starts with `TSYN_`, read once at start by `config`. [settings.md](settings.md) names all of them. A wrong value stops the program with a message that names the variable. A node started with `--settings` reads the same names from that file and ignores the environment.

The node of the desktop app also takes changes while it runs, as lines of JSON on its input. Only what is different is touched. Another hub needs a new node.
