# Operation

How the hub is installed, updated and backed up, and how it looks after itself. [setup.md](../setup.md) is the guide for that, the reasons are in [operation.md](../decisions/operation.md) of the decisions.

## Installation and updates

- **A release is one archive** with the hub, the web app and `tsyn` for every system, made by `pnpm release` from a commit. The list of its programs is signed with a key that stays outside of the repository. The programs for macOS 12 come from the same source with the older modules in `server/monterey`.
- **The app for macOS may be older than the release,** because only a Mac can build it. It waits in `~/tsynapse/macos` with the signed list that it came with. `pnpm release --only-macos` adds a newer one while the hub runs.
- **The hub runs in Docker on the network of its host,** because it has to see the Tailscale address of every caller. It ends when that address or its name changes, or when Tailscale is silent for 20 seconds, and Docker starts it again with the present ones.
- **Its image comes from `docker import`.** Each `docker build` left about 1.6 GB in a cache that all projects on that computer share. Only the release that runs and the one before stay.
- **Postgres has no network.** The hub reaches it through a socket in a shared volume, with a password that the first install makes up.
- **`tsyn install`** sets up a systemd user unit, a launchd agent or a scheduled task. Doing it again updates the program and keeps the settings. When the hub is another device than before, the node loses `terminal`, `agent`, `notifications` and `files` until they are named again.
- **An installation asks the running node what would end,** such as agents, terminals and transfers. Then somebody chooses to wait, to end it now or to stop. The terminal or agent in which the command was typed is never waited for. Nothing new begins between the question and the new start.
- **An update of the hub** saves the data, runs `tsyn migrate` and then changes the version. When a step fails or is interrupted, `hub.sh` starts the old version again, with the saved data if the database had already changed.
- **Going back keeps the data,** because most migrations only add something. One that an older hub cannot live with writes its number into `breaking_migrations`, and the older hub then refuses that database.
- **Another major version of Postgres** cannot read the data of the one before. `hub.sh` refuses such a release. The first one that has it must bring its own way over.
- **An open page** loads itself again after an update, or offers it while something would be lost.

## Backups

- **What is in one:** the version, each table as compressed `COPY` text, and a checksum of each part. A complete file, as `tsyn backup` writes it, also has the content of every file.
- **The vault** is `.backups` in `TSYN_FILES_DIR`. A backup there names the contents by their SHA-256, and `contents/<sha256>` is a hard link to the file of the hub. So it costs nothing until the hub deletes that file.
- **A name without `.part` means complete.** Everything is written under another name, read again and compared, and only then renamed. What a crash left is removed the next time.
- **When:** at the chosen hours. One that was missed is made up for. After a failure the hub tries again after 10 and 30 minutes and then every 2 hours.
- **Checks:** new contents are read again at once, all others once a week. Once a week the newest backup is restored into a second database, which is deleted again. A damaged content is set aside, and the next backup saves it again if the hub still has it.
- **Room:** a backup leaves at least 512 MiB free, and uploads leave 1 GiB, so a disk that uploads filled still has room for one. When it does not fit, the oldest go, but never the last two good ones, and never the last one from before an update until it is 14 days old.
- **A restore** fills a second database, checks everything, migrates it, and only then swaps the two by name. A backup of an older version works. In one of a newer version, what this hub does not know is left out and named.
- **[Previews of files](files.md)** never stop anything. A lost one is left out and is not counted as a lost file.

**A second place.** A computer that was [allowed](../security.md#copies-of-the-backups) to keep copies fetches the newest backup by itself, after each one and once an hour, so one that was off catches up. It goes on where a broken connection ended. The last 14 stay and are read again like those of the hub. The computer keeps 2 to 5 GB of its disk free and gives up older copies before that, but never the last two. When a content arrives damaged, the hub reads it again and makes a new backup at once. `tsyn copies --export` makes the complete file that `hub.sh restore` takes.

**A new server** gets that file, and all devices come back without a visit to each one, because the backup has the id of the hub, its key, what was allowed, and the push tokens. A node remembers the public key of its hub. When another device answers at the address of the hub, the node asks it to sign a challenge together with its Tailscale id, and links only when the key is the known one. The way is in [setup.md](../setup.md#a-new-server), and `internal/hub/move_test.go` goes it.

## What is kept, and for how long

The hub has to fit on a small server for years, so nothing in the database grows without an end:

| Kind | Kept |
| --- | --- |
| Previews of files | with the file, on the disk, about 16 KB each |
| Output of agents | 90 days or the time in the settings. The session itself stays for a year |
| Notifications | 30 days, or `TSYN_NOTIFICATION_RETENTION` |
| Audit log | 180 days |
| Security events | 180 days after the last time. What repeats is one row a day |
| Runs of schedules | the newest 200 entries of each. Older runs that ended the same way are one entry |
| State of a computer | 7 days, one entry a minute |
| Programs of a computer | the last list, until a year after its last answer |
| Log of changes of Postgres | at most 128 MB |
| Logs of the containers | at most 5 files of 10 MB each |

With 300 notifications a day, 30 agents a month and 1,500 files that is about 25 MB, and 24 MB of previews beside it. The text of an edit is stored once, as the diff. **Settings > Hub** shows the sizes. Three tests fail when a row takes much more room than today, and print the sizes:

```
go test -run Room -v ./internal/agents ./internal/jobs ./internal/notifications
```

## Problems

The hub looks after itself every minute. What it finds is under **Settings > Needs attention** and in a push message that says what to do. A feature hands over a `core.Check` that only says what it sees, and `care` alone decides what is told.

For whoever writes a check:

- **Name every subject you looked at,** also when all is well. One that is no longer named ends without a word.
- **`Keeps` is the distance from the limit.** A known problem stays up to this level, so a disk at the limit does not come and go.
- **`core.ErrTooEarly`** and any other error change nothing.

What `care` does with it:

- **Two looks in a row** open a problem or end it. A finding that is `Sure` opens it at once.
- **Each is told once,** again when it gets worse or after 7 days, and once more when it is over. One that returns within a day is only listed, unless it is urgent.
- **What is over leaves the phones.** Several at a time make one message, an urgent one comes alone.
- **A muted kind** is listed and never told.

| Kind | Found when |
| --- | --- |
| `key` | the Tailscale key of a device ends in 14 days, 3 days or 1 day, or has ended. That of the hub is urgent, because afterwards it cannot send anything |
| `disk`, `computer-disk` | a disk is low or fills up fast, see below |
| `files-folder` | the folder for files cannot be opened, or belongs to another database |
| `push` | a push service refuses the hub or no longer knows an iPhone, or no message got through for 30 minutes and 5 tries |
| `node-link` | a computer has been online for 30 minutes and its node is not linked |
| `silent-phone` | a phone with battery sync is online and has not called for 12 hours |
| `tailnet` | Tailscale has told the hub nothing for 10 minutes |
| `backup` | the last one failed and there was no good one for 36 hours, or the newest could not be restored in a trial |
| `backup-copies` | a computer that keeps copies got no new one for 7 days |
| `folders-apart` | a computer has not reached the others of a [synced folder](folders.md#whether-a-folder-is-in-sync) for a day, although all of them were on for the last hour |
| `agent-messages` | Claude Code or Codex sent a kind of message that the node [does not know](agents.md#when-claude-code-or-codex-change) |
| `restarts` | the hub started 3 times in 10 minutes and nobody asked for it |

### Room on the disks

Every disk is weighed in the same way (`diskspace`), that of the hub and those of the computers:

- **What is left:** less than 10 percent, but at least 5 GB and at most 20 GB, on a small disk a quarter of it. Below 2 GB on the hub it is urgent.
- **How fast it goes:** at the pace of the last 6 hours the disk is full within a day, or at that of the last hour within 2 hours. One large download does not count.

A computer measures the disk with the home folder, and on Windows also the one with the system. **Linux inside WSL also measures the drive of Windows that holds its disk file.** Linux itself shows the size that the file may grow to, so it can report hundreds of free GB until the drive is full and every program stops. When a computer goes off with a full disk, the problem stays for 3 days, because it may be the reason.

## Security events

What happened to the devices that matters for their security is a short list, `GET /security-events`. It is not a copy of a log. `core.Security` takes what a feature noticed, and `security` alone decides whether it is stored, joined or told.

- **What happens again within 24 hours is one row:** the same kind, about the same device, with the same other device or address. The row has the number and the first and the last time, and the list is sorted by the last one. So something that happens every minute is one row a day and one message.
- **Each kind has a choice,** `PATCH /security-kinds/{kind}`: `off` stores nothing, `list` only stores, `message` also tells. The switch for alerts about devices does not matter here. A hub whose owner had turned those off starts with `list` for new devices.
- **Several at a time** make one message with their titles, at most 10 of them.
- **Logins from a new source ring each time, up to 3 times in 24 hours** for each computer and kind, and the same source once. The third message says that further ones are only in the list. Several that are reported together make one message, with their number and some of the addresses. A login through a tunnel rings once.
- **Slow guessing nearby rings once in 24 hours,** when the failed logins that are only a few from each address add up to more than 50. The message names the address when it was only one.
- **It is told once, and not forgotten before.** The row itself says that a message is owed (`is_owed`). One that could not be handed over is tried again every 5 minutes and after a restart, until the kind is no longer to be told.
- **What happened at one moment is stored together or not at all.** `Note` answers whether it was stored, for a feature that can bring it again.
- **One at a time changes the list,** and nobody waits for that longer than a few seconds. `NoteUse`, for what the owner does with a tap, does not wait at all: it writes beside the command, also when the app hangs up, and the hub finishes that before it ends.

| Kind | Noted when | At first |
| --- | --- | --- |
| `new-device` | Tailscale names a device whose id the hub has never seen. A device that was away and comes back is not new. One that came while the hub was off is noted at its next start. The devices of the first sync of a hub are not | `message` |
| `moved-name` | a device has a name in the tailnet that another device had last. It takes the place of `new-device`. Whoever uses the name, for example for `ssh`, reaches another computer | `message` |
| `unknown-login` | somebody logged in to a computer from an address that is none of the devices, or that the computer does not name | `message` |
| `tunnel-login` | somebody logged in to a computer from that computer itself, over `127.0.0.1` or its own address. A tunnel such as `ssh -R` looks like this, so nobody sees where it really came from. So does a program on the computer, and a computer whose Tailscale runs without a network card of its own (`--tun=userspace-networking`) | `message` |
| `failed-logins` | at least 5 logins over SSH from one address of the tailnet or a private network failed within 10 minutes | `message` |
| `failed-logins-nearby` | other logins over SSH from the tailnet or a private network failed, fewer than 5 at a time from each address. It is one number a day for each computer, and only one above 50 sends a message | `message` |
| `failed-logins-outside` | any other login over SSH failed, from the internet or from an address that is not certain. It is one number a day for each computer | `list` |
| `known-login` | somebody logged in to a computer from another device of the tailnet | `list` |
| `terminal-opened` | a terminal of a computer was opened, or a device joined one that another device had opened | `list` |
| `phone-controlled` | a phone got a command, keys, a tap or an action on an app over ADB, or its screen or a live view was opened, or joined by another device. Reading a state, the battery or the list of its apps does not count | `list` |
| `agent-used` | an agent was started, got a message, or one of its requests was answered. Also when a waiting message got another text, when the agent may do more than before, and when a schedule for an agent was made, changed or started by hand | `list` |
| `kind-turned-off`, `kind-muted` | somebody chose `off` for a kind, or `list` for one that sent a message. The row names the kind and the device. These two are always noted, so they are not among the kinds to choose from, and they never send a message | always listed |

- **Each kind can be told, only listed or off.**
- **What happens again within 24 hours is one row,** with its number and the first and last time. Logins from new addresses ring up to 3 times a day for each computer and kind.
- **It is told once, and not forgotten before.** A message that could not be handed over is tried again, also after a restart.
- **What may have arrived counts.** A command to a phone is noted before the computer gets it, so a wrong PIN has a row. What the hub refuses is only in the audit log.
- **Only what a device asked for is a use.** Runs by the clock and the workers of a manager are none.
- **A row has two names where they differ,** the one in the hub and the one in the tailnet. Any device can give itself a name in the hub, so a stranger could be called "Laptop" there.
- **A computer can only fill its own part:** at most 20 rows with an address in 24 hours for each kind. Further ones share one row.

**A use names the device that it came from.** `core.UseOf` takes it from the caller. Only what a device asked for is a use: a schedule, a worker of a manager and an agent that takes over at a limit are what the hub and the agents do by themselves. A refused or failed attempt is in the audit log only. A message about a use leaves out the device that did it.

**Logins come from the computers.** `node/logins` asks `systemd-logind` over the system bus which sessions began from another computer, and follows its signal for new ones. Every account may do that, and nothing has to be installed. It sees SSH, and what else opens such a session, for example Tailscale SSH. So far that is Linux only.

- A login has a service, an address and a time. The name of the account stays on the computer.
- What the hub has not heard waits in memory, at most 500 logins. When there are more, the oldest one goes whose address came again later, so a flood does not push out a rare one.
- When `tsyn` starts, it names the sessions that are open. The hub knows a login again by its time, so nothing counts twice.
- Not seen are logins that began and ended while `tsyn` was not running, and those of an SSH server without PAM.

**Failed logins** come from the system journal, the only place that has them. `node/logins` asks `journalctl` once a minute for the new lines of the SSH server.

- **Each wrong password counts,** and so does a connection that ended without a login and without a password. Somebody whose fourth key fits is no failure.
- **A line is only believed where a stranger cannot write.** Whoever tries to log in chooses the name and the service, and the SSH server writes both into its lines. So an address counts only at the fixed end of a line, or when it is the only one in it. A line such as `Disconnecting … Change of username` that names two is counted without an address.
- **A line that was cut has no address either.** The SSH server cuts each line at 500 characters, and one unusual sign in a name takes up to five. So a long name can push the real address off the end, and the line then ends with what the stranger wrote. The journal takes the spaces off its end, so a cut line can be shorter than 500 characters there. Two rules find it, and both count it without an address:
  - The journal keeps such a line as it came in `SYSLOG_RAW`, a field that no other line of the SSH server has.
  - The line has 390 or more characters. An older journal does not have the field, and no line that was cut is shorter: a name has at most 187 signs in it. A name that people use is far from that.
- The journal says itself that a line comes from a program of `root` with the name of the SSH server. No other program can write such a line.
- **Nothing is left out.** The node follows at most 1,000 addresses nearby. Then the one that was quiet for the longest gives way, and what it did is in the number. More than 500 numbers that wait for the hub become one for each hour.
- What a computer sees starts with `tsyn`. What the hub did not confirm is sent again with the same numbers, and the hub knows it by its last time, so nothing counts twice. One report spans at most an hour of each address.
- **Not every account may read the journal.** It takes one of the groups `adm`, `systemd-journal` or `wheel`, which the first account of most systems has. `tsyn` asks for no rights. `GET /security-watchers` says for each computer whether it sees logins and failed logins. The computer says so with every new link and when it changes. One without a journal does not see any.
- **A journal that gives no answer within 30 seconds is not seen either.** The computer says so and stops `journalctl`. After any failure of the journal it tries again after 2 minutes, then after twice as long each time, at most an hour, from the same place.

**Whose address it is** says `DeviceAt` of `devices`: an address that Tailscale gave to a device, or the private address of a device that is online at the same [place](devices.md#places) as the computer. So a login over the home network is known, too. A private address elsewhere, or of a device that is off, is unknown.

`Note` never stops its caller. When the list cannot be written, the log of the hub says so and the feature goes on.

## How the hub is doing

`GET /hub/status`, **Settings > Hub** and `hub.sh status` show the same: versions, disk, sizes, the last backup, the ways of push and each device. The text for copying is made by the hub and has names of devices, but no address, login, note or notification. `hub.sh status` asks as an ordinary caller, so a hub computer with a tag that is not allowed is refused like any other device.

The log of the hub names the device and the app of each request, or the address when Tailscale does not know the caller. A request of more than 2 seconds is a warning.
