# Operation

How the hub is installed, updated and backed up, and how it looks after itself. [setup.md](../setup.md), [updates.md](../updates.md) and [backups.md](../backups.md) are the guides for that, the reasons are in [operation.md](../decisions/operation.md) of the decisions.

## Installation and updates

- **A release is one archive** with the hub, the web app and `tsyn` for every system, made by `pnpm release` from a commit of `main` on which `pnpm verify --all` passed. The list of its programs is signed with a key that stays outside of the repository. The programs and the Android app lie packed in it and on the hub, which unpacks them only for a client that does not take gzip. The programs for macOS 12 come from the same source with the older modules in `server/monterey`.
- **The app for macOS may be older than the release,** because only a Mac can build it. It waits in `~/tsynapse/macos` with the signed list that it came with. `pnpm release --only-macos` adds a newer one while the hub runs.
- **The hub runs in Docker on the network of its host,** because it has to see the Tailscale address of every caller. It ends when that address or its name changes, or when Tailscale is silent for 20 seconds, and Docker starts it again with the present ones.
- **Its image comes from `docker import`.** Each `docker build` left about 1.6 GB in a cache that all projects on that computer share. Only the release that runs and the one before stay.
- **Postgres has no network.** The hub reaches it through a socket in a shared volume, with a password that the first install makes up.
- **`tsyn install`** sets up a systemd user unit, a launchd agent or a scheduled task. Doing it again updates the program and keeps the settings. When the hub is another device than before, the node keeps only `battery`. Everything else and its folders are gone until they are named again, and the command says what is off.
- **An installation asks the running node what would end,** such as agents, terminals and transfers. Then somebody chooses to wait, to end it now or to stop. The terminal or agent in which the command was typed is never waited for. Nothing new begins between the question and the new start.
- **An update of the hub** saves the data, runs `tsyn migrate` and then changes the version. When a step fails or is interrupted, `hub.sh` starts the old version again, with the saved data if the database had already changed.
- **Going back keeps the data,** because most migrations only add something. One that an older hub cannot live with writes its number into `breaking_migrations`, and the older hub then refuses that database.
- **Another major version of Postgres** cannot read the data of the one before. `hub.sh` refuses such a release. The first one that has it must bring its own way over.
- **A new Android app** reaches the other phones only after one of them has tried it (`internal/apptrials`). With every look a phone says how its own app runs, and asks before it loads and before it installs. The order is a phone for tests, then any other one that was heard within a day, and the one that the owner carries last. 5 minutes on the screen or 12 hours without a fault are enough, and two faults end the trial with a message. The hub stores that first, and a message that the queue does not take goes out with the next report of a phone, also after a restart. A fault is an end that Android calls a crash, no answer or a failed start, or a page that could not be shown. Below Android 11 nobody knows the ends, so such a phone tries nothing.
- **A phone that takes the new app and does not say a word** counts as a failure 12 hours after its turn began, or 2 hours after the last install when that is later, because an app that cannot start cannot say so. The others keep their version and one message names the phone. When it is heard again, the trial begins anew.
- **A turn without an end** goes to the next phone alone after 12 hours, and when nobody takes a turn for 12 hours, the first phone that asks gets it. A phone whose own app failed twice, the last time within the hour, does not wait for the trial, but it does not take a version that failed on another phone either. When its app ends twice within 10 minutes, it takes the newest one in any case, because nothing is left to lose. A hub that knows no trials holds nobody, and after any other error the phone asks again later. A press on the phone installs at once, and "Give it to all now" on the page of the hub ends the wait for all. With one phone nothing waits.
- **An open page** fetches the files of the new version one after another and stays usable meanwhile. Then it loads itself again, or offers it while something would be lost or when a file did not come.

## Backups

- **What is in one:** the version, each table as compressed `COPY` text, and a checksum of each part. A complete file, as `tsyn backup` writes it, also has the content of every file.
- **The vault** is `.backups` in `TSYN_FILES_DIR`. A backup there names the contents by their SHA-256, and `contents/<sha256>` is a hard link to the file of the hub. So it costs nothing until the hub deletes that file.
- **A name without `.part` means complete.** Everything is written under another name, read again and compared, and only then renamed. What a crash left is removed the next time.
- **When:** at the chosen hours. One that was missed is made up for. After a failure the hub tries again after 10 and 30 minutes and then every 2 hours.
- **Checks:** new contents are read again at once, all others once a week. Once a week the newest backup is restored into a second database, which is deleted again. A damaged content is set aside, and the next backup saves it again if the hub still has it.
- **Room:** a backup leaves at least 512 MiB free, and uploads leave 1 GiB, so a disk that uploads filled still has room for one. When it does not fit, the oldest go, but never the last two good ones, and never the last one from before an update until it is 14 days old.
- **A restore** fills a second database, checks everything, migrates it, and only then swaps the two by name. A backup of an older version works. In one of a newer version, what this hub does not know is left out and named. Rows that only the newer version allows come back too.
- **[Previews of files](files.md)** never stop anything. A lost one is left out and is not counted as a lost file.

**A second place.** A computer that was [allowed](../security.md#copies-of-the-backups) to keep copies fetches the newest backup by itself, after each one and once an hour, so one that was off catches up. It goes on where a broken connection ended. The last 14 stay and are read again like those of the hub. The computer keeps 2 to 5 GB of its disk free and gives up older copies before that, but never the last two. When a content arrives damaged, the hub reads it again and makes a new backup at once. `tsyn copies --export` makes the complete file that `hub.sh restore` takes.

**A new server** gets that file, and all devices come back without a visit to each one, because the backup has the id of the hub, its key, what was allowed, and the push tokens. A node remembers the public key of its hub. When another device answers at the address of the hub, the node asks it to sign a challenge together with its Tailscale id, and links only when the key is the known one. The way is in [backups.md](../backups.md#a-new-server), and `internal/hub/move_test.go` goes it.

## What is kept, and for how long

The hub has to fit on a small server for years, so nothing in the database grows without an end:

| Kind | Kept |
| --- | --- |
| Previews of files | with the file, on the disk, about 16 KB each |
| Output of agents | 90 days or the time in the settings. The session itself stays for a year |
| Messages of the chat | until somebody deletes them. Between two devices also until both have been out of the tailnet for 90 days |
| Notifications | 30 days, or `TSYN_NOTIFICATION_RETENTION` |
| Audit log | 180 days |
| Security events | 180 days after the last time. What repeats is one row a day |
| Runs of schedules | the newest 200 entries of each. Older runs that ended the same way are one entry |
| Runs of rules | the newest 20 of each and those of the last hour. Of a rule about home only the newest and those of the last hour |
| State of a computer | 7 days, one entry a minute |
| Programs of a computer | the last list, until a year after its last answer |
| Log of changes of Postgres | at most 128 MB |
| Logs of the containers | at most 5 files of 10 MB each |

With 300 notifications a day, 30 agents a month and 1,500 files that is about 25 MB, and 24 MB of previews beside it. The text of an edit is stored once, as the diff. **Settings > Hub** shows the sizes. Three tests fail when a row takes much more room than today, and print the sizes:

```bash
cd server
go test -trimpath -run Room -v ./internal/agents ./internal/jobs ./internal/notifications
```

### On the other devices

What tsynapse writes on a computer or a phone goes by itself, too:

| Where | Kind | Kept |
| --- | --- | --- |
| Computer | `tsyn` | this version and the one before, about 35 MB each |
| | Log of the node and of the desktop app | 1 MB each. The node keeps the full one before, too |
| | States of a folder at the turns of an agent | the last 50 turns or about 64 MB beside the first state, until the session is deleted |
| | Files given to an agent | until the session is deleted |
| | Pictures pasted into a terminal | 24 hours |
| | Note about an agent in a terminal that waits or is done | until it goes on, at most 7 days |
| | Worktree of an agent | with its session. One with changes stays until it is [surely done](agents.md#what-changed) |
| | Note about a worktree that was removed | 30 days, so it can come back |
| | Copies of the backups | the last 14 |
| | What another computer deleted in a shared folder | 30 days |
| | Installer of the desktop app, on Windows | until the app starts again |
| Phone | An app that was downloaded for an update | until the next one, or until it is installed |
| | Messages that it shows, the first page of the usual lists, and the last 20 opened pull requests and lists of them | 7 days |
| | Drafts | 30 days |

The computer that builds the releases keeps the two newest archives.

## Problems

The hub looks after itself every minute. What it finds is under **Settings > Hub** and in a push message that says what to do. A feature hands over a `core.Check` that only says what it sees, and `care` alone decides what is told.

For whoever writes a check:

- **Name every subject you looked at,** also when all is well. One that is no longer named ends without a word.
- **`Keeps` is the distance from the limit.** A known problem stays up to this level, so a disk at the limit does not come and go.
- **`core.ErrTooEarly`** and any other error change nothing.
- **Say whole sentences** with `wording.Say`, see [push messages](push.md). A title has room for 50 letters and an action for 140, in every language. A test measures them.

What `care` does with it:

- **Two looks in a row** open a problem or end it. A finding that is `Sure` opens it at once.
- **Each is told once,** again when it gets worse or after 7 days, and once more when it is over. A key and a computer that is too hot or gone (`Once`) are not told again after 7 days. One that returns within a day is only listed, unless it is urgent.
- **What is over leaves the phones.** Several at a time make one message, an urgent one comes alone.
- **A muted kind** is listed and never told. The switches are under **Settings > Messages**.

| Kind | Found when |
| --- | --- |
| `key` | the Tailscale key of a device ends in 14 days, 3 days or 1 day, or has ended. That of the hub is urgent, because afterwards it cannot send anything |
| `disk`, `computer-disk` | a disk is low or fills up fast, see below |
| `computer-heat` | the processor of a computer was at its limit on average for 10 minutes: what its sensor calls critical, or else 100 °C, on a Mac 110 °C. With little to do, 15 °C below that is enough, because a fan that stands still shows there first |
| `computer-gone` | a computer that should be on has been gone for 10 minutes, and nobody turned it off with tsynapse. The hub finds these by itself: on in 95 percent of the 7 days before, of which it knows at least 3. `alwaysOn` in the settings of the device says yes or no instead. It takes the place of "Now offline" for that computer |
| `place-offline` | all devices at one place, such as the home, [went offline together](devices.md#places) 5 minutes ago. It takes the place of the messages about each of them, and is urgent as they are |
| `files-folder` | the folder for files cannot be opened, or belongs to another database |
| `push` | a push service refuses the hub or no longer knows an iPhone, or no message got through for 30 minutes and 5 tries |
| `node-link` | a computer has been online for 30 minutes and its node is not linked |
| `not-back` | a computer started again, and something that ran before does not run now, see [what did not come back](devices.md#what-did-not-come-back) |
| `silent-phone` | a phone with battery sync is online and has not called for 12 hours |
| `tailnet` | Tailscale has told the hub nothing for 10 minutes |
| `backup` | the last one failed and there was no good one for 36 hours, or the newest could not be restored in a trial |
| `backup-copies` | a computer that keeps copies got no new one for 7 days |
| `folders-apart` | a computer has not reached the others of a [synced folder](folders.md#whether-a-folder-is-in-sync) for a day, although all of them were on for the last hour |
| `agent-messages` | Claude Code or Codex sent a kind of message that the node [does not know](agents.md#when-claude-code-or-codex-change) |
| `restarts` | the hub started 3 times in 10 minutes and nobody asked for it |
| `hub-unwatched` | somebody should [tell the phones when the hub is away](#when-the-hub-itself-is-away), and for an hour no computer could |

### Room on the disks

Every disk is weighed in the same way (`diskspace`), that of the hub and those of the computers:

- **What is left:** less than 10 percent, but at least 5 GB and at most 20 GB, on a small disk a quarter of it. Below 2 GB on the hub it is urgent.
- **How fast it goes:** at the pace of the last 6 hours the disk is full within a day, or at that of the last hour within 2 hours. One large download does not count.

A computer measures the disk with the home folder, and on Windows also the one with the system. **Linux inside WSL also measures the drive of Windows that holds its disk file.** Linux itself shows the size that the file may grow to, so it can report hundreds of free GB until the drive is full and every program stops. When a computer goes off with a full disk, the problem stays for 3 days, because it may be the reason.

## When the hub itself is away

A hub that is away cannot say so. With **Settings > Messages > Watch the hub**, another computer does it. This is off at first, and only a device that may [allow what a computer offers](../security.md#trust-from-the-app) can turn it on.

**Which computer:** `lookout` takes one that is [always on](#problems) and has an owner, never that of the hub, and rather one at another [place](devices.md#places), because a power cut takes both. It keeps that one, and looks for another only after 10 minutes without it. A computer that the owner chose is never replaced by itself.

**What it gets:** every 25 minutes the hub hands it access to Google that lasts an hour, and the push addresses of the Android phones. [What that is worth to a thief](../security.md#the-computer-that-watches-over-the-hub) is in the security page.

**When it tells the phones:**

- Its link to the hub is gone, and for 5 minutes `/readyz` gives no answer, asked every 30 seconds. While the link stands it asks nothing.
- Its own Tailscale has a connection the whole time. Without one, and after sleep, the 5 minutes begin again.
- A hub that stops in good order says so before. Then it gets 20 minutes, so an update rings nobody.

**What the phone does:** the message has no text. The phone looks for the hub itself, and says "The hub does not answer" only when it does not find it either. "Tell when it is lost" on the phone turns this off there.

**When the hub is back,** the computer says how long it was away and which phones it told. The hub sends those a message, which takes the place of the first one. A phone that found the hub all the time shows nothing.

What it cannot do:

- An iPhone and ntfy hear nothing.
- After an hour without the hub the access is over. So nobody is told when the computer itself was offline for that hour, or when `tsyn` there restarted while the hub was away.
- A second outage is told only after the hub was back and handed over again.

## Security events

What happened to the devices that matters for their security is a short list. It is no copy of a log, and it never refuses anything. A feature says what it noticed, and `security` alone decides whether it is stored, joined or told. In the app it is **Settings > Security**. A row opens its device, and **What is noted** there has the choice for each kind and what each computer can notice. The app does not keep the list for a hub that is away, because it has addresses.

| Kind | Noted when | At first |
| --- | --- | --- |
| `new-device` | Tailscale names a device that the hub has never seen | told |
| `moved-name` | a device has the name that another one had last, so whoever uses the name reaches another computer | told |
| `unknown-login` | somebody logged in to a computer from an address that is none of the devices, or one of your computers used a key there for the first time | told |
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

**Logins** come from `systemd-logind`, so far only on Linux. It sees SSH, Tailscale SSH and what else opens such a session. Not seen are logins that began and ended while `tsyn` was not running, and those of an SSH server without PAM. The name of the account stays on the computer. An address is known when Tailscale gave it to a device that was online then, or when it was the private address of a device at the same [place](devices.md#places). The public IPv4 address of the home alone counts as unknown, because all devices there share it.

**The SSH key names the computer behind a shared address.** The journal has the fingerprint of the key that the SSH server accepted, and each computer tells the hub the fingerprints of its own keys: the `.pub` files in `~/.ssh` that have their private file beside them, which `tsyn` never opens. A login counts as one from that computer only when both fit, the key and the public address from which Tailscale sees it at that time. So a stolen key rings when somebody uses it elsewhere, and so does a stranger at the same address. The first login with a key rings, too, and says so. It stays unknown without the right to read the journal, with a certificate, and with a key that lies only in an agent.

**Failed logins** come from the system journal, the only place that has them. `tsyn` takes no rights by itself: it needs one of the groups `adm`, `systemd-journal` or `wheel`. `tsyn install` names the command for that when the computer has an SSH server and the journal shows nothing, and the page says which computer cannot see them, also when the journal gives no answer within 30 seconds. **A line is only believed where a stranger cannot write.** Whoever tries to log in chooses the name, and the SSH server writes it into its lines and cuts them at 500 characters. The journal then takes the spaces off the end and keeps the line as it came in `SYSLOG_RAW`. So an address counts only at the fixed end of a line that has fewer than 390 characters and no `SYSLOG_RAW`. Others are counted without one.

## How the hub is doing

`GET /hub/status`, **Settings > Hub** and `hub.sh status` show the same: versions, disk, sizes, the ways of push and each device. The page leaves out the largest tables, and leads to the backups. The text for copying is made by the hub and has names of devices, but no address, login, note or notification. `hub.sh status` asks as an ordinary caller, so a hub computer with a tag that is not allowed is refused like any other device.

The log of the hub names the device and the app of each request, or the address when Tailscale does not know the caller. A request of more than 2 seconds is a warning. Status 499 is a request whose asker left before the answer, for example because the page was closed. It is no error of the hub. Docker deletes that log with the hub that wrote it, so `hub.sh` first puts its last 100,000 lines into `~/tsynapse/logs` and keeps two of these files.
