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

- **A request with another `Origin` is refused,** also for sockets, so a page that is open in a browser of the tailnet cannot drive the hub. The names and addresses of the hub itself count as its own, and `TSYN_ALLOWED_ORIGINS` adds others.
- **The `Host` header must be one of the hub,** which stops DNS rebinding.
- **The app changes only to an address that the hub named itself,** in the range of Tailscale, after the hub there answered with the same id, and never from https to http.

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
- **The code for pairing** is treated like a PIN and works once. A paired computer has a shell on the phone. **Taking trust in `adb` back does not take the pairing back:** the owner removes it on the phone.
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

- **No capabilities, a read-only file system and the user 10001.** Its Tailscale socket lets it ask and not change, as long as nobody makes 10001 a Tailscale operator.
- **It shares the network of the host,** so Docker does not limit what it can reach. A published port would hide the address of the caller, and Docker opens such ports past the firewall. SELinux labels are off for this container, because they forbid the socket.
- **Postgres has no network,** and nothing has a default password.
- **Whoever may use Docker on that computer** can read everything.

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
- **On Linux the node sees every notification** that a program sends to the desktop, also hidden ones. On Windows unsent ones are encrypted for the user.
- **A phone that the hub no longer lets in** forgets the messages that it showed. One that was taken out of the tailnet cannot ask, so there they stay until the 7 days are over. When all are forgotten, the log of the database is emptied, too. The text of a single deleted one can stay in that log until the app empties it, about every hour.
- **Before the first unlock of a phone** no text of a message lies where it can be read without the PIN. Only two numbers about them do: until when something waits, which also tells about when the last message came, and in which start of the phone the line about it rang. Whoever holds the locked phone sees that something waits, and nothing else.
- **Widgets and the tile show names and states** of devices, the tile also on a locked phone. Nothing can be approved there.
- **Photos for an agent lose their place** and other EXIF data before they leave the phone. A photo that is sent from Files goes as it is.
- **The app lock** asks again after the time that the owner chose. The list of recent apps shows no picture of the app. Transfers, terminals and the connection go on behind it.
- **Nobody can flood the others.** Notifications of one app, one computer or one device have limits, and cannot push out a request of an agent or an alarm. Every allowed device can let an Android phone ring at alarm volume for up to 2 minutes. The channel `ring` in Android turns that off.

## What leaves the tailnet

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
- The log of the hub names the device and the app of each request, or the address of a caller that Tailscale does not know. It has no query and no body. `GET /hub/status` has the names of devices and no address or login.
- **What is copied is shared only after the owner turned it on,** once for the whole hub. Then the hub sees each shared text and keeps it in its memory for a day, never in the database, a backup, a log, an event or a push message. The app says so at the switch. Only a pinned text is stored.
  - A clipboard belongs to one login. Another login sees nothing of it, and a tagged machine gets 403, because it belongs to nobody.
  - A text that looks like a one-time code, a key or a password is held back on the device that copied it. The hub refuses it too, and its answer does not repeat it. A phone and a browser do not know the rule: there the text reaches the hub, which refuses it and keeps nothing. Only a press on "Send this one" or `tsyn copy --secret` shares it, for 10 minutes.
  - This is a guess from the shape of the text. A password that is made of ordinary words looks like text and is shared like text.
  - **A device of the owner that somebody took over can put a text into this clipboard,** for example a command. So each text names the device that it came from, and a terminal of the app shows a text of several lines before it is pasted.
  - **A pinned text is in the database of the hub and in its backups, not encrypted,** until somebody removes the pin. The app says so before the first one. The hub refuses to pin what looks like a secret or was sent as one. Removing the pin deletes the row, but the backups that were made before still have the text, until the last of them is gone.
  - The app keeps the list and the pins in memory and never in its saved lists.
  - **A computer with the app shares by itself from then on.** It reads the clipboard only after something was copied, and only while the switch of the hub and its own are on. It does not read what a password manager marks. What it puts into the clipboard of a computer can be read there by every program of the user, like anything that is copied there.
  - **An Android phone sends a text only after a press:** in the share menu, in the menu of a marked text, on the tile or on the page **Copied**. What an app marks as sensitive in the clipboard of the phone waits for another yes before it leaves the phone.
  - **Any app on the phone can open the window behind the menu of a marked text, with a text of its own,** for example a command with a new line at its end, which would then be in the clipboard of every computer. So nothing leaves the phone before the owner saw the name of the app and the beginning of the text and pressed **Send**. Hidden characters are written out there, and a press through the window of another app does not count. A window that is left before that sends nothing.
  - **Only an app that the owner chose sends without that press,** and the settings take it back. The phone keeps its package name, its name and when it was installed, never a text. Android says which app asks, but only when that app waits for an answer. Without that, or when another app passed the name on, the question comes every time. An app that may send without asking can do it unseen, with any text.
  - A locked phone sends nothing, and the window is closed while the clipboard is not shared. The window that reads the clipboard for the tile cannot be opened by other apps.
  - **An Android phone takes what is copied elsewhere by itself,** unless its switch is off. The push message for it has no text. The phone reads the text from the hub over the tailnet, also while it is locked. After that the app in front and the keyboard can read it, like anything that is copied on the phone, and some keyboards keep a history of it. A sensitive text never arrives this way.
  - A sensitive text gets the marks that keep it out of the history of the clipboard on Windows and out of programs that follow [nspasteboard.org](https://nspasteboard.org). It is taken out of the clipboard when its time is over.
- An error from `core.Push` never contains the title or body of the message, because the sender logs it.
- Mirrored notifications expire after `TSYN_NOTIFICATION_RETENTION`.
- An Android phone keeps unsent notifications for up to 14 days in a database that only the app can read and that no backup contains. Deleted text is overwritten. An hourly job deletes older ones, also without a network. Android can delay it while the phone sleeps. To tell what is new, the phone also keeps fingerprints of the last notifications and messages, not their text.
- The home screen widgets keep the last list they showed in the same database: name, state, last contact and battery of the devices, and tool and end time of requests of agents. Never the command, the folder or the reason. The list is deleted when the phone uses another hub. Widgets are offered for the home screen only, not for the lock screen, and nothing can be approved from them.
- The tile in the quick settings keeps the id and the name of one computer there, and Android shows that name and whether the computer is on, also in the quick settings of a locked phone. Waking it needs the unlocked phone, but not the lock of the app.
- For the bubbles the phone keeps the id and the title of at most 4 sessions, and answers that were typed and not sent, for up to 30 days, in the same database. The messages of a session are never stored there. All of it goes with the session, or when the phone uses another hub. The title is also in the shortcut of the bubble, which Android shows when somebody holds the icon of the app. A locked phone shows of a bubble what the notification shows: the title of the session and the text of the push message.
- Android 15 and newer hides messages with a one-time code from the app. The owner can allow them with a command over ADB. On a rooted phone they are part of the yes to root, which names them, and have their own switch. From then on those codes reach the hub like any other text.
- A computer keeps unsent notifications for up to 14 days in the memory of the node, and in a file only when the hub is away for more than 5 seconds or the node stops. On Linux only the user can read the file, like the messages that mail and chat programs keep there; root and somebody with an unencrypted disk can as well. On Windows each line is encrypted for the user with DPAPI. The file is in the cache folder, which backups usually leave out, and it is deleted once the hub has everything. Their text is never logged, also not when the hub refuses one.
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
- The import from tsync cannot write there. Its package for the old side has no call that writes, and a guard ends the program before any other command than a read leaves for the MongoDB. Files are opened for reading inside the storage folder only, links are not followed, and Supabase gets nothing but GET requests.
- The import takes the address of the old MongoDB from the environment or from a pipe, never from an argument, and removes the password from errors. Its report has counts and ids, never the text of a notification, a rule or a job.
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
- **A file that is looked at gets its type from its content,** out of a fixed list of pictures, videos, sounds, PDF and plain text. HTML and SVG are sent as plain text, and everything else is refused. The answer has `nosniff` and a policy that runs nothing. A PDF comes without that policy, because Chrome does not show one with it.
- **Small pictures** are drawn by the hub, one at a time and only when the decoded picture needs less than 160 MB. A device can add one only for a file that it sends itself, and the hub decodes it before keeping it.

## Reporting

See [SECURITY.md](../SECURITY.md).
