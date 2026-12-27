# Setup

Build a release, install the hub, connect each computer, and then the phone.

## What you need

- **[Tailscale](https://tailscale.com/download) on every device,** logged in with the same account. On a Linux server:

  ```bash
  curl -fsSL https://tailscale.com/install.sh | sh
  sudo tailscale up
  ```

  The second command prints a link. Open it in any browser and log in.

- **A Linux computer that is always on,** for the hub. It can be a rented server. It needs no open port to the internet.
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
- **About 8 GB of free disk space.** The Android app needs additional disk space, memory and time, like any Android build. A small rented server is not enough for it.

```bash
git clone https://github.com/xicko/tsynapse.git tsynapse-source
cd tsynapse-source
pnpm install
```

The source has a separate folder name, because the hub is installed in `~/tsynapse` when this computer also runs the hub.

### The Android app

The release includes it when the Android SDK and Java are installed. Without them, or with `pnpm release --without-android`, the release has no Android app. You can add it in a later release.

**On a computer with a screen,** install [Android Studio](https://developer.android.com/studio), open it once and finish its setup wizard. The build detects the SDK automatically, but not the Java that comes with Android Studio. On a Mac, set `JAVA_HOME` in the terminal in which you build:

```bash
export JAVA_HOME="/Applications/Android Studio.app/Contents/jbr/Contents/Home"
```

On Linux it is the folder `jbr` in the installation directory of Android Studio. Any other JDK 17 or newer works too, and the build finds it without `JAVA_HOME`.

**On a Linux server,** download the "Command line tools only" for Linux from the end of [the same page](https://developer.android.com/studio#command-line-tools-only). In the download folder:

```bash
sudo apt install openjdk-21-jdk-headless unzip
unzip commandlinetools-linux-*_latest.zip -d ~/Android/Sdk/cmdline-tools
mv ~/Android/Sdk/cmdline-tools/cmdline-tools ~/Android/Sdk/cmdline-tools/latest
~/Android/Sdk/cmdline-tools/latest/bin/sdkmanager "platform-tools" "platforms;android-37.0" "build-tools;37.0.0"
```

The last command asks you to accept Google's license. The build downloads all other dependencies. Before a release, a smoke test loads every page of the app in Hermes, the JavaScript engine of the phone. The first release builds Hermes for this, which takes some minutes and needs `sudo apt install build-essential cmake libicu-dev` on Linux. Without these packages the release is built without the test, and says so. If the SDK is not in `~/Android/Sdk`, or `~/Library/Android/sdk` on a Mac, set `ANDROID_HOME` to its location.

**Configure push messages before you build.** They need your own free Firebase project and its file `google-services.json`. Do steps 1 and 2 of [push messages](../apps/mobile/README.md#push-messages) now. Everything else works without them, and you can add them in a later release.

### The desktop app

On a Mac, install [Rust](https://rustup.rs) and run this once. Then build with `pnpm release --desktop`:

```bash
rustup target add aarch64-apple-darwin x86_64-apple-darwin
```

For Linux and Windows, see [below](#the-desktop-app-for-linux-and-windows). The desktop app is optional: the hub also works in every browser.

### Build it

If you have SSH access to the computer of the hub, continue with [step 2](#2-the-hub): one command builds and installs. Otherwise build the archive here:

```bash
pnpm release
```

The first build takes about 15 minutes, and longer with the Android app. Later builds are faster. The command starts with a list of what the release will not contain. Cancel it with Ctrl+C if something is missing.

**The first run creates the signing keys** of your releases in `~/.tsynapse-release`. Your devices only install automatic updates that are signed with these keys. Keep a backup of the folder in a safe place, such as a password manager, and share it with nobody. [The keys](#the-keys) describes its content, and how a spare key helps when you lose it.

At the end it prints the path of the archive, `deploy/dist/tsynapse-<version>.tar.gz`. It contains the hub, the web app, the binaries for every system and the apps. The two newest archives are kept, older ones are deleted. The message `commit everything first` means that you have uncommitted changes: a release is named after a commit.

## 2. The hub

On the computer of the hub, install [Docker](https://docs.docker.com/engine/install/) 25 or newer. The packages from Docker include the Compose plugin. Then add your user to the group `docker`, and log in again:

```bash
sudo usermod -aG docker $USER
```

Members of this group effectively have root access to that computer. Docker on macOS and Windows does not work for the hub, because it hides the IP address of the calling device.

**Change two settings in the [Tailscale admin console](https://login.tailscale.com/admin/machines).** Both are in the menu of that computer:

- **Disable key expiry.** Otherwise Tailscale logs the computer out after 180 days, and no device reaches the hub until you log in again.
- **Edit machine name:** with the name `hub`, the app on your phone finds it automatically.

**Install it.** With SSH access to that computer, one command in this repository builds the release, copies it and installs it. For the macOS app, add `--desktop`:

```bash
pnpm release --install --host me@hub
```

Without SSH, copy the archive from step 1 to that computer, and run there:

```bash
tar -xzf tsynapse-<version>.tar.gz
tsynapse-<version>/hub.sh install
```

You can delete the unpacked folder afterwards. The hub is installed in `~/tsynapse`.

**The command ends with the address of the hub,** such as `http://100.64.0.1:7420`. Open it in a browser on any of your devices. `~/tsynapse/hub.sh computer` prints it again.

**Access:** only the Tailscale login of that computer may use the hub. A tagged computer has no login, so pass yours: `hub.sh install me@example.com`. The login is stored as `TSYN_ALLOWED_LOGINS` in `~/tsynapse/hub.env`. To give more people access, separate their logins with commas and run `~/tsynapse/hub.sh start`. Everyone in the list can run commands on your devices. [settings.md](settings.md) lists all other settings.

## 3. A computer

This installs the node on a computer. It then shows its battery level, can be woken, and offers more when you allow it. In the browser, open **Devices**, press the plus and copy the command. The hub also printed it at the end of step 2.

Run it in a terminal of the new computer as your own user, never with `sudo`. Tailscale has to be connected there.

| System | Good to know |
| --- | --- |
| Linux | The node starts at boot. If the command asks for `sudo loginctl enable-linger`, run it, otherwise the node starts only after you log in. If it asks for `sudo usermod -aG systemd-journal`, run it and restart the computer, otherwise [Security](architecture/operation.md#security-events) misses some logins |
| macOS 12 and newer | The node starts when you log in. macOS may ask whether `tsyn` may find devices on the local network: allow it. If the release contains the desktop app, the command also installs it into **Applications**. `--without-app` skips it |
| Windows 10 and newer | Open PowerShell with **Run as administrator**. The node itself runs without administrator rights. If the release contains the desktop app, the command installs it too. `--without-app` skips it. Without the app, "tsynapse in Edge" in the Start menu opens the hub in a separate window |

The command ends with `linked to http://…` or with an error message. You can run it again at any time: it updates `tsyn` and keeps your settings.

**If the shell does not find `tsyn` afterwards,** `~/.local/bin` is not in your `PATH`. On a Mac, run this once and open a new terminal. On Linux, log in again:

```bash
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zprofile
```

### Capabilities

A new node offers the capabilities `battery,wake,adb,power`. Terminals, coding agents, files and the others are disabled until you list them. Append options to the end of the command. On Linux and macOS, `| sh` becomes `| sh -s --`:

```bash
… | sh -s -- --capabilities battery,wake,adb,power,terminal,agent,files --agent-roots ~/code --receive-dir ~/Downloads
```

Create the folders first if they do not exist, for example on a new server: `mkdir -p ~/code ~/Downloads`. The node detects a folder that is created later.

In PowerShell, the options go before the last `}`:

```powershell
… 'http://…/api/v1/install.ps1'))) --capabilities battery,wake,adb,power,terminal }
```

| Capability | What it allows |
| --- | --- |
| `battery`, `wake` | show the battery level, and send Wake-on-LAN packets to other devices in the same network |
| `power` | put the computer to sleep, shut it down, restart it or lock it. macOS only offers sleep and lock |
| `adb` | control Android phones through this computer |
| `terminal` | open a shell |
| `agent` | run Claude Code and Codex, in the folders that `--agent-roots` names |
| `files` | receive files into the folder that `--receive-dir` names |
| `folders` | [sync folders](architecture/folders.md) between your computers |
| `notifications` | show the notifications of this computer on your other devices. Not on macOS, which does not let programs read them |

**The list replaces the previous one,** so include every capability that the node should offer. Later, `~/.local/bin/tsyn install --capabilities …` changes it without the full command.

**Then approve it on the hub.** `adb`, `terminal`, `agent` and `folders` also need your approval for each computer. Do that on your phone, in its browser or in the app after step 4: open the computer under **Devices**, choose **Settings** and press **Allow**. This button is not available on a computer. Without a phone, run the command below on the computer of the hub. The install command printed it, with the device ID:

```bash
~/tsynapse/hub.sh trust terminal:nEXAMPLE1CNTRL
```

The app cannot change what you approve this way. To revoke it, edit `TSYN_TRUSTED_NODES` in `~/tsynapse/hub.env` and run `~/tsynapse/hub.sh start`. `TSYN_TRUST_FROM` in the same file defines which devices may approve capabilities in the app: `phones`, `any`, `none` or a list of device IDs. See [security.md](security.md#trust-from-the-app).

### More about nodes

**Shut down a Linux server remotely.** By default, polkit only lets a local user shut down the computer. Allow it for your user in `/etc/polkit-1/rules.d/50-tsynapse.rules`, and replace `me` with your user name:

```js
polkit.addRule(function (action, subject) {
  var allowed = ['suspend', 'power-off', 'power-off-multiple-sessions', 'reboot', 'reboot-multiple-sessions'];
  var name = action.id.replace('org.freedesktop.login1.', '');
  if (subject.user === 'me' && allowed.indexOf(name) >= 0) return polkit.Result.YES;
});
```

**Reinstalling restarts the node.** This would interrupt active work, so the command checks the node first. If there are active agents, terminals or transfers, it lists them and asks whether to wait, to stop them or to cancel. It changes nothing before you answer. In a script it exits with code 75 and names the options:

| Option | What it does |
|---|---|
| `--when-busy wait` | waits until active sessions and transfers have finished, then installs. It has no time limit, also while the node does not answer, so set your own, such as `timeout 2h` |
| `--when-busy end` | stops the active work and installs now |
| `--when-busy stop` | cancels when something is active, also in an interactive shell |

Idle agents do not count, because the next message starts them again. Terminals in [tmux](architecture/terminals.md#a-shell-that-outlives-its-node) survive the restart and do not count either.

**The node keeps the computer awake** while an agent works, a terminal is in use or a file arrives, on battery only above 20 percent. `--stay-awake false` disables this.

**The desktop app** includes its own node. If both are installed, the one from this command runs and the app says so. The app starts its node when you remove the other one with `tsyn uninstall`.

**To uninstall,** run `~/.local/bin/tsyn uninstall`. On Windows, as administrator: `& "$env:LOCALAPPDATA\Programs\tsynapse\tsyn.exe" uninstall`. If agents or terminals are active, it lists them and asks first. In a script, add `--when-busy end`, otherwise it exits with code 75.

## 4. The phone

### Android

The app needs Android 8 or newer.

1. Install Tailscale from the Play Store, log in with the same account and connect.
2. In the browser of a computer, open the hub and go to **Settings > Hub > Connect another device**. Scan the code with the camera of the phone and open the link.
3. The app is not installed yet, so press **Continue in the browser** on the phone. Then open **Settings > This browser > Get the Android app**. This entry only appears if the release contains the app, see [step 1](#the-android-app).
4. Open the downloaded file and install it. Android asks once whether the browser may install apps.
5. Scan the code again and press **Open in the app**, then **Connect**. Or open the app: it detects a hub with the machine name `hub` or `tsynapse`. Otherwise enter the address.
6. The app guides you through the three permissions that it needs. If Android calls one of them a restricted setting, open **App info** of tsynapse, then the menu at the top right, and choose **Allow restricted settings**. The permissions stay under **Settings > This phone > Background services**.

**For push messages** the hub also needs a key of your Firebase project: steps 3 and 4 of [push messages](../apps/mobile/README.md#push-messages). The hub detects it automatically. With several keys in `~/tsynapse/credentials/` it uses none and lists them in its log, until `~/tsynapse/hub.env` selects one: `TSYN_FCM_CREDENTIALS_FILE=/etc/tsynapse/credentials/<name of the file>`.

**To test a change from this repository,** connect the phone with USB debugging instead. This build is signed with the public debug key, so it never installs updates from the hub:

```bash
cd apps/mobile
npx expo run:android --variant release --device
```

### iPhone

There is no native app yet. Open the hub in Safari.

An iPhone gets push messages through [Bark](https://github.com/Finb/Bark), a free app. The hub needs no configuration for it. This is not tested on a real iPhone yet:

1. Install Bark from the App Store, open it and allow its notifications.
2. Open the hub in Safari on that iPhone, and there **Settings > Messages > Push messages**.
3. Copy the address that Bark shows, paste it and press **Connect and test**.

Messages are sent through the server in that address, by default the public Bark server. To use [your own server](https://github.com/Finb/bark-server), add it in Bark and paste the new address. The hub must be able to reach it.

Alternatively, use the app of [ntfy](https://ntfy.sh). Set `TSYN_NTFY_URL` and `TSYN_NTFY_TOPIC` on the hub, install that app and subscribe to the same topic in it. Everyone who knows the topic can read the messages, so choose a long random name. A tap on a message opens the item in the browser. ntfy.sh takes 250 messages a day, so the hub sends it only some of the mirrored notifications. If your own server has a higher limit, set `TSYN_NTFY_MIRRORED=all`. `none` excludes them.

## Send files from a computer or a script

`tsyn` is installed on every computer where you ran the install command, and it is configured for your hub:

```bash
tsyn send report.pdf --to desk
tsyn send holiday/ --to desk
tsyn send *.log
pg_dump notes | tsyn send - --name notes.sql --keep 7d
```

A folder keeps its structure and appears as one entry in the app. So do more than 3 files. Without `--to`, every device can download the file from the hub. `--to` takes the name of a device in the app, or its first letters. A file is sent directly to a computer that is online, and otherwise waits on the hub. After an interruption, run the same command again to resume. The exit code is 0 only when everything has arrived. On a computer with only the desktop app, set the hub with `--hub` or `TSYN_HUB_URL`.

**From Windows Explorer:** select files or folders, then **Send to > tsynapse** in their menu. On Windows 11 it is under **Show more options**. The desktop app opens its upload dialog with the files. On a computer without the app, a console window lists your devices and preselects the last one. It closes when everything has arrived, and stays open after an error. The install command creates this second entry, so run it again on a computer with an older installation. `tsyn send --ask` asks the same in any terminal.

**From macOS Finder:** the desktop app has to be in Applications. Select files or folders, then **Send to tsynapse** in their menu, or under **Services** there. If it is missing, enable it in the macOS settings under **Keyboard > Shortcuts > Services**.

## Notify when a command has finished

```bash
tsyn tell pnpm build
tsyn tell --quiet ./sync-photos.sh
```

The command runs as usual. Afterwards you get one message with its result, its duration and its last line of output. `--quiet` omits that line. Phones stay silent while you use a computer that shows the message, too. `tsyn tell` returns the exit code of the command, so it also works in scripts. After Ctrl+C nothing is sent.

## Notify when an agent in a terminal waits

```bash
tsyn watch-agents on
```

Or press **Tell me when they wait** in the app, next to the agents in tmux. From then on, your devices get a message when a Claude Code or Codex session that you started yourself on this computer waits for your answer or has finished. The message is only sent if nobody answers there within some seconds. The command adds hooks to the settings of both programs. Codex asks once at its next start whether to trust them. `tsyn watch-agents off` removes the hooks. [More about it](architecture/terminals.md#an-agent-that-somebody-started-by-hand).

## Update

On the computer with this repository:

```bash
pnpm release --install --host <hub>
```

`<hub>` is an SSH destination, for example `me@server` or a host in `~/.ssh/config`. It is stored next to the key, so the next time `pnpm release --install` is enough. `TSYN_RELEASE_HOST` overrides it for a single run. The command checks the SSH connection, builds, copies the release and installs it.

Without SSH, build a release, copy it to the hub and run `hub.sh install` in it, without a login.

Both ways create a backup first and stop the hub for some seconds. If the new version cannot use the existing data, or you press Ctrl+C, the old version keeps running. Only after a power failure during the update you have to run `~/tsynapse/hub.sh start` yourself. If the SSH connection is lost, `~/tsynapse/hub.sh status` shows which version runs.

**Nodes update automatically.** Each node installs the new `tsyn` when no terminal, agent or file transfer is active. An agent that waits for your answer counts as active. If the new version does not stay connected for a minute, the node rolls back to the old one. The page of each computer under **Devices** shows the state of the update and has a switch for it. To disable updates on the computer itself, install the node with `--update false`.

**Run the command from step 3 again on a computer**

- whose `tsyn` is too old to update itself,
- when you lost the signing key without a spare one, and `pnpm release` created a new key, or
- when the app says that it does not update automatically. The reason is next to it.

It keeps the settings of the computer. The node of the desktop app changes only with the app.

After an update, macOS may ask again whether `tsyn` may open a folder such as Downloads or find devices on the local network, because it identifies a program by its hash.

An open page of the web app reloads automatically. With unsaved text, an upload or an open terminal it asks first.

**The Android app updates automatically** when it was installed from the hub. It checks every hour and when the hub has another version, downloads over Wi-Fi, and installs when it has been in the background for 10 minutes without active work. With more than one phone, the update is staged: one phone installs the new version first. The others follow after it has run there for 5 minutes on the screen or for 12 hours. After the update, notifications, transfers and the connection resume without opening the app. **Settings > About** shows both versions, the state of the update, a switch and **Install now**, which also uses mobile data.

- Press **Allow to install updates** there once. Without it, and on Android 11 and older, you have to confirm each update in a notification.
- **An app that was installed over USB has a different signing key**, and Android does not accept an update with another key. Uninstall the app once, then install it as in step 4. This deletes its settings and unsent data, so check **Files** and **Chat** first.

**The desktop app updates automatically on a Mac** when `pnpm release` built it with `--desktop` or `--only-macos`. It installs a new version while its window is closed and no terminal, agent or transfer is active on that computer. **Settings > About** shows the state of the update. The app keeps the previous version until the new one has connected to the hub, and rolls back when the new one does not start. On Linux and Windows you have to confirm the update there, because the app cannot roll back automatically. It asks once a day. On a Mac, the command that adds a computer installs the app the first time.

An iPhone only says that it is older than the hub.

## Roll back

```bash
~/tsynapse/hub.sh back
```

This starts the previous version and keeps the data. The nodes roll back too, to the previous binary that each of them kept. Most updates only add to the database schema, and the older version works with that. If an update is not backward compatible, the script says so and changes nothing. Then you can roll back together with the data from before the update:

```bash
~/tsynapse/hub.sh back --restore
```

**The hub loses all data since the update**, but the script saves it in a separate backup first.

## Backups

**The hub creates a backup every night,** at 04:00 UTC by default. You can change the hour in the app under **Settings > Hub > Backups**. There you also choose how many backups to keep, disable them, or create one now. The app shows the time of the last good backup. After 36 hours without one, you get a message with the reason.

Each backup is verified after it was written, and once a week one is restored into a temporary database as a test. Backups are incremental: each one contains a compressed dump of the database and only the files that are new. They are stored next to the files of the hub. When the disk gets full, the oldest backups are deleted first. The last two good ones are always kept.

```bash
~/tsynapse/hub.sh backups
~/tsynapse/hub.sh restore <name>
```

The first command lists the backups, the second one restores one. It verifies the backup before it changes anything, and saves the current data. If that fails, it stops. `--without-backup` continues without saving the current data. If a file in the backup is damaged or missing, it names the file and stops. `--without-missing` restores everything else. If the backup needs a newer version of the hub, it names the version and stops. Update the hub first, and restore again.

**These backups are on the same disk as the hub,** so a disk failure destroys them, too. Let one of your computers keep copies:

1. The app on your phone asks once, under **Settings > Hub**, when a computer with `tsyn` is connected. Later you find the same choice under **Settings > Hub > Backups**.
2. From then on, that computer downloads each new backup automatically, only the parts that it does not have, and keeps the last 14. Interrupted downloads resume.
3. The app shows the time of the last copy. After 7 days without one you get a message.

The computer needs enough disk space for all files of the hub, and it always leaves a part of its disk free. `tsyn copies` lists the copies and their folder. `tsyn uninstall` does not delete them, so delete the folder yourself when you do not need them. To exclude a computer permanently, install its node with `--keep-backups false`.

To create a full backup in one file, for example for external storage:

```bash
~/tsynapse/hub.sh backup
```

This writes it to `~/tsynapse/backups` while the hub runs, and keeps the last 7. To change the number, run `~/tsynapse/hub.sh keep 30` once. `hub.sh restore <file>` restores it, also on a [new server](#a-new-server).

**A backup is private and not encrypted.** It contains your chat and files, the notifications of your phones, your sessions with coding agents, and the tokens for push messages. The same applies to a copy on another computer: only your user account can read it, and an encrypted disk protects it when the computer is stolen.

**Backups and copies do not include `hub.env` and `credentials/`,** because they contain passwords and keys. Store these two yourself in a safe place, such as a password manager. A restore lists the settings that you have to set again.

## A new server

This moves the hub with all its devices, also when the old server is lost. Nothing changes on the old server, so you can return to it at any time.

1. **Create a full backup.** If the old server still works, stop its hub first, so that it receives no new data:

   ```bash
   ~/tsynapse/hub.sh stop
   ~/tsynapse/hub.sh backup
   ```

   Copy the file that it names, and also `~/tsynapse/hub.env` and `~/tsynapse/credentials/`. If the old server is lost, export the last copy from the computer that keeps them. The program is in `~/.local/bin`, on Windows in `%LOCALAPPDATA%\Programs\tsynapse`. With only the desktop app it is inside the app, on macOS as `/Applications/tsynapse.app/Contents/MacOS/tsyn`:

   ```bash
   tsyn copies
   tsyn copies --export newest > tsynapse.tar
   ```

   In PowerShell, run the second one with `cmd /c`, because the redirection of PowerShell corrupts binary files: `cmd /c "tsyn copies --export newest > tsynapse.tar"`.

2. **Install the hub** as in [step 2](#2-the-hub), with the same version as before or a newer one. The new server still has a different address, so no device sees the empty hub.

3. **Restore the settings.** Copy the lines that you had added from the old `hub.env` into the new `~/tsynapse/hub.env`, and the keys into `~/tsynapse/credentials/`. Without the old files, set them again as in [step 3](#3-a-computer) and [step 4](#4-the-phone).

4. **Restore.** This also starts the hub with the settings from before:

   ```bash
   ~/tsynapse/hub.sh restore tsynapse.tar
   ```

5. **Give the new server the address of the old one.** In the admin console of Tailscale, remove the old server, or give it another IPv4 address if you still need it. Then give its IPv4 address and its name to the new server. The hub there notices it within a minute and starts again. Every phone, browser and computer then finds the hub where it was. If you skip this, enter the new address on every device, and say yes when it asks whether this is your hub.

6. **Wait a minute.** Phones, browsers and nodes reconnect automatically, and all approvals from your phone are still valid. A node verifies that the new server has the key of your hub, which is in the backup, and logs `the hub moved to another computer`. A computer that is off now does this later. The computer that keeps copies continues in the same folder and only downloads new data.

If a node logs `another computer answers at the address of the hub` instead, it never received the key, because the backup or its `tsyn` is from an older version. Run the command from [step 3](#3-a-computer) there again, with the same `--capabilities` and folders. In the desktop app, disable the capabilities and enable them again.

**A macOS app that was added later** is not in a backup. Copy the folder `~/tsynapse/macos` as well, or add the app once more from a Mac.

**Check it** in the app: the page of each computer under **Devices** says that it is connected, and **Settings > Hub > Backups** shows a new backup after some minutes and a new copy after that.

## The keys

They are in `~/.tsynapse-release` on the computer where you build. To build on another computer, copy the folder there. `TSYN_RELEASE_DIR` sets another location outside of the repository. Nothing else needs these keys, not even the hub.

| File | What it signs |
| --- | --- |
| `signing-key.pem` | the release: the list of all binaries and apps with their checksums |
| `release-keys.json` | nothing. It lists the keys that your nodes accept, once there is a spare one |
| `android.keystore`, `android-password` | the Android app |
| `desktop.key`, `desktop.key.pub` | the desktop app |

**With a spare key** you do not have to reinstall every node when the first key is lost or stolen:

```bash
pnpm release:keys --spare
```

It creates a second key in `~/.tsynapse-release-spare`. Move that folder to another place, separate from the backup of the first key. Your nodes accept both keys after the next release. `pnpm release:keys` lists the keys. To use the spare key:

1. Copy its `signing-key.pem` to `~/.tsynapse-release`, and `release-keys.json` too if that is missing.
2. Revoke the old key with `pnpm release:keys --drop <start of the old key>`.
3. Build and install a release, and create a new spare key.

The spare key only covers the nodes. The Android app and the desktop app have one key each, so you still need the backup of the folder.

## The desktop app for Linux and Windows

`pnpm release --desktop` builds the app for every system whose toolchain is installed, and prints the install command for each missing one. It needs [Rust](https://rustup.rs) and these tools:

| Built on | For | What it needs |
| --- | --- | --- |
| Linux | itself and Windows | The [system packages of Tauri](https://v2.tauri.app/start/prerequisites/#linux). For Windows `sudo apt install clang lld llvm nsis` and the three commands below |
| A Mac | Apple silicon, Intel and Windows | `rustup target add aarch64-apple-darwin x86_64-apple-darwin`. For Windows `brew install llvm lld makensis` and the three commands below |

```bash
rustup target add x86_64-pc-windows-msvc
cargo install --locked cargo-xwin
cargo xwin cache xwin
```

The last one downloads the Windows SDK and asks you to accept Microsoft's license.

**The desktop app is not code-signed** by Apple or Microsoft, because you build it yourself. macOS refuses a copy that came through a browser until you allow it under **System Settings > Privacy & Security**, and Windows warns about one until you choose **More info > Run anyway**. The command of [step 3](#3-a-computer) downloads the app without a browser, so macOS opens it without a warning. This is not tested on Windows yet.

**The macOS app can only be built on a Mac.** After a release from Linux, the hub keeps offering its last macOS app, which works with the new hub. You can add a new one from a Mac at any time, from the same commit and with the same signing keys:

```bash
pnpm release --only-macos --install
```

This does not restart the hub. Without SSH, omit `--install`, copy `tsynapse-macos-<version>.tar.gz` to the hub, unpack it there and run `hub.sh install` in it. A later release with its own macOS app replaces it.

## Troubleshooting

| Problem | Solution |
| --- | --- |
| The command from step 3 ends without output | Tailscale is not connected on that computer, or it is logged in to another tailnet than the hub |
| `403` while downloading the script | The Tailscale login of the computer is not allowed on the hub. See step 2 |
| `is not reached through Tailscale` | Connect Tailscale on that computer. The node retries automatically |
| The app or a browser does not reach the hub while another VPN is connected | That VPN also routes the IPv4 range of Tailscale. An app that was connected before switches to the IPv6 address of the hub, and **Settings > Hub** says so. For the first connection, or in a browser, use that address: `http://[<address>]:7420`. `tailscale ip -6 <hub>` prints it. `tsyn` bypasses such a VPN automatically |
| `another computer answers at the address of the hub` | You moved the hub to [a new server](#a-new-server) without its data, or with a backup from an older version. Run the command from step 3 again. If you did not move it, somebody else uses its address |
| `No copy of the backups for 7 days` | Turn on the computer that keeps them. If it is on, `node.log` there has the reason, for example a full disk |
| A capability of a computer is not allowed yet | Press **Allow** in the app on your phone, or run `hub.sh trust`, as in step 3 |
| The hub is slow, sends no messages, or its disk is full | See **Settings > Hub** in the app, or run `~/tsynapse/hub.sh status`, which also shows the disk usage of Docker |
| The hub does not start | See `~/tsynapse/hub.sh logs` |
| You need a log from before the last update of the hub | `~/tsynapse/logs` has the compressed logs of the last two versions. Read them with `zcat` or `zgrep` |
| No device reaches the hub any more, and `tailscale status` on its computer says that it is logged out | The key of that computer expired. Run `sudo tailscale up` there, and disable key expiry as in step 2 |
| `Update failed` at a computer | The node keeps the old version and retries after an hour, at most three times. To retry later, turn **Update by itself** off and on. `node.log` there has the details |
| The app on the phone does not update | **Settings > About** shows the reason. If it waits for the first phone of a staged update, open the app there, or press **Give it to all now** under **Settings > Hub**. `INSTALL_FAILED_…` is an error code of Android. After a failure the app retries within a day, or immediately with **Install now** |
| The desktop app rolled back to the old version | **Settings > About** shows the reason. It installs that version again only when you press **Install and start again** |
| A node does not connect | Read its log: `node.log` in `~/.config/tsynapse`, in `~/Library/Application Support/tsynapse` or in `%APPDATA%\tsynapse` |

## Uninstall

1. **On each computer,** run `~/.local/bin/tsyn uninstall`, as in [step 3](#3-a-computer). It does not delete copies of the backups, and prints their location. Uninstall the desktop app and the phone app like any other app.
2. **On the computer of the hub,** run `~/tsynapse/hub.sh remove`. This removes the hub and keeps its data: `~/tsynapse/hub.sh start` starts it again.
3. **To delete the data too,** run `~/tsynapse/hub.sh remove --with-data`. This also deletes the backups on that computer and cannot be undone, so you have to type the name of the computer to confirm.

If your crontab contains `hub.sh backup`, remove that line, too.
