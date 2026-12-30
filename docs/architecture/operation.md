# Operation

How the hub is installed, updated, backed up and monitored. [setup.md](../setup.md), [updates.md](../updates.md) and [backups.md](../backups.md) are the user guides for that, the reasons are in [operation.md](../decisions/operation.md) of the decisions.

## Installation and updates

- **A release is one archive** with the hub, the web app and `tsyn` for every system, built by `pnpm release` from a commit of `main` that passed `pnpm verify --all`. The manifest of its binaries is signed with a key that is stored outside of the repository. The binaries and the Android app are stored compressed, in the archive and on the hub, which only decompresses them for clients without gzip support. The binaries for macOS 12 are built from the same source with the older modules in `server/monterey`. `pnpm release --publish` also uploads the release to GitHub, where [`install.sh`](../security.md#the-command-from-github) downloads it.
- **The macOS app can be older than the release,** because it can only be built on a Mac. It is stored in `~/tsynapse/macos` with its own signed manifest. `pnpm release --only-macos --install` adds a newer one while the hub runs.
- **The hub runs in Docker with host networking,** because it has to see the Tailscale address of every caller. It exits when that address or its name changes, or when Tailscale does not respond for 20 seconds, and Docker restarts it with the current values.
- **Its image is created with `docker import`.** Each `docker build` left about 1.6 GB in a build cache that all projects on that computer share. Only the current release and the previous one are kept.
- **Postgres has no network access.** The hub connects through a Unix socket in a shared volume, with a password that the first installation generates. (`nothing of the hub is reachable but the port it opens itself`, `no password has a default`)
- **`tsyn install`** creates a systemd user unit, a launchd agent or a scheduled task. What needs root or changes Windows is one question with its command, and nothing happens without a yes. Its sentences are in the language of the system. Running it again updates the binary and keeps the settings. If it connects to another hub than before, the node only keeps the capability `battery`. All other capabilities and their folders have to be set again, and the command lists them. (`TestTheInstallationOffersToLetAComputerWake`, `TestALoginWithoutServicesOfItsOwnGetsThem`, `TestAWindowsComputerIsReachedAfterARestart`)
- **The installer asks the running node for active work,** such as agents, terminals and transfers. The user can then wait, stop the work or cancel. The terminal or agent in which the command was entered does not count. While the installer waits, the node works as usual. As soon as nothing is active, it starts nothing new until the restart.
- **An update of the hub** creates a backup, runs `tsyn migrate` and then switches the version. If a step before that switch fails or is interrupted, `hub.sh` starts the old version again, with the restored data if the database had already changed. If only the new version does not start, `hub.sh` says so, and `hub.sh back` returns to the old one.
- **A rollback keeps the data,** because most migrations only add something. A migration that is not backward compatible writes its number to `breaking_migrations`, and an older hub then refuses that database.
- **A new major version of Postgres** cannot read the data of the previous one. `hub.sh` rejects such a release. The first release that contains one has to include its own migration path.
- **A new Android app goes to one phone first** (`internal/apptrials`): a test phone if there is one, and last the one that the owner carries. The others get it when it ran there without an error for 5 minutes on the screen, or for 12 hours. Two errors stop the rollout with a message, and the others keep their version. A phone that installs the new app and stays silent counts as failed, too, because an app that cannot start cannot report it.
- **Ways around the wait:** a phone whose own app keeps failing always installs the newest version. A press on the phone or "Give it to all now" on the page of the hub ends the wait. With only one phone there is no rollout.
- **An open page** downloads the files of the new version in the background and stays usable. Then it reloads, or offers this if unsaved input would be lost or a file could not be downloaded.
- **A page that is opened after an update starts with the version before,** which the browser still has, so it does not wait for the new files on a slow line. Then it changes like an open page. For this, each hub keeps its own page and the one of the version before in `.pages` of `TSYN_FILES_DIR` (`internal/web/keep.go`). It answers the first request that names the old start page with `304`, once for each device until the hub starts again, and still has the scripts of that version. A second visit, a reload and a browser without the old page get the new version, so a fault in the old page never lasts. After `hub.sh back` nothing newer is used.

## Backups

- **Content:** the version, each table as compressed `COPY` text, and a checksum of each part. A full backup in one file, as created by `tsyn backup`, also contains the content of every file.
- **Location:** `.backups` in `TSYN_FILES_DIR`. A backup there refers to file contents by their SHA-256, and `contents/<sha256>` is a hard link to the file of the hub. So it needs no additional space until the hub deletes that file.
- **A name without `.part` means complete.** Everything is written under a temporary name, read again, compared, and only then renamed. The next backup removes files that a crash left.
- **Schedule:** once a day at the selected hour. A missed backup is made up for. After a failure the hub retries, first after 10 minutes and later every 2 hours.
- **Verification:** new contents are read again immediately, all others once a week. Once a week the newest backup is restored into a temporary database. A corrupt content is quarantined, and the next backup saves it again if the hub still has it.
- **Disk space:** a backup leaves at least 512 MiB free, and uploads leave 1 GiB, so there is still space for a backup on a disk that uploads have filled. If a backup or an upload does not fit, the oldest backups are deleted, but never the last two good ones, and never the last one from before an update until it is 14 days old.
- **A restore can be interrupted.** It fills a second database, verifies everything, migrates it, and only then swaps the two databases. If the power fails, the previous data stays intact, and the hub deletes the remains of the restore at its next start.
- **Backups of other versions:** one of an older version works. From one of a newer version, the restore skips data that this hub does not know, and lists it. Rows that only the newer version allows are restored, too. If the newer version contains a breaking migration, the hub refuses the backup.
- **Damaged backups:** a damaged or missing file affects only itself. The restore takes it from the hub if the hub still has it with the same SHA-256, and names the others, which `--without-missing` skips. The tables come before the files in a full backup, so this also works with one that was cut off. A damaged table stops the restore.
- **[Previews of files](files.md)** never block a backup. A missing one is skipped and does not count as a lost file.

**A second location.** A computer that is [allowed](../security.md#copies-of-the-backups) to keep copies downloads the newest backup automatically, after each one and once an hour, so that it catches up after it was off. Interrupted downloads resume. It keeps the last 14 copies and verifies them like the hub. The computer keeps 2 to 5 GB of its disk free and deletes older copies for that, but never the last two. If a content arrives corrupt, the hub verifies its file and creates a new backup immediately. `tsyn copies --export` creates the full backup file that `hub.sh restore` reads.

**A new server** restores that file, and all devices reconnect without manual steps, because the backup contains the ID of the hub, its key, the approved capabilities, and the push tokens. [What a restore does not bring back](../security.md#what-is-stored) has to be approved again. A node stores the public key of its hub. If another device responds at the address of the hub, the node asks it to sign a challenge together with its Tailscale ID, and only connects if the key matches. The steps are in [backups.md](../backups.md#a-new-server), and `internal/hub/move_test.go` tests them.

## What is kept, and for how long

The hub has to run on a small server for years, so nothing in the database grows without a limit, except what the owner keeps on purpose, such as a pinned session:

| Kind | Kept |
| --- | --- |
| Previews of files | with the file, on the disk, about 16 KB each |
| The page of the hub, and the one of the version before | until the next update, on the disk, about 8 MB each |
| Output of agents | 90 days or the time in the settings. The session itself stays for a year, or without a limit if its output has none or the session is pinned |
| Messages of the chat | until somebody deletes them. Between two devices also until both have been out of the tailnet for 90 days |
| Notifications | 30 days, or `TSYN_NOTIFICATION_RETENTION` |
| Audit log | 180 days |
| Security events | 180 days after the last occurrence. Repeated events are one row per day |
| Runs of jobs | the newest 200 entries of each job. Older runs with the same result are combined into one entry |
| Runs of rules | the newest 20 of each rule and those of the last hour. For a rule about home only the newest and those of the last hour |
| State of a computer | 7 days, one entry a minute |
| Installed programs of a computer | the last list, until a year after its last response |
| Write-ahead log of Postgres | at most 128 MB |
| Logs of the containers | at most 5 files of 10 MB each |

With 300 notifications a day, 30 agents a month and 1,500 files this is about 25 MB, plus 24 MB of previews. The text of an edit is stored once, as a diff. **Settings > Hub** shows the sizes. Three tests fail when a row needs much more space than today, and print the sizes:

```bash
cd server
go test -trimpath -run 'LittleMoreRoom|RoomOfAFewPages' -v ./internal/agents ./internal/jobs ./internal/notifications
```

### On the other devices

Data that tsynapse writes on a computer or a phone is deleted automatically, too:

| Where | Kind | Kept |
| --- | --- | --- |
| Computer | `tsyn` | the current and the previous version, 35 to 39 MB each |
| | Log of the node and of the desktop app | 1 MB each. The node also keeps the previous one |
| | Snapshots of a folder at the turns of an agent | the last 50 turns or about 64 MB in addition to the first snapshot, until the session is deleted |
| | Files given to an agent | until the output of the session or the session itself is deleted |
| | Pictures pasted into a terminal | 24 hours |
| | State of an agent in a terminal that waits or is done | until it continues, at most 7 days |
| | Worktree of a session | with its session. One with changes stays until it is [surely done](agents.md#what-changed), and on Windows until somebody removes it |
| | Record of a removed worktree | 30 days, so that it can be restored |
| | Copies of the backups | the last 14 |
| | Files that another computer deleted in a synced folder | 30 days |
| | Installer of the desktop app, on Windows | until the app starts again |
| Phone | A downloaded update | until the next one, or until it is installed |
| | Shown messages, the first page of common lists, and the last 20 opened pull requests and lists of them | 7 days |
| | Drafts | 30 days |

The computer that builds the releases keeps the two newest archives of each kind.

Some things on a computer are large, and tsynapse does not delete them, or not always. They also stay after `tsyn uninstall`:

| Kind | Where | Size | Who removes it | By hand |
| --- | --- | --- | --- | --- |
| Image of the [simulated phone](phone-control.md#test-phones-for-agents) | in Docker, on Linux, after somebody loaded it | 1.8 GB for each version | nobody, also when a new `tsyn` needs another version | `docker image rm $(docker image ls --quiet ghcr.io/aglose/apksim)` and `docker network rm tsynapse-phones`, while no simulated phone runs |
| Worktree that an agent created itself with Git | where the agent put it. `git worktree list` in the repository shows it | the files of the project, and often some GB in `node_modules` or `target` | the node, when it is [surely done](agents.md#what-changed) and in a folder for agents. Never on Windows, or with **Tidy worktrees** turned off in Settings > Agents | on the page *Left by agents* see what is only there, then `git worktree remove <folder>`. Git refuses when a file is changed or new, but not because of a file that it ignores |
| What Go compiled | `go env GOCACHE` | several GB, without a limit | Go, after 5 days without use | `go clean -cache` |
| Modules that Go downloaded | `go env GOMODCACHE` | several GB | nobody | `go clean -modcache` |
| Cache of Gradle | `~/.gradle/caches` | several GB | Gradle, 7 days after the last use, and after 30 days what it downloaded | `./gradlew --stop` in a project, then delete the folder |
| Cache of Docker builds | in Docker. `docker system df` shows the size | several GB | Docker, after 60 days without use, or when the cache is above its limit | `docker builder prune --all` |
| Crates that Cargo downloaded | `~/.cargo/registry` | about 1 GB | Cargo, after 3 months without use | delete the folder |
| Build folders, such as `target` and `node_modules` | in each project and each worktree | up to several GB for each worktree | nobody, except with its worktree | on the page *Left by agents* choose **Delete build folders** in the menu of a worktree. In the project itself `cargo clean`, or delete the folder |

The caches of Go, Gradle, Docker and Cargo belong to the whole computer and not only to the agents. Deleting one loses no work, but the next build takes longer and downloads again. The page *Left by agents* shows the size of those of Go and Gradle and of the crates of Cargo, but not of the cache of Docker.

## What it needs

Measured in December 2026 with a hub and one computer in containers on Linux. The database held 100,000 notifications, 5,000 sessions of agents with 600,000 events and 100,000 entries of the audit log, far more than a year of normal use leaves. At rest means that nobody uses anything for ten minutes.

| What | Measured |
| --- | --- |
| Hub at rest | 0.12 % of one core, 40 to 65 MB of memory |
| Its database at rest | 0.26 % of one core, 162 queries a minute, about 85 MB of memory and 130 MB of shared cache |
| Database with all these rows | 330 MB on the disk |
| A request that reads | 4 ms in the middle, the list of projects 38 ms |
| The list of notifications, 8 requests at a time | about 1,000 answers a second |
| 50 new notifications of a phone | 25 to 40 ms |
| A computer at rest with all capabilities | 0.01 % of one core, 35 MB of memory, 0.4 MB an hour through the tailnet |
| Programs that this computer starts at rest | none |
| The first page in a browser | 1.2 MB, shown after 1 s with a processor slowed down four times and no delay in the network. The whole web app has 3.3 MB |
| The page of devices, open and at rest | no request, less than 0.5 % of one core |

## Problems

The hub checks itself every minute. Problems are shown under **Settings > Hub** and in a push message with instructions. A feature implements a `core.Check` that only reports its findings, and `care` decides about messages.

To write a check:

- **Report every subject that you checked,** also when it is fine. A subject that is no longer reported ends without a message.
- **`Keeps` is the hysteresis.** An existing problem stays open up to this level, so that a disk at the limit does not open and close the problem again and again.
- **`core.ErrTooEarly`** and any other error change nothing.
- **Pass complete sentences** to `wording.Say`, see [push messages](push.md). A title has at most 50 characters and an action 140, in every language. A test checks this.

How `care` processes findings:

- **Two consecutive checks** open or close a problem. A finding with `Sure` opens it immediately.
- **Each problem causes one message,** another one when it gets worse or after 7 days, and one when it is solved. Kinds with `Once`, such as an expiring key or an offline computer, cause no message after 7 days. A problem that returns within a day is only listed, unless it is urgent or a nearly empty battery.
- **Messages about solved problems are removed from the phones.** Several problems at a time are combined into one message, an urgent one is sent separately.
- **A muted kind** is listed but never sent. The switches are under **Settings > Messages**.

Each feature lists its kinds in a function `Checks`, with the limits next to it. These need an explanation:

| Kind | Reported when |
| --- | --- |
| `key` | the Tailscale key of a device expires soon or has expired. For the hub it is urgent, because it cannot send anything after that |
| `battery` | a battery has 15 percent or less without power, until it was charged above 20. It is told each time, also twice a day, and not on the device itself. A level of more than 2 hours ago opens nothing, and one of a day ago is forgotten. A device whose messages are turned off is left out |
| `phone-storage` | an Android phone has less than 5 GB of free storage, or less than a twentieth of a small one, until it has half as much again. A report of more than 3 hours ago opens nothing, and one of 3 days ago is forgotten |
| `computer-heat` | the average CPU temperature reached its limit for 10 minutes. With low load a lower temperature is enough, because a broken fan is noticed there first |
| `computer-gone` | an always-on computer has been offline for 10 minutes, and nobody turned it off with tsynapse. The hub detects these computers by how long they were online in the last days. `alwaysOn` in the settings of the device overrides this. It replaces the message "Now offline" for that computer |
| `place-offline` | all devices at one place, such as the home, [went offline together](devices.md#places). It replaces the messages about each of them, and is as urgent |
| `not-back` | a computer restarted, and something that ran before does not run now, see [programs after a restart](devices.md#programs-after-a-restart) |
| `folders-apart` | a computer has not reached the others of a [synced folder](folders.md#whether-a-folder-is-in-sync) for a day, although all of them were on for the last hour |
| `agent-messages` | Claude Code or Codex sent a message type that the node [does not know](agents.md#when-claude-code-or-codex-change) |
| `restarts` | the hub started 3 times in 10 minutes without a user action |
| `hub-unwatched` | [monitoring of the hub](#when-the-hub-itself-is-away) is enabled, and no computer was available for it for an hour |

### Disk space

Every disk is checked in the same way (`diskspace`), on the hub and on the computers:

- **Free space** (`levels.go`). On the hub, very little is urgent.
- **Trend** (`trend.go`): at the rate of the last 6 hours the disk is full within 36 hours. It must have lost space in at least 4 of these hours and in the last one, so builds or a download of up to 2 hours do not count. A disk that would be full within an hour counts earlier, when it lost space in each 10 minutes of the last 90. The texts round the hours and the rate, because both are only an estimate.

A computer measures the disk with the home folder, and on Windows also the system disk. **Linux in WSL also measures the Windows drive that contains its virtual disk.** Linux itself reports the maximum size of that file, so it can show hundreds of free GB until the drive is full and every program stops. If a computer goes offline with a full disk, the problem stays open for 3 days, because it may be the reason.

**While little is left in the home folder, its computer looks for the folder that grew** (`node/room/grown.go`): once a day, one file after the other for at most an hour, and never while there is enough room. A search that takes longer names nothing. It adds up the files that were created in the last 7 days and names the deepest folder that holds most of them, from 5 GB on. Only the owner of the computer [can read which one it is](../security.md#nodes). It does not find:

- **an old file that keeps growing,** because only the time of its creation counts,
- **anything outside of the home folder,** such as the Windows drive below WSL,
- **on a Mac, folders that macOS protects,** such as Documents or the data of other apps, unless tsynapse may read the whole disk. Otherwise macOS would ask the user about each of them.

## When the hub itself is away

A hub that is offline cannot report it. With **Settings > Messages > Watch the hub**, another computer does this. It is off by default, and only a device that may [approve capabilities](../security.md#trust-from-the-app) can enable it.

**Which computer:** `lookout` selects one that is [always on](#problems) and has an owner, never the one of the hub, and preferably one at another [place](devices.md#places), because a power failure would affect both. It keeps that one, and only selects another after it was unavailable for 10 minutes. A computer that the owner selected is never replaced automatically.

**What it receives:** every 25 minutes the hub sends it an access token for Google that is valid for an hour, and the push tokens of the Android phones. [What an attacker could do with these](../security.md#the-computer-that-watches-over-the-hub) is described on the security page.

**When it notifies the phones:**

- Its link to the hub is closed, and `/readyz` does not respond for 5 minutes, checked every 30 seconds. While the link is open it checks nothing.
- Its own Tailscale is connected the whole time. If it is not, and after sleep, the 5 minutes start again.
- A hub that shuts down normally announces this. Then the limit is 20 minutes, so that an update causes no message.

**What the phone does:** the message has no text. The phone checks the hub itself, and only shows "The hub does not answer" if it cannot reach it either. "Tell when it is lost" on the phone disables this there.

**When the hub is back,** the computer reports how long it was offline and which phones it notified. The hub sends those a message, which replaces the first one. A phone that could always reach the hub shows nothing.

Limitations:

- iPhones and ntfy get no message.
- The access token expires after an hour without the hub. So nobody is notified if the computer itself was offline for that hour, or if `tsyn` restarted there while the hub was offline.
- A second outage is only reported after the hub was back and sent a new token.

## Security events

Security-relevant events of the devices are collected in a short list. It is not a copy of a log, and it never blocks anything. A feature reports an event, and `security` decides whether it is stored, combined or sent as a message. In the app it is **Settings > Security**. A row opens its device, and **What is noted** there has the setting for each kind and shows what each computer can detect. The app does not store the list for offline use, because it contains addresses.

- **Each kind has three settings:** message, only listed, or off. `security/kinds.go` contains the kinds that can be changed, with their defaults. The two that say that somebody reduced a setting cannot be disabled.
- **A login is unknown** if it came from an address that belongs to none of the devices, or if one of your computers used a key there for the first time. A login of a computer to itself, as with `ssh -R`, is a separate kind, because its real origin is unknown.
- **Failed logins have three kinds,** because every open port on the internet is attacked all day, and a local address is not.
- **Repeated events within 24 hours are one row,** with a count and the first and last time. Logins from new addresses cause up to 3 messages a day per computer and kind.
- **The message is sent reliably once.** If it could not be queued, it is retried, also after a restart.
- **Attempts count.** A command to a phone is recorded before the node gets it, so a wrong PIN has a row. Requests that the hub rejects are only in the audit log.
- **Only actions of a device are recorded,** not scheduled runs and the workers of a manager.
- **A row shows two names if they differ,** the one in the hub and the one in the tailnet. Any device can set its name in the hub, so an unknown one could call itself "Laptop".
- **Each computer has a limit:** at most 20 rows with an address in 24 hours per kind. Further ones are combined into one row.

**Logins on Linux** are read from `systemd-logind`. This covers SSH, Tailscale SSH and everything else that opens such a session. It does not cover logins that started and ended while `tsyn` was not running, and those of an SSH server without PAM. The user name stays on the computer. An address is known if it is the tailnet address of a device. For a device that was online then, its private address at the same [place](devices.md#places) and its public IPv6 address count, too. The public IPv4 address of the home alone counts as unknown, because all devices there share it. (`TestLoginsFromOtherComputersAreSeen`)

**Logins on a Mac** over SSH come from `/var/run/utmpx`, the list of open terminals, which every account may read. It names the address and the time. A connection without a terminal, such as `scp` or a single command, is not in it, and the SSH server writes neither failed logins nor keys into the system log.

Logins on Windows are not read.

### Who watches or controls a screen

Each computer looks every 15 seconds who sees its screen, and which phone its own scrcpy shows (`node/onlookers`). The hub keeps in memory who looks now (`onlookers`), notes the beginning once as a security event, and shows it on the page of the device and in the list. It stops nothing. Only the way, an address, a time and "only watches" leave the computer.

| Where | How it is known | What it cannot tell |
| --- | --- | --- |
| scrcpy, on the computer that runs it | scrcpy keeps an `adb -s <phone> shell … com.genymobile.scrcpy.Server` running while it shows a phone. Its arguments name the phone, and `control=false` says that it only watches. Programs that build on scrcpy do the same | One of another account, one with an ADB server of its own, one on a computer without `tsyn`, and a phone without an address of the tailnet or of the same place |
| Screen of a Mac | A connection to port 5900 that sent at least 64 KB, from `netstat`. An administrator also reads the line of a successful login in the system log, so the viewer is seen at once | Other programs than the screen sharing of macOS |
| Linux, VNC and RDP | A connection to port 3389 or 5900 to 5999 that sent at least 64 KB, from `ss` | Other ports, connections of the computer to itself, and without `ss` anything. The login page of `xrdp` is a picture and counts, too |
| Windows, Remote Desktop | The session of `tsyn` itself says whether it is remote, from which address and since when | The session of another account, and VNC |

- **An ordinary account is enough.** The bytes that a connection sent tell a picture from a password question, so nobody who only knocks is shown. A computer that cannot look says so under **What is noted**. (`TestAnOrdinaryAccountReadsTheConnectionsOfThisMac`, `TestTheConnectionsOfLinuxAreRead`)
- **The phone cannot know it by itself.** Android shows an ordinary app neither the programs nor the connections of others, and the mirror of a screen is a private display. Only `scrcpy --new-display` makes a display that every app sees. That Wireless debugging is on says nothing about a viewer. So the hub nudges the phone, and the app asks the hub and shows a silent notification with an icon in the status bar. It goes when the hub says that nobody looks any more, or after 40 minutes without a word of the hub.
- **The app itself counts, too:** a phone whose screen is open in tsynapse has the same sign.
- **There is a message** when it begins, except from a device that is in use now.
- **A time is missing** when it began before `tsyn` looked for the first time.
- **A computer that loses the hub** is forgotten after 3 minutes.

**The SSH key identifies the computer behind a shared address.** The journal contains the fingerprint of the key that the SSH server accepted. Each node reports the fingerprints of its own keys: the `.pub` files in `~/.ssh` that have a private key next to them, which `tsyn` never opens. (`TestAComputerIsKnownByItsKeyWhereItIs`, `TestOnlyKeysWithTheirPrivateHalfAreOwn`)

- A login only counts as one from that computer if both match, the key and the public address from which Tailscale sees it at that time. So using a stolen key elsewhere causes a message, and so does a stranger at the same address. (`TestAKeyAndAPlaceAreOnlyGoodTogether`)
- The first login with a key also causes a message.
- The login stays unknown without permission to read the journal, with a certificate, and with a key that only exists in an SSH agent.

**Failed logins** are read from the system journal, the only place that has them. `tsyn` does not change its permissions: it needs one of the groups `adm`, `systemd-journal` or `wheel`. `tsyn install` prints the command for that if the computer has an SSH server and the journal is not readable. The page shows which computer cannot see failed logins, also if the journal does not respond within 30 seconds.

**Nobody can fake an address in the log.** Whoever tries to log in chooses the user name, and the SSH server writes it into its log lines and truncates them at 500 characters. The journal then removes trailing spaces and stores the original line in `SYSLOG_RAW`. So an address is only accepted at the fixed end of a line that has fewer than 390 characters and no `SYSLOG_RAW`. Other lines are counted without an address.

## Status of the hub

`GET /hub/status`, **Settings > Hub** and `hub.sh status` show the same data. The hub generates the text for copying. It contains names of devices, but no address, login, chat message or notification. `hub.sh status` is an ordinary caller, so a hub computer with a tag that is not allowed is rejected like any other device.

The log of the hub contains the device and the app of each request, or the address if Tailscale does not know the caller. A request of more than 2 seconds is logged as a warning, except sockets and large transfers. Status 499 means that the client closed the connection before the response, for example because the page was closed. It is not an error of the hub. Docker deletes the log with its container, so `hub.sh` first saves its last 100,000 lines to `~/tsynapse/logs` and keeps two of these files.
