# Setup

Build a release, install the hub, connect each computer, and then the phone.

| Word | What it is |
| --- | --- |
| Tailnet | your private Tailscale network, with all devices that are logged in to your account |
| Hub | your own server. It connects your devices and stores what they share |
| Release | one archive with the hub, the web app, and the programs and apps for your devices |
| Node | the program `tsyn` on a computer. It connects the computer to the hub |
| Capability | something that a node offers to your other devices, such as a shell. You choose which ones |

[words.md](words.md) explains all other names.

## What you need

- **[Tailscale](https://tailscale.com/download) on every device,** logged in with the same account. On a Linux server:

  ```bash
  curl -fsSL https://tailscale.com/install.sh | sh
  sudo tailscale up
  ```

  The second command prints a link. Open it in any browser and log in.

- **A Linux computer that is always on,** for the hub. It can be a rented server. It needs no open port to the internet.
- **A computer to build on,** a Mac or Linux. It can be one that you connect later, and also the one of the hub.

`pnpm release` always builds the hub, the web app and the programs for all computers. The other apps depend on the computer that you build on:

| App | Built on a Mac | Built on Linux |
| --- | --- | --- |
| Android | when the Android SDK and Java are installed | the same |
| macOS | with `--desktop` | not possible. A Mac works without it, with the hub in its browser |
| Windows, Linux | with `--desktop`, see [updates.md](updates.md#the-desktop-app-for-linux-and-windows). Linux only on Linux, and only for the same processor | the same |

## 1. Build a release

### The tools

- **Git.** On Ubuntu and Debian `sudo apt install git`. A Mac offers to install it when you run `git` for the first time.
- **[Go](https://go.dev/dl/) 1.27.**
- **[Node.js](https://nodejs.org) 24.11 or newer,** and then pnpm with `corepack enable pnpm`. Node.js 25 and newer come without corepack, so run `npm install --global corepack` first.
- **About 8 GB of free disk space.** The Android app needs additional disk space, memory and time, like any Android build. A small rented server is not enough for it.

```bash
git clone https://github.com/xicko/tsynapse.git tsynapse-source
cd tsynapse-source
pnpm install
```

The source has a separate folder name, because the hub is installed in `~/tsynapse` when this computer also runs the hub.

### The Android app

The release includes it when the Android SDK and Java are installed. Without the SDK, the release has no Android app, and you can add it in a later release. If the SDK is there but Java or a part of it is missing, the build stops and names what is missing. `pnpm release --without-android` builds without the app.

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

The last command asks you to accept Google's license. The build downloads everything else. If the SDK is not in `~/Android/Sdk`, or `~/Library/Android/sdk` on a Mac, set `ANDROID_HOME` to its location.

Each release with the app opens every page once in Hermes, the JavaScript engine of the app, to find errors. The first time, this test builds Hermes, which takes some minutes. On Linux it needs `sudo apt install build-essential cmake libicu-dev`, on a Mac CMake. Without them the release is built without the test, and says so.

### Push messages for Android

They are optional and need your own Firebase project. Everything else works without it, and you can add it in a later release.

1. Create a project in the [Firebase console](https://console.firebase.google.com). It is free, and Analytics is not needed.
2. In **Project settings > General**, add an Android app with the package `com.xicko.tsynapse`. Download its `google-services.json` and save it as `apps/mobile/google-services.json` before you build. Git ignores it.
3. In **Project settings > Service accounts**, press **Generate new private key**. With this file the hub sends the messages, so do not share it. You need it in [step 4](#android).

### The desktop app

On a Mac, install [Rust](https://rustup.rs) and run this once. Then build with `pnpm release --desktop`:

```bash
rustup target add aarch64-apple-darwin x86_64-apple-darwin
```

For Linux and Windows, see [updates.md](updates.md#the-desktop-app-for-linux-and-windows). The desktop app is optional, because the hub also works in every browser.

### Build it

If you have SSH access to the computer of the hub, continue with [step 2](#2-the-hub): one command builds and installs. Otherwise build the archive here:

```bash
pnpm release
```

The first build takes about 15 minutes, and longer with the Android app. Later builds are faster. The command starts with a list of the apps that the release will contain and those that it leaves out. Cancel it with Ctrl+C if something is missing.

**The first run creates the signing keys** of your releases in `~/.tsynapse-release`. Your devices only install automatic updates that are signed with these keys. Keep a backup of the folder in a safe place, such as a password manager, and share it with nobody. [updates.md](updates.md#the-keys) describes its content, and how a spare key helps when you lose it.

At the end it prints the path of the archive, `deploy/dist/tsynapse-<version>.tar.gz`. It contains the hub, the web app, the binaries for every system and the apps. The two newest archives are kept, older ones are deleted. The message `commit everything first` means that you have uncommitted changes: a release is named after a commit.

## 2. The hub

On the computer of the hub, install [Docker](https://docs.docker.com/engine/install/) 25 or newer, not in rootless mode. The packages from Docker include the Compose plugin. Then add your user to the group `docker`, and log in again:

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

Without SSH, copy the archive from step 1 to that computer, and run this there. In the first line, use the name that the build printed:

```bash
archive=tsynapse-2026-12-27-0123456789ab.tar.gz
tar -xzf "$archive"
"./${archive%.tar.gz}/hub.sh" install
```

You can delete the unpacked folder afterwards. The hub is installed in `~/tsynapse`.

**At the end, the command prints the address of the hub,** such as `http://100.64.0.1:7420`, and the commands that add a computer. Open the address in a browser on any of your devices. `~/tsynapse/hub.sh computer` prints it again.

**Access:** only the Tailscale login of that computer may use the hub. A computer that joined Tailscale with a tag has no login, so pass yours: `hub.sh install me@example.com`. `pnpm release --install` cannot pass a login, so install such a hub without SSH the first time. Later updates work both ways. The login is stored as `TSYN_ALLOWED_LOGINS` in `~/tsynapse/hub.env`. To give more people access, separate their logins with commas and run `~/tsynapse/hub.sh start`. Everyone in the list can run commands on your devices. [settings.md](settings.md) lists all other settings.

## 3. A computer

This installs the node on a computer. It then shows its battery level, can be woken, and offers more when you allow it. In the browser, open **Devices**, press the plus and copy the command. The hub also printed it at the end of step 2.

Run it in a terminal of the new computer as your own user, never with `sudo`. Tailscale has to be connected there.

**Linux.** The node starts at boot.

- The command also works over `ssh`, `su` or without a login of its own. If the system does not allow it to start programs with the computer, it offers `sudo loginctl enable-linger`. After a no, the node starts only after you log in.
- It may offer `sudo usermod -aG systemd-journal`, which counts from the next restart of the computer. Without it, [Security](architecture/operation.md#security-events) misses some logins.
- On a server that has only `root`, create a user first: `adduser ada`.
- The desktop app is not installed with it. If your release contains it, open the hub in the browser of that computer, then **Settings > This browser**, and choose a file under **Desktop app**.

**macOS 12 and newer.** The node starts when you log in.

- macOS may ask whether `tsyn` may find devices on the local network: allow it.
- If the release contains the desktop app, the command also installs it into **Applications**, or into `~/Applications` if you may not write there. `--without-app` skips it.

**Windows 10 and newer.** Open PowerShell with **Run as administrator**. The node itself runs without administrator rights.

- The node starts with the computer, but Tailscale connects only after somebody logs in, so a computer that was woken or restarted stays offline until then. The command offers to change that with `tailscale set --unattended=true`, and the page of the computer in the app says so too.
- The desktop app alone works only while you are logged in. When you first turn on the shell, agents or files there, it offers the install command.
- If the release contains the desktop app, the command installs it too. `--without-app` skips it. Without the app, "tsynapse in Edge" in the Start menu opens the hub in a separate window.
- The command also checks whether your other devices can wake the computer over its cable. If a setting prevents it, the command names the setting and offers to change it. Nothing is changed without a yes.

The command prints `linked to http://…` or what is missing, in Mongolian if that is the language of the system. You can run it again at any time: it updates `tsyn` and keeps your settings.

**If the shell does not find `tsyn` afterwards,** `~/.local/bin` is not in your `PATH`. On Linux, log in again: most systems add the folder then. If yours does not, add it in the profile of your shell. On a Mac, run this once and open a new terminal:

```bash
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zprofile
```

On Windows it is in `%LOCALAPPDATA%\Programs\tsynapse`, which is not in the `PATH`. In PowerShell, write the whole path:

```powershell
& "$env:LOCALAPPDATA\Programs\tsynapse\tsyn.exe" send report.pdf
```

### Capabilities

A new node offers the capabilities `battery,wake,adb,power`. Terminals, AI agents, files and the others are disabled until you list them. Next to the command, the app has the switch **Offer its shell**, and **Offer the same as** when another computer already offers more. Both add the options for you. For anything else, append options to the end of the command. On Linux and macOS, `| sh` becomes `| sh -s --`:

```bash
… | sh -s -- --capabilities battery,wake,adb,power,terminal,agent,files --agent-roots ~/code --receive-dir ~/Downloads
```

The command creates missing folders inside your home folder. Create folders elsewhere yourself. The node detects a folder that is created later.

In PowerShell, the options go before the last `}`:

```powershell
… 'http://…/api/v1/install.ps1'))) --capabilities battery,wake,adb,power,terminal }
```

| Capability | What it allows |
| --- | --- |
| `battery`, `wake` | show the battery level, and send Wake-on-LAN packets to other devices in the same network |
| `power` | put the computer to sleep, shut it down, restart it or lock it. macOS only offers sleep and lock. A Linux server may need [a rule](computers.md#more-about-nodes) |
| `adb` | control Android phones through this computer. It needs `adb` from the Android platform tools |
| `terminal` | open a shell. With `tmux` 3.3 or newer it survives a restart of the node |
| `agent` | run Claude Code and Codex, in the folders that `--agent-roots` names |
| `files` | receive files into the folder that `--receive-dir` names |
| `folders` | [sync folders](architecture/folders.md) between your computers |
| `explorer` | show all files of your account on this computer |
| `notifications` | show the notifications of this computer on your other devices. Only on Linux. On Windows, turn it on in the desktop app. macOS does not let programs read them |
| `camera` | show the camera of this computer live, only to you. Only Linux needs it in this list. On macOS and Windows the switch **Show the camera** in the desktop app turns it on, as long as the app runs |

**The list replaces the previous one,** so include every capability that the node should offer. Later, `~/.local/bin/tsyn install --capabilities …` changes it without the full command. On Windows, run `& "$env:LOCALAPPDATA\Programs\tsynapse\tsyn.exe" install --capabilities …` as administrator.

**Then approve it on the hub.** `adb`, `terminal`, `agent`, `folders`, `explorer` and `camera` also need your approval for each computer. Do that on your phone, in its browser or in the app after step 4: open the computer under **Devices**, choose **Settings** and press **Allow**. This button is not available on a computer. Without a phone, run the command below on the computer of the hub. The install command printed it, with the device ID:

```bash
~/tsynapse/hub.sh trust terminal:nEXAMPLE1CNTRL
```

The app cannot change what you approve this way. To revoke it, edit `TSYN_TRUSTED_NODES` in `~/tsynapse/hub.env` and run `~/tsynapse/hub.sh start`. [settings.md](settings.md#the-hub) also says how to choose the devices that may approve.

## 4. The phone

### Android

The app needs Android 8 or newer on a phone with a 64-bit system.

1. Install Tailscale from the Play Store, log in with the same account and connect.
2. In the browser of a computer, open the hub and go to **Settings > Hub > Connect another device**. Scan the code with the camera of the phone and open the link.
3. The app is not installed yet, so press **Continue in the browser** on the phone. Then open **Settings > This browser > Get the Android app**. This entry only appears if the release contains the app, see [step 1](#the-android-app).
4. Open the downloaded file and install it. Android asks once whether the browser may install apps.
5. Scan the code again and press **Open in the app**, then **Connect**. Or open the app: it detects a hub with the machine name `hub` or `tsynapse`. Otherwise enter the address.
6. The app guides you through the permissions that it needs. If Android calls one of them a restricted setting, open **App info** of tsynapse, then the menu at the top right, and choose **Allow restricted settings**. The permissions stay under **Settings > This phone > Background services**.

**For push messages,** put the key from [step 1](#push-messages-for-android) into `~/tsynapse/credentials/` on the computer of the hub, and restart the hub there:

```bash
~/tsynapse/hub.sh stop
~/tsynapse/hub.sh start
```

After you press **Force stop** for the app in the settings of Android, no message arrives until you open the app again.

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

Alternatively, use the app of [ntfy](https://ntfy.sh). Set `TSYN_NTFY_URL` and `TSYN_NTFY_TOPIC` [on the hub](settings.md#the-hub), install that app and subscribe to the same topic in it. Everyone who knows the topic can read the messages, so choose a long random name. A tap on a message opens the item in the browser. ntfy.sh takes 250 messages a day, so the hub sends it only some of the notifications of your other devices.

## 5. First steps

- **Send a file:** share it from any app of the phone to tsynapse and choose the computer. The computer needs the capability `files`. On a computer, run `tsyn send photo.jpg`.
- **Open a shell:** open **Terminals** and choose the computer. The computer needs the capability `terminal`.
- **Start an AI agent:** press the plus under **Agents**, choose the computer and a folder, and describe the task. The computer needs the capability `agent`. Install Claude Code or Codex there and log in once.
- **Give an Android phone another location:** open the phone under **Devices**, then **Mock location**. Press the map for a place, or several times for a route, choose the speed and start. Android wants tsynapse chosen once under **Developer options > Select mock location app**. A computer that is paired with the phone over ADB does that for you.
- **Look through the camera of a computer:** on macOS and Windows, turn on **Show the camera** under **Settings > This computer** in the desktop app. On Linux, the computer needs the capability `camera`. On your phone, open the computer under **Devices**, choose **Settings** and press **Allow**. Then open **Camera** there and press **Look**. A message on the computer shows who looks. When another computer wants to look, your phone asks you each time.
- **See the notifications of your phone** on the computer, under **Notifications** in the browser or in the desktop app.

**One-time codes that an iPhone gets by SMS** can go to your other devices at once. No app may read messages there, but an automation of the app Shortcuts may send them to the hub. The steps are on the page **Push messages** on the iPhone. The hub keeps only messages with a code. This is not tested on a real iPhone yet, and Apple does not document whether a message from an unknown sender starts the automation.

## What next

| Page | What it covers |
| --- | --- |
| [computers.md](computers.md) | sending files from a script, messages when a command has finished, remote shutdown, reinstalling a node |
| [updates.md](updates.md) | installing a new release, rolling back, the signing keys, the desktop apps |
| [backups.md](backups.md) | what a backup contains, copies on another computer, moving to a new server |
| [troubleshooting.md](troubleshooting.md) | error messages and what to do |
| [settings.md](settings.md) | every setting of the hub and of a node |
| [security.md](security.md) | who can do what, and what is not protected |

## Uninstall

1. **On each computer,** run `~/.local/bin/tsyn uninstall`, as in [step 3](#3-a-computer). It does not delete copies of the backups, and prints their location. [What else can stay](architecture/operation.md#on-the-other-devices), such as the image of a simulated phone, has its command there. Uninstall the desktop app and the phone app like any other app.
2. **On the computer of the hub,** run `~/tsynapse/hub.sh remove`. This removes the hub and keeps its data: `~/tsynapse/hub.sh start` starts it again.
3. **To delete the data too,** run `~/tsynapse/hub.sh remove --with-data`. This also deletes the backups on that computer and cannot be undone, so you have to type the name of the computer to confirm.

If your crontab contains `hub.sh backup`, remove that line, too.
