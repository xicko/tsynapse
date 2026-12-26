# Security

The hub can run commands on phones and computers. Treat every route as remote code execution until shown otherwise.

## In short

There are no accounts, passwords or tokens in tsynapse. Tailscale says who calls, and the hub answers only the logins that you allowed. **So your tailnet and the login behind it are the door.**

| Who | Can do |
| --- | --- |
| A device with an allowed login | Everything in the app: read notes, files and notifications, turn computers off, and use the shell and agents of the computers that are trusted with them |
| Any other device in the tailnet | Nothing, unless its tag is in `TSYN_ALLOWED_TAGS` |
| Everybody outside of the tailnet | Nothing. The hub listens only on its Tailscale addresses |
| The hub, on a computer with `tsyn` | What the computer offers. For ADB, a shell and agents you also have to allow it on another device |
| A coding agent | What the user of that computer can do, within the policy of the session. No answer is a no |
| Google, Apple, and the servers of Bark and ntfy | Read the push messages that pass through them |
| Whoever has a backup | Read everything in it. Backups are not encrypted |

What this does not protect from:

- **somebody who takes over your login at Tailscale,** or holds one of your devices unlocked. The app lock guards the app and not the hub,
- **what an allowed command or agent does.** The folders for agents limit where one starts, not what a command can reach,
- **any other program on your devices.** Tailscale names the device and not the account, so to the hub every account and every service there is you, and so is a container that reaches the tailnet through that device,
- **somebody with root** on the computer of the hub or on a computer with `tsyn`.

Worth doing: a second factor for the login of your tailnet, the app lock on phones, encrypted disks, and only the capabilities that you use. With several people on one hub, read [who may allow](#trust-from-the-app) first: each of them can run commands on your devices.

The rest of this page lists the promises, for whoever changes the code or wants to know them exactly. Those about coding agents are in [security-of-agents.md](security-of-agents.md).

## Who may call

- **The hub listens on its Tailscale addresses only,** or on loopback in development. Never on `0.0.0.0`.
- **Tailscale `WhoIs` names the caller** of every request and socket, by the address of the connection. Forwarding headers are ignored.
- **The login must be in `TSYN_ALLOWED_LOGINS`,** and a tagged machine in `TSYN_ALLOWED_TAGS`.
- **What a device says about itself** (battery, notifications, push tokens, its files) is accepted only from that device. The hub takes it from Tailscale, never from the request.
- **A device of somebody else is left alone.** The hub tries no port there and looks for no address.
- **A slow caller holds nothing up.** A request has 15 seconds for its body, also when the hub refuses it. Only uploads set their own pace.
- **A link can only suggest a hub.** `tsynapse://connect` carries an address, and the app changes nothing before a press.

### Browsers

## Browsers

- A request with an `Origin` header is refused unless the origin is the hub itself or is listed in `TSYN_ALLOWED_ORIGINS`. The hub itself is each of its own names and Tailscale addresses with its own port, so a page that was opened at one of them may call the hub at another one. Whoever could answer in place of such a name could already call the hub from a page at that name. This applies to WebSockets too, so a page open in a tailnet browser cannot drive the hub.
- The `Host` header must match the hub, which stops DNS rebinding.
- An app that changes to [another address of the hub](architecture.md#apps) takes only one that the hub named itself, in the range of Tailscale, and only after the hub there answered with the same id. A hub with https is never exchanged for one without, and a hub on the same computer not at all.

## Commands

- Commands are argument arrays. Nothing is joined into a shell string.
- A node runs only the capabilities enabled in its own config. `terminal`, `agent` and `notifications` are off by default.
- A terminal belongs to the login that opened it. Another login gets 404, and a tagged machine, which has no login, gets 403. The audit log records opening and closing, never what was typed or shown. It names the device that closed a terminal. A terminal that ended by itself, was left alone, or was lost with its node has no such device, so `system` closed it.
- A terminal goes on without a link, a hub or a screen, so it is a shell with the owner's rights that waits. This is what keeps it from strangers:
  - Every return to it checks the login again, and the hub checks on each new link that the computer is still trusted with `terminal`. The terminals of a login that is no longer allowed end when the hub starts.
  - The node hands it only to the device of the hub that opened it. Another computer that names its id gets nothing, and changes nothing.
  - Taking `terminal` back ends it at once. If the computer is away, it ends with the next link, or by the limits below.
  - It ends an hour after somebody last looked when the shell waits at its prompt, and after 24 hours when a program runs, also when the hub never comes back.
  - A shell that [runs in tmux](architecture/terminals.md#a-shell-that-outlives-its-node) goes on without its node, by the same limits. Closing it, taking `terminal` back, turning terminals off on the computer and `tsyn uninstall` end it with everything in its session, as they do for every other one. A node that starts without `terminal` ends what an earlier one left. If no node comes back, its `tmux` ends it after 24 hours. That way it only hangs up, so a program that was started with `nohup` stays, as after closing any other terminal of the computer.
  - The socket of that `tmux` is in the settings folder, which only the account of the node can open. A program of the same account could reach it, and it can do the same without it.
  - Its output is only in the memory of the node and of the hub, at most 256 KiB in each, and in that `tmux`, at most 3,000 lines. The database has the id, the computer, the login and the folder. The name of the running program is not stored.
- Folder names go only to the app of the owner. `GET /terminal-folders` needs the same login and the same trust as a terminal, `GET /agent-folders` names only folders below those that the computer allows for agents, `GET /agent-commands` and `GET /agent-files` answer only for a folder below those, which the node checks itself, and no log contains a folder.
- `GET /file-search` needs the same login and the same trust as a terminal, which could show the same files. File names go only to the app of the one who asked. The hub stores neither them nor the words, and no log, audit entry or event has them.
  - The words reach `mdfind` and `plocate` as one argument, and Windows in a variable of the environment, never through a shell. Quotes and wildcards are escaped in one place (`node/filesearch/questions.go`) with its own tests.
- `POST /file-requests` needs the same login and the same trust as a terminal, which could read the same file. A computer that is trusted only with `files` is never asked. The audit log has `file.request` with the computer and the recipient, without the name. The path is in no log. A message about a file that did not come has its name, as the other messages about files do.
- The programs of a computer need the same login and the same trust as a terminal. The hub keeps only names, which are part of its backups: no version, path, setting or address, and nothing from a registry of winget other than the two of Microsoft. The node checks each name before it sends it, and the hub checks it again. No log, audit entry or event has one. From the folder for programs of a Mac it also has the names of programs that no package manager brought. The names say something about a person, so a device without a login does not get them.
  - A chosen list becomes a file on another computer. Its owner starts it as a program: a Brewfile is Ruby. So only names get in, never text from outside: the hub and the node each compare every name with the form of its package manager and refuse the whole list when one does not fit. The name of an app, which can have any sign, is written with its letters and digits only (`node/packages/set_up_lists.go`).
  - Nothing is installed by the hub, the node or the app. The command waits in a terminal without Enter. The audit log has `packages.set_up` and `packages.forget` with the computer, without a name.
- `typed` of `POST /terminals` gives nobody more than a terminal does. It is one line without control characters, so it cannot start what it says. Like all that is typed it is in no log.
- The tmux sessions of a computer have the rules of a terminal: the same login and the same trust, and only the owner's app gets their names, titles and folders. None of them is logged, stored or part of an event. What a pane shows is never read, only which program runs in front of it.
  - Sessions and windows are chosen by the ids of tmux, never by a name, and an id holds the server, so it cannot meet a session of a later one.
  - The node changes no option, no setting and no key of the owner's tmux.
  - A terminal that shows a tmux session ends without the session. Ending the session is `tmux.end` in the audit log, with the computer and the login and without the name.
- Closing a terminal ends every process in its session, also those started with `nohup`. A program that makes a session of its own, as `tmux` does, is not one of them. It goes on after the terminal, the node and the trust in `terminal`, like one that was started at the computer itself. A shell never sees the node's `TSYN_` settings.
- The app does not trust the output of a terminal:
  - A link opens only after a question that names its real host and shows the whole address, and only for `http` and `https`.
  - No escape sequence writes to the clipboard, reads it, or has the title typed into the shell.
  - A title is shown as plain text of at most 80 characters, and hidden characters in it become visible.
  - A question that a program asked before a reconnect is not answered again, because the answer would be typed into the shell.
  - Output cannot fill the memory of the app or freeze it. A letter has at most 8 marks, a terminal at most 10,000 links with a name of their own, and what xterm.js remembers of colours and widths is forgotten again and again.
- Pasted text loses its control characters, so it cannot end the bracketed paste early. Text with several lines is shown first, because each line may run at once. Text that a keyboard inserts in one piece, such as from its own clipboard, is checked in the same way when it has a line break or a control character.
- A pasted picture needs the login that opened the terminal, which could write the same file with a command. The node takes only PNG, JPEG, GIF and WebP by their content, chooses the name itself, and lets only its own account read it. The path that comes back is pasted like any text, without control characters and never with an Enter.
- A PIN or password is passed to the process that needs it, is never logged, never stored and never published.
- ADB commands come from an allowlist of subcommands that act on the device. The hub and the node both check it, because subcommands such as `pull`, `reverse` or `wait-for-device kill-server` would reach the node itself.
- A PIN and typed text travel to `adb shell` through standard input and the device reads them as data. A rejected PIN is not repeated in the error.
- A phone can report only its own ADB port. A PIN and typed text are not sent to a port that the hub only found by trying it, because another app could be what answers there.
- The 6 digits for [pairing](architecture/phone-control.md#adb-ports) are treated like a PIN: standard input of `adb pair`, no log, no audit entry, no error. They work once, and only while the window is open on the phone, so whoever types them sees its screen. The hub makes the address from what it knows of the phone, never from the request, and the caller names only the port. The audit log has `adb.pair` with the phone. On the phone itself Android asks for the unlocked screen before the notification takes them, and the app keeps them nowhere.
- Unlocking checks before the swipe, before the PIN and before Enter that the lock screen is in front. It stops when the phone does not confirm that, so the PIN does not end up in an app.
- The audit log names the ADB subcommand, never its arguments. A live view is `adb.live.<subcommand>` and `adb.live.close`, and an app is `adb.app.<action>` without the package.
- A live view of a phone has the rules of a terminal: only the login that opened it sees it, and its output stays in memory. It needs trust in `adb`, not in `terminal`, because a command over ADB already gives the same power over the phone. Somebody can type a PIN into it, so it does not open on a port that the hub only found by trying it.
- The screen of a phone has the rules of a live view: trust in `adb`, only for the login that opened it, only in memory, and never on a port that the hub only found by trying it. The audit log has `adb.screen` and `adb.screen.close` with the phone.
  - What is shown, touched or typed is never logged, stored or part of an event. The node, the hub and the app pass the pictures on and keep none.
  - The clipboard of the phone does not leave it. Letters that Android cannot type go through it. The node reads what was there, keeps it in memory for about a second and puts it back. A picture in the clipboard cannot be put back, and the clipboard is empty afterwards.
  - The node lets through only messages that it knows. Starting an app, reading the clipboard and connecting a keyboard over USB are not among them.
  - **The phone does not show that somebody looks**, and the app says so before the first view. A program that runs over ADB can post a notification but not take it back, so a mark would stay after a lost connection and be wrong. Android shows its own mark for wireless debugging as long as ADB is open. Who may look is decided by the key that the phone allowed and by the trust in the computer.
  - Android hides windows that forbid screenshots, such as those of banks, and some versions also hide the field for the PIN.
- A package name from a request may only have letters, digits, underscores and dots, so nothing in it can be a command on the phone. The list of apps is private: the hub does not store it, and the app does not keep it after it closes.
- The app remembers the last 50 commands for phones, on the device where they were typed. They never go to the hub, and the output is not kept. Left out are commands that type text or press keys, set a PIN, join a network, or name a password, token or the like. This recognises the usual forms only, so each command can be removed, and all of them with **Clear history**. Another hub address removes them, too.

## Nodes

What needs trust, and what does not:

| Capability | Offered at first | Needs trust from another device |
| --- | --- | --- |
| battery, network cards, wake packets, numbers about the state | yes | no |
| `power` | in a new installation, never by an update | no. Its owner decides at the computer |
| `files`, `notifications` | no | no |
| `adb` | in a new installation | yes |
| `terminal`, `agent`, `folders` | no | yes |
| `backup` | offered by every node | yes |

- **Without trust a node gets no work,** and the hub refuses what it sends about it.
- **Prefer the id of a device in `TSYN_TRUSTED_NODES`.** A computer picks its own name, and a name is free again after its device is gone. The hub ties a listed name to the first device that links under it, so do not list one before its computer is on the tailnet.
- **A computer can lie only about itself.** The hub never replaces what a computer said about itself, or what somebody typed, by what another one says.
- **A node trusted with `adb` can receive a PIN,** because the hub believes it about which phones it reaches.
- **The state of a computer is private.** It has numbers only and no name of a program or a file. Only the owner of the computer reads it, because it shows when somebody works there. But everybody on the hub hears when a computer is too hot or gone, like any other problem.
- **The computer of the hub always stays on.** The hub refuses to sleep, shut down, restart or lock it, because nothing could wake it again.
- **A node checks the hub too.** It sends its first byte only when the connection runs through Tailscale to a device of the tailnet, or when the hub is on the same computer. `TSYN_HUB_DEVICE` ties it to one device. It follows no redirects and uses no proxy.
- **A hub that moved proves its key.** To pose as the hub, somebody needs a backup or its disk, and also its address in the tailnet. When a node uses the name of the hub instead of its address, the name of a removed device is enough. After a backup got into wrong hands, `UPDATE hub_identity SET signing_seed = NULL` in the database makes a new key.

### Trust from the app

Two sides have to agree: the computer offers the capability in its own settings, and another device allows it.

- **Never the computer itself, and never a tagged machine.** Without a setting it takes a phone or tablet that never ran a node and is not [for tests by agents](security-of-agents.md#phones-for-tests), and only while one login at most is allowed. With several people, one could send the PIN of another one's phone to a computer of their own.
- **`TSYN_TRUST_FROM` changes this:** `phones` also with several logins, `any` for every other device with a login, `none` for nobody, or a list of ids. With `none`, what was allowed in the app no longer counts.
- **Anybody with a login may take trust back.** That ends the terminals and agents of the computer at once, or with its next link when it is away.
- **It counts for the id, and only for what the computer offers now.** Nothing is allowed in advance.
- **It is never silent.** All other devices get an urgent message, and the audit log has it, also when it was refused.
- **A computer asks once** and never again, also not after a no.

What it does not stop: the hub cannot check the lock of a phone, so whoever holds the unlocked phone, or runs commands on it over ADB, can allow what a computer offers. And Tailscale takes the system of a device from the device, so a computer that somebody controls completely can claim to be a phone. It can then allow another computer, never itself. Whoever does not accept this uses a list of ids, or `none` and `hub.sh trust`.

### Copies of the backups

A computer that keeps copies has everything that is on the hub.

- **It is allowed like a terminal.** Development mode does not include it.
- **Taking it back stops the next request.** What is already on the computer stays there, and only its owner can delete it.
- **The hub never sends a path,** so it cannot make a node write outside of its folder.
- **The copies are not encrypted.** Other accounts cannot read them, but whoever starts the computer from another system can when its disk is not encrypted.
- **Somebody who controls the hub** can fill the copies with useless ones, and the good ones are gone after 14 of them.

## Commands

- **Commands are lists of arguments.** Nothing is joined into a line for a shell, and nothing from outside can become an option.
- **A PIN, a password or typed text** goes through standard input. It is never logged, stored, published or repeated in an error, and never sent to a port that the hub only found by trying it.

### Terminals

- **A terminal belongs to the login that opened it.** Another login gets 404, a tagged machine 403. Every return checks the login and the trust of the computer again.
- **It goes on without a screen, so it is a shell that waits.** It ends an hour after somebody last looked when the shell is at its prompt, and after 24 hours when a program runs. When `terminal` is taken back it ends at once, or with the next link or at these limits when the computer is away. One that [runs in tmux](architecture/terminals.md#a-shell-that-outlives-its-node) goes on without its node, and ends after 24 hours if none comes back.
- **A shell never sees the settings of the node** (`TSYN_…`).
- **What was typed or shown is never logged or stored.** It is in the memory of the node and the hub, at most 256 KiB each, and in the tmux of the node.
- **Closing one ends everything in its session,** also what was started with `nohup`. A program with a session of its own, such as the owner's tmux, goes on.
- **The tmux of the owner is not changed,** and what its panes show is never read. Sessions are chosen by id, never by name.
- **Folders, names of files, the search for files and the programs of a computer** need the same login and the same trust as a terminal, and so does asking a computer for a file. No log has one of them.
- **Folders and files for agents** need trust in `agent` and no login, so an allowed tagged machine gets them too.
- **A list of programs that is set up on another computer has only names,** checked by the hub and the node, because a Brewfile is a program. Nothing is installed: the command waits in a terminal without Enter.
- **The app does not trust what a terminal prints.** A link opens after a question with its real host. No escape sequence reaches the clipboard or types anything, and output cannot fill the memory of the app.
- **Pasted text loses its control characters,** and several lines are shown before they go in. A pasted picture gets its name from the node.

### Phones over ADB

- **Only listed subcommands run,** checked by the hub and the node, because others would reach the node itself.
- **The node reaches a phone through an ADB server of its own,** on a socket that only its account can open. The usual one on port 5037 asks nobody, so every account and every program on the computer could use the phone. The node never starts that one. Its own sees no cables, because a USB device chooses its serial and could take the address of a phone. Cables have a separate one.
- **A phone on a cable is used only after it proved over Tailscale which device it is.** Before that only the question itself goes over the cable. The proof ends with the plug, with the ADB server or after an hour. It shows that the phone of the owner helped: an app on that phone could answer for another one on the cable.
- **A usual server of another account is not used** for a phone on a cable, because that account would read along.
- **While a usual server runs, every account on that computer can make it connect to the phone,** because it has the key that the phone allowed. Android Studio and `adb` in a terminal start one, and `adb kill-server` ends it.
- **The usual server that an older `tsyn` started** is ended after the update, as soon as nobody uses it. Until then it keeps the phones that it had. With a phone always on the cable that never happens, and it stays until a restart of the computer or `adb kill-server`. One of another account is left alone.
- **On Windows the servers of the node are open to the whole computer,** because `adb` can listen only on a port there. While one runs, every account can use the phone. Another account could also take the port first, pose as the server and read a PIN.
- **An `adb` before 29.0.1** cannot leave cables out, so the node sends no phone anything through it. A computer with an older `tsyn` still uses the usual server.
- **A live view or the screen of a phone** has the rules of a terminal, with trust in `adb`. Neither opens on a port that the hub only found by trying it. Pictures, touches and keys are never stored or logged. The audit log names the kind of command, never what was in it.
- **The phone does not show that somebody looks at its screen.** The app says so before the first view.
- **The clipboard of the phone does not leave it.** It is used to type some letters and gets its text back, but a picture in it is lost.
- **Unlocking checks that the lock screen is in front** before each step, so the PIN does not end up in an app.
- **The code for pairing** is treated like a PIN and works once. On the phone itself Android asks for the unlocked screen before the notification takes it, but only from Android 12 on. The app keeps it nowhere.
- **A paired computer has a shell on the phone,** over the network and by cable. Every program of that account can use it with plain `adb`. Android keeps the computer as long as it connects once in 7 days. **Taking trust in `adb` back does not take the pairing back:** the owner removes it on the phone.
- **Wireless debugging stays on after the pairing,** until the owner turns it off.
- **The app remembers the last 50 commands,** on that device only and without those that look like a secret.

## Installing

A new computer runs a script that it got from the hub over plain HTTP. What makes that safe:

- **Tailscale encrypts the way and proves the address.** The command names the Tailscale address of the hub and first asks Tailscale whether it belongs to that device. It uses no proxy.
- **The script has the SHA-256 of every program.** This finds a broken download. Whoever controls the hub at that time chooses the program.
- **It does nothing before its last line has arrived,** refuses root, and runs the node as the user who installed it.
- **`node.env` and the log can only be read by that user.** `tsyn node` refuses a settings file that others can read.
- **An installation asks the running node on loopback what it does,** with a token that only that user can read. No browser gets an answer.

### The command from GitHub

`install.sh` of a release trusts less than its place on the internet:

- **It accepts only files that are signed** with a key that is in the script, for exactly its own version. Nothing runs before it was checked.
- **The script itself comes over HTTPS from GitHub, and nothing else proves it.** Whoever can change it there can run programs on every computer that installs from then on. Installed computers refuse a release with other keys.
- **Only a hub of the own tailnet counts,** a device of the same login or one with a tag.
- **It refuses root.** Each step that needs it is shown whole and runs after a yes at the terminal.
- **It updates a hub only forward** and only one that was signed with a key that it knows.

`pnpm release --publish` refuses while the repository is not public, for a commit that is not on `main` at GitHub, and without signatures.

## Updates of the nodes

A node installs a new version of itself. **The hub must not get the power to run code of its choice that way.**

- **Every release is signed** with an Ed25519 key that stays on the computer that builds it. The hub has only the public half. The node checks the signature before the download and the content after it.
- **A node learns its first keys once,** when it is installed. A new key counts only in a list that a known key signed. Every release carries all lists, and a key that a list left out does not come back.
- **A node only goes forward,** by the time of the build in the signature. The one way back is the program that it ran before and kept itself.
- **An update never turns a capability on.**
- **What a hub in wrong hands can still do:** keep updates away, cause that one step back, and give its own program to a computer that is installed anew.

What to do about keys:

- **A spare key** comes from `pnpm release:keys --spare` and belongs in another place.
- **A lost key** costs nothing with a spare one. Without it, move the old file away, build a release and install each computer again.
- **A stolen key** alone is not enough, the thief also needs the hub. A list without it ends its use on each computer that gets the next release. If the thief had the hub too, install each computer again.
- **A `tsyn` from before the lists** knows only the first key, see [versions.md](versions.md).

## Updates of the apps

- **The Android app** takes a file only with a higher version, the right SHA-256, its own package and its own certificate. Android checks the certificate again and refuses an older version. No press and no message can name an address or a file.
- **A test build follows nobody,** because its key is public. A release refuses to contain one.
- **The desktop app** checks the signature with the key that was built into it. The signature holds the version, so an old app cannot come under a new number.
- **Plain http is used only in the tailnet** or on the same computer.
- **What a hub in wrong hands can still do:** keep updates away, and offer another app to a phone that has none yet. So install the first one while you trust the hub.
- **A lost key** costs one installation by hand on each device.

## The hub in Docker

- The container has no capabilities, a read-only file system and the user 10001. Its Tailscale socket gives that user the right to ask, not to change anything, as long as nobody makes 10001 a Tailscale operator.
- It shares the network of the host, so Docker does not limit what it can reach there. A published port would, but then every caller would have the address of Docker, and Docker opens published ports past the firewall of the host.
- SELinux labels are off for this one container, because they forbid it the Tailscale socket.
- Docker keeps no log of single commands such as `tsyn backup`, because a backup goes through the output of its container.
- Postgres has no network at all, and its socket still needs the password. Nothing has a default password.
- `~/tsynapse` can only be opened by its owner. Whoever may use Docker on that computer can read everything anyway.

## Root on Android

On a rooted phone the Android app works with root after the owner said yes once, in the app and in Magisk. It uses root to set itself up, to update without a dialog, to stay reachable, and to read what Android hides from apps.

- **The commands are fixed in the app.** Text from the hub, a push message, a web page or an agent never becomes part of one. A value that comes from outside, such as a port or an address, is checked first and quoted for the shell.
- **The hub can only name an action from a list,** such as restarting the phone. It has no call that takes a command. At present there is no such action.
- **Root changes only what belongs to this app,** and the port of ADB with its firewall rules. It never changes other apps, other Magisk modules, partitions or SELinux.
- **One switch turns it off again.** The app then uses the ways that every phone has. It closes the port of ADB if it opened it and takes its module away. The permissions stay, and Android shows them in its settings.
- **What it does without another question:** access to notifications and one-time codes, permission to show notifications, work and data in the background, installing its own updates, opening itself again after an update that closed it on the screen, and keeping its permissions while it is unused. When the owner opens a session as a bubble, it allows the bubbles of this app. It does not do so when the owner chose single conversations or turned bubbles off for the whole phone. It looks at the start, after an update and every 15 minutes. This look needs no root, and root is only used when something is missing.
- **What the owner takes away stays away.** When something was there at the last look and is gone, although neither the app nor Android was updated, somebody took it away in the settings of Android. The app then leaves it alone and says so in **Settings > Background Services**, where a press sets it up again. After more than 7 days without a look the app cannot know that, and repairs it.
- **An update is checked twice.** The app checks the size, the SHA-256, the package, the certificate and that the version is higher. Root then checks the SHA-256 of the same file again and hands exactly those bytes to Android, which checks the certificate and the version itself. Root is never told to allow an older version.
- **A no is not asked again.** When Magisk refuses, the app stops using root, works the way without it, and says so once. The same holds when root disappears.
- **All features share one root shell.** It opens when something is to do and closes after a minute without work. It gets nothing from the environment of the app except the search path. Each command has a limit of time, and one that was cut off is not repeated.
- **The app lists what it did with root,** the last 30 entries, with the time. The list stays on the phone.
- **Before the first unlock after a restart** only the module for ADB works. The data of the app is encrypted until then, and the app does not move it to storage that is open earlier.
- Whoever takes over this app on a rooted phone has root there. That is the price of the yes, and the app says so before it asks.

## Wireless ADB on a rooted phone

ADB gives full control of a phone. The Android app can open it for the hub under **Settings > Background Services**, with root.

| | A fixed port through root (used) | Wireless debugging of Android 11 and newer (used without root) |
| --- | --- | --- |
| Who gets in | A computer whose key was allowed on the screen of the phone. Keys that were allowed over USB count | A computer that was paired with a code on the screen |
| Encryption | None by ADB. WireGuard encrypts it on the tailnet | TLS |
| Port | 5555, or the one that ADB already uses | A new one each time it is turned on |
| Network it can be limited to | The tailnet. The firewall rule is there before the port opens | None by Android. A rule could only follow after Android chose the port |
| Without Wi-Fi | Works | Android turns it off |
| After a restart | Closed, unless a module opens it | Usually off, because Android looks for a known Wi-Fi before there is one |

ADB cannot listen on one interface only: it takes a port, not an address. So the firewall of the phone does it. A packet for the port is dropped unless it comes in through a VPN interface or one that Tailscale made itself, from an address of the tailnet, for the tailnet address of this phone. IPv6 is dropped as a whole, because the hub uses IPv4. This also keeps out the other apps of the phone.

- **Only a press opens it.** The app first says what it opens and for whom. Reading the state needs no root. No event, push message or notification opens it, and the hub has no call for it.
- **It stays open until a press closes it.** Every 15 minutes the app looks whether the port is still open, limited and at the right address. If not, for example after a restart, it runs the same script again, with the same checks. It tries at most once an hour, and not while USB debugging is off.
- **The commands are one fixed script** in `apps/mobile/modules/tsynapse-native/android/src/main/magisk`. It takes a word such as `open`, the port, the address of the phone, and for the module paths and the SHA-256. Each is quoted for the shell, and the script checks the port and the address again.
- **The limit comes first.** If a rule cannot be set, the port stays closed. When the port is open, the app tries to reach it from the phone itself, which the firewall must refuse, and closes the port if that works. If it cannot be closed either, the app says so. The rules are only removed once ADB has stopped listening.
- **The limit survives a restart of Android without a restart of the phone.** Android then clears the `INPUT` rules while ADB goes on listening. The limit is therefore in `PREROUTING` of the `mangle` table, which Android does not touch.
- **The app also looks every 15 minutes** whether the port it limited can be reached from the phone itself. If so, it shows a notification once. Android can delay this while the phone sleeps.
- **Only ADB may answer on the port.** ADB proves the computer to the phone, but not the phone to the computer, and the hub types PINs through it. Another app could take the port while USB debugging is off. The firewall drops every answer from that port that is not from ADB, and the script checks who listens.
- **A phone whose ADB asks nobody is refused.** On some systems `ro.adb.secure` is off, and then every computer gets in without a key.
- **After a restart a Magisk module opens it,** also before the phone is unlocked. The module is part of the app and is installed together with the first opening. The app checks its SHA-256, copies it to a folder that only root can write to, and checks it there again before Magisk gets it. Without Magisk, or next to another module, the app opens the port itself once the phone is unlocked.
- **Closing the port also takes the module away.** The module needs a file in the folder of the app. Without the app or its data that file is gone. The module then opens nothing, and removes itself at the next start.
- When an update of the app brings another version of the module, the app installs it once. A module that the owner removed in Magisk is not installed again until then.
- **What happens after a restart is only known to root.** The app says nothing about it until it knows, and forgets the answer when it is closed. **Check with root** looks again and changes nothing.
- Every device on the tailnet can reach the port, as far as the access rules of the tailnet allow. The key of ADB decides who gets in. Old keys can be removed in the developer options with **Revoke USB debugging authorizations**.

### A port that is already open

The app looks at the port that ADB is set to, whoever opened it. Before Android 12 it cannot read that setting, so it finds another port than 5555 only with **Check with root**.

- The app tries the port over IPv4 and IPv6. A limit that covers only one of them counts as open to every network.
- An open port that is not limited is shown as a warning. The hub can use it as it is: root checks that ADB is what answers there, and nothing on the phone changes.
- The app can also limit the port, and does so again when the limit is lost, or close it until the next restart. It never moves ADB to another port.
- It does not install its module next to another one that opens ADB, and does not change the other one. It finds a module or start script by the name of the setting, `adb.tcp.port`, in its files.

### What the limit does not do

- ADB announces itself with mDNS on every network of the phone once it has a port. Everybody on the same Wi-Fi can see that ADB runs, with the serial number, the model and the version of Android. The firewall cannot stop this without stopping mDNS for the whole phone. The app says it before it opens the port.
- A second VPN at the same time, for example in a work profile, also has a VPN interface. Whoever runs that VPN can reach the port with the tailnet address of the phone, and then needs an allowed key. The rule cannot name the interface of Tailscale, because Android gives it a new name when Tailscale connects again.
- Tailscale can also run without its app and without an interface of its own. Then no rule can tell the tailnet from the other apps of the phone. The app opens nothing and says that Tailscale is not connected.
- A device that uses the phone as a hotspot cannot reach the same port number on other computers while the limit is there.
- After a restart without a module the hub still knows the port, and another app could answer there. The app offers to remove it from the hub.

## Desktop app

- The window shows only the export inside the app. A link to any other address opens in the browser, and no other origin can call a command. The one exception is a frame with a [page of an agent](#pages-of-an-agent) from the chosen hub.
- The page can call the commands in `capabilities/main.json` and nothing of Tauri's own: no files, no shell, and no notifications, except to ask if they are allowed. Its content security policy runs only its own scripts. It may connect to any host, because the hub is chosen at run time.
- The page cannot start a program of its choice. To open the screen of a computer it names only `windows` or `macos` and an IP address. The app refuses an address outside the tailnet, makes the link itself, and on Windows starts `mstsc.exe` from the folder of the system with that one address. No shell reads it.
- The clipboard panel has a page of its own, which can call less: the commands in `capabilities/panel.json`. It can put a text into the clipboard, pause the sharing, send a text that was kept back and open the window, but not read the clipboard, change the hub or turn a capability on. It uses the hub that the window chose and stores none.
- `terminal` and `agent` are off until the owner agrees in a dialog of the system, which a script in the page cannot answer. Return, Escape and Space all say no, because a script could open the dialog while the owner types. There is one question at a time, and after a no the next one waits 30 seconds.
- The notifications of the computer are off until the owner agrees in the same kind of dialog, because they hold private messages and one-time codes. On Windows the system asks as well, and there the switch turns on only after the app has really read a notification.
- A yes holds for one hub: another address switches all three off, and while one of them is on, the node and `tsyn news` refuse another device at the same address, unless it [proves to be the same hub](#nodes). For `terminal` and `agent` the hub must also trust this computer, see [Nodes](#nodes), so neither the hub nor the computer can open a shell alone.
- Folders for agents are only added through the folder picker of the system.
- The node and `tsyn news` get their settings from the app. `TSYN_` variables in the environment of the app are dropped, so they cannot switch a capability on. Changes come over the input of the program, which only the app can write to. A capability that is switched off ends what it was doing at once.
- `tsyn news` reads the hub's lists as this computer, checks the hub's address like the node does, and gets only what the hub lets this computer read. It hands messages to the app through a pipe. Neither side logs them, not even a line that cannot be read, and an error names no text that the hub sent.
- **Read is not answered.** What somebody opens, closes or has on a page leaves the other devices. A request of an agent never does: `tsyn news` does not report it, the hub passes over it, and only an answer, its end or its withdrawal takes it away. A device can only say what it read itself, and the hub learns the key of a message, never its text.
- **The address of Bark is a secret.** Whoever has the key in it can send messages to that iPhone. Only the iPhone itself can store or remove it, the hub gives back only the name of the server, and no log, error or web address has the key. The Bark server and Apple can read the messages.
- `GET /announcements` has the text of device alerts, problems, broadcasts and the like until their end, at most 7 days, for every device of the tailnet. They got the same text by push before.
- **A link from another device never opens by itself.** It waits in a message that shows its address, with the letters of another alphabet written out as `xn--…`. The hub takes only `http` and `https` without a user or a password, and the desktop app checks that again before it gives the address to the browser. The message is listed for that computer only, and the address is not logged.
- `tsyn tell` sends the command, its exit code, its time and its last line, which then go the way of every push message. `--quiet` leaves the line out. A line that looks like a password, a key or a code is never sent, and of a command with one only its name. That is a guess, so a secret in an unusual form can pass. The hub logs none of it.
- An answer to `tsyn news` may have 16 MiB and 1,000 entries, and is never unpacked. So whoever answers in place of the hub cannot fill the memory of the computer.
- A notification names the tool that an agent wants to use, not what it wants to run. On Linux its text is escaped, because it may contain markup there.
- macOS lets the page load http addresses, because a hub on a tailnet has no certificate. WireGuard encrypts that traffic while Tailscale is connected. The page cannot check that, only the node does. Without Tailscale the page shows what answers at the address of the hub.
- An app that was built without the key for updates never looks for one. What the others check is under [Updates of the apps](#updates-of-the-apps).

## Receiving files

A node with `files` in `TSYN_NODE_CAPABILITIES` accepts files from other devices and writes them to `TSYN_RECEIVE_DIR`. It is off by default. In the desktop app the owner turns it on by choosing the folder in the folder picker of the system. That needs a connection to the hub and counts only for this hub: another address turns it off, and another computer under the same address is refused unless it [proves to be the same hub](#nodes).

- **The node listens only while a file is expected**, and only on a Tailscale address of its own. `TSYN_RECEIVE_PORT` fixes the port, for a firewall or an access rule of the tailnet. Without it the system picks a free one.
- **A sender passes three checks**: Tailscale `WhoIs` names the device that the hub introduced, the request has the key of the introduction, and the `Host` header is the address that was introduced. An introduction is for one file with a fixed name, size and hash. Everybody else gets 404.
- **The sender checks the computer too.** Each answer carries a second key that only the hub, the sender and the computer know. The app sends no content before it has seen that key.
- **Any page may ask, but not without the key.** The listener allows every origin, because the desktop app and pages of the hub have different ones. There are no cookies, and the key is never in a URL.
- **The name is a label.** The node removes path parts, control and direction-changing characters, and what Windows reserves, and shortens long names. When the disk refuses what is left, a plainer name follows. A file with the same name gets a number. Nothing is ever replaced.
- **The folder of a group is a label, too.** The hub refuses an absolute path, `.` and `..`. The node does not rely on that: it cleans every part like a name, creates the folders one by one inside its own, and never enters one through a symbolic link. The hub cleans the paths in a zip in the same way.
- **The content cannot leave the folder**, also not through a symbolic link in it. It is written to a hidden file with access for the owner only, and gets its name after its hash fits. It is never executable.
- **What the node saves about a file:** the id of the sender, the key of the transfer, the size and hash, the folder, and how far it came. This lies next to the settings with access for the owner only. The name of the file is in it only until the hub has heard that a direct one arrived.
- **Limits:** 64 GiB per file, 32 unfinished files and 16 connections for each device, 64 connections in all, and 1 GiB of the disk stays free. A request without its body ends after 5 seconds, also one without a key. A device that may call the hub can still keep the port open by announcing files again and again.
- The hub never sees the content of a file that went straight. It sees the name, and keeps it with the size, both devices and the time for 30 days, so that the owner can look up what was sent. Every device that may call the hub can read this list and clear it. Keys and names are never logged.
- **The page can open the folder for files, but no other one.** The command of the desktop app takes no path. It opens the folder from the settings, and only if it is a folder.
- **The file is not marked as downloaded.** macOS and Windows do not warn before such a file is opened, as they do for a download of a browser.

### On an Android phone

- **The phone fetches, nothing listens.** It asks the hub for the files that are for it, with the same guard for the address of the hub as every other request of the module. A push message only wakes it and names no file.
- **Any device that may call the hub can send the phone a file**, and it arrives without a question. The owner can turn that off in Background services. The file is checked against its SHA-256 and never opened by itself.
- **The name is a label here, too.** The same characters are removed as on a computer. Android decides the path from the folder, the name and the type, and an existing file is never replaced.
- **Pictures, videos and documents land where other apps can read them** if they have the permission of Android for it, and where a backup of the owner's photos takes them. That is what the owner expects of a received file, but it is more open than the cache of the app.
- **An app package** is not opened directly. The button leads to the downloads of Android, which ask before anything is installed.
- **Only a caller can report about its own files.** `GET /waiting-files` and `PUT /files/{fileId}/delivery` take the device from Tailscale, never from the request.

### Screenshots that a phone sends by itself

- **The app can read the folder for screenshots and nothing else.** The owner gives it that folder in the picker of Android, for reading only. The app asks for no access to photos, and it refuses a folder with another name. The access ends when the switch is turned off, when the app leaves the hub, or in the settings of Android.
- **A screenshot can show anything**, such as a message, a balance or a code. So the switch is off until the owner turns it on, only what is taken afterwards is sent, and the page names the computer that gets it.
- **They never lie on the hub.** They go through the tailnet to the chosen computer, with the same two keys and the same check of the hash as every file that goes straight. When the computer cannot take them, they wait on the phone.
- **The computer decides the path.** The name of the phone and of the file lose the same characters as every received file, and the time is ignored when it cannot be right. No existing file is replaced.
- The audit log has one `file.introduce` for each, with the computer and without the name.

### What other apps share

- Every app on the phone can open the share screen of tsynapse, with any address. The app takes only `content://` addresses that belong to another app, so nobody can make it send a file of its own. It takes up to 100 files and 100,000 characters at a time.
- Nothing is sent without a press on Send, and nothing is shown before the app is unlocked. The only exception is a device in the top row of the share sheet: the press on it is the confirmation, so the files are sent after unlocking.
- For that reason the top row does not use the ids of the devices. Each one has a random token of 128 bits that only the app and Android know. An app that makes up such an intent without the token gets the usual sheet. The token changes when the device is gone and comes back, and all of them end with the hub address.
- The names of up to 8 devices are visible in the share sheet and in the menu of the app icon, also while the app is locked.

## Synced folders

A node with `folders` in `TSYN_NODE_CAPABILITIES` syncs folders with other computers. It is off by default and needs [trust](#nodes) like a shell, because whoever controls the hub could otherwise ask a computer to share a folder. In the desktop app the owner turns it on with a switch, after a question in a window of the system. Changing the hub turns it off.

- **The node decides which folder is allowed,** not the hub. It has to lie in the home folder and cannot be the home folder itself. Refused are hidden folders, where keys and settings are, the folders where programs keep their settings or start from, folders of a cloud service, folders that hold a Git repository, and the folder of a hub with its passwords and backups, which `hub.env` gives away. Links are followed before the check, so none leads outside.
- **Only a person sees and changes them.** A device with a tag has no login, so the hub answers it with 403, also when the tag is in `TSYN_ALLOWED_TAGS`. The names and places of folders are private, and taking a computer out of one stops what the owner relies on.
- **A bad file travels, too.** Whoever can write into the folder on one computer writes into it on all of them. Nothing in tsynapse starts a file from there.
- **Files of two computers come together only after a yes.** A computer refuses files that nobody knew of when the folder was chosen.
- **[Syncthing](https://github.com/syncthing/syncthing) moves the files,** directly between the computers and encrypted once more with TLS inside of the tailnet. The hub learns the names and places of the folders and how many files a computer counted, never a file or its name. It keeps the public id of each engine and passes it only to computers that share a folder and are trusted.
- **The node fetches Syncthing from GitHub,** from one fixed address for each version. The SHA-256 of the archive and of the program are in our code, and the program is checked again at each start. Its own updates are off.
- **It asks nobody outside of the tailnet.** Discovery, relays, NAT, usage reports and crash reports are off before its first start. It connects only to addresses of the tailnet and accepts only computers that the node named.
- **Its page is on loopback,** on a new port with a new key at each start and a random password that is not kept. Without a password every program and every user of the computer could change its settings.
- On macOS 12 the engine is an older version without fixes to come. It opens no port and only connects to the others.
- The audit log has `folder.create`, `folder.update` and `folder.remove` with the id of the folder. No log has the name of a file.
- **It is not a backup.** A deletion travels, and the copies in `.stversions` are gone after 30 days.

## Requests the hub makes

For health checks and the address of a Bark server, which a person types:

- **The address is checked when it is dialled,** after its name is resolved and again for each redirect. Loopback, link-local, multicast, cloud metadata and the service addresses of Tailscale are refused, also inside an IPv6 address.
- **Text from the other side is never stored or pushed.** A check says the status or a phrase of the hub.
- **Only http and https,** at most three redirects, no proxy, 10 seconds and 20 checks at once. For Bark no redirect is followed.

## Root on Android

On a rooted phone the Android app works with root after the owner said yes once, in the app and in Magisk. It uses root to set itself up, to update without a dialog, to stay reachable, and to read what Android hides from apps, such as one-time codes. Whoever takes over this app on such a phone has root there, and the app says so before it asks.

- **The commands are fixed in the app.** Text from the hub, a push message, a web page or an agent never becomes part of one. A value from outside, such as a port, is checked first and quoted.
- **The hub can only name an action from a list.** At present there is none.
- **Root changes only what belongs to this app,** and the port of ADB with its firewall rules. Never other apps, other modules, partitions or SELinux.
- **What the owner takes away stays away,** and a no is not asked again. But after more than 7 days without a look the app cannot know who took it away, and repairs it.
- **An update is checked twice:** by the app, and by root for exactly the bytes that Android gets. Root is never told to allow an older version.
- **One switch turns it off again,** closes the port and takes the module away. The permissions that it gave stay.
- **The app lists the last 30 things** that it did with root. The list stays on the phone.

### Wireless ADB on a rooted phone

ADB gives full control of a phone. The app can open it for the hub through a fixed port. It does not use Wireless debugging of Android, which takes a new port each time, is off without Wi-Fi and after most restarts, and cannot be limited to the tailnet before it opens.

- **Only a press opens it,** and it stays open until a press closes it. The hub has no call for it.
- **The limit comes first.** The firewall of the phone lets only the tailnet in, over a VPN interface, and drops IPv6. When a rule cannot be set, the port stays closed. The app then tries the port from the phone itself, which must fail, and looks again every 15 minutes.
- **The limit is in `PREROUTING` of the `mangle` table,** because a restart of Android clears `INPUT` while ADB goes on listening.
- **Only ADB may answer on the port,** because the hub types PINs through it. The firewall drops every other answer.
- **ADB still asks for its key.** A phone whose ADB asks nobody (`ro.adb.secure` is off) is refused. Old keys go with **Revoke USB debugging authorizations**.
- **After a restart a Magisk module opens it,** the same script with a known SHA-256. It removes itself when the app is gone.
- **A port that something else opened** is shown with a warning when it is not limited. The app can limit it, but never moves it and never changes another module.

What the limit does not do:

- **ADB announces itself on every network of the phone** with its serial number and model, through mDNS.
- **A second VPN** also has a VPN interface. Whoever runs it reaches the port and then needs an allowed key.
- **Tailscale without an interface of its own** cannot be told from other apps. The app then opens nothing.
- **A guest of the hotspot of the phone** cannot reach the same port number on other computers.
- **After a restart without the module** the hub still knows the port, and another app could answer there.

## The desktop app

- **The window shows only the app.** Every other link opens in the browser, and no other origin can call a command. The one exception is a locked [page of an agent](security-of-agents.md#pages-of-an-agent).
- **The page can call a fixed list of commands** (`capabilities/main.json`), with no files, no shell and no program of its choice. The clipboard panel can call fewer. The page may connect to any host, because the hub is chosen at run time.
- **A shell, agents and the notifications of the computer** need a yes in a dialog of the system that a script cannot answer. Return, Escape and Space say no. The yes holds for one hub.
- **Folders** are only added through the picker of the system.
- **Variables of the environment cannot turn a capability on.** A capability that is switched off ends at once.
- **A link from another device never opens by itself.** The message shows its address with foreign letters written out.
- **Read is not answered.** A request of an agent leaves the other devices only when it is answered, ends or is withdrawn.
- **`tsyn tell`** never sends a last line that looks like a secret. That is a guess. `--quiet` leaves the line out.
- **macOS lets the page load http,** because a hub on a tailnet has no certificate. Without Tailscale the page shows what answers at that address. Only the node checks that.

## Files

A computer accepts files only with `files`, which is off at first.

- **It listens only while a file is expected,** on a Tailscale address of its own.
- **A sender passes three checks:** Tailscale names the device that the hub introduced, the request has the key of that one file, and the `Host` header fits. Everybody else gets 404. The computer proves itself with a second key before any content is sent.
- **A name is a label.** Paths, hidden characters and reserved names are removed, nothing is replaced, and nothing leaves the folder, also not through a link. The same holds for paths in a zip.
- **A file gets its name after its hash fits** and is never executable. It is not marked as downloaded, so macOS and Windows do not warn before it is opened.
- **The hub never sees the content of a file that went straight.** Every device that may call the hub can read the list of what was sent.
- **On an Android phone** a file arrives without a question, unless the owner turns that off. It lands where other apps with that permission can read it and where a backup of photos takes it, and is never opened by itself.
- **Screenshots go by themselves only after a switch,** only new ones, only from the folder that the owner picked, and never over the disk of the hub.
- **What other apps share** needs a press in tsynapse, after unlocking. Only `content://` addresses of other apps are taken, so nobody can make it send a file of its own. A device in the top row of the share sheet is that press, and has a random token instead of its id. Names of up to 8 devices are visible there while the app is locked.
- **A file is downloaded as `application/octet-stream` with `nosniff`.** To look at one, its type comes from its content, out of a fixed list, and the answer runs nothing. HTML has a locked page. A PDF comes without that policy, because Chrome does not show one with it.
- **A PDF on a phone is read in a web view of its own,** because a PDF can be made to break its reader. The page has no address of the hub and gets only parts of this one file. Scripts inside a PDF do not run. A link has no address in the page: the app opens it, after a question that shows the address.
- **That page locks itself,** because the web view of Expo has no setting that keeps it from files of the app or from other pages. Before it reads the PDF, a content security policy forbids it to load anything but its own scripts and styles, and the Navigation API refuses every other page. An iPhone before iOS 26.2 lacks the second lock. Neither holds against a PDF that breaks out of the web engine itself.

### Synced folders

- **The node decides which folder is allowed.** It lies in the home folder, and is no hidden folder, no folder of settings, of programs, of a cloud service, with a Git repository or of a hub. Links are followed before the check.
- **Folders such as `.ssh` and `.config`, known files of browsers and the PowerShell folders** inside a chosen folder neither leave nor arrive. The node writes this into the `.stignore` of the folder at each start, above the lines of the owner. Another computer cannot send a `.stignore`.
- **Both are lists of known names and not a wall.** A key or a password elsewhere in the folder, such as `.env` or `id_ed25519`, goes along. Whoever may choose a synced folder, which is every allowed login, can read and change every other file in it, also a script that the owner starts later.
- **Only a person sees and changes them,** never a device with a tag. Files of two computers come together only after a yes.
- **The hub learns the names and places of folders** how many files there are, and how many files and how much data are still missing, never a file or its name.
- **Syncthing comes from one fixed address,** with its SHA-256 in our code, checked at each start. Discovery, relays, NAT, reports and its own updates are off. It accepts only computers that the node named, and its page is on loopback with a new key at each start. On macOS 12 it is an old version without fixes to come. It opens no port there.
- **A bad file travels, too, and so does a deletion.** It is not a backup.

## NFC tags

- **The code on a sticker is no key.** Only the owner's own devices can use it. The hub keeps its hash.
- **A tap does only what a person can do in the app,** and nothing that could lose work. It counts now or never. A prompt to an agent asks for the app lock first.
- **A sticker stays writable.** Somebody who can touch it can break it, but cannot make the hub do anything new.

## What is stored

| What | Where | How long | Who can read it |
| --- | --- | --- | --- |
| Notes, files, prompts and output of agents, mirrored notifications | the hub and its backups | see [operation.md](architecture/operation.md#what-is-kept-and-for-how-long) | every allowed login |
| Audit log: action, target, outcome and login | the hub | 180 days | every allowed login |
| [Security events](architecture/operation.md#security-events): kind, devices, times, and the address of an unknown login | the hub | 180 days | every allowed login |
| [Place](architecture/devices.md#places) of a device: a random id and its private address, only the last one | the hub | 90 days after the device was last online | the owner of a device at that place |
| Whether a phone is at home, and since when, without a history | the hub | until the next change | the owner of the phone |
| Texts of alerts, problems and broadcasts | the hub | until they are over, at most 7 days | every device that may call the hub |
| Copied texts, after the owner turned it on | memory of the hub | a day, at most 10 minutes for a secret | the same login, never a tagged machine |
| Pinned texts, not encrypted | the hub and its backups | until the pin is removed | the same login |
| Text of the messages that the phone shows, also one with a one-time code | the app on the phone | until each is opened, swiped away or over, at most 7 days and 200 | only the app |
| Unsent notifications | the phone or the computer | 14 days | only the app or the user of the computer |
| First page of the usual lists | the app on the phone | 7 days | only the app |
| Drafts, and changes that wait for the hub | the app | 30 days, 24 hours for a message that waits, 7 days for other changes | only the app |
| Recording of a spoken message | the app on the phone | until its text is in the field, at most 30 days | only the app |

- **Of failed logins** a computer sends the address, a number and two times, and of those from the internet no address. The names in the journal stay there.
- **The audit log and the logs never have** a text, a prompt, an output, a command with its arguments, the name of a file or folder, a key, a token, a PIN or a search. An error from a push never has the text of the message, and a push token is never given back, also not in an error.
- **A device with a tag has no owner.** What only the owner of a device reads, every allowed login reads about such a one.
- **Public addresses** say roughly where somebody is. They are compared in memory and never stored or logged.
- **A backup holds everything in the database and every file,** and is not encrypted. An encrypted disk or `age` is the way to carry one elsewhere. What was deleted stays in older backups until the last of them is gone. `hub.env` and `credentials/` are in no backup.
- **A copied text that looks like a secret** is held back on a computer. A phone and a browser do not know the rule: there the text reaches the hub, which refuses it and keeps nothing. This is a guess from its shape: a password made of ordinary words is shared like text. What a password manager marks is not read. A device that somebody took over can put a text into the clipboard, so each text names where it came from.
- **Any app on the phone can open the window behind the menu of a marked text,** with a text of its own, such as a command that would then be in the clipboard of every computer. So the window names the app, shows the beginning of the text and waits for a press. No press counts in the first 0.7 seconds, without the focus, or while the window of another app covers any part of it. An app that the owner chose not to ask about again can send any text unseen.
- **An Android phone takes what is copied elsewhere by itself,** also while it is locked, unless its switch is off. The app in front and the keyboard can read it then, and some keyboards keep a history. A sensitive text never arrives this way.
- **On Linux the node sees every notification** that a program sends to the desktop, also hidden ones. On Windows unsent ones are encrypted for the user.
- **A phone that the hub no longer lets in** forgets the messages that it showed. One that was taken out of the tailnet cannot ask, so there they stay until the 7 days are over. When all are forgotten, the log of the database is emptied, too. The text of a single deleted one can stay in that log until the app empties it, about every hour.
- **Before the first unlock of a phone** no text of a message lies where it can be read without the PIN. Only two numbers about them do: until when something waits, which also tells about when the last message came, and in which start of the phone the line about it rang. Whoever holds the locked phone sees that something waits, and nothing else.
- **Widgets and the tile show names and states** of devices, the tile also on a locked phone. Nothing can be approved there.
- **Photos for an agent lose their place** and other EXIF data before they leave the phone. A photo that is sent from Files goes as it is.
- **The app lock** asks again after the time that the owner chose. The list of recent apps shows no picture of the app. Transfers, terminals and the connection go on behind it.
- **Nobody can flood the others.** Notifications of one app, one computer or one device have limits, and cannot push out a request of an agent or an alarm. Every allowed device can let an Android phone ring at alarm volume for up to 2 minutes. The channel `ring` in Android turns that off.

## What leaves the tailnet

- **Push messages** pass through Google, through ntfy, or through a Bark server and Apple, and all of them can read the text. A note has at most 200 characters there. ntfy and Bark also get the name of the hub. Use an ntfy topic that only you can read.
- **The address of Bark is a secret.** Whoever has it can send messages to that iPhone. Only the iPhone can store or remove it, and nothing gives it back.
- **What an agent reads** goes to Anthropic or OpenAI, with [notifications](security-of-agents.md#notifications-that-an-agent-reads) only after the owner turned that on.
- **The sound of a spoken message never leaves the phone.** The app uses only the recognizer that Android offers as "on device", from Android 13 on, and never another one. It records only while the page with the recording is in front. The app cannot check what the maker of a phone does there.
- **The Android services send nothing outside of the tailnet** once they know that the hub is on it. The libraries that load pictures, videos and sounds in the open app do not know this rule. Such an address holds a random id.

## Reporting

See [SECURITY.md](../SECURITY.md).
