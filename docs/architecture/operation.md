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

- **A check names every subject it looked at**, a device or a part of the hub, also when all is well. `Level` 0 is well, and a higher number is worse. A subject that it no longer names ends without a word: a computer that was switched off, a device that left the tailnet.
- **`Keeps` is the distance from the limit.** A known problem stays up to this level although the finding alone would not start one, so a disk that is just at the limit does not come and go. A check also uses it after a start of the hub, while it cannot say yet that a known problem is over.
- **Two looks in a row** open a problem, and two end it. A finding that is `Sure` opens it at once.
- **Each problem is told once**, again when its level rises, and once more when it is over. One that stays is told again after 7 days, unless the kind is `Once`. That is a key, whose levels are the reminders, and a computer that is too hot or gone, because nothing changed. The table `problems` remembers it, so a restart repeats nothing.
- **What is over leaves the phones.** The word that a problem is over replaces the message about it. When several end together, or one ends without a word, the old messages are taken back.
- **A problem that returns within a day** is listed and not told again, unless it is urgent.
- **Several at a time** make one message with their titles. An urgent one always comes alone.
- **Muting** belongs to a kind, with `PATCH /problem-kinds/{kind}`. A muted problem is listed, has no message and does not count for the dot at Settings. The switch for alerts about devices does not matter here, because that is about coming and going.
- **`core.ErrTooEarly`** or any other error of a check changes nothing.

| Kind | Found when |
| --- | --- |
| `key` | the Tailscale key of a device ends in 14 days, 3 days or 1 day, or has ended. That of the hub is urgent, because afterwards the hub cannot send anything. Left out are devices that were not seen for 30 days and keys that ended more than 14 days ago |
| `disk` | the disk of the hub has less than 10 percent free, but at least 5 GB and at most 20 GB, on a small disk a quarter of it. Below 2 GB it is urgent. The hub measures the disk with its files. If the database is on another disk, it does not see that one. It also counts how fast the room goes, see below |
| `computer-disk` | a disk of a computer is as low as that of the hub would be, or fills up as fast. It is never urgent. Of the computer that the hub runs on only the drive of Windows below counts, because `disk` is about the rest |
| `computer-heat` | the processor of a computer was at its limit on average for 10 minutes: what its sensor calls critical, or else 100 °C, on a Mac 110 °C. With less than 30 percent to do, 15 °C below that is enough, because a fan that stands still shows there first. A processor that is made to work at 95 °C is no problem. The last 10 minutes are in memory, so after a start of the hub it takes that long |
| `computer-gone` | a computer that should be on has been gone for 10 minutes, and nobody turned it off with tsynapse. The hub finds out by itself which ones these are: at least 3 days of the 7 before it went are known, and it was on in 95 percent of their minutes. `alwaysOn` in the settings of the device says yes or no instead. It takes the place of "Now offline" for that computer, so one that only restarts makes no message. A hub that was off for more than 8 hours in a week no longer finds them by itself until those days are over |
| `files-folder` | the folder for files cannot be opened, or it belongs to another database |
| `push` | A Bark server no longer knows an iPhone. Firebase, ntfy or a Bark server refuses the key of the hub, no message got through for 30 minutes and 5 tries, or the credentials folder holds several keys. Every 6 hours without a message the hub signs in to Google to find out. A device without a token and a message that is refused for its content say nothing about the way |
| `node-link` | a computer has been online for 30 minutes and its node is not linked. A computer that is off is no problem |
| `silent-phone` | an Android phone with battery sync has been online for 2 hours and has not called the hub for 12 hours. When it last called is only in memory, so after a start of the hub the 12 hours begin again |
| `tailnet` | Tailscale on the hub has not told the hub about the devices for 10 minutes |
| `backup` | the last backup failed and there was no good one for 36 hours, or a trial could not restore the newest one |
| `backup-copies` | a computer that is allowed to keep copies of the backups got no new one for 7 days |
| `agent-messages` | Claude Code or Codex sent a kind of message in the last 7 days that the node does not know. It is one problem for each program, with its version, the computers and the names |
| `restarts` | the hub started 3 times in 10 minutes and nobody asked for it. The table `hub_starts` keeps the last 100 starts and why each one ended. It is over after an hour |

### Room on the disks

Every disk is weighed in the same way (`diskspace`), that of the hub and those of the computers:

- **What is left:** less than 10 percent, but at least 5 GB and at most 20 GB, on a small disk a quarter of it. Below 2 GB on the hub it is urgent.
- **How fast it goes:** at the pace of the last 6 hours the disk is full within a day, or at that of the last hour within 2 hours. One large download does not count.

A computer measures the disk with the home folder, and on Windows also the one with the system. **Linux inside WSL also measures the drive of Windows that holds its disk file.** Linux itself shows the size that the file may grow to, so it can report hundreds of free GB until the drive is full and every program stops. When a computer goes off with a full disk, the problem stays for 3 days, because it may be the reason.

## Security events

What happened to the devices that matters for their security is a short list. It is no copy of a log, and it never refuses anything. A feature says what it noticed, and `security` alone decides whether it is stored, joined or told. In the app it is **Settings > Security**. A row opens its device, and **What is noted** there has the choice for each kind and what each computer can notice. The app does not keep the list for a hub that is away, because it has addresses.

| Kind | Noted when | At first |
| --- | --- | --- |
| `new-device` | Tailscale names a device that the hub has never seen | told |
| `moved-name` | a device has the name that another one had last, so whoever uses the name reaches another computer | told |
| `unknown-login` | somebody logged in to a computer from an address that is none of the devices | told |
| `tunnel-login` | somebody logged in to a computer from itself, as through `ssh -R`. Nobody sees where it really came from | told |
| `failed-logins` | at least 5 logins over SSH from one address nearby failed within 10 minutes | told |
| `failed-logins-nearby` | fewer than 5 from each address nearby, one number a day. More than 50 are told once a day, with the address when it was only one | told |
| `failed-logins-outside` | any other failed login, from the internet or from an address that is not certain, one number a day | listed |
| `known-login` | somebody logged in from another device of the tailnet | listed |
| `terminal-opened`, `phone-controlled`, `agent-used` | a device used a terminal, a phone or an agent, or joined another one's | listed |
| `kind-turned-off`, `kind-muted` | somebody chose to hear less of a kind. Nobody can turn these two off | listed |

- **Each kind can be told, only listed or off.**
- **What happens again within 24 hours is one row,** with its number and the first and last time. Logins from new addresses ring up to 3 times a day for each computer and kind.
- **It is told once, and not forgotten before.** A message that could not be handed over is tried again, also after a restart.
- **What may have arrived counts.** A command to a phone is noted before the computer gets it, so a wrong PIN has a row. What the hub refuses is only in the audit log.
- **Only what a device asked for is a use.** Runs by the clock and the workers of a manager are none.
- **A row has two names where they differ,** the one in the hub and the one in the tailnet. Any device can give itself a name in the hub, so a stranger could be called "Laptop" there.
- **A computer can only fill its own part:** at most 20 rows with an address in 24 hours for each kind. Further ones share one row.

**Logins** come from `systemd-logind`, so far only on Linux. It sees SSH, Tailscale SSH and what else opens such a session. Not seen are logins that began and ended while `tsyn` was not running, and those of an SSH server without PAM. The name of the account stays on the computer. An address is known when Tailscale gave it to a device that was online then, or when it was the private address of a device at the same [place](devices.md#places). The public IPv4 address of the home counts as unknown, because all devices there share it.

**Failed logins** come from the system journal, the only place that has them. `tsyn` asks for no rights: it takes one of the groups `adm`, `systemd-journal` or `wheel`, and the computer says when it cannot see them, also when the journal gives no answer within 30 seconds. **A line is only believed where a stranger cannot write.** Whoever tries to log in chooses the name, and the SSH server writes it into its lines and cuts them at 500 characters. The journal then takes the spaces off the end and keeps the line as it came in `SYSLOG_RAW`. So an address counts only at the fixed end of a line that has fewer than 390 characters and no `SYSLOG_RAW`. Others are counted without one.

## How the hub is doing

`GET /hub/status`, **Settings > Hub** and `hub.sh status` show the same: versions, disk, sizes, the last backup, the ways of push and each device. The text for copying is made by the hub and has names of devices, but no address, login, note or notification. `hub.sh status` asks as an ordinary caller, so a hub computer with a tag that is not allowed is refused like any other device.

The log of the hub names the device and the app of each request, or the address when Tailscale does not know the caller. A request of more than 2 seconds is a warning.
