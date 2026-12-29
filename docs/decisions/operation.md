# Operation

What would let a stranger into an update, lose data, or keep an old version alive when somebody changed it by mistake. How it all works is in [operation.md](../architecture/operation.md) of the architecture.

## Releases

| Decision | Why |
| --- | --- |
| A release is built on the computer of whoever runs the hub. No workflow builds or publishes one | The keys stay with the owner |
| The key of the releases has no password. A computer trusts a list of keys, and a key of that list signs the next one | A password would be stored next to the key, and the thief also needs the hub. With one key alone, losing it means a visit to each computer |
| `install.sh` fetches the files of its own release, never "the newest". `ssh-keygen -Y verify` checks them, or `openssl` 3 | Nobody can mix two releases or put an old one in the place. The `openssl` of macOS does not know Ed25519 |
| The command for a new computer first asks Tailscale whether the address belongs to the device of the hub, and uses no proxy | The hub has no HTTPS. On another network a stranger's script would run |
| The Android project leaves JitPack out, which Expo and React Native add, and names the checksum of Gradle | JitPack builds what lies in any repository at the moment when somebody asks |
| The release puts the tools of the AppImage into the cache of Tauri, with a checksum for each, and gives Tauri an address where nothing answers | Tauri checks none of them, and the release signs the result |
| The Android app needs its own key, and a test build never follows the hub | The debug key of Android is the same everywhere, so a hub could install any app over such a build |

## Updates of the programs

| Decision | Why |
| --- | --- |
| A node installs only what is signed with a key that the hub does not have | A hub in wrong hands could run any program on every computer, also where a terminal is not allowed |
| The old `tsyn` starts the new one as its child, and swaps the files only after it was linked for a minute | A program that ends at once or hangs cannot help itself. This way `tsyn` is always a program that has worked |
| A node rolls back only to the program that it kept itself | A signed old release from the hub would bring back a known hole on every computer |
| An update waits for agents, transfers and terminals without `tmux`, without a time limit | A lost run of an agent costs more than an old version |
| One phone tries a new Android app before the others. When it takes the app and is silent since, the others wait | Silence most likely means that the app does not start, and Android never downgrades. The next one is often the phone that the owner carries |
| With root an update goes through `pm install` with this app as the installer, and never with the option for an older version | Android still sees the app as its own installer, so an update without root needs no dialog |
| The desktop app updates by itself only on macOS | A version that does not start must be replaced by the one before. Only there the app is one folder that can be put back without a password |

## The hub and its database

| Decision | Why |
| --- | --- |
| The hub mounts the folder of the Tailscale socket, not the socket and not `/run`, and ends when Tailscale is silent for 20 seconds | systemd makes that folder again when Tailscale restarts, and a container keeps the old one. `/run` has the sockets of other programs |
| Postgres has no network, only a socket in a shared volume. Its image is named by its checksum | Nothing else can reach it, also when a firewall is wrong. Docker fetches a name such as `18-alpine` once and never again, without its repairs |
| No script undoes a migration. Going back past a breaking one means to restore the backup of the update | It would lose data silently |
| A migration that stops the version before writes its number into `breaking_migrations`. An older hub accepts all others | Refusing every unknown one made each rollback lose the data since the update |
| A restore leaves out what this version does not know, and gives up a rule of the database that a row of the backup breaks | A hub that was rolled back has backups with tables and rows of the newer version |
| `hub.sh remove --with-data` wants the name of the computer | Nothing brings the data back, and one arrow key in the history of a shell was enough |
| `hub.sh status` asks the hub as an ordinary caller | A second way in needs its own protection against pages in a browser and other users of the computer |
| A node with a settings file always logs whether it is linked, whatever `TSYN_LOG_LEVEL` says | The installation reads the log to tell whether it worked |

## Backups

| Decision | Why |
| --- | --- |
| Every node offers to keep copies, but somebody has to allow it, also in development | Everything on the hub is in a copy |
| Copies are not encrypted. `hub.env` and the keys for push messages are not in them | The key would be lost together with the server. An encrypted disk does the same without one |
| A hub on a new server proves with a key in its database that it is the same one. The Tailscale state is in no copy | Whoever has that file is the server for the whole tailnet. The key counts only at the address of the hub |
| The list of backups looks again when a file is missing | `ReadDir` in an `os.Root` leaves out a file that is deleted while it reads, and does not say so. The list was empty when a new backup replaced the only one |

## Security events

| Decision | Why |
| --- | --- |
| A device is new when the hub has never seen its id. Which ones the feed knows is a table of its own, not the list of devices | The sync stores a device first, so one whose event could not be stored would never be told |
| A command to a phone is noted before it is sent | An answer can be lost, and a caller can hang up |
| Turning a kind off is a row that nobody can turn off | Otherwise a stranger turns it off, does what they want and turns it on again |
| A login from the public address of a computer counts as its own only with one of its SSH keys, and the first login with a key rings | The address is shared by all devices at home. A computer can name any fingerprint, because public keys are public |
| A login over `127.0.0.1` rings | It is where a tunnel ends, so it says nothing about who came |
