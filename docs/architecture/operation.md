# Operation

How the hub is installed, updated and backed up, and how it looks after itself.

## Installation and updates

[setup.md](../setup.md) is the guide. This is how the parts work together.

- **A release** is one archive with the hub, the web app and `tsyn` for every system, made by `pnpm release` from a commit. `deploy/release` reads from each macOS program which macOS it needs. The programs for macOS 12 come from the same source with the older modules in `server/monterey`. The list of programs is signed with a key that stays outside of the repository, and only the workflow on GitHub builds with `--unsigned`. `--install` sends the archive through `ssh` and runs `hub.sh install` there.
- **The app for macOS may be older than the release,** because only a Mac can build it. `~/tsynapse/macos` holds one with the signed list that it came with, and the hub reads that folder as `TSYN_MAC_APPS_DIR` at each request. `hub.sh install` fills it from the image of the version before when the new release has no app for macOS, and `pnpm release --only-macos` adds a newer one while the hub runs. The hub takes only apps for macOS from there, only when the release has none, and only when both lists are signed with the same key. The updater and the install script get it with its own version, signature and checksum.
- **The hub** runs in Docker on a Linux computer. It shares the network of its host, because it has to see the Tailscale address of every caller, and it asks the Tailscale of the host through its socket. It opens one port, on the Tailscale address only. With `TSYN_LISTEN=tailscale:7420` it finds that address itself, and it ends when the address or the name changes or when Tailscale does not answer for 20 seconds. Docker then starts it again with the present ones.
- **The image of the hub** is made without `docker build`, because each build left about 1.6 GB in the build cache, which all projects on that computer share. `deploy/image.sh` starts the Postgres image, which the hub needs anyway, puts the programs, the web app and the certificates into one folder there and hands it to `docker import`. The settings of the image are in `deploy/image.conf`. After an update only the release that runs and the one before stay. Images that lost their name are found by the label `tsynapse=hub`, so nothing of another project is touched. When Docker cannot remove an old version, the update goes on and the next one tries again.
- **Postgres** has no network. The hub reaches it through a socket in a volume that both share, with a password that the first install makes up.
- **A new computer** gets the install script from the hub, `GET /api/v1/install.sh` or `install.ps1`. The script picks the program by system, processor and version of macOS, checks its SHA-256 and starts `tsyn install`.
- **`install.sh`** in the root of the repository is the source of the command for a release on GitHub. `pnpm release --publish` fills in the version and the keys and puts it there with the programs, the apps, the archive of the hub and their signed list. `--dry-run` builds the same, publishes nothing and says which files there would be. They stay in `deploy/dist/github-<version>`, and `TSYNAPSE_DOWNLOADS` lets the script take them from another place, for a trial. It looks for a hub up to four times within some seconds before it says that there is none, because a tailnet that was just connected needs a moment, and a second hub would be a trap. What it checks is in [security.md](../security.md#the-command-from-github).
- **`tsyn install`** copies the program, writes `node.env` and sets up a systemd user unit, a launchd agent or a scheduled task that runs `tsyn node --settings node.env`. Then it reads the log of the node until the node is linked or 30 seconds are over, 90 on Windows. The node always writes that line, whatever `TSYN_LOG_LEVEL` says. Doing it again updates the program and keeps the settings. When the hub is another device than before, the node loses `terminal`, `agent`, `notifications` and `files` until they are named again.
- **An installation asks the node before it starts it again** (`install/at_work.go`). A running node has a page on loopback (`node/bell`), and `node.bell` in the settings folder names its address and a token. `POST /work` lists what a new start would end: agents that work, wait for an answer or have something in the background, terminals and commands that end with the node, phones that are shown live, files and copies on their way. `PUT /work` closes the door of the node when that list is empty, so nothing begins between the question and the new start. The door stays closed only while this request is open. When the installation fails or is stopped, the request ends and the node goes on.
  - The agent or the terminal in which the command was typed is named, but never waited for. The agent is known by `AGENT_SESSION_ID`, and a shell that ends with the node has `TSYN_TERMINAL_ENDS_WITH_NODE`.
  - A request of the hub that is under way, such as somebody who reads a session live, holds the installation up for 10 seconds at most.
  - A node from before this has no such page. The lock of the node says that it runs, and the command then says that it cannot know what would end.
- **An update** of the hub stops it, saves the data, prepares the database with `tsyn migrate` and then changes the version. When a step fails or is interrupted, `hub.sh` starts the old version again, with the saved data if the new one had already changed the database. A hub refuses a database with a migration that it does not know when the table `breaking_migrations` names it, or when the database lacks a migration that the hub does know. Any other unknown migration only added something, so `hub.sh back` keeps the data.
- **Another major version of Postgres** cannot read the data of the one before, and its image would start an empty database beside it. `hub.sh install` and `hub.sh back` therefore compare `compose.yml` of both releases before they stop anything, and refuse when the number differs. A release with a newer Postgres has to bring its own way over, and only then change this check.
- **An open page** remembers the release that the first `ready` of the events named. When a later one differs, the page loads itself again, or offers it while something would be lost. A script of a screen that is gone leads to the same, once the hub answers. The apps for the phone and the desktop bring their own files. They look for a new version of themselves instead.
- **A backup** is a tar file: the tables as `COPY` text, the files, and a checksum of each part at the end. Tables and the list of files come from one snapshot. A restore fills a second database with the schema that the backup had, checks everything, migrates it, and only then swaps the databases by name. A backup from an older version works. One from a newer version follows the rule for the database above, and tables and columns that this version does not know are left out and named. So a hub that went back can still restore its own backups, and the newer version adds the tables again when it returns.

## Backups

`backup` writes and reads them, `backups` decides when, and `hub.sh` uses the same code through `tsyn`.

- **What is in one:** `backup.json` with the version and the schema, each table as compressed `COPY` text, and a checksum of each part at the end. A complete file, as `tsyn backup` writes it, also has the content of every file and of every attachment of an agent session. The older format without compression still works.
- **The vault** is `.backups` in `TSYN_FILES_DIR`. A backup there has no contents but a list of them with their SHA-256. `contents/<sha256>` is a hard link to the file of the hub, so it costs nothing until the hub deletes that file, and it is a copy where the disk knows no links. Content of an unfinished upload is left out, because its sender still has it. The [previews of files](files.md) are in the list too, marked with `preview`.
- **A name without `.part` means complete.** A backup is written under another name, brought to the disk, read again and compared, and only then renamed. The same goes for each content. What a crash left behind is removed the next time. One lock file keeps the hub and `hub.sh` from working on the vault at once.
- **When:** `backups` looks every 5 minutes, the first time 5 minutes after the start. A backup is due when the last good one is older than the last chosen hour, so a night that the hub was off is made up for. After a failure it tries again after 10 minutes, 30 minutes and then every 2 hours.
- **Checks:** new contents are read again at once and all others once a week, a part each night. A damaged content is set aside, and the next backup saves it again if the hub still has it. A backup that is damaged no longer counts. Once a week the newest one is restored into the database `<name>_trial`, which is deleted again.
- **A preview never stops anything.** One that is lost or damaged is left out of a backup, a copy, an export or a restore, and is not counted as a lost file.
- **Room:** a backup leaves at least 512 MiB of the disk free. Uploads leave 1 GiB, so a disk that uploads filled still has room for one. If it does not fit, the oldest ones go, but never the last two good ones, and never the last one from before an update until it is 14 days old.
- **An update** saves into the vault too, so the hub stands still only while the database is copied.

**A second place.** `node/copies` runs on a computer that somebody [allowed](../security.md#copies-of-the-backups) to keep copies. It pulls, so a computer that was off for days catches up by itself.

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
3. When another device answers at the address of the hub, the node asks it for a proof. If the key is the known one and the signed id is the one that Tailscale names for that connection, the node remembers the new device beside the old one and links. [security.md](../security.md#nodes) says what this protects from.

`TSYN_HUB_DEVICE` and the settings of the desktop app stay as they are, and `tsyn install` takes the new device for the same hub. The way is in [setup.md](../setup.md#a-new-server), and `internal/hub/move_test.go` goes it from the copy to the linked node.

## What the data costs

The hub has to fit on a small server for years, so nothing in the database grows without an end:

| Kind | Kept | Takes |
| --- | --- | --- |
| Previews of files | with the file | about 16 KB each on the disk, once for the hub and all its backups. In the database about 200 bytes each, and as much in every kept backup |
| Output of agents | 90 days | about 1.6 KB for an edit of 1 KB |
| Notifications | 30 days | about 0.6 KB each |
| Audit log | 180 days | |
| Security events | 180 days after the last time | one row a day for what repeats, and for logins at most 20 addresses a day for each computer and kind |
| Which logins the hub has noted | 7 days, at most the newest 20,000 of each computer | about 0.2 KB each |
| Runs of schedules | the newest 200 entries of each schedule | |
| State of a computer | 7 days, one entry a minute, at most 200,000 for all computers | about 1.6 MB for each computer |
| Programs of a computer | the last list, until a year after its last answer | a few KB for each computer |

With 300 notifications a day, 30 agents a month and 1,500 files, that is about 25 MB, and 24 MB of previews beside it. Measured with 1,500 previews of 17 KB: moving them out of the database made it 29 MB smaller, and each kept backup takes 0.7 MB instead of 28 MB.

- **Runs that ended the same way are one entry.** The newest 50 runs of a schedule stay as they are. An older one joins the entry before it when both have the same end, the same message and the same reason to start. The entry has the number of runs and the time of the first and the last one, so a failure and the recovery after it stay visible one by one.
- **The text of an edit is stored once.** An agent sends it with the tool, so that a request can show it, and again as the diff of the result. When the diff is stored, the hub keeps only the first line of the tool, which is the path (`agents/edit_text.go`). An edit that failed, or that has a file without a diff, keeps its text. This made an edit a third smaller and its part of a backup a quarter. Edits from before stay as they are until their 90 days are over.
- **The log of changes** of Postgres is limited to 128 MB with `max_wal_size` and rests at 32 to 64 MB. By default it may grow to 1 GB. A large import can pass the limit for a moment, and then Postgres writes its data more often.
- **The logs of the containers** have at most 5 files of 10 MB each, which Docker compresses.

**Settings > Hub** shows the sizes of a hub. Three tests fail when a row takes much more room than today, and they print the sizes:

```
go test -run Room -v ./internal/agents ./internal/jobs ./internal/notifications
```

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
| `disk` | the disk of the hub has less than 10 percent free, but at least 5 GB and at most 20 GB, on a small disk a quarter of it. Below 2 GB it is urgent. The hub measures the disk with its files. If the database is on another disk, it does not see that one. It also counts how fast the room goes, see below |
| `computer-disk` | a disk of a computer is as low as that of the hub would be, or fills up as fast. It is never urgent. Of the computer that the hub runs on only the drive of Windows below counts, because `disk` is about the rest |
| `files-folder` | the folder for files cannot be opened, or it belongs to another database |
| `push` | A Bark server no longer knows an iPhone. Firebase, ntfy or a Bark server refuses the key of the hub, no message got through for 30 minutes and 5 tries, or the credentials folder holds several keys. Every 6 hours without a message the hub signs in to Google to find out. A device without a token and a message that is refused for its content say nothing about the way |
| `node-link` | a computer has been online for 30 minutes and its node is not linked. A computer that is off is no problem |
| `silent-phone` | an Android phone with battery sync has been online for 2 hours and has not called the hub for 12 hours. When it last called is only in memory, so after a start of the hub the 12 hours begin again |
| `tailnet` | Tailscale on the hub has not told the hub about the devices for 10 minutes |
| `backup` | the last backup failed and there was no good one for 36 hours, or a trial could not restore the newest one |
| `backup-copies` | a computer that is allowed to keep copies of the backups got no new one for 7 days |
| `folders-apart` | a computer has not reached the others of a synced folder for a day, and all of them were on for the last hour. A computer that is off is no problem. While nobody has the page open, the hub asks every 30 minutes |
| `agent-messages` | Claude Code or Codex sent a kind of message in the last 7 days that the node does not know. It ends when the computer runs a node that knows it. It is one problem for each program, with its version, the computers and the names |
| `restarts` | the hub started 3 times in 10 minutes and nobody asked for it. The table `hub_starts` keeps the last 100 starts and why each one ended. It is over after an hour |

### Room on the disks

`diskspace` weighs every disk in the same way, that of the hub and those of the computers, by two things:

- **What is left:** the limits in the table.
- **How fast it goes:** at the pace of the last 6 hours the disk is full within a day, or at the pace of the last hour within 2 hours. The pace is the middle one of three equal parts of that time, and never more than the last part. So a large download or one build does not count, and what stopped is no problem any more. The node and the hub have the numbers of the last 6 hours in memory, so after a start it takes an hour or 6 until the pace counts.

`node/room` finds the disks by itself and measures them every 5 minutes:

- **Everywhere** the disk with the home folder, where agents, downloads and updates write.
- **On Windows** also the drive with the system, when that is another one.
- **In Linux inside WSL** also the drive of Windows that holds its disk file. Linux shows the size that the file may grow to, not what the drive has left, so it can report hundreds of free GB until the drive is full and every program stops. The registry of Windows says which drive it is, and without an answer it is `C:`. A drive that is not mounted in Linux cannot be measured.
- **On a Mac** that seems low, macOS is asked how much it can free by itself.

The hub keeps the last report of each computer in its row in `nodes`. When a computer goes off with a full disk, the problem stays for 3 days, because it may be the reason. `GET /nodes` has it as `disks`, and the page of a computer shows it under **Free room**, with the age when it is older than 2 hours. The disk of the computer that the hub runs on is there too, but only `disk` warns about it.

## Security events

What happened to the devices that matters for their security is a short list, `GET /security-events`. It is not a copy of a log. `core.Security` takes what a feature noticed, and `security` alone decides whether it is stored, joined or told.

- **What happens again within 24 hours is one row:** the same kind, about the same device, with the same other device or address. The row has the number and the first and the last time, and the list is sorted by the last one. So something that happens every minute is one row a day and one message.
- **Each kind has a choice,** `PATCH /security-kinds/{kind}`: `off` stores nothing, `list` only stores, `message` also tells. The switch for alerts about devices does not matter here. A hub whose owner had turned those off starts with `list` for new devices.
- **Several at a time** make one message with their titles, at most 10 of them.
- **Logins from a new source ring each time, up to 3 times in 24 hours** for each computer and kind, and the same source once. The third message says that further ones are only in the list. Several that are reported together make one message, with their number and some of the addresses. A login through a tunnel rings once.
- **It is told once, and not forgotten before.** The row itself says that a message is owed (`is_owed`). One that could not be handed over is tried again every 5 minutes and after a restart, until the kind is no longer to be told.
- **What happened at one moment is stored together or not at all.** `Note` answers whether it was stored, for a feature that can bring it again.
- **One at a time changes the list,** and nobody waits for that longer than a few seconds. `NoteUse`, for what the owner does with a tap, does not wait at all: it writes beside the command, also when the app hangs up, and the hub finishes that before it ends.

| Kind | Noted when | At first |
| --- | --- | --- |
| `new-device` | Tailscale names a device whose id the hub has never seen. A device that was away and comes back is not new. One that came while the hub was off is noted at its next start. The devices of the first sync of a hub are not | `message` |
| `moved-name` | a device has a name in the tailnet that another device had last. It takes the place of `new-device`. Whoever uses the name, for example for `ssh`, reaches another computer | `message` |
| `unknown-login` | somebody logged in to a computer from an address that is none of the devices, or that the computer does not name | `message` |
| `tunnel-login` | somebody logged in to a computer from that computer itself, over `127.0.0.1` or its own address. A tunnel such as `ssh -R` looks like this, so nobody sees where it really came from. So does a program on the computer, and a computer whose Tailscale runs without a network card of its own (`--tun=userspace-networking`) | `message` |
| `known-login` | somebody logged in to a computer from another device of the tailnet | `list` |
| `terminal-opened` | a terminal of a computer was opened, or a device joined one that another device had opened | `list` |
| `phone-controlled` | a phone got a command, keys, a tap or an action on an app over ADB, or its screen or a live view was opened, or joined by another device. Reading a state, the battery or the list of its apps does not count | `list` |
| `agent-used` | an agent was started, got a message, or one of its requests was answered. Also when a waiting message got another text, when the agent may do more than before, and when a schedule for an agent was made, changed or started by hand | `list` |
| `kind-turned-off`, `kind-muted` | somebody chose `off` for a kind, or `list` for one that sent a message. The row names the kind and the device. These two are always noted, so they are not among the kinds to choose from, and they never send a message | always listed |

The device sync finds the first two (`devices/unusual.go`), by comparing all devices that the hub has ever stored with the table `noted_names`: the names under which the feed knows them. A name gets there only after the feed has stored what it means. So when that fails, or the hub stops in between, the next sync brings it again, also for a device that is gone by then. A failure of the feed never stops the sync.

**A use names the device that it came from.** `core.UseOf` takes it from the caller. Only what a device asked for is a use: a run by the clock, a worker of a manager and an agent that takes over at a limit are what the hub and the agents do by themselves. A message about a use leaves out the device that did it.

**What may have arrived counts.** The note of a command to a phone begins right before the computer gets the command, so a wrong PIN has a row, and so has a caller that hangs up. A terminal and a screen are noted unless the computer said no. What the hub refuses, and what never leaves it, is in the audit log only.

**A row has two names where they differ:** the name in the hub, and in brackets the one in the tailnet. Any device can give itself a name in the hub, so a stranger could be called "Laptop" there.

**The device that opened a terminal is stored with it** (`terminals.opened_by`), so after a restart of the hub it still joins its own terminal without a row. A terminal from before this column has no such device, and each one that joins it is noted.

**Logins come from the computers.** `node/logins` asks `systemd-logind` over the system bus which sessions began from another computer, and follows its signal for new ones. Every account may do that, and nothing has to be installed. It sees SSH, and what else opens such a session, for example Tailscale SSH. So far that is Linux only.

- A login has a service, an address and a time. The name of the account stays on the computer.
- What the hub has not heard waits in memory, at most 500 logins. When there are more, the oldest one goes whose address came again later, so a flood does not push out a rare one.
- When `tsyn` starts, or the system bus does, it names the sessions that are open. The hub knows a login again by its computer, time, address and service (`security_logins`), before it asks whose address that is. So nothing counts twice, and a session that is still open does not turn into a stranger when its device sleeps.
- A login that began more than 7 days ago is not noted.
- Without `systemd-logind` the node tries again after 10 seconds, then after twice as long each time, at most an hour.
- Not seen are logins that began and ended while `tsyn` was not running, and those of an SSH server without PAM.

**A computer can only fill its own part of the list.** Any address may be invented, so a computer gets at most 20 rows with an address in 24 hours for each kind. Further ones share one row. It has one report at a time, of at most 100 logins.

**Whose address it is** says `DeviceAt` of `devices`:

- an address that Tailscale gave to a device,
- the private address of a device at the same [place](devices.md#places) as the computer, so a login over the home network is known, too,
- a public IPv6 address that Tailscale names for a device. The hub keeps those in memory and asks every minute.

The device has to be online, or was seen after the login. Every other address is unknown. That includes the public IPv4 address of the home, which all devices there share, and an IPv6 address that only counts at home (`fd…`, `fe80:…`), because Tailscale does not name those.

`Note` never stops its caller. When the list cannot be written, the log of the hub says so and the feature goes on.

## How the hub is doing

`GET /hub/status` has the version, the start, the disk with the files, what takes the room, the size of the database and its largest tables, the last backup, the state of each push way, the linked computers with their versions, and for each device its last request, battery and notifications. The app shows it under **Settings > Hub**.

- **`text` in the answer is made by the hub**, so the button in the app and `hub.sh status` give the same words. It has the names of devices, and no address, login, note or notification.
- **`tsyn status`** asks over the address the hub listens on, like `tsyn health`, but as an ordinary caller. A hub computer with a tag that is not in `TSYN_ALLOWED_TAGS` is refused like any other device, and `hub.sh status` says so.
- **What takes the room** is `storage`, by kind and with the indexes: what a feature has in its tables, the files, what only a backup still holds, and the log of changes that Postgres writes. `status/storage.go` says which table belongs to which kind. A new table without a line there counts as the database itself.
- **The last request of a device and the state of push** are in memory and start again with the hub.
- **The last backup** comes from whoever implements `status.Backups`. Without it the field is absent. `hub.sh status` names the newest file in its folder by itself.
- **The log** names the device and the app of each request, also when it was refused, and the address when Tailscale does not know the caller. Health checks that succeed are left out. A request of more than 2 seconds is a warning, unless it is a socket or moves more than 1 MiB.
