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

The rest of this page is for whoever changes the code, or wants to know it exactly.

## Who may call

- The hub listens on its Tailscale addresses, IPv4 and IPv6, or on loopback in development. Never on `0.0.0.0`. `TSYN_LISTEN=tailscale:<port>` finds the addresses by itself.
- Every request and socket is resolved with Tailscale `WhoIs` on the peer address. Forwarding headers are ignored.
- The caller's login must be in `TSYN_ALLOWED_LOGINS`. Tagged machines must be listed in `TSYN_ALLOWED_TAGS`.
- Routes that report a device's own state (battery, notifications, push tokens) accept only that device.
- The hub does nothing by itself to a device whose owner is not in `TSYN_ALLOWED_LOGINS`. It tries no port there and looks for no address. See [devices of other people](architecture/devices.md#devices-of-other-people).
- A request body has at most 15 seconds to arrive, also when the hub refuses the caller or the route takes no body. After the answer is ready the rest has 5 seconds, then the connection closes. Uploads set their own pace, and a call may run for as long as it needs once its body has arrived.

**A link can only suggest a hub.** `tsynapse://connect` carries an address and nothing else. The app shows that address and the hub in use, and changes nothing before a press. A wrong hub would receive the notifications and files of the phone, so connect only to an address that you know. While the app lock is closed, the link shows nothing.

## Browsers

- A request with an `Origin` header is refused unless the origin is the hub itself or is listed in `TSYN_ALLOWED_ORIGINS`. The hub itself is each of its own names and Tailscale addresses with its own port, so a page that was opened at one of them may call the hub at another one. Whoever could answer in place of such a name could already call the hub from a page at that name. This applies to WebSockets too, so a page open in a tailnet browser cannot drive the hub.
- The `Host` header must match the hub, which stops DNS rebinding.
- An app that changes to [another address of the hub](architecture.md#apps) takes only one that the hub named itself, in the range of Tailscale, and only after the hub there answered with the same id. A hub with https is never exchanged for one without, and a hub on the same computer not at all.

## Commands

- Commands are argument arrays. Nothing is joined into a shell string.
- A node runs only the capabilities enabled in its own config. `terminal`, `agent` and `notifications` are off by default.
- A terminal belongs to the login that opened it. Another login gets 404, and a tagged machine, which has no login, gets 403. The audit log records opening and closing, and `terminal.join` when a device joins a terminal that another one opened, never what was typed or shown. It names the device that closed a terminal. A terminal that ended by itself, was left alone, or was lost with its node has no such device, so `system` closed it.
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
- The 6 digits for [pairing](architecture/phone-control.md#adb-ports) are treated like a PIN: standard input of `adb pair`, no log, no audit entry, no error. They work once, and only while the window is open on the phone, so whoever types them sees its screen. The hub makes the address from what it knows of the phone, never from the request. The caller names only the port and the computer, and the computer has to be a connected one with trust in `adb`. The audit log has `adb.pair` with the phone.
- A paired computer has a shell on the phone. So the app names it before the press, and no other computer takes the code. **Withdrawing the trust in `adb` does not take the pairing back:** the hub no longer uses the computer for the phone, but the phone still lets it in. The owner removes it on the phone, under **Wireless debugging > Paired devices**.
- Unlocking checks before the swipe, before the PIN and before Enter that the lock screen is in front. It stops when the phone does not confirm that, so the PIN does not end up in an app.
- The audit log names the ADB subcommand, never its arguments. A live view is `adb.live.<subcommand>`, `adb.live.join` for another device that joins it, and `adb.live.close`, and an app is `adb.app.<action>` without the package.
- A live view of a phone has the rules of a terminal: only the login that opened it sees it, and its output stays in memory. It needs trust in `adb`, not in `terminal`, because a command over ADB already gives the same power over the phone. Somebody can type a PIN into it, so it does not open on a port that the hub only found by trying it.
- The screen of a phone has the rules of a live view: trust in `adb`, only for the login that opened it, only in memory, and never on a port that the hub only found by trying it. The audit log has `adb.screen`, `adb.screen.join` for another device that joins it, and `adb.screen.close` with the phone.
  - What is shown, touched or typed is never logged, stored or part of an event. The node, the hub and the app pass the pictures on and keep none.
  - The clipboard of the phone does not leave it. Letters that Android cannot type go through it. The node reads what was there, keeps it in memory for about a second and puts it back. A picture in the clipboard cannot be put back, and the clipboard is empty afterwards.
  - The node lets through only messages that it knows. Starting an app, reading the clipboard and connecting a keyboard over USB are not among them.
  - **The phone does not show that somebody looks**, and the app says so before the first view. A program that runs over ADB can post a notification but not take it back, so a mark would stay after a lost connection and be wrong. Android shows its own mark for wireless debugging as long as ADB is open. Who may look is decided by the key that the phone allowed and by the trust in the computer.
  - Android hides windows that forbid screenshots, such as those of banks, and some versions also hide the field for the PIN.
- A package name from a request may only have letters, digits, underscores and dots, so nothing in it can be a command on the phone. The list of apps is private: the hub does not store it, and the app does not keep it after it closes.
- The app remembers the last 50 commands for phones, on the device where they were typed. They never go to the hub, and the output is not kept. Left out are commands that type text or press keys, set a PIN, join a network, or name a password, token or the like. This recognises the usual forms only, so each command can be removed, and all of them with **Clear history**. Another hub address removes them, too.

## Nodes

- Every computer that may call the hub may link as a node, report its battery and its own network cards, mirror its own notifications, send wake packets, be turned off and receive files. The hub uses `adb`, `terminal`, `agent` and `folders`, and gives [copies of its backups](#copies-of-the-backups), only to nodes that are trusted with it: in `TSYN_TRUSTED_NODES`, for example `adb:nTESTa1CNTRL,terminal:laptop.example.ts.net`, or [in the app](#trust-from-the-app). Nobody is trusted at first.
- A report of network cards and networks counts only for the device that the link belongs to, which the hub knows from Tailscale. A computer can lie only about itself, and then the wrong computer wakes when somebody wakes that one. It gets no access to anything. A node learns the MAC address of a computer when it shall wake it, but not in which network that computer is.
- **`power` needs no trust.** A node that is asked to sleep or shut down learns only that, and what it says about it counts only for its own computer. The permission lies on the other side: whoever may use the hub can turn a computer off when its node offers `power`. So the owner of the computer decides it there, with `--capabilities` or the switch in the desktop app. It is on for a new installation. An update never turns it on, and the desktop app asks in a window of the system before it does.
- **The state of a computer needs no capability either.** The hub asks every linked computer once a minute how busy, full and warm it is, how much went over its network and how long it has been running, and no setting of the computer turns that off. The answer has numbers only: no name of a program, a file, an address or a network card. The hub keeps them for 7 days, and its backups have them too.
- **Only the owner of a computer reads its state,** now and before, because the numbers show when somebody works at it. That is the rule for its [place](architecture/devices.md#places), too. Another person on the same hub gets 403, and so does a device with a tag. A computer with a tag belongs to nobody, so every person who may use the hub reads its state.
- **The computer of the hub always stays on.** The hub knows its own device from Tailscale and refuses to wake it, put it to sleep, shut it down, restart it or lock it, with 409 and without an exception. Nothing could wake it again, because the hub is what wakes the others. The app shows none of this for it. A terminal or an agent on that computer can still do what its user may do there.
- The audit log has every request as `device.power.<action>`, with `.forced` at the end when programs were closed without asking them.
- Only a node that is trusted with `adb`, `terminal` or `agent` is asked for the network card of another computer. The hub refuses an address that already belongs to another device, and it never replaces what a computer said about itself or what somebody typed.
- An Android phone with a login may look for network cards, too, but only for itself, with `GET` and `PUT /devices/{id}/neighbours`. The hub names the computers whose card nobody knows, and where each one told Tailscale it is. It takes a card only for one of these computers and at one of these addresses, with the same two limits as for a node. Such a phone could type a MAC address into the config anyway, so this gives it nothing new. A tagged phone is refused.
- Trust works in both directions. A node that is not trusted gets no work for that capability, and the hub refuses what the node sends about it. The log and the node list name each capability that is not used and the entry that would change it.
- **Prefer the device id.** Tailscale never gives an id to a second device. A name is free again once its device is removed or renamed, and a computer picks its own name, so a name alone is not safe.
- The hub therefore ties a listed name to the first device that links under it. Another device with that name needs its id in the setting, also when it is the same computer added to the tailnet again. The hub forgets the device when it starts without the name in the setting. Do not list a name before its computer is on the tailnet, because another computer could take it first.
- The hub believes a trusted node about which phones it reaches, so a node trusted with `adb` can receive a PIN or typed text meant for a phone.
- Development mode only listens on loopback and trusts its own node while the setting is empty.
- **A node checks the hub too.** It sends its first byte only when the connection runs through Tailscale and ends at a device of the tailnet, or when the hub is on the same computer. Without Tailscale a hub's name or address leads to whatever the network at hand puts there. The check asks the local Tailscale for both ends of the connection, so a network that hands out Tailscale addresses does not pass it.
- `TSYN_HUB_DEVICE` ties a node to one hub by device id. Another device at the same address is refused, for example one that took a free name.
- **A hub that moved to a new server is let in when it proves its key.** The node knows the public key from the time when it was linked to the agreed device. The proof signs a new challenge and the device id that Tailscale names for that connection, so a stranger can neither make one nor pass on the one of the real hub. Such a stranger gets one request, with nothing in it but the challenge. To pose as the hub, somebody needs both: a backup, or the disk of the server, and the address of the hub in the tailnet, which only an administrator of the tailnet can give away. If the node uses the name of the hub instead of its address, the name of a device that was removed is enough.
- After a backup got into wrong hands, a new key is made by `UPDATE hub_identity SET signing_seed = NULL` in the database of the hub. Every node that links after that knows only the new one.
- A node does not follow redirects and uses no proxy, so a hub cannot make it ask other addresses. The app does not follow redirects of a computer that receives a file either.

### Trust from the app

`PUT /nodes/{nodeId}/trust/{capability}` lets the hub use what a computer offers, and `DELETE` takes that back. Both work at once and without a restart. Two sides have to agree: the computer has to offer the capability in its own settings, and another device has to allow it.

**Who may allow.** The hub refuses everybody else with 403, and the app says why.

- Never the computer itself, and never a tagged machine, whatever the settings say.
- Without a setting, a phone or tablet that never ran a node and is not [for tests by agents](#phones-for-tests), and only while `TSYN_ALLOWED_LOGINS` has at most one login. With several people, one could make the hub send the PIN of another one's phone to a computer of their own.
- `TSYN_TRUST_FROM` changes this: `phones` also with several logins, `any` for every other device with a login, `none` for nobody, or a list of device ids. With `none`, what was allowed in the app before no longer counts.
- Anybody with a login may take back, because that only closes something.

**The computer asks once.** When it offers something that nobody allowed yet, the other devices get one message, such as "desk asks for your permission: it wants to offer a shell", that leads to **Computers**. The message allows nothing by itself. What was asked about once is never asked again, also not after a no or after it was taken back, so a computer cannot wear its owner down. Removing the computer forgets that. While nobody may allow anything, nobody is asked.

**What keeps it honest.**

- It counts for the device id, never for a name. A computer that joins the tailnet again has to be allowed again.
- Only what a computer offers at that time can be allowed, so nothing is allowed in advance.
- `TSYN_TRUSTED_NODES` always counts and can only be changed on the hub. The app shows it as set there.
- The audit log has `node.allow` and `node.withdraw` with the device that asked, also when it was refused. All other devices get an urgent message with the name of the device, so a stolen phone does not do it in silence.
- The app asks what this means and then for the fingerprint, face or code of the phone.
- Taking back `terminal` ends the terminals of that computer with everything that runs in them, and taking back `agent` stops its agents. Other computers notice nothing.

**What it does not stop.**

- **The hub cannot check the lock of the phone.** Somebody who holds the unlocked phone, or who may run commands on it over ADB, can call the hub as that phone. They can also use everything that is already trusted, so they gain the computers that offer something and were not allowed yet.
- **Tailscale takes the system of a device from the device.** A computer that somebody controls completely can claim to be a phone. It can then allow another computer that offers something, but never itself.
- Whoever does not accept this names the devices in `TSYN_TRUST_FROM`, or sets it to `none` and works with `hub.sh trust` only.

### Copies of the backups

A computer that keeps copies has everything that is on the hub, so this is trust like the one for a terminal. The capability is `backup`.

- **Every node offers it, and none has it.** The offer sends nothing and only makes the question in the app possible. The owner of a computer takes the offer back with `TSYN_NODE_KEEP_BACKUPS=false` or `tsyn install --keep-backups false`.
- It is allowed like the others: on a phone with its lock, or with `backup:<device id>` in `TSYN_TRUSTED_NODES`. Development mode, which trusts its own node with everything else, does not include it.
- Only a linked node that was allowed gets a backup or a content. The hub checks this for each request and answers 403 to everybody else, also to the phone that allowed it. Taking it back stops the next request. **What is already on the computer stays there**, and only its owner can delete it.
- The hub never sends a path. The node takes only names of backups, hashes and an id, and checks each of them, so a hub cannot make it write outside its folder.
- The folder has the mode 0700 and the files 0600. On Windows they are in the profile of the user, which other accounts cannot read. They are not encrypted: whoever can start that computer from another system can read them if its disk is not encrypted.
- The logs on both sides have the names of backups and counts, never the name of a file or its content.
- A node on the computer of the hub is not asked, because that is no second place.
- The hub decides what the newest backup is. Somebody who controls the hub can fill the copies with useless ones, and the good ones are gone after 14 of them.

## Installing

A new computer runs a script that it got from the hub over plain HTTP. What makes that safe:

- **Tailscale encrypts the way and proves the address.** The command names the Tailscale address of the hub, not a name. It first asks Tailscale whether it is connected and whether this address belongs to the device of the hub. Without that, somebody on the network at hand could answer at the same address.
- **The command uses no proxy,** and neither does the script. A proxy sees and can change everything, and on Windows a network can name one by itself.
- **Only a caller that the hub knows gets the script or a program,** like every other route.
- The script contains the SHA-256 of every program and starts nothing that differs. This finds a broken download. It does not protect against the hub itself: whoever controls the hub at the time of the installation chooses the program.
- The script does nothing before its last line has arrived, so a download that breaks off runs no half of it.
- It ties the node to the device id of the hub with `TSYN_HUB_DEVICE`. `tsyn install` keeps that id as long as the address stays the same.
- **A node runs as the user who installed it.** The script and `tsyn install` refuse root. On Windows only the installation needs an administrator, and the task itself runs without those rights.
- **A running node answers on loopback what it does,** for an installation that is about to start it again. The page needs a token from `node.bell`, which only that user can read, takes no request from a browser, and tells the names of the folders in which agents work, but no title and no text. It can also keep the node from beginning new work, only for as long as the one who asks stays connected. Whoever can read the file runs as that user and could end the node anyway.
- `node.env` and `node.log` can only be read by that user. `tsyn node` refuses a settings file that others can read.

## The command from GitHub

`install.sh` of a release on GitHub finds the hub of the tailnet and hands the computer over to it, or makes a Linux computer the hub. It trusts less than its place on the internet:

- **The script knows its version and the public keys of its maker.** Whoever builds the release fills them in. It fetches the files of this one release, and accepts their list only with a signature of one of these keys. The list also has to name that version, so an older release in the same place is refused.
- **Nothing runs before it was checked:** first the signature of the list, then the SHA-256 of each file. A download that breaks off or a changed file ends the script, and what arrived is deleted.
- **It does nothing before its last line has arrived.**
- **The script itself comes over HTTPS from GitHub, and nothing else proves it.** Whoever can change it there can run programs on every computer that installs from then on. Installed computers keep the keys that they know and refuse a release with others.
- **Only a hub of the own tailnet counts:** a device of the same login, or one with a tag. `--hub` chooses one of those and cannot name another address.
- **It refuses root.** Each step that needs it is named with its reason and its whole line, and runs only after a yes at the terminal. There are three: connecting Tailscale, starting Docker, and letting the account use Docker.
- **It updates the hub of this computer only** when that one was signed with a key that the script knows, and only to a release that was built later. The time is in the signed list of both. A newer hub, one whose time cannot be read, and one from a release of its owner's own are left alone.

`pnpm release --publish` refuses while the repository is not public, for a commit that is not on `main` at GitHub, and without signatures. It asks for the visibility once more right before the upload.

## Updates of the nodes

A node installs a new version of itself. **The hub must not get the power to run code of its choice that way**, because a computer may allow it less than a terminal.

- **Every release is signed** with an Ed25519 key that stays on the computer that builds it, outside of the repository, readable only by its owner. The hub has only the public half and passes the signature on.
- **The node learns its first public keys once,** when `tsyn install` writes them to `node.env`. Without a key, or with a signature of an unknown one, it changes nothing and says so in the app.
- **A new key counts only when a known one signed it.** A release carries every list of keys that there ever was, the oldest first. Each list has a number, names the keys that may sign from then on, and is signed with a key of the list before. The node goes through them, passes over a list with a lower number or an unknown signature, and keeps the newest in `release-keys.json` before it looks at the release. A key that a list left out does not come back, also when the hub holds that list back later. The hub cannot make a list.
- **Each key of a list may sign the next one.** There is no main key. Whoever can hand out a release with a stolen key runs programs on the computers already, so a rank among the keys would protect nothing.
- **A computer that is installed again** forgets what it learned and trusts the keys in the script of the hub.
- **The signature covers** the version, the time of the build and the system, the size and the SHA-256 of each program. The node checks the signature before the download and the content after it.
- **A node only goes forward.** It takes a release only if it was built later than the one that runs, so nobody can bring back an old one with a known hole. The one way back is `tsyn.previous`, the program that this node ran before and kept itself. A hub that names that version can cause this step and no other.
- **What a hub in wrong hands can still do:** keep updates from the nodes, or make them go back that one step. It can also give its own key and program to a computer that is installed anew, as described above.
- **The settings of the computer stay.** A new version gets the same `node.env`, so an update never turns on `terminal` or `agent`.
- `pnpm release --install` gives `ssh` the name of the hub after `--`, and refuses names that begin with a dash. The hub checks the SHA-256 of the archive that arrives and then runs the `hub.sh` in it.
- **A lost key** costs nothing when the newest list names another one that is still there. Without a second key it costs one installation on each computer: move the old file away, build a release and run the install command there.
- **A spare key** is made with `pnpm release:keys --spare`, in a folder of its own that belongs in another place. `pnpm release` refuses to sign with a key that the newest list does not have, and it makes no new key in place of one that is gone.
- **A stolen key** alone is not enough, since the thief also needs the hub. A list without it ends its use on each computer that gets the next release. If the thief had the hub too, install each computer again.
- **A `tsyn` from before the lists** passes over them and knows only the first key. As long as such computers are served, see [versions.md](versions.md), the first key has to sign the releases, or they need one installation.

## Updates of the apps

The same rule holds for the app on a phone and on a desktop: the hub hands out files and has no key.

- **Three keys**, one for each kind, are made on the computer that builds the first release and stay in `~/.tsynapse-release`, readable only by their owner. `pnpm release` never prints them or the password of the Android key.
- **The Android app** takes a file only when the hub names a higher `versionCode`. Before the install it checks the size, the SHA-256, the name of the package and that the certificate is its own. Android then checks the certificate again and refuses an older version.
- **The buttons in the notification about an update** go to a receiver that no other app can reach. They name only the version that the question was about, never an address or a file: the app looks at the hub again and checks the file as always, or waits a day.
- **A test build follows nobody.** It is signed with the debug key of Android, which is public, so everybody could sign an app for it. A release refuses to contain such an app.
- **The app may install apps** only after the owner allowed it in the settings of Android, or [with root](#root-on-android). It uses that for its own package alone, and names it in the request.
- **The desktop app** checks the signature with the key that was built into it. The signature also holds the version, so a hub cannot offer an old app under a new number. The file always comes from an address of the hub, whatever the answer names. That can be one of its other addresses in the tailnet. The app does not compare the id of the hub there, because the signature decides.
- **An app for macOS that is older than the release** comes from a second signed list, and the hub offers it only when the key is that of the release. `hub.sh` refuses to add one with another key. The Mac checks the signature of the app itself, as always.
- **Plain http** is used only when the address of the hub leads to the tailnet or to the same computer. Any other hub needs https.
- **The version before** is a copy of the app that ran, in the settings folder of the app. Whoever can write there can also change the app itself.
- **What a hub in wrong hands can still do:** keep updates from the apps. The page with **Get the Android app** can also offer another app to a phone that has none yet. So install the first one while you trust the hub.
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

| | A fixed port through root (used) | Wireless debugging of Android 11 and newer (not used) |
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
- `GET /devices/{id}/unread-messages` has the text of the messages that a phone got and has not read. Only that phone can ask, and the hub forgets the text when a message is over or read.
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
- Nothing is sent without a press on Send, or on Clipboard for a text, and nothing is shown before the app is unlocked. The only exception is a device in the top row of the share sheet: the press on it is the confirmation, so the files are sent after unlocking.
- For that reason the top row does not use the ids of the devices. Each one has a random token of 128 bits that only the app and Android know. An app that makes up such an intent without the token gets the usual sheet. The token changes when the device is gone and comes back, and all of them end with the hub address.
- The names of up to 8 devices are visible in the share sheet and in the menu of the app icon, also while the app is locked.

## Synced folders

A node with `folders` in `TSYN_NODE_CAPABILITIES` syncs folders with other computers. It is off by default and needs [trust](#nodes) like a shell, because whoever controls the hub could otherwise ask a computer to share a folder. In the desktop app the owner turns it on with a switch, after a question in a window of the system. Changing the hub turns it off.

- **The node decides which folder is allowed,** not the hub. It has to lie in the home folder and cannot be the home folder itself. Refused are hidden folders, where keys and settings are, the folders where programs keep their settings or start from, folders of a cloud service, folders that hold a Git repository, and the folder of a hub with its passwords and backups, which `hub.env` gives away. Links are followed before the check, so none leads outside.
- **Only a person sees and changes them.** A device with a tag has no login, so the hub answers it with 403, also when the tag is in `TSYN_ALLOWED_TAGS`. The names and places of folders are private, and taking a computer out of one stops what the owner relies on.
- **A bad file travels, too.** Whoever can write into the folder on one computer writes into it on all of them. Nothing in tsynapse starts a file from there.
- **Files of two computers come together only after a yes.** A computer refuses files that nobody knew of when the folder was chosen.
- **[Syncthing](https://github.com/syncthing/syncthing) moves the files,** directly between the computers and encrypted once more with TLS inside of the tailnet. The hub learns the names and places of the folders how many files a computer counted, and for each folder how many files and how much data are still missing, never a file or its name. It keeps the public id of each engine and passes it only to computers that share a folder and are trusted.
- **The node fetches Syncthing from GitHub,** from one fixed address for each version. The SHA-256 of the archive and of the program are in our code, and the program is checked again at each start. Its own updates are off.
- **It asks nobody outside of the tailnet.** Discovery, relays, NAT, usage reports and crash reports are off before its first start. It connects only to addresses of the tailnet and accepts only computers that the node named.
- **Its page is on loopback,** on a new port with a new key at each start and a random password that is not kept. Without a password every program and every user of the computer could change its settings.
- On macOS 12 the engine is an older version without fixes to come. It opens no port and only connects to the others.
- The audit log has `folder.create`, `folder.update` and `folder.remove` with the id of the folder. No log has the name of a file.
- **It is not a backup.** A deletion travels, and the copies in `.stversions` are gone after 30 days.

## Requests the hub makes

- A health check only uses http and https, follows at most three redirects, ignores proxy settings, gives up after 10 seconds and never reads the body.
- The address is checked when it is dialled, after the name is resolved and again for every redirect. Loopback, link-local, multicast and cloud metadata addresses are refused, and so are Tailscale's service addresses, which end on the hub's own computer.
- An IPv4 address inside an IPv6 one is checked as well: mapped, compatible, NAT64, 6to4 and Tailscale's 4via6. The local NAT64 range `64:ff9b:1::/48` is refused as a whole, because its layout differs per network.
- A check reports the status code or one of the hub's own phrases. Text from the other side is never stored or pushed.
- A redirect target is not told which address the check started from.
- At most 20 checks run at the same time.
- **The address of a Bark server** is typed by a person, too. It has the same checks when it is saved and when it is dialled, no redirect is followed, and a name or password in it is refused. The page gets one of the hub's own phrases or the short reason that Apple gave, never the text of the server, because that repeats the key.

## Coding agents

An agent runs with the rights of the user who runs the node. `agent` works only when it is in `TSYN_NODE_CAPABILITIES`, `TSYN_AGENT_ROOTS` names at least one folder and the hub [trusts the node](#nodes) with it.

- When the hub no longer trusts a node with `agent`, the node stops its agents, because nobody could stop or answer them. It keeps the events that the hub does not have yet and sends them once it is trusted again.
- An agent starts only inside those folders. The path is checked after its symlinks are resolved. This limits where an agent starts, not what an allowed command can reach.
- **A question has a folder of its own beside those** (`questions/<session>` in the settings folder of the node). The node makes it, names it after the session and lets a session start or go on there only when the folder is exactly that one, also after its symlinks are resolved. No request can name it. It is empty at first, and no agent of another session is offered it. The rights are those of any session with `ask`: the agent looks around by itself and asks before anything else.
- **A question goes to the company of the agent that answers it,** and with "whoever has the most room" that is Anthropic on one day and OpenAI on another. The line below the box names the agent before anything is sent, only the shown one is asked, and the owner can choose one for good.
- **Which repository a folder belongs to** is asked only of a trusted node and only for folders inside those. The node leaves the login, the port and everything after a `?` out of the address of the remote before it sends it, so a token in it stays on the computer. The address groups sessions into [projects](architecture/projects.md#what-a-project-is) and gives nobody a right: a session keeps its folder, its policy and its computer wherever it is moved.
- Nothing turns permission checks off. An unknown policy is refused, and no request can choose a mode that skips them. `auto` is the policy that allows most. In it the program of the agent decides, not tsynapse: the node gives no yes that the owner did not give.

| Policy      | Claude Code                                                                                                      | Codex                                                                                           |
| ----------- | ---------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------- |
| `ask`       | mode `default`                                                                                                   | read-only sandbox, asks on request                                                              |
| `edit`      | mode `acceptEdits`                                                                                               | sandbox that may write in the folder, asks on request                                           |
| `auto`      | mode `auto`: its own safety check stops risky actions or asks                                                    | sandbox that may write in the folder, and its own automatic review decides about what leaves it |
| `read_only` | mode `plan` with the tools that read files and the web, no shell and no MCP tools, and what would ask is refused | read-only sandbox, never asks                                                                   |

- No answer is a no. That covers silence for as long as the owner chose, 10 minutes to 24 hours and 8 hours at first, a stopped session, a request the node cannot read and a node that ended. A yes counts only while the node waits for it.
- **`auto` is a check, not a promise.** The check is a model of the agent's maker, and it can be wrong. It sees what the agent wants to do before that happens, and nobody else does. Use it for folders whose content you can get back.
  - What Claude Code stops becomes a line in the session with the reason. After three stops in a row, or 20 in all, it asks, and that is a request like any other: one push message, and a yes only on the page of the request. The node asks for the mode once for each process, so it never ends that pause by itself. The automatic review of Codex asks nobody. It stops the action, and after several in a row Codex ends the turn.
  - There is no button that lets a stopped action through, because neither program offers one to others. The owner can write in the session that this one action is allowed, and the check takes that into account.
  - The node believes only what the program says about its mode. When the model, the version or the account has none, Claude Code asks as in `ask`, and Codex works as in `edit`, which asks before anything outside of its sandbox. The session shows what holds and why. A computer with an older tsyn starts the agent with `ask`.
  - `ask`, `edit` and `read_only` turn the mode off in the settings that Claude Code gets, so neither the project nor the user's own settings can turn it on there. Claude Code therefore enters `auto` only with a new process, while it rests, and leaves it at any moment.
  - Until a plan is approved nothing of this is active: the check of Claude Code stays off while it plans, and Codex gets its reviewer only after the yes. A question is never answered by the check, and a plan always waits for the owner.
- The end of a request is fixed when it is asked. A later change of the setting does not make it longer, and an answer after the end is refused. "Let it ask again" is a message to the agent, which then makes a new request that has to be read and answered like any other.
- After silence the agent stops its turn. It does not get the chance to reach the same thing in a way that needs no answer.
- A message that waits for a computer is checked again before it is delivered: the login or tag that sent it must still be allowed, and the computer must still be trusted with `agent`. It is never an answer to a request. The hub deletes the text when the message was delivered, taken back or given up. What was not delivered stays readable in the session.
- The request shows every argument, the command first, and says when one is empty. Invisible, blank and direction-changing characters are written out. When a request is too long to show, its first line says how much is missing.
- The app offers a yes only on the page of the request, behind the app lock, after its last line was on the screen and while it is known which computer asks. Neither answer works in the first second, so the second tap of a double tap that opened the page decides nothing. The app recognises the first line of a request that was cut and then offers only a no. The sentence is written by `node/agent/render.go` and read by `features/agents/approvals/request.ts`, so change both together.
- A bubble shows a request and offers a no, never a yes. The no works after the first second, too. The button for a yes opens the page of the request in the app, with all of its conditions. A question and a plan are only answered there. A notification offers neither.
- A bubble and the field for an answer in a notification send a message to a session and nothing else. Android asks for the unlocked phone first, and the app checks that again. With the app lock on, a notification has no such field, and a bubble shows and reads nothing until the owner is recognised, with the same delay as the app. Until the app has told the native part whether the lock is on, it counts as on.
- Every app that the owner lets read notifications can also press what is in them. So it can send its own text through the field for an answer while the phone is unlocked and the app lock is off. Android offers no answer in a notification without this. It cannot allow a request.
- A yes can count for the rest of the session, but only for a shell command, and only when it is given on the page of the request under the same conditions. It covers the same command, character for character, with the same arguments in the same folder, and no pattern. Another argument, for example to leave the sandbox or to run in the background, asks again, and so does every file change and every other tool. What the command does can still change, because the agent may have edited the script that it runs. The node keeps the answer in memory until the program of the session ends, so an agent that was closed for being idle asks again. Nothing is written to the settings of the agent, the timeline has each use in the row of its command, and the audit log has the yes as `agent.allow_for_session`.
- A request of a helper has the same rules as one of the agent, and says which helper asks. The name is a hint from the program of the agent and decides nothing. The node waits at most half a second for it, and then asks with the kind of the helper alone. A yes for the session covers the same command for the agent and all of its helpers.
- **A question** of an agent changes nothing, so it can be asked in every policy, also `read_only`. The app sends the positions of the choices and the owner's own words, and the hub refuses answers that do not fit the question. The node gives the agent the text that the agent itself wrote for these choices. An answer is never a yes to a command. When the question of Codex asks for something secret, such as a password, the node answers for the owner that nobody gives it, because the answer would be stored with the session.
- **A session that starts with a plan** changes nothing before the plan is approved. Claude Code works in mode `plan` and Codex in its read-only sandbox, and until then the node refuses every request for permission by itself, without asking the owner. The app offers "Approve" under the same conditions as a yes. After that the policy of the session holds, so an approved plan is not a yes to the commands in it. One gap is left: a command that the user's own Claude Code settings allow runs without a question, also while it plans.
- What a prompt or a tool wrote, every request for permission, every question and every message about a problem is shown by the app as plain text: no HTML, no links, no pictures. Invisible and direction-changing characters are written out there too. The colours of a diff come from the first character of a line and from nothing else.
- Only the answer of an agent and its plan are drawn as Markdown. A web page that the agent read can make it write anything, so the app treats this text as hostile, too:
  - It knows headings, emphasis, code, lists, quotes, tables, rules and links, and draws them with its own components (`features/agents/text`). HTML stays the text that it is.
  - Showing an answer never causes a request. The only pictures in a session are the ones that somebody attached to a prompt and the ones that the agent [showed with its tool](#pictures-of-an-agent), and both come from the hub. A picture in the text of an answer is a link that is called "Picture".
  - A link leads to `http`, `https` or `mailto` and nowhere else. An address with a login, a backslash, an escaped host or a hidden character is no link, and is written next to its text. One of more than 600 characters stays as it was written, because the question on a small phone could not show it whole. On the web a link is not an `<a>`, so no browser opens, loads or previews it by itself.
  - A link to `tsynapse://devices/<id or name>` names a device of the tailnet. The app looks it up in the list of the hub and shows a card with the name and the state from there, whatever the text of the link says. The buttons on it open its screen or a terminal, or wake it, and the app builds their addresses from the device. Nothing on the card turns a device off or runs a command, and nothing opens without a press. A name that is not in the list, or that two devices have, stays plain text. A paragraph gets at most 3 cards.
  - A tap on a link opens nothing. It first asks, with the host, the whole address, and a warning when letters of the host can look like others. The text of a link can name another address, the question cannot.
  - A link to `localhost` of the agent's computer opens without a question, because it reaches nothing but a [web page that this agent runs](#web-pages-that-an-agent-runs). When its text names another address, such as `bank.example` or another port, or is very long, it asks like every other link. A text like "your bank" names no address and asks nothing, so such a page can still pretend to be another one. The address in the browser shows the computer.
  - Hidden characters are written out in every part of it, also in code, tables and the text of links. "Copy" takes the text as the agent wrote it, with these characters.
  - An answer cannot look like a request for permission. That has its own card outside of the timeline and its own page. A task in a list is a picture of a box and cannot be pressed, and the name above a block of code comes from a list in the app, not from the answer.
  - What a helper wrote is shown only on the page of the helper, by the same rules. A task that the agent gave it says that it comes from the agent. Its description and its kind are one short line, with hidden characters made visible.
  - Nesting ends after 8 levels, and of a very large answer the app draws a part and a button for more. The time to read an answer grows with its length only, also for 64 KiB of a single mark.
- A bubble follows the same rules with `commonmark-java` as the parser. It draws emphasis, code, lists and quotes. HTML stays text, hidden characters are written out, and nothing in it can be tapped: a link and a picture show their address in brackets, except a link to a device, which is only its text. Nesting ends after 8 levels, and a very long answer is marked up only in part.
- What an agent did is folded into rows, such as "Ran 5 commands". The number of failures is always on the row, and the last failure stands below it once the agent went on to something else. A request that waits is on its row and on its card. Who said yes is in the row of the tool. When two tools of the same name were open, it stands beside them, because the app does not know to which one it belongs.
- The first words of such a row, such as "Ran" or "Changed", come from the app. The rest is the command or the path that the agent used, with hidden characters written out. A row says "Changed" only after the agent reported success. A diff is what the agent reported, not a comparison of the files. When the node cannot know what was there before, it sends no diff.
- **Pictures and files that go with a prompt** can be read by every device that may call the hub, like the prompt itself. The hub finds the type in the content and never believes the name or the sender. Only PNG, JPEG, GIF and WebP that it can measure, with at most 8,000 pixels on a side, count as pictures and are shown. Everything else, also HTML and SVG, comes only as a download of type `application/octet-stream`. Every answer has `nosniff` and a policy that runs nothing.
- The node asks the hub for each of these files and checks its size and SHA-256. They are in `attachments/<session>` in its settings folder, with access for that user only, and never in the project. Names are made safe before they become a path. The node deletes them with the session or its output.
- Claude Code gets one more rule: it may read the files of its own session without asking. The rule covers no other folder and allows no change. Codex can read them already, because its sandbox limits only what it writes.
- A picture can hold text that tries to give the agent orders, such as a screenshot of a web page. The agent has the same policy as without the picture, so what it may do does not change.
- Rules in the user's own Claude Code settings still apply to `ask` and `edit`, so a tool that is allowed there does not ask. In `auto` Claude Code leaves out the ones that would allow any command. They cannot widen `read_only`. MCP servers from the user's own Codex settings run in every policy.
- Settings, hooks and MCP servers from the project folder are not loaded, because a repository could use them to allow itself. For Codex the node marks the project and every folder above it as untrusted, also when the user trusts it elsewhere. This holds for the session only and changes no file.
- Any device that may call the hub can answer, also the computer the agent runs on. A command that somebody allowed can therefore reach the hub as that computer. Allow commands with that in mind. In `auto` such a command can run without anybody seeing it first, and what stands in its way is the check of the program. Through the hub it could answer its own request, start another session or plan one, so choose `ask` for an agent that reads what strangers wrote.
- The agent is told how to name the computer it runs on in an answer, by its device id from the hub. The node puts the id into these instructions only when it looks like one. Codex takes one text of instructions, so the node first reads the user's own from its settings, without those of the project, and puts both together. When it cannot read them, Codex gets no text from tsynapse.
- **The limits of an account are asked from the program of the agent, never with its token.** The node reads no file with a login and sends the hub only what the program says: the name of the account, usually an email address, its organization, its plan, the limits and the credits. The hub keeps this in its database, so it is in the backups too, and shows it to every device that may call the hub. Neither the node nor the hub writes the name into a log.
- **To count tokens, the node reads the conversation files of the agents.** It opens only those of the sessions that the hub names, in the folder of the program on its own computer, and an id that could lead out of that folder is refused. Only numbers and times leave the computer, never a word of a conversation. A number is what the program wrote down, so it is a hint and no bill.
- The agent gets a short list of environment variables: the user, paths, locale and where the agent keeps its settings. It gets no `TSYN_` variable and no other secret from the node's environment, also no API key. The agent has to be logged in by itself.
- Claude Code asks through an endpoint on loopback that exists while the session runs. It needs a random token, refuses browsers, and can only ask.
- The hub sends an agent a prompt of its own only to continue a turn that a restart of the computer interrupted or a usage limit ended. The text is fixed, the policy, the folder, the model and a plan that is not approved stay as they were, and the timeline marks it as sent by the hub. `agentsGoOn` turns it off.
- **A hand-over at a usage limit gives the next agent no new rights.** It is off until the owner turns it on, for all sessions of an agent or for one. The next session belongs to the same device and has the same folder. Its policy is the narrower one of the first session and of the rule, in the order `read_only`, `ask`, `edit`, `auto`. A policy that the hub does not know counts as `read_only`, the narrowest. A session whose plan is not approved is handed over only to an agent that plans first, too. Requests for permission are not handed over, each agent asks for itself. The computer still has to be trusted with `agent`, and the folder has to be inside `TSYN_AGENT_ROOTS`. The login is not looked at again, as for a turn that goes on after a reset: it is the same task of the same owner.
- The next agent reads prompts and answers of the first one, so the company behind it gets them. The switch in the settings is the consent to that. The answers are quoted under a heading that names their author, and text in them can still mislead the next agent, like any file in the folder. It stays inside its policy. The hub logs and audits only that a task was handed over (`agent.hand_over`), and the push names both agents and no text.
- **A manager leads workers without new rights.** The [tools](architecture/projects.md#the-tools-of-a-manager) reach only the project of the session that uses them, and only computers that are trusted with `agent`. The hub decides this for each call from its own tables. What the agent sends is only a name, and the node cannot speak for a session of another computer.
  - A worker gets the narrowest of three policies: what the manager may do now, what it asked for, and what the owner chose in the settings. No tool changes a policy or answers a request, a question or a plan. Requests of a worker go to the owner, never to the manager. A session with `read_only` has no tools, and one whose plan is not approved cannot start or wake a worker.
  - **Text of an agent is never taken for the owner.** The hub writes a fixed sentence before it and `> ` before each of its lines, also after unusual line ends, and removes control characters and those that change the direction. A backslash goes before each `@` that begins a word, because Claude Code reads the file behind such a mention without a question, wherever it is. The agents are told that a quoted text is a report and no permission. A model can still be misled by what it reads, so the limit that holds is the policy.
  - The tools run without a question, because they do nothing that the policy of a worker does not decide again. The rule in Claude Code allows only this server.
  - The server is on loopback, exists while the program of the agent runs, needs a random token of that run, and refuses browsers and other host names. The token is in the environment of the agent, not in its arguments. A command that the agent runs could read it there and use the same tools, which gives it nothing that the agent does not have.
  - The worker belongs to the device that started the manager. Its login is not looked at again, as at a hand-over. The owner can stop a worker on the page of the project, and then no agent can wake it.
  - Loops end at the limits: 12 workers at once, 30 starts and 60 messages in an hour. The audit log has each start and stop of a worker and each message to one, without the text, and the text is in no log.
- **What an agent [leaves for the owner](architecture/left-for-the-owner.md) is its text, never a wish of the owner.** It is one line without control characters, and the app shows it as plain text. The answer goes out as a message of the owner, with the sentence behind `> ` and a backslash before each mention, also in a choice that the agent offered. It counts only for the words that the owner read. An agent reaches its own entries, a manager also those of its workers, and nobody can answer one with a tool. The audit log has the answer and the tick without the text.
- The message of the morning has only numbers: how many agents finished, failed, wait for an answer or still work. No title of a session, folder, prompt or answer leaves the hub with it.
- **A plan sends a prompt later, and allows nothing more than the owner could do now.** Any device that may start a session can make, change and delete one, and nobody else: a web page and a node have no way to make one, and an agent gets none. A command of an agent that reaches the hub counts as its computer, as described above. The plan belongs to the device that changed it last. Before each prompt goes out the hub checks that this login or tag may still use it, that the computer is trusted with `agent` and that the folder is inside `TSYN_AGENT_ROOTS`, as for a session that is started by hand. A new session gets exactly the policy that is in the plan, and a session that exists keeps its own. When none was chosen, the hub writes the one of the settings into the plan as it is made, and a later change of the settings does not reach it. A plan or a hand-over with `auto` works like any other session where the computer, the program or the model has none: it asks, and the session says why. The app says so before the plan is made, as far as the hub knows it by then. A plan can never answer a request for permission, approve a plan of an agent, or start in a folder where another agent may write at that moment.
- **A plan wakes only a computer of the one who made it.** The hub compares the login of the plan with the owner of the computer in Tailscale, also when the hub allows both logins. A computer with a tag has no owner, so every login that may use the hub can wake it. A plan of a tagged machine wakes only what has a tag. Wake on LAN that is turned off stays off, and the computer of the hub is never woken. The audit log has `agent.schedule.wake` with the computer when the packets were sent. A plan that may not wake leaves no entry, because it asks again every 15 seconds, and its run says why.
- **Every plan has an end.** One time is over after its run. A repeated one ends at the time or after the number of runs that the owner chose, and always when 3 runs in a row failed, so a broken plan does not use up a subscription. One push tells it, without the prompt. Turning the plan off, deleting it or deleting its session ends it at once, and a prompt that waits for its computer is taken back. The audit log has a prompt that is planned, changed or sent as `agent.schedule`, never with its text. Prompts of plans are in the database and its backups like those of sessions.
- Text that an agent is still writing leaves its computer only while somebody has the page of the session open. The hub passes it on from memory to devices that may read the session. It is never stored, logged, audited or part of `/events` or a push message. Only the finished event is stored, like before, and what an agent thinks never is.
- **What a session changed in its folder** goes from the node through the hub to the app that asks, and to nobody else. The hub stores and logs none of it, the answer has `Cache-Control: no-store`, and no event or push message names a file.
- To compare, the node runs the Git of the computer, and treats the repository as untrusted input. Git gets fixed arguments. The hub names only a session and a path, which has to be inside the folder, is taken literally and comes after `--`, so it cannot become an option. A private Git folder in the settings folder of the node takes the place of the one in the repository, so the settings, hooks and filters of the repository are never read. Hooks, `fsmonitor`, external diffs, pagers, editors and credential helpers are off in each call. The repository gets no commit, branch, stash or new index from it.
- This private folder holds copies of the files that were not committed when the session began, up to 5 MB each and 100 MB together. Only the user of the node can read it. It goes with the session. What Git ignores, such as `.env`, is not copied, not compared and not shown.
- It also gets the files that changed until each turn began and ended, within the same limits, and the first 160 bytes of each message to the agent. About 64 MB of them are kept, and at most 50 turns. They go with the session and are never logged. The hub passes the list of turns on and stores nothing of it.
- Git may renew the date of an object in the `objects` folder of the owner's repository when a file has a content that is already stored there. Nothing else in that repository changes.
- **To find the pull request of a branch,** the node runs `gh`, the GitHub CLI, with the login that its user has there. The node reads no token and passes none on: it gets only the answer of `gh`. The arguments are fixed. The owner, the name of the repository and the branch go in as variables of a GraphQL request on standard input, so none of them can become an option or a part of the question, and the request only reads. It always goes to `github.com`, and only when the address of the remote is there. `gh` runs outside of the repository and without the `TSYN_` variables of the node. The hub takes only a link that begins with `https://github.com/`, and the app asks before it opens one. Neither the branch nor the title is logged or stored.
- **A worktree** is the one thing that the node writes into a repository of the owner, and only when the owner picked it for a session: a new branch `agent-…` and the entry of the worktree. The name of the branch that it begins from has to be in the list that Git gives for the repository. Hooks do not run, and the files are written through a private Git folder, so no filter of the repository runs either. Files of Git LFS therefore stay pointers until somebody runs `git lfs pull` in the worktree. The folder is in `.worktrees` inside a folder for agents, and an agent there has the same rules as anywhere else.
- **A session that goes on from an answer** of one in a worktree gets a worktree by the same rules, without a new question about the branch: it begins from the commit of the old one, which the node remembers itself and does not take from the hub. The changed and new files are copied between the two folders and never through a link out of either. Files that Git ignores, such as `.env`, stay where they are. The names of the conversation and of the answer may hold only letters, digits, `-` and `_`, so neither can become an option of the program.
- A worktree is removed only when the owner asks for it or deletes its session, and only when no file in it has changes that are not committed and every commit is on a branch. Otherwise it needs a second yes, which names what would be lost. Files that Git ignores go with it, as `git worktree remove` does it. Only `.env*`, `*.local`, `*.pem` and `*.key` count as made by hand, outside of folders with dependencies such as `node_modules`: the second question names them, and a deleted or old session leaves its worktree where it is because of them.
- Any device that may send a message to a session can stop its turn. The audit log has it as `agent.interrupt`.
- A message of the queue is stored in the hub like one that waits for a computer that is away, and its text is never logged. Any device that may send a message can change, remove and send it. The audit log has a change as `agent.message.edit`, without the text. Before the hub delivers it, it checks again that the login that wrote it may still use the hub.
- The search for sessions reads prompts and messages, which every device that may call the hub can read anyway. The words are never logged: the hub writes the path of a request into its log, without what follows it. The answer has `Cache-Control: no-store`.
- Any device that may send a message to a session can change its model, its effort and its policy, within the four policies above. The app asks once more before a policy that allows more than the one the session began with. The hub does not ask, because the same device could start a new session with that policy. This holds for `auto`, too: every device that may call the hub can choose it. Every change is a line in the session, and the audit log has it as `agent.settings`.
- The policy of new sessions is a setting of the hub, one for each agent and an exception for a computer. It is `ask` until somebody changes it. Any device that may call the hub can change it, and it counts only for a start that names no policy. The audit log has each change as `settings.agent_policies`.
- `read_only` is more than a mode, so Claude Code takes it, or leaves it, only with a new process. When a program does not confirm another policy, the node sets the old one again. The node tells the hub the policy that the program has after every change, in its stored events. So the hub never shows less than the agent may do for longer than the link is away. For Codex a stricter policy is refused in the middle of a turn, because it would count only from the next turn on.
- A stricter policy ends every "yes for the session" that was given before. While an agent plans, a new policy is only remembered: it does not end the planning, and it counts after the plan is approved. `read_only` is refused until then, because a plan that nobody may carry out has no use.
- The search for files answers with names below the folder of the session, never with contents, and leaves out what Git ignores. The folder must be inside `TSYN_AGENT_ROOTS`, as for a start. A link that leads out of the folder is not followed and not listed. Neither the names nor what was searched for is logged or part of `/events`.
- **Codex sessions know the skills of the owner.** A skill is text that the agent follows, and it can hold scripts. The agent runs them with the rights that it has anyway: the policy of the session decides about each command, as for any other. A skill gives nothing more. By its source, Codex 0.179.0 reads no `hooks` and no `allowed-tools` from a skill, so what a skill allows itself for Claude Code does not count there.
  - The node reads the folders in `~/.claude/skills` of its user, or in `CLAUDE_CONFIG_DIR`: of each `SKILL.md` the first 64 KiB, and of the other files only their names, sizes and modes. For the names that Codex has already it reads the `SKILL.md` files in the folders of Codex. It looks at no more than 500 skills, 2,000 entries in each and 6 levels.
  - It writes only links, and only into its own settings folder. A link leads to a folder that lies in the folder for skills, or to the target of a link that the owner put there. The name of a skill never becomes a path: names with slashes, `..` or hidden characters are left out.
  - The app shows which skills hold scripts or hooks. What a skill says about itself is text from outside: it is cut, stripped of hidden characters and shown as plain text.
  - The names of skills say something about their owner, so they are in no log and not in the audit log. The hub stores the names of those that are off, and passes the list on with `Cache-Control: no-store`. Any device that may call the hub can read the list and change the choice, which the audit log has as `agent.skills`.
- To list its commands, the program of the agent runs for a moment in the folder, with the same settings as a session: nothing from the project folder is loaded that could allow something. Hooks and MCP servers are off, and there is no prompt. Names and descriptions are cut, and the app shows them as plain text.
- Prompts, output and arguments are stored in Postgres and, until the hub has them, in the user's configuration folder with access for that user only. The list of an agent's process ids is kept next to them on macOS. They are never logged and never part of an event or a push message, and neither are the names of attached files, the questions of an agent and the answers to them. A push message names the session, the computer, the tool and the device that answered. The state of the agents at work, which goes to phones that show it, has the same and the numbers of agents and tasks, but not the text of a task, because an agent writes that. The output of a session goes 90 days after its last change, or after the time that the owner chose, and with it the text of its requests, its pictures and its files. A picture or a file that went with no prompt is deleted after 24 hours. The first prompt, the title, the folder and the result stay for a year. A session can be deleted at once, for example when a tool printed a password, and one can be kept for ever. What was deleted stays in the backups that were made before.

### Phones for tests

An agent never gets a phone by itself. The owner marks one as for tests by agents, and only such phones exist for agents. The rules are in the hub (`testphones`), so a node or an agent cannot pass them by.

- **Who marks a phone:** the devices that may [trust a computer](#trust-from-the-app). An agent runs on a computer and could call the hub from there, so a computer with a node cannot mark one. Every device of the owner may turn it off or take the phone back.
- **What the owner gives:** the whole phone, as if the agent held it in its hand. It sees what is on the screen, also notifications that arrive, and can press everything, also in apps with an account. The app says so before the first yes. A phone with private accounts is no phone for tests.
- **tsynapse on such a phone,** also its page in a browser, takes the phone for the owner. An agent can press there what the owner can: answer what another agent asks, start agents and open terminals. The hub cannot tell the two apart. It only takes the right to trust from the phone, so an agent cannot give itself another computer or phone.
- **The yes for the phone counts for all its tools.** They ask for no further permission in `ask`, `edit` and `auto`. A session with `read_only` gets none, and one whose plan is not approved can only look at the list. The hub checks the policy again at each use.
- **No shell and no root.** The hub makes every command itself. A name of an app has only letters, digits, underscores and dots, a key comes from a list, positions are numbers, and a text goes through standard input. Nothing the agent writes becomes part of a command.
- **One kind of file: an APK that the agent builds.** The node sends it only from the folder of the session or the folders where agents may work, and follows links before it checks this. It has to be a whole APK. Its name on the way is always the same, so a path never becomes part of a command. Android checks the signature, so a build replaces only an app that was signed with the same key. A new app gets no permission by itself, but the agent can press "Allow" on the screen. The path is neither in the audit log nor in the log of the hub. The build stays on the phone until somebody uninstalls it.
- **Files for a simulated phone:** `pick_file` takes any kind of file, but only for a simulated phone, only while its app waits for one, and only from the same folders. Its name on the phone has only letters, digits, dots, dashes and underscores. Neither the path nor the name is in the audit log.
- **Permissions on a simulated phone:** `answer_permission` answers only there and only while the app asks. The name of the permission comes from the app, so the agent gets it with what the phone shows and not in the words of the hub.
- **No PIN.** A phone that stays locked is said to be locked.
- **Not on a guessed port:** as for the screen, because another app could be what answers there.
- **What the phone shows is data.** The hub puts `> ` before each line of it, under a fixed sentence that says that it comes from the phone and is never a wish of the owner. The picture has the same sentence. A model can still believe what it reads, so a phone for tests should hold nothing that must not be pressed.
- **A simulated phone** is a container on the computer of the agent. It has no capabilities of Linux, cannot gain rights, and has limits for memory, processors and processes. Its network has no way out: the app reaches this computer, but no other phone, not the internet and not the tailnet. The image is fixed by its checksum, and the node never fetches it. A program on the same computer can reach the ADB port of such a phone, which holds only the build and what the agent typed. The container runs as root inside, because the image cannot do without.
- **Kept:** the audit log has `test_phone.allow`, `.forbid`, `.take_back` and one entry for each tool, with the phone. It never has a text, a picture, an app or a position. Pictures and what the phone shows stay in memory and go to the agent. The session shows each step with what the agent asked for, also a text that it typed, but not what the phone showed. The program of the agent keeps its own record on its computer, as for everything it reads.
- **The helper** that reads the screen is built into `tsyn`, and a test compares its checksum with the one in its release. It has no icon and asks Android only for the network, as nearly every app does. It reads the screen only when ADB starts it. It stays on the phone until somebody uninstalls it.

### The devices of the owner

An agent sees which devices the owner has, can wake one, can send files to one, and can run a command on another computer. The rules are in the hub (`devicetools`), and each device has a setting for it.

- **What an agent sees:** name, system, on or off, when it was last seen, and the battery. It sees no address, no place and no owner. What it sees goes to Anthropic or OpenAI like everything else that an agent reads. A device with `never` or of another person is not in the list, and asking for it by its name says that there is none.
- **What it does needs a yes** for each time, as long as the setting is `ask`. The hub checks that the yes was given in this session and for exactly this question, so a yes for one device does not count for another.
- **Who may give agents more:** the devices that may [trust a computer](#trust-from-the-app), because an agent could change the setting from its own computer. Every device of the owner may make it stricter.
- **Only files in the folder of the session can be sent,** or in its worktree. Links are resolved first, and the node opens each file from that folder in a way that cannot leave it (`os.OpenInRoot`), so a link that is exchanged in between leads nowhere. A file outside is refused with the same words whether it exists or not. The node reads files that the agent may not, and otherwise this would be a way around the permissions of the session.
- **The owner sees where the file lies in that folder, its size and the device.** Names with line breaks or hidden characters are shown in quotes with these written out, so a name cannot add a line to the question.
- **A command on another computer always needs a yes,** in every policy and also with `allow`. The question names the computer first, then the full path of the folder and the whole command, with quotes around everything that is not a plain word and with line breaks written out, so nothing in it can look like another line. A command that is too long to show is refused. "Allow for this session" covers exactly this command in this folder on this computer, until the agent ends.
- **It runs with the rights of the owner there,** as a terminal does, and only on a computer that is trusted with `terminal`. The settings of tsynapse (`TSYN_…`) are not in its environment, everything else that a terminal has is, and it reads every file that the owner can read. What it prints goes to the agent, and is kept in the session like the output of its own commands.
- **It is no wall around the network.** A command that the owner allowed on a computer can call the hub as that computer, and wake a device there. The tools make this visible and ask for it. They give no right that a computer does not have.
- **A session with `read_only`** gets none of this, and one whose plan is not approved can only look at the list and read [notifications](#notifications-that-an-agent-reads), when the owner allowed that.
- **Kept:** the audit log has `agent.device.wake`, `agent.device.send`, `agent.device.run_command` and `device.agent_use.<value>`, each with the device and never with the command. A wake and a change of the setting are there also when they were refused. A file is there when the hub let it go, without its name.

## Pages of an agent

An agent can show an HTML page, and the page may run scripts after the owner opened it. Treat it as a page from a stranger: an agent may have copied anything into it from a web page or a repository. It must not reach the hub, the app, another page or the internet, because it can hold what the agent read on the computer.

**The same lock holds for every HTML file** that the app shows as a page: one in Files, also when it came from another device, and one that is attached in a chat. `/files/{id}/page/view` and `/agent-attachments/{id}/page/view` use the same code.

**What locks it.** The view of the hub (`lockedpage`) shows it in a frame with `sandbox="allow-scripts"` and nothing more. Both documents have these headers, so opening the address of the view in a browser is as safe as the frame in the app:

| Header | What it stops |
| --- | --- |
| `Content-Security-Policy` with `default-src 'none'` | Every request: scripts, pictures, `fetch`, sockets, workers, forms. Only what is inside the page works |
| `sandbox allow-scripts` in the same header | The page has an origin of its own that is nobody's. It cannot read cookies, storage or the page around it, opens no window, starts no download, shows no dialog and cannot leave its frame |
| `frame-src` with the one address of the document, in the view | The frame cannot go to another address, which would carry text out in the address |
| `Connection-Allowlist` | What a content policy does not cover: `prerender`, name lookups, WebRTC. Chrome knows it, Safari does not |
| `frame-ancestors` | Only the hub and the origins of the apps may show the view |

**What stays open.** WebKit (iPhone, Safari, and the desktop app on macOS and Linux) knows no `Connection-Allowlist`. There a page can still open a bare connection with `<link rel="preconnect">`. No request and no content go through it, but the name of the host can carry a few characters to whoever owns that name. An owner who does not want this does not open pages there.

**Which files a computer gives.** The node decides, and the hub only passes on an address that stands in an answer of the same session:

- only `.html` and `.htm`, regular files with text in UTF-8, at most 4 MB,
- only in the folder of the session or its worktree, which must be in a folder for agents, and in the folder of the skill `answer-me-with-html`: `~/.answer-me-with-html/pages`, or its folder for temporary files when nobody else may open that,
- links are followed first, and what counts is where they lead. A name such as `notes.html` that leads to another kind of file or out of these folders is refused.

A file outside is refused with the same words whether it exists or not. Neither the address nor the content is logged. The audit log has `agent.page` with the session.

**What a page may hand over** is one text, offered to the owner. The app shows it, a press puts it into the message field, and only the owner sends it. The page cannot see whether that happened.

- The app takes it only from its own frame, and cuts it at 20,000 characters. It drops a message of more than 150,000 characters without reading it, and closes a page that sends more than 20 messages in 10 seconds. The owner can open it again, and the count begins anew. A page sees the way to the app (`window.ReactNativeWebView` on a phone), so it can send anything there, and everything but an offer is ignored.
- Characters that nobody sees are removed: control characters, marks that change the direction of writing, and tags. They could tell the agent something that the owner did not read.
- For a file that is no part of a chat, the press only copies the text. The page cannot write to the clipboard by itself.
- It begins with a line that names the page, so it cannot start a command. An `@` before a name gets a backslash, because Claude Code would read the file with that name.

**On a phone** the web view has no storage, no files, no location, no camera and no microphone. It stays with the two addresses of the page: a press on a link leads nowhere, and never opens another app.

`hub/hostile_page_test.go` opens a page in Chrome that tries about 60 ways out, and counts each connection, datagram and name lookup. It also opens the page without the lock, to prove that the test sees them. A change of the headers needs the same check in WebKit by hand.

## Pictures of an agent

An agent can show a picture in the chat. It can hold what the agent read, and text that somebody else wrote.

- **Which files a computer gives:** only PNG, JPEG, GIF and WebP, by their name and by their first bytes, at most 10 MB, and only in the folder of the session or its worktree. Links are followed first, as for pages. A file outside is refused with the same words whether it exists or not.
- **The hub checks again** and finds the type in the bytes. SVG and HTML are no pictures. It takes a picture only from the computer of the session, and only while that session runs. A session that may only read shows none.
- **A picture is no message of tsynapse.** It has a frame, and "Picture from the agent" stands below it. A request for permission has its own card and is never a picture.
- **Nothing is asked for elsewhere.** The app loads it only from the hub.

## Web pages that an agent runs

An agent often starts a web server that listens on `localhost`. Such a server asks nobody who calls and often gives out more than its page, for example the source code. So the node never makes it reachable for the tailnet. It opens a door for one device (`node/agent/sites`):

- **Only a press opens it.** The device that asks the hub gets the door, and no other one. The node asks Tailscale who is at the other end as soon as a connection arrives, and closes it at once for anybody else. So nobody else takes one of its 128 places for long.
- **Another program on that device does not come in either.** The address has 128 random bits, which the first visit turns into a cookie (`HttpOnly`, `SameSite=Lax`). Every request needs it, and the program of the agent never sees it. A second cookie of the same name, which another page can set, does not shut the owner out.
- **Another website in the same browser** can at most lead the browser to the page, like a link does. **A page on another port of the same computer** has it, because browsers share cookies between the ports of an address and take them for one site. That can be the page of another agent. So the door refuses every request whose `Origin` is not its own, also `null`, and every socket without one. It adds `Cross-Origin-Resource-Policy: same-origin` and `frame-ancestors 'self'` to each answer. Such a page can still cause a `GET`, for example with the address of a picture, but it does not see the answer.
- **The program of the agent sees only cookies that it set itself through this door,** with the same value. The browser sends those of all services on that computer along, and among them can be a login.
- **Only what the agent runs.** The hub names a session and a port. The node connects to it only while a program of this session listens there, and looks again before each new connection, so a door never leads to a program that took the port later. Where another program listens on the same port and could answer in its place, there is no door.
- **The node asks a program nothing by itself.** It reads which ports are open, and which addresses the agent and its programs wrote in the session. A program that waits for exactly one request, such as a login in the terminal, gets the first one when somebody presses "Open".
- **It listens on the Tailscale address** of the computer and on no other. The hub names that address, the node checks that it is its own, and the hub refuses an address from the node that leads elsewhere.
- **It closes** 30 minutes after the last request, 12 hours after it was opened last, with the session and with the node, and when any device presses "Close". An open socket does not count as a request, so a forgotten tab keeps neither the door nor the agent. The time counts by the clock on the wall, also while the computer sleeps, and a door whose time is over answers no request. There are at most 5.
- **The cookie has no `Secure`,** because the door speaks plain `http`, like the hub without a certificate. WireGuard encrypts the way between the two devices.
- **Kept:** the audit log has `agent.site` with the session, also when it was refused. Addresses, paths and content are not logged.

**What it does not lock.** This is a web page in the browser, not in the app, and it can do there what every web page can. It is not held back from the network like the [pages](#pages-of-an-agent) that an agent shows in the app. It cannot drive the hub, because the hub refuses the origin of another page. It can set cookies for the address of its computer, which every other service there gets too.

## NFC tags

A sticker holds a random code of 128 bits and the name of the Android app, so that no other app opens it. It has no name of its own, no address and not what it does.

- **The code is no key.** `POST /tag-taps` asks who calls, like every other request. Somebody who reads a sticker has a code that only the owner's own devices can use.
- **The hub keeps a SHA-256 hash of the code** and answers the code one time, when the tag is made. A copy of the database makes no sticker.
- **A tap does only what a person can do in the app,** through the same checks: wake-on-LAN that is turned off stays off, and a job that runs already is not started again. Nothing that could lose work, such as a shutdown, is in the list.
- **A tap counts now or never.** The hub keeps none for later. Taps of the same tag within 2 seconds count once.
- **A job that sends a prompt to an agent asks for the app lock first,** because it costs money and changes files. The phone says whether its lock is closed, so this guards the phone and not the hub, like the lock itself. Waking a computer goes at once.
- **Only Android opens the window of a tap.** Its activity asks for a permission that only the NFC part of the system has, so another app cannot send a code with it. While the phone is locked it does nothing.
- **A sticker is written once and read again.** One that holds something is only written over after a yes. It stays writable, so somebody who can touch it can put something else on it. That can break the sticker, but it cannot make the hub do anything new.
- **Kept:** the audit log has each tap as `tag.tap` with the id of the tag, or `unknown`, and never the code.

## Notifications that an agent reads

This is off until the owner turns it on, and only a device that may [trust a computer](#trust-from-the-app) can do that. Then an agent of a session can read notifications with the tool `read_notifications`. Their texts go to Anthropic or OpenAI, with the account of that agent, and the switch says so.

- **What is left out** is the same as [for a summary](#notifications-that-an-agent-sums-up): one-time codes, passwords, banks, Android apps that Google Play does not list, and the apps that the owner leaves out. Long numbers and links are taken out. A text that looks like a password or a key without saying so is left out as well. This finds words and shapes, not meaning, so a secret that looks like ordinary words is sent.
- **Whose notifications:** those of devices that agents may see, so none with `never` and none of a person who may not use this hub. When several people use one hub, an agent reads only the devices of the login that owns its computer, and those with a tag. An agent on a computer with a tag reads devices with a tag only, unless a single person has all the others.
- **The text is data.** It comes from strangers and can hold instructions for the agent. Each line reaches it quoted, under a fixed sentence that says so, and apart from the words of the hub. This lowers the risk and does not take it away. So a session in `auto`, which runs commands without asking, does not get the tool. In every other session the owner is asked before a command runs, and should look twice at one after the agent read messages. When the owner changes a session to `auto` later, it still knows what it read.
- **Not a wall against a shell.** An agent that runs a command as the owner can ask the hub for the list like any other program of the owner. The permission for that command guards it, not this switch.
- **Kept:** the audit log has `agent.device.read_notifications` with the number of texts, the device or `all devices`, and the computer of the agent, and `settings.agents_read_notifications` with `on` or `off`, also when it was refused. The texts are in no log of the hub, and the app shows for the step what the agent asked for and how many there were. Claude Code and Codex keep them in the file of the conversation on that computer, and what the agent writes about them is in the session like every answer.

## Notifications that an agent sums up

This is off until the owner turns it on. Then texts of notifications leave the tailnet: they go to Anthropic or OpenAI, with the account that the agent on a computer of the owner uses. The switch says so, and the audit log has each change as `settings.sum_up_notifications`.

**What is never sent.** The hub decides it before anything leaves, and when in doubt a text is left out.

- **One-time codes and passwords.** A text is left out when it has a word such as OTP, password or verification code, in 17 languages. For a weaker word, such as code, PIN or login, a number or something that looks like a code is enough. Full-width digits, digits of other scripts, hidden characters and gaps between the digits do not help a code through. The app has another rule for its Copy button, which rather misses a code than offers a wrong one, so the two are not the same.
- **Banks and wallets.** An Android app that Google Play lists under finance, an app or a sender with a name such as bank or wallet, a sender that is only a short number, and a text about a balance, a payment or a transfer with a number in it. The owner cannot allow these.
- **Android apps that Google Play does not list**, or that were not looked up yet, because nobody can tell whether one is a bank. The owner can allow one by hand.
- **Apps that the owner leaves out.**
- **In every other text** a number with four digits or more becomes `[number]`, and an address on the web or of a mailbox becomes `[link]`. Times such as 18:30 stay. The name of the device is not sent.

This finds words, not meaning. A code or a bank message without any of these words is sent, with its long numbers taken out.

**The text is data.** Others write it, so it can hold instructions for the agent.

- The agent has no tools, no MCP servers, no hooks, no memory and no files of a project. It runs in an empty folder, and the node refuses an answer from a process that has a tool. Only the text of the answer is used.
- Claude Code reads a file that a text names with `@`, also without any tool. The node turns that off with `CLAUDE_CODE_DISABLE_ATTACHMENTS` and replaces the sign. This was tried with version 2.1.358 against a stand-in for the API.
- A text can still lead the agent to write something wrong. The answer has no links, no long numbers and at most three sentences, and the message says that an agent wrote it. It can open nothing but the list of notifications.
- The message with the summary goes to the phones like any other, through Google, Bark or ntfy.

Neither the texts nor the summary are in a log. The hub stores a summary only when it stops while the message still waits for a phone, like any other push message. The audit log has `notifications.sum_up` with the number of texts, the agent and the computer. What Anthropic or OpenAI keep is a matter of the account.

## Data

- Secrets come from the environment. `gitleaks` runs in CI.
- The audit log keeps each action, its target, its outcome and who asked for it for 180 days. That is a login, the tags of a tagged machine, or `system` when the hub acted by itself.
- A push message for a note carries at most 200 characters of it, which FCM, Bark and ntfy can read.
- The hub keeps for each device at which [place](architecture/devices.md#places) it is, or was last: a random id, its address in the private network there and the time. It keeps the last one only, no history, and forgets it 90 days after the device was last online, or when the device leaves the tailnet.
  - For home, and for a place that the owner named or chose, it also keeps the last private address of each device there, without a time, so that it recognises the place later. That goes 90 days after the last device left, or when the device leaves the tailnet.
  - Only a login that owns a device at a place can name it or say whether it is home. For everybody else the place does not exist.
  - For each phone of the owner it keeps whether it is at home, away or unknown, and since when. That is one row for each phone, which the next change overwrites, so there is no history of who was at home. Only a login that owns the phone reads it, everybody else gets `unknown` without a phone. No event, push message or log says it. The event `presence.updated` tells every connected device that something changed.
  - The public address and the public IPv6 addresses say roughly where somebody is. They are compared in memory and never stored, answered or logged.
  - `place`, `connection` and the helpers and `lastBeside` in `wakeHelp` are answered only to a login that owns the device. Another login of the tailnet and a tagged machine do not get them. A device with a tag has no owner, so every login that may call the hub gets them.
  - The log names a device but never its place or address, and events and push messages have nothing of it.
- A message about a problem names the device and what to do, never the content of a note, file or notification. Who muted a kind of problem is in the audit log as `problems.mute`.
- The list of [security events](architecture/operation.md#security-events) has a kind, the ids and names of the devices, a number and two times, for 180 days after the last one. For a terminal, a phone and an agent it says which device used it, never what was typed, asked or shown. A login has the service, and its address only when it is none of the devices, because then the address is all there is to recognise it by. The message about it names that address, too, and Google, Bark or ntfy can read it. It holds no command, text, file name, password or name of an account, and it is no reason to refuse anything: it only tells. Every login that may call the hub can read it and choose what is noted. Such a choice is in the audit log as `security.choose`, with the kind and the choice. Turning a kind off is a row in the list too, which nobody can turn off.
- The log of the hub names the device and the app of each request, or the address of a caller that Tailscale does not know. It has no query and no body. `GET /hub/status` has the names of devices and no address or login.
- **What is copied is shared only after the owner turned it on,** once for the whole hub. Then the hub sees each shared text and keeps it in its memory for a day, never in the database, a backup, a log, an event or a push message. The app says so at the switch. Only a pinned text is stored.
  - A clipboard belongs to one login. Another login sees nothing of it, and a tagged machine gets 403, because it belongs to nobody.
  - A text that looks like a one-time code, a key or a password is held back on the device that copied it. The hub refuses it too, and its answer does not repeat it. A phone and a browser do not know the rule: there the text reaches the hub, which refuses it and keeps nothing. Only a press on "Send this one" or `tsyn copy --secret` shares it, for 10 minutes.
  - This is a guess from the shape of the text. A password that is made of ordinary words looks like text and is shared like text.
  - **A device of the owner that somebody took over can put a text into this clipboard,** for example a command. So each text names the device that it came from, and a terminal of the app shows a text of several lines before it is pasted.
  - **A pinned text is in the database of the hub and in its backups, not encrypted,** until somebody removes the pin. The app says so before the first one. The hub refuses to pin what looks like a secret or was sent as one. Removing the pin deletes the row, but the backups that were made before still have the text, until the last of them is gone.
  - The app keeps the list and the pins in memory and never in its saved lists.
  - **A computer with the app shares by itself from then on.** It reads the clipboard only after something was copied, and only while the switch of the hub and its own are on. It does not read what a password manager marks. What it puts into the clipboard of a computer can be read there by every program of the user, like anything that is copied there.
  - A sensitive text gets the marks that keep it out of the history of the clipboard on Windows and out of programs that follow [nspasteboard.org](https://nspasteboard.org). It is taken out of the clipboard when its time is over.
- An error from `core.Push` never contains the title or body of the message, because the sender logs it.
- Mirrored notifications expire after `TSYN_NOTIFICATION_RETENTION`.
- An Android phone keeps unsent notifications for up to 14 days in a database that only the app can read and that no backup contains. Deleted text is overwritten. An hourly job deletes older ones, also without a network. Android can delay it while the phone sleeps. To tell what is new, the phone also keeps fingerprints of the last notifications and messages, not their text.
- The phone keeps the messages that it shows in the same database, with their text, so that they come back after a restart. That can be a copy of a notification with a one-time code, or what an agent asks for. Each one is deleted when it is opened, swiped away, taken back or over, at the latest after 7 days, and there are at most 200. All of them go when the phone uses another hub, or when the hub answers that this phone may not use it. A phone that was taken out of the tailnet cannot ask the hub any more, so there they stay until the 7 days are over.
- The home screen widgets keep the last list they showed in the same database: name, state, last contact and battery of the devices, and tool and end time of requests of agents. Never the command, the folder or the reason. The list is deleted when the phone uses another hub. Widgets are offered for the home screen only, not for the lock screen, and nothing can be approved from them.
- The tile in the quick settings keeps the id and the name of one computer there, and Android shows that name and whether the computer is on, also in the quick settings of a locked phone. Waking it needs the unlocked phone, but not the lock of the app.
- For the bubbles the phone keeps the id and the title of at most 4 sessions, and answers that were typed and not sent, for up to 30 days, in the same database. The conversation is never stored there, only the push messages about the session that were not read yet. All of it goes with the session, or when the phone uses another hub. The title is also in the shortcut of the bubble, which Android shows when somebody holds the icon of the app. A locked phone shows of a bubble what the notification shows: the title of the session and the text of the push message.
- Android 15 and newer hides messages with a one-time code from the app. The owner can allow them with a command over ADB. On a rooted phone they are part of the yes to root, which names them, and have their own switch. From then on those codes reach the hub like any other text.
- A computer keeps unsent notifications for up to 14 days in the memory of the node, and in a file only when the hub is away for more than 5 seconds or the node stops. On Linux only the user can read the file, like the messages that mail and chat programs keep there; root and somebody with an unencrypted disk can as well. On Windows each line is encrypted for the user with DPAPI. The file is in the cache folder, which backups usually leave out, and it is deleted once the hub has everything. Their text is never logged, also not when the hub refuses one. On Windows, beside a node that the install command set up, the desktop app keeps and sends them itself. That node takes no notifications from other programs and opens nothing for it.
- On Linux the node sees every notification that a program sends to the user's desktop, also one that the desktop hides, because the session bus lets every program of the user do that. It asks the bus for nothing else, and passes over a call that goes to another program. The name of the app is what the program says, like on the desktop.
- One program or one computer cannot flood the others: an app keeps its place in the queue only for 200 notifications at once and one more every 2 seconds, a computer sends 5,000 at once and then 5 every second, and the hub refuses more than 10,000 at once.
- One device cannot make the others ring without end: of its notifications 3 are pushed at once and one more every 15 seconds, and the rest becomes one message. They also cannot take the place of a request of an agent or an alarm.
- Every device that may use the hub can let an Android phone with the app ring at alarm volume for up to 2 minutes, also at night. The phone shows who asked, Stop needs no unlocking, and the channel `ring` in the settings of Android turns it off. The audit log has `device.ring` with the phone, also when it was refused.
- A device cannot hide the notifications of another one by sending something that looks like a part of them. Only what mostly repeats a push is left out.
- The database in which macOS keeps its notifications is not read. That would need full access to the disk and is not meant for apps.
- The Android services send nothing outside the tailnet once they know that the hub is on it, whatever address the hub's name leads to. The pictures, videos and sounds that the open app shows are the exception, because the libraries that load them do not know this rule. Such an address holds a random id and no text of a file.
- A push token is never logged and never returned by the API, also not in the error for a refused request.
- A device that deleted its push token or left the tailnet gets no push messages, also none that were already waiting.
- A backup holds everything in the database and every file: notes, pinned texts, mirrored notifications, prompts and output of agents with their pictures and files, push tokens, the audit log. It is not encrypted. The backups of the hub are in its data volume, and `hub.sh backup` writes a file that only its owner can read. An encrypted disk or `age` is the way to carry one elsewhere. A computer that [keeps copies](#copies-of-the-backups) has the same data.
- A file that was deleted stays in the backups that were made before, until the last of them is gone. That is 7 nights without another choice, and 14 backups on a computer that keeps copies.
- `hub.env` and `credentials/` are in no backup and never leave the server, because they hold the password of the database and keys for Google and ntfy. The addresses of Bark are in the database, so a backup has them. A backup only has the names of the settings, so that a restore can say which ones are missing.
- Push messages pass through Google and the ntfy server, and those for an iPhone through a Bark server and Apple. All of them can read the text. ntfy and Bark also get the name of the hub in the tailnet, for the link to the item. Use an ntfy topic that only you can read.
- Uploads are hashed while they stream. A mismatch deletes the file.
- File names from clients are labels only. Paths on disk are generated.
- A phone keeps unfinished downloads and the copies of unfinished uploads in the cache folder of the app, which no backup contains. Finished downloads are there too on an iPhone and before Android 10, or when a folder did not take the file.
- A phone also keeps the first page of its usual lists there for up to 7 days, with the text of notes and notifications, the first prompt of agent sessions and the private addresses of the devices. Only the app can read them, and with the app lock they are read after unlocking. Requests for approval, output of agents and terminals are never kept.
- The app lock asks again when the app was away for longer than the owner chose: at once, 1, 5 or 30 minutes, with 5 as the usual. The time comes from the clock that counts since the start of the phone, which the settings cannot turn back. Behind the lock transfers, terminals and the connection go on, and a tapped message waits until the owner was recognised.
- While the lock is on, the list of recent apps shows no picture of the app. Before Android 13 this only works by blocking screenshots, so there it applies only while the app is in the background.
- What is typed for a note or an agent stays in the storage of the app until it is sent, for at most 30 days, and so does a note that waits for the hub. A browser keeps it in the storage of the page. Android leaves the data of the app out of its backups.
- For a picture or a file that is attached to such a draft, the storage has its name, its type and its size. A phone keeps a copy in the cache folder of the app until the message is sent or the attachment is removed. A browser keeps the copy only in memory.
- The app asks for the camera when somebody wants to take a photo for an agent, and for nothing else. Photos are chosen in the picker of the system, which gives the app only what was chosen, so Android needs no permission for the photos. Every photo loses its place and its other EXIF data, because the app writes a JPEG or HEIC again before it leaves the phone, also when it is small enough already.
- **A message can be spoken on an Android phone, and the sound never leaves it.** The app asks for the microphone at the first press on the button in the message field, not before.
  - It records only while the app is in front and the page with the recording is shown. In the background, with the screen off, during an answered call or on another page it stops, and only a press goes on. After "Stop" the microphone stays on for half a second more, so that the last word is complete.
  - During the recording the app captures the microphone twice, once for the file and once for the words on the screen. Both start and end together. The second sound goes straight to the recognizer and is never stored, and the words are only in memory. The library leaves an empty file in the cache folder each time, which the app deletes.
  - The recording is a file in the private storage of the app (`files/Audio`), which other apps cannot open and backups leave out. Its length and state are in the storage of the app.
  - Only the recognizer that Android offers as "on device" gets the sound, from Android 13 on. The app never falls back to another one. Android demands of it that it works without the network, and since Android 16 that the sound does not leave the phone, except for a use the owner starts, for statistics that cannot be traced back, or in a protected environment with a way to opt out. The app cannot check this for the maker of a phone.
  - The file is deleted as soon as its text is in the message field, five seconds after "Cancel" or "Delete", with the session when it is deleted in this app, and at the first start after 30 days in any case. If the app is closed in those five seconds, that happens at its next start.
  - Neither the sound nor the text is written to a log. The text is a draft like a typed one, and only a press on "Send" gives it to the hub.
  - When English is missing, Android downloads it after a press on "Get English". The hub has no part in it.
- A switch or a deletion that waits for the hub is kept for at most 7 days with the ids and values of the change, without the text of what is deleted. A message to an agent that waits is kept with its text and is sent for at most 24 hours. Both only go to the hub they were made for.
- On Android the app can read a chosen file until its upload has ended or was stopped, and then gives the permission back. What is left over is given back when the app starts.
- The names and addresses of these files, the keys of unfinished transfers and their hashes are in the database of the native module, which no backup contains. The notification shows the name of a file, also on the lock screen if the phone is set to show content there. The log has only sizes and counts.
- Transfers on Android use the same guard as the other services: once the hub is known to be on the tailnet, nothing is sent to an address outside it.
- Files are downloaded only as attachments of type `application/octet-stream` with `nosniff`, whatever type the uploader claimed.
- **A file that is looked at gets its type from its content,** out of a fixed list of pictures, videos, sounds, PDF and plain text. HTML and SVG are sent as plain text there, and an HTML file has a [locked page](#pages-of-an-agent) of its own beside that, and everything else is refused. The answer has `nosniff` and a policy that runs nothing. A PDF comes without that policy, because Chrome does not show one with it.
- **Another app on the phone gets the address of one file** when somebody presses "Open in another app". It gets no key with it. The hub answers because the request comes from this phone, as it answers every app there.
- **Small pictures** are drawn by the hub, one at a time and only when the decoded picture needs less than 160 MB. A device can add one only for a file that it sends itself, and the hub decodes it before keeping it.

## Reporting

See [SECURITY.md](../SECURITY.md).
