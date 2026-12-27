# Setup

First you build a release, then you install the hub, connect each computer, and at last the phone.

## What you need

- **[Tailscale](https://tailscale.com/download) on every device,** signed in with the same account. On a Linux server:

  ```bash
  curl -fsSL https://tailscale.com/install.sh | sh
  sudo tailscale up
  ```

  The second command prints a link. Open it in any browser and sign in.

- **A Linux computer that is always on,** for the hub. It can be a rented server. No port of it has to be open to the internet.
- **A computer to build on,** a Mac or Linux. It can be one that you connect later, and also the one of the hub.

| You build on | Your devices get |
| --- | --- |
| A Mac | everything: the hub, the programs for all computers, the Android app and the app for macOS |
| Linux | everything except the app for macOS. A Mac works without it, with the hub in its browser |

## 1. Build a release

### The tools

- **Git.** On Ubuntu and Debian `sudo apt install git`. A Mac offers to install it when you run `git` for the first time.
- **[Go](https://go.dev/dl/) 1.27.**
- **[Node.js](https://nodejs.org) 24,** and then pnpm with `corepack enable pnpm`.
- **About 8 GB of free disk.** The Android app needs disk, memory and time on top, about as much as a usual Android build. A small rented server is too weak for it.

```bash
git clone https://github.com/xicko/tsynapse.git tsynapse-source
cd tsynapse-source
pnpm install
```

The source has a name of its own, because the hub lives in `~/tsynapse` when this computer also becomes the hub.

### The Android app

It goes into the release when the Android SDK and Java are there. Without them, or with `pnpm release --without-android`, the release has no Android app, and you can add it with a later one.

**On a computer with a screen,** install [Android Studio](https://developer.android.com/studio), open it once and let its assistant finish. The build finds the SDK by itself, but not the Java inside Android Studio. On a Mac, name it in the terminal in which you build:

```bash
export JAVA_HOME="/Applications/Android Studio.app/Contents/jbr/Contents/Home"
```

On Linux it is the folder `jbr` inside the one of Android Studio. Any other JDK of Java 17 or newer works too, and the build finds it without `JAVA_HOME`.

**On a Linux server,** download the "Command line tools only" for Linux from the end of [the same page](https://developer.android.com/studio#command-line-tools-only). In the folder of the download:

```bash
sudo apt install openjdk-21-jdk-headless unzip
unzip commandlinetools-linux-*_latest.zip -d ~/Android/Sdk/cmdline-tools
mv ~/Android/Sdk/cmdline-tools/cmdline-tools ~/Android/Sdk/cmdline-tools/latest
~/Android/Sdk/cmdline-tools/latest/bin/sdkmanager "platform-tools" "platforms;android-37.0" "build-tools;37.0.0"
```

The last command asks you to accept the licence of Google. The build fetches everything else that it needs. Before a release, every page of the app is loaded once in the engine of the phone. For this the first release builds the engine, which takes some minutes and needs `sudo apt install build-essential cmake libicu-dev` on Linux. Without it the release is made all the same, and says so. If the SDK is in another place than `~/Android/Sdk`, or `~/Library/Android/sdk` on a Mac, set `ANDROID_HOME` to its folder.

**Push messages have to be prepared before you build.** They need a free Firebase project of your own and its file `google-services.json`. Do steps 1 and 2 of [push messages](../apps/mobile/README.md#push-messages) now. Without them everything else works, and a later release can bring them.

### The desktop app

On a Mac, install [Rust](https://rustup.rs) and run this once. Then build with `pnpm release --desktop`:

```bash
rustup target add aarch64-apple-darwin x86_64-apple-darwin
```

[Further down](#the-desktop-app-for-linux-and-windows) is what Linux and Windows need. You can leave it out: the hub opens in every browser.

### Build it

When you can reach the computer of the hub with `ssh`, go on with [step 2](#2-the-hub): one command there builds and installs. Otherwise build the file here:

```bash
pnpm release
```

The first time takes about a quarter of an hour, and longer with the Android app. Later it is faster. It says first what the release will not contain. Stop it with Ctrl+C if you did not want that.

**The first run makes the keys** that sign your releases, in `~/.tsynapse-release`. Your devices install an update by themselves only with these keys. Keep a copy of the folder in a safe place, such as a password manager, and give it to nobody. [The keys](#the-keys) says what is in it, and how a spare key helps when you lose it.

At the end it prints the path of one file, `deploy/dist/tsynapse-<version>.tar.gz`. It holds the hub, the web app, the programs for every system and the apps. The two newest files stay in that folder, older ones are removed. If it says `commit everything first`, you changed a file: a release is named after a commit.

## 2. The hub

On the computer of the hub, install [Docker](https://docs.docker.com/engine/install/) 25 or newer. The packages of Docker itself bring the compose plugin along. Then let your user use it, and log in again:

```bash
sudo usermod -aG docker $USER
```

Whoever may use Docker can do everything on that computer. Docker on macOS and Windows does not work for the hub, because it hides from the hub which device calls.

**Two settings in the [admin console of Tailscale](https://login.tailscale.com/admin/machines)** save trouble later. Both are in the menu of that computer:

- **Disable key expiry.** Otherwise Tailscale signs the computer out after 180 days, and no device finds the hub until you sign it in again.
- **Edit machine name:** with the name `hub`, the app on your phone finds it by itself.

**Install it.** When you can reach that computer with `ssh`, one command on the computer with this repository builds the release, copies it there and installs it. For the app for macOS, add `--desktop`:

```bash
pnpm release --install --host me@hub
```

Without `ssh`, copy the file from step 1 there in any way, and run there:

```bash
tar -xzf tsynapse-<version>.tar.gz
tsynapse-<version>/hub.sh install
```

The unpacked folder can go afterwards. The hub lives in `~/tsynapse`.

**It ends with the address of the hub,** such as `http://100.64.0.1:7420`. Open it in a browser on any of your devices. `~/tsynapse/hub.sh computer` prints it again.

**Who may use it:** the login of that computer in Tailscale, and nobody else. A computer with a tag has no login, so name yours there: `hub.sh install me@example.com`. The login is `TSYN_ALLOWED_LOGINS` in `~/tsynapse/hub.env`. To let more people in, separate their logins with commas and run `~/tsynapse/hub.sh start`. Everybody in the list can run commands on your devices. [settings.md](settings.md) has everything else that can stand there.

## 3. A computer

This connects a computer, so that it shows its battery, can be woken and can do more when you allow it. In the browser, open **Devices**, press the plus and copy the command. The hub also printed it at the end of step 2.

Run it in a terminal of the new computer as your own user, never with `sudo`. Tailscale has to be on there.

| System | Good to know |
| --- | --- |
| Linux | The node starts with the computer. If the command asks for `sudo loginctl enable-linger`, it starts only after you log in until you do that. If it asks for `sudo usermod -aG systemd-journal`, [Security](architecture/operation.md#security-events) does not see every login until you do that and restart the computer |
| macOS 12 and newer | The node starts when you log in. macOS may ask whether `tsyn` may find devices on the local network: allow it. When the release has the app, the command also puts it into **Applications**, and `--without-app` leaves it out |
| Windows 10 and newer | Open PowerShell with **Run as administrator**. The node itself runs without those rights. When the release has the app, the command installs it too, and `--without-app` leaves it out. Without the app, "tsynapse in Edge" in the Start menu opens the hub in a window of its own |

The command ends with `linked to http://…`, or says what is wrong. Run it again at any time: it updates `tsyn` and keeps your settings.

**If the terminal does not find `tsyn` afterwards,** its folder `~/.local/bin` is not in your `PATH`. On a Mac, run this once and open a new terminal. On Linux, log in again:

```bash
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zprofile
```

### What the hub may do there

A new computer offers `battery,wake,adb,power`. Terminals, coding agents, files and the rest are off until you name them. To add options to the command, put them at its end. On Linux and macOS, `| sh` becomes `| sh -s --`:

```bash
… | sh -s -- --capabilities battery,wake,adb,power,terminal,agent,files --agent-roots ~/code --receive-dir ~/Downloads
```

Make the folders first when they are not there, as on a new server: `mkdir -p ~/code ~/Downloads`. One that comes later is found by itself.

In PowerShell, the options go before the last `}`:

```powershell
… 'http://…/api/v1/install.ps1'))) --capabilities battery,wake,adb,power,terminal }
```

| Name | What the hub may do |
| --- | --- |
| `battery`, `wake` | show the battery, and wake other devices of the same network |
| `power` | put the computer to sleep, shut it down, restart it or lock it. macOS only offers sleep and lock |
| `adb` | control Android phones through this computer |
| `terminal` | open a shell |
| `agent` | run Claude Code and Codex, in the folders that `--agent-roots` names |
| `files` | put files that you send into the folder that `--receive-dir` names |
| `folders` | [sync folders](architecture/folders.md) between your computers |
| `notifications` | show the notifications of this computer on your other devices. Not on macOS, which lets no program read them |

**The list replaces the one from before,** so name everything that the computer should offer. Later, `~/.local/bin/tsyn install --capabilities …` changes it without the long command.

**Then allow it on the hub too.** `adb`, `terminal`, `agent` and `folders` work only on computers that you trust with them. Do that on your phone, in its browser or in the app after step 4: open the computer under **Devices**, choose **Settings** and press **Allow**. A computer does not show that button. Without a phone, do it on the computer of the hub. The command above printed the line, with the id of the computer:

```bash
~/tsynapse/hub.sh trust terminal:nEXAMPLE1CNTRL
```

What you trust here counts always, and the app cannot change it. To take it away, edit `TSYN_TRUSTED_NODES` in `~/tsynapse/hub.env` and run `~/tsynapse/hub.sh start`. `TSYN_TRUST_FROM` in the same file says who may allow something in the app: `phones`, `any`, `none` or a list of device ids. See [security.md](security.md#trust-from-the-app).

### More about a computer

**Turn off a Linux server.** Linux lets only the user at the screen turn it off. Where nobody sits, allow it in `/etc/polkit-1/rules.d/50-tsynapse.rules`, with your own user name:

```js
polkit.addRule(function (action, subject) {
  var allowed = ['suspend', 'power-off', 'power-off-multiple-sessions', 'reboot', 'reboot-multiple-sessions'];
  var name = action.id.replace('org.freedesktop.login1.', '');
  if (subject.user === 'me' && allowed.indexOf(name) >= 0) return polkit.Result.YES;
});
```

**Installing again starts the node again.** That would end what runs there, so the command asks the node first. When agents work, terminals are open or files are on their way, it lists them and asks: wait until all of it is done, end it now, or stop here. Nothing is changed before the answer. A script has nobody to ask, so there the command stops with exit code 75 and names the option that decides:

| Option | What it does |
|---|---|
| `--when-busy wait` | installs as soon as nothing would end any more. It waits as long as that takes, also while the node does not answer, so give it a limit of your own, such as `timeout 2h` |
| `--when-busy end` | ends the work and installs now |
| `--when-busy stop` | changes nothing when something would end, also when somebody could be asked |

An agent that only rests is not counted, because the next message starts it again. Terminals in [tmux](architecture/terminals.md#a-shell-that-outlives-its-node) go on and are not counted either.

**A computer stays awake** while an agent works, a terminal is in use or a file arrives, on battery only above 20 percent. To let it sleep anyway, add `--stay-awake false`.

**The desktop app** brings a node of its own. When both are on one computer, the one from this command works and the app says so. The app takes over when you remove it with `tsyn uninstall`.

**To remove everything again,** run `~/.local/bin/tsyn uninstall`. On Windows, as administrator: `& "$env:LOCALAPPDATA\Programs\tsynapse\tsyn.exe" uninstall`. When agents work or terminals are open there, it lists them and asks first. A script adds `--when-busy end`, or gets exit code 75.

## 4. The phone

### Android

The app needs Android 8 or newer.

1. Install Tailscale from the Play Store, sign in with the same account and turn it on.
2. In the browser of a computer, open the hub and go to **Settings > Hub > Connect another device**. Scan the code with the camera of the phone and open the link.
3. The app is not there yet, so press **Go on in the browser** on the phone. Then open **Settings > This browser > Get the Android app**. This entry is only there when the release has the app, see [step 1](#the-android-app).
4. Open the file that arrives and install it. Android asks once whether the browser may install apps.
5. Scan the code again and press **Open in the app**, then **Connect**. Or open the app: it finds a hub with the name `hub` or `tsynapse` by itself, and otherwise you type the address.
6. The app leads once through the three permissions that it needs. If Android calls one of them a restricted setting, open **App info** of tsynapse, then the menu at the top right, and choose **Allow restricted settings**. The permissions stay under **Settings > This phone > Background services**.

**For push messages** the hub also needs a key of your Firebase project: steps 3 and 4 of [push messages](../apps/mobile/README.md#push-messages). The hub finds it by itself. With several keys in `~/tsynapse/credentials/` the hub uses none and names them in its log, until `~/tsynapse/hub.env` says which one: `TSYN_FCM_CREDENTIALS_FILE=/etc/tsynapse/credentials/<name of the file>`.

**To try a change from this repository,** connect the phone with USB debugging instead. Such a test build is signed with a key that everybody knows, so it never takes an update from the hub:

```bash
cd apps/mobile
npx expo run:android --variant release --device
```

### iPhone

There is no app for it yet. Open the hub in Safari.

An iPhone gets push messages through [Bark](https://github.com/Finb/Bark), a free app. The hub needs no setting for it. Nobody has confirmed this on a real iPhone yet:

1. Install Bark from the App Store, open it and allow its notifications.
2. Open the hub in Safari on that iPhone, and there **Settings > Messages > Push messages**.
3. Copy the address that Bark shows, paste it and press **Connect and test**.

Messages then go through the server of that address, first the public one of Bark. With a [server of your own](https://github.com/Finb/bark-server), add it in Bark and paste the new address. The hub has to reach it.

The app of [ntfy](https://ntfy.sh) is the other way. Set `TSYN_NTFY_URL` and `TSYN_NTFY_TOPIC` on the hub, install that app and subscribe to the same topic in it. Everybody who knows the topic can read the messages, so choose a long random one. A tap on a message opens the item in the browser. ntfy.sh takes 250 messages a day, so the hub sends it only some of the mirrored notifications. With a server of your own that allows more, set `TSYN_NTFY_MIRRORED=all`. `none` leaves them out.

## Send files from a computer or a script

`tsyn` is on every computer where you ran the install command, and it knows the hub:

```bash
tsyn send report.pdf --to desk
tsyn send holiday/ --to desk
tsyn send *.log
pg_dump notes | tsyn send - --name notes.sql --keep 7d
```

A folder keeps its structure and is one entry in the app, and so are more than 3 files. Without `--to` every device can fetch the file from the hub. A device is named as in the app, or by its first letters. A file goes straight to a computer that is on, and otherwise waits on the hub. After an interruption the same command goes on where it stopped, and it ends with 0 only when everything arrived. On a computer with only the desktop app, name the hub with `--hub` or `TSYN_HUB_URL`.

**From the Explorer of Windows:** select files or folders, then **Send to > tsynapse** in their menu. On Windows 11 it is under **Show more options**. The desktop app opens its upload with the files in it. On a computer without the app a window lists your devices, with the one from the last time as the answer to Enter. It closes by itself when everything arrived, and stays open when something went wrong. The install command makes this second entry, so run it once more on a computer that was set up before. `tsyn send --ask` asks the same in any terminal.

**From the Finder of macOS:** the desktop app has to be in Applications. Select files or folders, then **Send to tsynapse** in their menu, or under **Services** there. If it is missing, turn it on in the settings of macOS, under **Keyboard > Shortcuts > Services**.

## Hear when a command has ended

```bash
tsyn tell pnpm build
tsyn tell --quiet ./sync-photos.sh
```

The command runs as usual, and one message then says whether it went well, how long it took and what its last line was. `--quiet` leaves that line out. Phones stay silent while you work at a computer that shows the message, too. The exit code is the one of the command, so it also fits into a script. After Ctrl+C nothing is sent.

## Hear when an agent in a terminal waits

```bash
tsyn watch-agents on
```

Or press **Tell me when they wait** in the app, beside the agents in tmux. From then on every Claude Code and Codex that you start yourself on this computer tells your devices when it waits for your answer or is done. It rings only when nobody answers there for some seconds. Codex asks once at its next start: choose to trust the hooks. The command adds hooks to the settings of both, and `tsyn watch-agents off` takes them out again. [More about it](architecture/terminals.md#an-agent-that-somebody-started-by-hand).

## Update

On the computer with this repository:

```bash
pnpm release --install --host <hub>
```

`<hub>` is the computer of the hub as `ssh` knows it, for example `me@server` or a name in `~/.ssh/config`. It is remembered next to the key, so the next time `pnpm release --install` is enough. `TSYN_RELEASE_HOST` names another one for a single run. The command asks first whether that computer answers, builds, copies the release there and installs it.

Without `ssh`, build a release, copy it to the hub and run `hub.sh install` in it, without a login.

Both ways stop the hub for some seconds and save the data first. If the new version does not fit the data, or you press Ctrl+C, the old one goes on. Only after a power cut in the middle you have to run `~/tsynapse/hub.sh start` yourself. If the connection breaks off, `~/tsynapse/hub.sh status` says which version runs.

**The computers follow by themselves.** Each one gets the new `tsyn` when no terminal, no agent and no file transfer runs there. An agent that waits for your answer counts as running. The new program first has to stay linked for a minute, or the old one goes on. The page of each computer under **Devices** shows whether it waits, updates or failed, with a switch for it. To forbid it on the computer itself, install the node with `--update false`.

**Run the command from step 3 once more on a computer**

- that has a `tsyn` from before it could update itself,
- when you lost the key, had no spare one, and `pnpm release` made a new one, or
- when the app says that it does not update by itself. The reason is next to it.

It keeps the settings of the computer. The node of the desktop app changes only with the app.

After an update, macOS may ask again whether `tsyn` may open a folder such as Downloads or find devices on the local network, because it knows a program by its content.

An open page of the web app loads itself again. With typed text, an upload or an open terminal it only offers to.

**The Android app follows by itself** when it came from the hub. It looks every hour and after it reaches a hub with another version, downloads over Wi-Fi, and installs when it was off the screen for 10 minutes and has nothing to do. With more than one phone, one of them tries the new version first, and the others follow when it held there for 5 minutes on the screen or for 12 hours. Then notifications, transfers and the connection go on without the app being opened. **Settings > About** shows both versions, what it waits for, a switch and **Install now**, which also uses mobile data.

- Press **Allow to install updates** there once. Without it, and on Android 11 and older, each update needs one press on a notification.
- **An app that was installed with a cable has another key**, and Android does not let one key replace the other. Move once: uninstall the app, then install it as in step 4. The app forgets its settings, and what waited to be sent is lost, so look at **Files** and **Chat** first.

**The desktop app follows by itself on a Mac** when `pnpm release` built it with `--desktop` or `--only-macos`. It downloads and installs a new version while its window is closed and no terminal, agent or transfer runs on that computer. **Settings > About** shows what it waits for. The version before stays until the new one has reached the hub, and comes back when the new one does not start. On Linux and Windows it takes one press there, because it could not go back by itself. The app asks for it once a day. On a Mac, the command that adds a computer installs the app the first time.

An iPhone only says that it is older than the hub.

## Go back

```bash
~/tsynapse/hub.sh back
```

This starts the version before the last update and keeps the data. The computers go back too, to the program that each of them kept. Most updates only add something to the database, and the older version works with that. If an update changed what the older version needs, the script says so and changes nothing. Then you can go back together with the data from before the update:

```bash
~/tsynapse/hub.sh back --restore
```

**What happened since the update is lost to the hub**, but it is saved in a backup of its own first.

## Backups

**The hub saves its data every night by itself,** at 04:00 UTC until you choose another hour in the app under **Settings > Hub > Backups**. There you also choose how many backups stay, turn them off, or make one now. The app shows when the last good one was made. If there was none for 36 hours, you get a message with the reason.

Each backup is checked after it was written, and one a week is restored into a database of its own to see that it works. It lies beside the files of the hub and only adds what changed: a compressed copy of the database, and nothing for files that were saved before. When the disk gets full, the oldest ones go first. The last two good ones always stay.

```bash
~/tsynapse/hub.sh backups
~/tsynapse/hub.sh restore <name>
```

The first command lists the backups, the second one puts one back. It checks everything before it changes anything, and saves what the hub holds now. If that cannot be saved, it stops. Add `--without-backup` to go on and lose it. If the content of a file is damaged or gone, it names the file and stops. Add `--without-missing` to bring back everything else. If the backup needs a newer hub than this one, it names the version and stops. Update the hub then, and restore again.

**These backups are on the same disk as the hub,** so they are lost when that disk breaks. Let one of your computers keep copies:

1. The app on your phone asks once, under **Settings > Hub**, when a computer with `tsyn` is connected. Later you find the same choice under **Settings > Hub > Backups**.
2. From then on that computer fetches each new backup by itself, only what it does not have yet, and keeps the last 14. A connection that breaks costs nothing, it goes on where it stopped.
3. The app shows when the last copy was made. After 7 days without one you get a message.

The computer needs room for all files of the hub, and it leaves a part of its disk free. `tsyn copies` shows the copies there and their folder. `tsyn uninstall` leaves them, so delete the folder yourself when you do not need them. To take a computer out of the choice for good, install its node with `--keep-backups false`.

For one complete file that you can carry to another place yourself:

```bash
~/tsynapse/hub.sh backup
```

This writes it to `~/tsynapse/backups`, while the hub runs, and keeps the last 7. To keep another number of these files, run `~/tsynapse/hub.sh keep 30` once. `hub.sh restore <file>` puts it back, also on a [new server](#a-new-server).

**A backup is private and not encrypted.** It contains your chat and files, the notifications of your phones, what you asked coding agents and what they answered, and the tokens for push messages. So does a copy on another computer: only your account there can read it, and an encrypted disk protects it when the computer is stolen.

**`hub.env` and `credentials/` are in no backup and in no copy,** because they hold passwords and keys. Copy those two yourself, to a place that is safe for secrets, such as a password manager. A restore names the settings that you have to set again.

## A new server

This brings back all devices, also when the old server is gone. Nothing changes on the old one, so you can go back to it until you are content.

1. **Get the data as one file.** If the old server still works, stop its hub first, so that nothing arrives there any more:

   ```bash
   ~/tsynapse/hub.sh stop
   ~/tsynapse/hub.sh backup
   ```

   Copy the file that it names, and also `~/tsynapse/hub.env` and `~/tsynapse/credentials/`. If the old server is gone, take the last copy from the computer that keeps them. The program is in `~/.local/bin`, on Windows in `%LOCALAPPDATA%\Programs\tsynapse`. With only the desktop app it is inside the app, on macOS as `/Applications/tsynapse.app/Contents/MacOS/tsyn`:

   ```bash
   tsyn copies
   tsyn copies --export newest > tsynapse.tar
   ```

   In PowerShell, start the second one with `cmd /c`, because PowerShell itself damages such a file: `cmd /c "tsyn copies --export newest > tsynapse.tar"`.

2. **Install the hub** as in [step 2](#2-the-hub), with the same version as before or a newer one. The new server still has an address of its own, so no device sees the empty hub.

3. **Put the settings back.** Copy the lines that you had added from the old `hub.env` into the new `~/tsynapse/hub.env`, and the keys into `~/tsynapse/credentials/`. Without the old files, set them again as in [step 3](#3-a-computer) and [step 4](#4-the-phone).

4. **Restore.** This also starts the hub with the settings from before:

   ```bash
   ~/tsynapse/hub.sh restore tsynapse.tar
   ```

5. **Give the new server the address of the old one.** In the admin console of Tailscale, remove the old server, or give it another IPv4 address if you still need it. Then give its IPv4 address and its name to the new server. The hub there notices it within a minute and starts again. Every phone, browser and computer then finds the hub where it was. If you skip this, enter the new address on every device.

6. **Wait a minute.** Phones, browsers and computers come back by themselves, and what you allowed on your phone still counts. A computer checks that the new server has the key of your hub, which is in the backup, and writes `the hub moved to another computer` in its log. One that is off now does so when it is on again. The computer that keeps copies goes on in the same folder and fetches only what is new.

If a computer writes `another computer answers at the address of the hub` instead, it never got the key, because the backup or its `tsyn` is from an older version. Run the command from [step 3](#3-a-computer) there again, with the same `--capabilities` and folders as before. In the desktop app, turn off what the hub may do there and turn it on again.

**An app for macOS that was added later** is not in a backup. Copy the folder `~/tsynapse/macos` as well, or add the app once more from a Mac.

**Check it** in the app: the page of each computer under **Devices** says that it is connected, and **Settings > Hub > Backups** shows a new backup after some minutes and a new copy after that.

## The keys

They are in `~/.tsynapse-release` on the computer where you build. To build on another computer, copy the folder there. `TSYN_RELEASE_DIR` names another folder, outside of the repository. Nobody else needs it, not even the hub.

| What is in it | What it signs |
| --- | --- |
| `signing-key.pem` | the release: the list of all programs and apps with their checksums |
| `release-keys.json` | nothing. It says which keys your computers accept, once there is a spare one |
| `android.keystore`, `android-password` | the Android app |
| `desktop.key`, `desktop.key.pub` | the desktop app |

**A spare key** saves the way to each computer when the first one is lost or stolen:

```bash
pnpm release:keys --spare
```

It makes a second key in `~/.tsynapse-release-spare`. Move that folder away from this computer, and not beside the copy of the first key. Your computers accept both keys after the next release. `pnpm release:keys` shows the keys. When you need the spare one:

1. Copy its `signing-key.pem` to `~/.tsynapse-release`, and `release-keys.json` too if that is gone.
2. `pnpm release:keys --drop <start of the old key>`, so that nobody can use the old one.
3. Build and install a release, and make a new spare key.

It helps only the computers. The Android app and the desktop app have one key each, so the copy of the folder stays important.

## The desktop app for Linux and Windows

`pnpm release --desktop` builds the app for every system whose tools are there, and names the command for each one that is missing. It needs [Rust](https://rustup.rs) and this:

| Built on | For | What it needs |
| --- | --- | --- |
| Linux | itself and Windows | The [system packages of Tauri](https://v2.tauri.app/start/prerequisites/#linux). For Windows `sudo apt install clang lld llvm nsis` and the three commands below |
| A Mac | Apple silicon, Intel and Windows | `rustup target add aarch64-apple-darwin x86_64-apple-darwin`. For Windows `brew install llvm lld makensis` and the three commands below |

```bash
rustup target add x86_64-pc-windows-msvc
cargo install --locked cargo-xwin
cargo xwin cache xwin
```

The last one downloads build files of Microsoft and asks you to accept their licence.

**The desktop app has no certificate** from Apple or Microsoft, because you build it yourself. macOS refuses a copy that came through a browser until you allow it under **System Settings > Privacy & Security**, and Windows warns about one until you choose **More info > Run anyway**. The command of [step 3](#3-a-computer) fetches the app without a browser, so macOS opens it at once. On Windows nobody has tried that yet.

**The app for macOS can only be built on a Mac.** After a release from Linux the hub goes on offering the last one that it has, and the Macs work with the new hub. A Mac adds a new one whenever it suits, from the same commit and with the same folder of keys:

```bash
pnpm release --only-macos --install
```

The hub does not stop for that. Without `ssh`, leave out `--install`, copy the file `tsynapse-macos-<version>.tar.gz` to the hub, unpack it there and run `hub.sh install` in it. A release that brings its own app for macOS takes its place again.

## When something does not work

| You see | Do this |
| --- | --- |
| The command from step 3 ends without a word | Tailscale is off on that computer, or signed in to another tailnet than the hub |
| `403` while downloading the script | The computer is signed in to Tailscale with a login that the hub does not know. See step 2 |
| `is not reached through Tailscale` | Connect Tailscale on that computer. The node tries again by itself |
| The app or a browser finds no hub while another VPN is on | That VPN takes the IPv4 addresses of Tailscale. An app that reached the hub once changes to its IPv6 address by itself, and **Settings > Hub** says so. For the first connection, or to load the page in a browser again, use that address: `http://[<address>]:7420`. `tailscale ip -6 <hub>` names it. `tsyn` gets past such a VPN by itself |
| `another computer answers at the address of the hub` | You moved the hub to [a new server](#a-new-server) without its data, or with a backup from an older version. Run the command from step 3 again. If you did not move it, somebody else uses its address |
| `No copy of the backups for 7 days` | Turn on the computer that keeps them. If it is on, `node.log` there says why, for example that its disk is full |
| A computer is not allowed to do something yet | Press **Allow** in the app on your phone, or run `hub.sh trust`, as in step 3 |
| Something is slow, silent or full | **Settings > Hub** in the app, or `~/tsynapse/hub.sh status`, which also says how much room Docker takes for the hub |
| The hub does not start | `~/tsynapse/hub.sh logs` |
| Something went wrong before the last update of the hub | `~/tsynapse/logs` keeps the logs of the last two hubs before this one. Read them with `zcat` or `zgrep` |
| No device finds the hub any more, and `tailscale status` on its computer says that it is logged out | The key of that computer expired. Run `sudo tailscale up` there, and disable key expiry as in step 2 |
| `Update failed` at a computer | It goes on with the old version and tries again after an hour, three times at most. After that, turn **Update by itself** off and on for another try. `node.log` there has the whole story |
| The app on the phone does not update | **Settings > About** says why. When it waits for the phone that tries the new version, open the app there, or press **Give it to all now** under **Settings > Hub**. `INSTALL_FAILED_…` is the word of Android. After a refusal the app tries again within a day, and at once with **Install now** |
| The desktop app came back in the old version | **Settings > About** says why. It tries that version again only when you press **Install and start again** |
| A node does not link | Read its log: `node.log` in `~/.config/tsynapse`, in `~/Library/Application Support/tsynapse` or in `%APPDATA%\tsynapse` |

## Remove everything

1. **On each computer,** run `~/.local/bin/tsyn uninstall`, as in [step 3](#3-a-computer). It keeps the copies of the backups when the computer has some, and says where they are. The desktop app and the phone app go like any other app.
2. **On the computer of the hub,** run `~/tsynapse/hub.sh remove`. The hub is gone then, and its data stays: `~/tsynapse/hub.sh start` brings everything back.
3. **To delete the data too,** run `~/tsynapse/hub.sh remove --with-data`. This also deletes the backups on that computer, and nothing brings them back. So you have to type the name of the computer first.

If you have a line with `hub.sh backup` in `crontab -e`, take it out too.
