# Operation

How the hub is installed, updated, backed up and monitored. [setup.md](../setup.md), [updates.md](../updates.md) and [backups.md](../backups.md) are the user guides for that, the reasons are in [operation.md](../decisions/operation.md) of the decisions.

## Installation and updates

- **A release is one archive** with the hub, the web app and `tsyn` for every system, built by `pnpm release` from a commit of `main` that passed `pnpm verify --all`. The manifest of its binaries is signed with a key that is stored outside of the repository. The binaries and the Android app are stored compressed, in the archive and on the hub, which only decompresses them for clients without gzip support. The binaries for macOS 12 are built from the same source with the older modules in `server/monterey`.
- **The macOS app can be older than the release,** because it can only be built on a Mac. It is stored in `~/tsynapse/macos` with its own signed manifest. `pnpm release --only-macos` adds a newer one while the hub runs.
- **The hub runs in Docker with host networking,** because it has to see the Tailscale address of every caller. It exits when that address or its name changes, or when Tailscale does not respond for 20 seconds, and Docker restarts it with the current values.
- **Its image is created with `docker import`.** Each `docker build` left about 1.6 GB in a build cache that all projects on that computer share. Only the current release and the previous one are kept.
- **Postgres has no network access.** The hub connects through a Unix socket in a shared volume, with a password that the first installation generates.
- **`tsyn install`** creates a systemd user unit, a launchd agent or a scheduled task. Running it again updates the binary and keeps the settings. If it connects to another hub than before, the node only keeps the capability `battery`. All other capabilities and their folders have to be set again, and the command lists them.
- **The installer asks the running node for active work,** such as agents, terminals and transfers. The user can then wait, stop the work or cancel. The terminal or agent in which the command was entered does not count. The node starts nothing new between the question and the restart.
- **An update of the hub** creates a backup, runs `tsyn migrate` and then switches the version. If a step fails or is interrupted, `hub.sh` starts the old version again, with the restored data if the database had already changed.
- **A rollback keeps the data,** because most migrations only add something. A migration that is not backward compatible writes its number to `breaking_migrations`, and an older hub then refuses that database.
- **A new major version of Postgres** cannot read the data of the previous one. `hub.sh` rejects such a release. The first release that contains one has to include its own migration path.
- **A new Android app is rolled out in stages** (`internal/apptrials`): the other phones only get it after one phone has run it successfully. With every check a phone reports the state of its own app, and it asks before the download and before the installation. The first phone is a test phone if there is one, then any phone that was online within a day, and last the one that the owner carries. 5 minutes in the foreground or 12 hours without an error are enough. Two errors stop the rollout with a message. The hub stores this first, so a message that could not be queued is sent with the next report of a phone, also after a restart. An error is an exit that Android reports as a crash, an ANR or a failed start, or a page that could not be shown. Android 10 and older does not report exits, so such a phone is never the first.
- **A phone that installs the new app and stays silent** counts as failed 12 hours after its turn began, or 2 hours after the last installation if that is later, because an app that cannot start cannot report it. The others keep their version, and one message names the phone. When it reports again, the rollout starts again.
- **If the first phone does not finish,** the next one follows after 12 hours. If no phone accepts the update for 12 hours, the first phone that asks gets it. A phone whose own app failed twice, the last time within the hour, does not wait for the rollout, but it does not install a version that failed on another phone either. If its app exits twice within 10 minutes, it always installs the newest version, because it cannot get worse. A hub without staged rollouts never makes a phone wait, and after any other error the phone asks again later. A press on the phone installs immediately, and "Give it to all now" on the page of the hub ends the wait for all. With only one phone there is no rollout.
- **An open page** downloads the files of the new version in the background and stays usable. Then it reloads, or offers this if unsaved input would be lost or a file could not be downloaded.

## Backups

- **Content:** the version, each table as compressed `COPY` text, and a checksum of each part. A full backup in one file, as created by `tsyn backup`, also contains the content of every file.
- **Location:** `.backups` in `TSYN_FILES_DIR`. A backup there refers to file contents by their SHA-256, and `contents/<sha256>` is a hard link to the file of the hub. So it needs no additional space until the hub deletes that file.
- **A name without `.part` means complete.** Everything is written under a temporary name, read again, compared, and only then renamed. The next backup removes files that a crash left.
- **Schedule:** at the selected hours. A missed backup is made up for. After a failure the hub retries after 10 and 30 minutes and then every 2 hours.
- **Verification:** new contents are read again immediately, all others once a week. Once a week the newest backup is restored into a temporary database. A corrupt content is quarantined, and the next backup saves it again if the hub still has it.
- **Disk space:** a backup leaves at least 512 MiB free, and uploads leave 1 GiB, so there is still space for a backup on a disk that uploads have filled. If it does not fit, the oldest backups are deleted, but never the last two good ones, and never the last one from before an update until it is 14 days old.
- **A restore** fills a second database, verifies everything, migrates it, and only then swaps the two databases. A backup of an older version works. From a backup of a newer version, the restore skips data that this hub does not know, and lists it. Rows that only the newer version allows are restored, too.
- **[Previews of files](files.md)** never block a backup. A missing one is skipped and does not count as a lost file.

**A second location.** A computer that is [allowed](../security.md#copies-of-the-backups) to keep copies downloads the newest backup automatically, after each one and once an hour, so that it catches up after it was off. Interrupted downloads resume. It keeps the last 14 copies and verifies them like the hub. The computer keeps 2 to 5 GB of its disk free and deletes older copies for that, but never the last two. If a content arrives corrupt, the hub verifies its file and creates a new backup immediately. `tsyn copies --export` creates the full backup file that `hub.sh restore` reads.

**A new server** restores that file, and all devices reconnect without manual steps, because the backup contains the ID of the hub, its key, all approvals, and the push tokens. A node stores the public key of its hub. If another device responds at the address of the hub, the node asks it to sign a challenge together with its Tailscale ID, and only connects if the key matches. The steps are in [backups.md](../backups.md#a-new-server), and `internal/hub/move_test.go` tests them.

## What is kept, and for how long

The hub has to run on a small server for years, so nothing in the database grows without a limit:

| Kind | Kept |
| --- | --- |
| Previews of files | with the file, on the disk, about 16 KB each |
| Output of agents | 90 days or the time in the settings. The session itself stays for a year |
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
go test -trimpath -run Room -v ./internal/agents ./internal/jobs ./internal/notifications
```

### On the other devices

Data that tsynapse writes on a computer or a phone is deleted automatically, too:

| Where | Kind | Kept |
| --- | --- | --- |
| Computer | `tsyn` | the current and the previous version, about 35 MB each |
| | Log of the node and of the desktop app | 1 MB each. The node also keeps the previous one |
| | Snapshots of a folder at the turns of an agent | the last 50 turns or about 64 MB in addition to the first snapshot, until the session is deleted |
| | Files given to an agent | until the session is deleted |
| | Pictures pasted into a terminal | 24 hours |
| | State of an agent in a terminal that waits or is done | until it continues, at most 7 days |
| | Worktree of an agent | with its session. One with changes stays until it is [surely done](agents.md#what-changed) |
| | Record of a removed worktree | 30 days, so that it can be restored |
| | Copies of the backups | the last 14 |
| | Files that another computer deleted in a synced folder | 30 days |
| | Installer of the desktop app, on Windows | until the app starts again |
| Phone | A downloaded update | until the next one, or until it is installed |
| | Shown messages, the first page of common lists, and the last 20 opened pull requests and lists of them | 7 days |
| | Drafts | 30 days |

The computer that builds the releases keeps the two newest archives.

## Problems

The hub checks itself every minute. Problems are shown under **Settings > Hub** and in a push message with instructions. A feature implements a `core.Check` that only reports its findings, and `care` decides about messages.

To write a check:

- **Report every subject that you checked,** also when it is fine. A subject that is no longer reported ends without a message.
- **`Keeps` is the hysteresis.** An existing problem stays open up to this level, so that a disk at the limit does not open and close the problem again and again.
- **`core.ErrTooEarly`** and any other error change nothing.
- **Pass complete sentences** to `wording.Say`, see [push messages](push.md). A title has at most 50 characters and an action 140, in every language. A test checks this.

How `care` processes findings:

- **Two consecutive checks** open or close a problem. A finding with `Sure` opens it immediately.
- **Each problem causes one message,** another one when it gets worse or after 7 days, and one when it is solved. An expiring key, and a computer that is too hot or offline (`Once`), cause no message after 7 days. A problem that returns within a day is only listed, unless it is urgent.
- **Messages about solved problems are removed from the phones.** Several problems at a time are combined into one message, an urgent one is sent separately.
- **A muted kind** is listed but never sent. The switches are under **Settings > Messages**.

| Kind | Reported when |
| --- | --- |
| `key` | the Tailscale key of a device expires in 14 days, 3 days or 1 day, or has expired. For the hub it is urgent, because it cannot send anything after that |
| `disk`, `computer-disk` | a disk is low or fills up fast, see below |
| `computer-heat` | the average CPU temperature reached its limit for 10 minutes: the critical value of the sensor, or otherwise 100 °C, on a Mac 110 °C. With low load, 15 °C below that is enough, because a broken fan is noticed there first |
| `computer-gone` | an always-on computer has been offline for 10 minutes, and nobody turned it off with tsynapse. The hub detects these computers: online for 95 percent of the last 7 days, with data for at least 3. `alwaysOn` in the settings of the device overrides this. It replaces the message "Now offline" for that computer |
| `place-offline` | all devices at one place, such as the home, [went offline together](devices.md#places) 5 minutes ago. It replaces the messages about each of them, and is as urgent |
| `files-folder` | the files directory cannot be opened, or belongs to another database |
| `push` | a push service rejects the hub or no longer knows an iPhone, or no message was delivered for 30 minutes and 5 attempts |
| `node-link` | a computer has been online for 30 minutes and its node is not connected |
| `not-back` | a computer restarted, and something that ran before does not run now, see [programs after a restart](devices.md#programs-after-a-restart) |
| `silent-phone` | a phone with battery sync is online and has sent no request for 12 hours |
| `tailnet` | Tailscale has not responded to the hub for 10 minutes |
| `backup` | the last one failed and there was no good one for 36 hours, or the test restore of the newest one failed |
| `backup-copies` | a computer that keeps copies got no new one for 7 days |
| `folders-apart` | a computer has not reached the others of a [synced folder](folders.md#whether-a-folder-is-in-sync) for a day, although all of them were on for the last hour |
| `agent-messages` | Claude Code or Codex sent a message type that the node [does not know](agents.md#when-claude-code-or-codex-change) |
| `restarts` | the hub started 3 times in 10 minutes without a user action |
| `hub-unwatched` | [monitoring of the hub](#when-the-hub-itself-is-away) is enabled, and no computer was available for it for an hour |

### Disk space

Every disk is checked in the same way (`diskspace`), on the hub and on the computers:

- **Free space:** less than 10 percent, but at least 5 GB and at most 20 GB, on a small disk a quarter of it. Below 2 GB on the hub it is urgent.
- **Trend:** at the rate of the last 6 hours the disk is full within a day, or at the rate of the last hour within 2 hours. A single large download does not count.

A computer measures the disk with the home folder, and on Windows also the system disk. **Linux in WSL also measures the Windows drive that contains its virtual disk.** Linux itself reports the maximum size of that file, so it can show hundreds of free GB until the drive is full and every program stops. If a computer goes offline with a full disk, the problem stays open for 3 days, because it may be the reason.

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

| Kind | Recorded when | Default |
| --- | --- | --- |
| `new-device` | Tailscale reports a device that the hub has never seen | message |
| `moved-name` | a device has the last name of another one, so that the name now leads to another computer | message |
| `unknown-login` | somebody logged in to a computer from an address that belongs to none of the devices, or one of your computers used a key there for the first time | message |
| `tunnel-login` | somebody logged in to a computer from itself, as with `ssh -R`. The real origin is unknown | message |
| `failed-logins` | at least 5 SSH logins from one local address failed within 10 minutes | message |
| `failed-logins-nearby` | fewer than 5 from each local address, one count per day. More than 50 cause one message per day, with the address if there was only one | message |
| `failed-logins-outside` | any other failed login, from the internet or from an unverified address, one count per day | listed |
| `known-login` | somebody logged in from another device of the tailnet | listed |
| `terminal-opened`, `phone-controlled`, `agent-used` | a device used a terminal, a phone or an agent, or joined a session of another device | listed |
| `kind-turned-off`, `kind-muted` | somebody reduced the setting of a kind. These two cannot be disabled | listed |

- **Each kind has three settings:** message, only listed, or off.
- **Repeated events within 24 hours are one row,** with a count and the first and last time. Logins from new addresses cause up to 3 messages a day per computer and kind.
- **The message is sent reliably once.** If it could not be queued, it is retried, also after a restart.
- **Attempts count.** A command to a phone is recorded before the node gets it, so a wrong PIN has a row. Requests that the hub rejects are only in the audit log.
- **Only actions of a device are recorded,** not scheduled runs and the workers of a manager.
- **A row shows two names if they differ,** the one in the hub and the one in the tailnet. Any device can set its name in the hub, so an unknown one could call itself "Laptop".
- **Each computer has a limit:** at most 20 rows with an address in 24 hours per kind. Further ones are combined into one row.

**Logins** are read from `systemd-logind`, currently only on Linux. This covers SSH, Tailscale SSH and everything else that opens such a session. It does not cover logins that started and ended while `tsyn` was not running, and those of an SSH server without PAM. The user name stays on the computer. An address is known if Tailscale assigned it to a device that was online then, or if it was the private address of a device at the same [place](devices.md#places). The public IPv4 address of the home alone counts as unknown, because all devices there share it.

**The SSH key identifies the computer behind a shared address.** The journal contains the fingerprint of the key that the SSH server accepted, and each node reports the fingerprints of its own keys: the `.pub` files in `~/.ssh` that have a private key next to them, which `tsyn` never opens. A login only counts as one from that computer if both match, the key and the public address from which Tailscale sees it at that time. So using a stolen key elsewhere causes a message, and so does a stranger at the same address. The first login with a key also causes a message. The login stays unknown without permission to read the journal, with a certificate, and with a key that only exists in an SSH agent.

**Failed logins** are read from the system journal, the only place that has them. `tsyn` does not change its permissions: it needs one of the groups `adm`, `systemd-journal` or `wheel`. `tsyn install` prints the command for that if the computer has an SSH server and the journal is not readable. The page shows which computer cannot see failed logins, also if the journal does not respond within 30 seconds. **Log injection is prevented.** Whoever tries to log in chooses the user name, and the SSH server writes it into its log lines and truncates them at 500 characters. The journal then removes trailing spaces and stores the original line in `SYSLOG_RAW`. So an address is only accepted at the fixed end of a line that has fewer than 390 characters and no `SYSLOG_RAW`. Other lines are counted without an address.

## Status of the hub

`GET /hub/status`, **Settings > Hub** and `hub.sh status` show the same data: versions, disk, sizes, push services and each device. The page omits the largest tables, and links to the backups. The hub generates the text for copying. It contains names of devices, but no address, login, chat message or notification. `hub.sh status` is an ordinary caller, so a hub computer with a tag that is not allowed is rejected like any other device.

The log of the hub contains the device and the app of each request, or the address if Tailscale does not know the caller. A request of more than 2 seconds is logged as a warning. Status 499 means that the client closed the connection before the response, for example because the page was closed. It is not an error of the hub. Docker deletes the log with its container, so `hub.sh` first saves its last 100,000 lines to `~/tsynapse/logs` and keeps two of these files.
