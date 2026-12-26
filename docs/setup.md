# Setup

First the hub, then each computer, then the phone. Everything needs [Tailscale](https://tailscale.com/download), signed in on every device.

## 1. Build a release

On the computer with this repository. It needs Git, [Go](https://go.dev/dl/) 1.27, [Node.js](https://nodejs.org) 24 with [pnpm](https://pnpm.io) and about 8 GB of free disk:

```bash
pnpm install
pnpm release
```

The first time takes about a quarter of an hour, later it is some minutes. It prints the path of one file, `deploy/dist/tsynapse-<version>.tar.gz`. The file holds the hub, the web app and `tsyn` for every system. It needs a clean Git tree, because the version is named after the commit.

**The first run makes the keys** and says where they are: `~/.tsynapse-release`. They sign every release. Your computers, your phone and the desktop app install an update by themselves only with these signatures. Keep a copy of the folder in a safe place, such as a password manager, and give it to nobody, not even to the hub. To build on another computer, copy the folder there. `TSYN_RELEASE_DIR` names another folder, outside of the repository.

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

**The Android app is in the release** when the Android SDK is on this computer, in its usual place or in `ANDROID_HOME`, together with a JDK of Java 17 or newer, which the build finds by itself. That build takes several minutes and several GB of disk until it is done. `--without-android` leaves it out. Push messages work only when `apps/mobile/google-services.json` is there during the build.

**The desktop app is in the release** with `pnpm release --desktop`. It needs [Rust](https://rustup.rs).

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

**The build says first what will be missing,** and again at the end: an app whose tools are not there, with the command that brings them, and push messages without `google-services.json`. Stop it with Ctrl+C if you did not want that. A release without an app for a device leaves the app there as it is.

**The desktop app has no certificate** from Apple or Microsoft, because you build it yourself. macOS refuses a copy that came through a browser until you allow it under **System Settings > Privacy & Security**, and Windows warns about one until you choose **More info > Run anyway**. The command of [step 3](#3-a-computer) fetches the app without a browser, so macOS opens it at once. On Windows nobody has tried that yet.

**The app for macOS can only be built on a Mac.** After a release from Linux the hub goes on offering the last one that it has, and the Macs work with the new hub. A Mac adds a new one whenever it suits, from the same commit and with the same folder of keys:

```bash
pnpm release --only-macos --install
```

The hub does not stop for that. Without `ssh`, leave out `--install`, copy the file `tsynapse-macos-<version>.tar.gz` to the hub, unpack it there and run `hub.sh install` in it. A release that brings its own app for macOS takes its place again.

## 2. The hub

The hub runs on one Linux computer that is always on. It needs [Docker](https://docs.docker.com/engine/install/) 25 or newer with the compose plugin, and your user must be allowed to use Docker: run `sudo usermod -aG docker $USER` once and log in again. Whoever may use Docker can do everything on that computer. Docker on macOS and Windows does not work for this, because it hides from the hub which device calls.

Copy the file to that computer. There:

```bash
tar -xzf tsynapse-<version>.tar.gz
tsynapse-<version>/hub.sh install
```

The hub belongs to the login of that computer in Tailscale, and only this login may use it. A computer with a tag has no login, so name yours: `hub.sh install me@example.com`. The login is `TSYN_ALLOWED_LOGINS` in `~/tsynapse/hub.env`. [settings.md](settings.md) has everything else that can stand there. To let more people in, separate their logins with commas and run `~/tsynapse/hub.sh start`. Everybody in the list can run commands on your devices.

The script ends with the address of the hub. Open it in a browser on any of your devices. The unpacked folder can go now, the hub lives in `~/tsynapse`.

## 3. A computer

The hub prints one command for each system. They are also in the app, under **Settings > Computers > Add a computer**, and `~/tsynapse/hub.sh computer` prints them again. Run the command on the new computer as your own user, never with `sudo`.

| System | Good to know |
| --- | --- |
| Linux | The node starts with the computer. If the command asks for `sudo loginctl enable-linger`, it starts only after you log in until you do that |
| macOS 12 and newer | The node starts when you log in. The command also puts the app into **Applications** when the release has it, and `| sh -s -- --without-app` leaves it out. If `tailscale` is not found, run `alias tailscale=/Applications/Tailscale.app/Contents/MacOS/Tailscale` first |
| Windows 10 and newer | Open PowerShell with **Run as administrator**. The node itself runs without those rights. The command also installs the app when the release has it, and `--without-app` before the last brace leaves it out. Without the app, "tsynapse in Edge" in the Start menu opens the hub in a window of its own |

The command ends with `linked to http://…`, or says what is wrong. Run it again at any time: it updates `tsyn` and keeps your settings.

**Choose what the hub may do there.** Without a choice it is `battery,wake,adb,power` on a new computer. `terminal`, `agent`, `notifications`, `files` and `folders` are off until you name them. `folders` [syncs folders](architecture/folders.md) between your computers. `agent` needs the folders where agents may work, and `files` needs the folder for what you send to this computer:

```bash
… | sh -s -- --capabilities battery,wake,terminal,agent,files --agent-roots ~/code --receive-dir ~/Downloads
```

In PowerShell, the options go before the last `}`:

```powershell
… 'http://…/api/v1/install.ps1'))) --capabilities battery,wake,terminal }
```

**Allow it on the hub too.** The hub uses `adb`, `terminal` and `agent` only on computers that you trust with them. In the app on your phone, open **Settings > Computers** and press **Allow**. It works at once.

You can also do it on the computer of the hub. This always counts, and the app cannot change it. The command above prints the line, with the id of the computer:

```bash
~/tsynapse/hub.sh trust terminal:nEXAMPLE1CNTRL
```

It adds to `TSYN_TRUSTED_NODES` in `~/tsynapse/hub.env`. To take trust away, edit that file and run `~/tsynapse/hub.sh start`. `TSYN_TRUST_FROM` in the same file says who may allow something in the app: `phones`, `any`, `none` or a list of device ids. See [security.md](security.md#trust-from-the-app).

**Turn a computer off from the app.** `power` lets your devices put it to sleep, shut it down, restart it or lock it. A computer that was installed before this existed does not have it. Name it once together with what the computer already has. The app shows the whole command on the page of the computer:

```bash
~/.local/bin/tsyn install --capabilities battery,wake,adb,terminal,power
```

macOS only offers sleep and lock. Linux lets the user at the screen do all of it. For a server where nobody sits, allow it in `/etc/polkit-1/rules.d/50-tsynapse.rules`, with your own user name:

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
| `--when-busy wait` | installs as soon as nothing would end any more. It waits as long as that takes, so give it a limit of your own, such as `timeout 2h` |
| `--when-busy end` | ends the work and installs now |
| `--when-busy stop` | changes nothing when something would end, also when somebody could be asked |

An agent that only rests is not counted, because the next message starts it again. Terminals in [tmux](architecture/terminals.md#a-shell-that-outlives-its-node) go on and are not counted either.

**A computer stays awake** while an agent works, a terminal is in use or a file arrives, on battery only above 20 percent. To let it sleep anyway, add `--stay-awake false`.

**The desktop app** brings a node of its own. When both are on one computer, the one from this command works and the app says so. The app takes over when you remove it with `tsyn uninstall`.

**To remove everything again,** run `~/.local/bin/tsyn uninstall`. On Windows, as administrator: `& "$env:LOCALAPPDATA\Programs\tsynapse\tsyn.exe" uninstall`.

## 4. The phone

**Android.** Turn on Tailscale on the phone, open the address of the hub in its browser and go to **Settings > Get the Android app**. Install the file that arrives. Android asks once whether the browser may install apps. The entry is there when the hub has a release with the Android app, see step 1.

To try a change from this repository, connect the phone with USB debugging instead. Such a test build is signed with a key that everybody knows, so it never takes an update from the hub:

```bash
cd apps/mobile
npx expo run:android --variant release --device
```

**Connect it.** On a device that is already connected, open **Settings > Connect Another Device**, scan the code with the camera of the phone and press **Open in the app**, then **Connect**. Typing the address of the hub works too. The app then leads once through the three permissions it needs. They stay under **Settings > Background Services**.

For push messages the app and the hub need a Firebase project, see [the app](../apps/mobile/README.md#push-messages). Put its key file in `~/tsynapse/credentials/` and run `~/tsynapse/hub.sh stop` and then `~/tsynapse/hub.sh start`. The hub finds the key by itself. With several keys in that folder it uses none and names them in its log, until `~/tsynapse/hub.env` says which one: `TSYN_FCM_CREDENTIALS_FILE=/etc/tsynapse/credentials/<name of the file>`.

An iPhone gets push messages through [Bark](https://github.com/Finb/Bark), a free app. The hub needs no setting for it:

1. Install Bark from the App Store, open it and allow its notifications.
2. Open the hub in Safari on that iPhone, and there **Settings > Push Messages**.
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

**From the Explorer of Windows:** select files or folders, then **Send to > tsynapse** in their menu. On Windows 11 it is under **Show more options**. A window lists your devices, with the one from the last time as the answer to Enter. It closes by itself when everything arrived, and stays open when something went wrong. The install command makes this entry, so run it once more on a computer that was set up before. `tsyn send --ask` asks the same in any terminal.

## Hear when a command has ended

```bash
tsyn tell pnpm build
tsyn tell --quiet ./sync-photos.sh
```

The command runs as usual, and one message then says whether it went well, how long it took and what its last line was. `--quiet` leaves that line out. Phones stay silent while you work at a computer that shows the message, too. The exit code is the one of the command, so it also fits into a script. After Ctrl+C nothing is sent.

## Update

On the computer with this repository:

```bash
pnpm release --install --host <hub>
```

`<hub>` is the computer of the hub as `ssh` knows it, for example `me@server` or a name in `~/.ssh/config`. It is remembered next to the key, so the next time `pnpm release --install` is enough. `TSYN_RELEASE_HOST` names another one for a single run. The command asks first whether that computer answers, builds, copies the release there and installs it.

Without `ssh`, build a release, copy it to the hub and run `hub.sh install` in it, without a login.

Both ways stop the hub for some seconds and save the data first. If the new version does not fit the data, or you press Ctrl+C, the old one goes on. Only after a power cut in the middle you have to run `~/tsynapse/hub.sh start` yourself. If the connection breaks off, `~/tsynapse/hub.sh status` says which version runs.

**The computers follow by themselves.** Each one gets the new `tsyn` when no terminal, no agent and no file transfer runs there. An agent that waits for your answer counts as running. The new program first has to stay linked for a minute, or the old one goes on. **Settings > Computers** shows who waits, who updates and what failed, with a switch for each computer. To forbid it on the computer itself, install the node with `--update false`.

**Run the command from step 3 once more on a computer**

- that has a `tsyn` from before it could update itself,
- when you lost the key, had no spare one, and `pnpm release` made a new one, or
- when the app says that it does not update by itself. The reason is next to it.

It keeps the settings of the computer. The node of the desktop app changes only with the app.

After an update, macOS may ask again whether `tsyn` may open a folder such as Downloads or find devices on the local network, because it knows a program by its content.

An open page of the web app loads itself again. With typed text, an upload or an open terminal it only offers to.

**The Android app follows by itself** when it came from the hub. It looks every hour and after it reaches a hub with another version, downloads over Wi-Fi, and installs when it was off the screen for 10 minutes and has nothing to do. Then notifications, transfers and the connection go on without the app being opened. **Settings > Version** shows both versions, what it waits for, a switch and **Install now**, which also uses mobile data.

- Press **Allow this app to install its updates** there once. Without it, and on Android 11 and older, each update needs one press on a notification.
- **An app that was installed with a cable has another key**, and Android does not let one key replace the other. Move once: uninstall the app, then install it as in step 4. The app forgets its settings, and what waited to be sent is lost, so look at **Files** and **Notes** first.

**The desktop app follows by itself on a Mac** when `pnpm release` built it with `--desktop` or `--only-macos`. It downloads in the background and installs while its window is closed and no terminal, agent or transfer runs on that computer. **Settings > Desktop app** shows what it waits for. The version before stays until the new one has reached the hub, and comes back when the new one does not start. On Linux it takes one press there, because it could not go back by itself. On a Mac, the command that adds a computer installs the app the first time.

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

## Coming from tsync

`~/tsynapse/hub.sh import-tsync` copies settings, jobs, files and recent notifications, and only reads from tsync. See [Import from tsync](import-tsync.md).

## Backups

**The hub saves its data every night by itself,** at 04:00 UTC until you choose another hour in the app under **Settings > Backup choices**. There you also choose how many backups stay, turn them off, or make one now. The app shows when the last good one was made. If there was none for 36 hours, you get a message with the reason.

Each backup is checked after it was written, and one a week is restored into a database of its own to see that it works. It lies beside the files of the hub and only adds what changed: a compressed copy of the database, and nothing for files that were saved before. When the disk gets full, the oldest ones go first. The last two good ones always stay.

```bash
~/tsynapse/hub.sh backups
~/tsynapse/hub.sh restore <name>
```

The first command lists the backups, the second one puts one back. It checks everything before it changes anything, and saves what the hub holds now. If that cannot be saved, it stops. Add `--without-backup` to go on and lose it. If the content of a file is damaged or gone, it names the file and stops. Add `--without-missing` to bring back everything else.

**These backups are on the same disk as the hub,** so they are lost when that disk breaks. Let one of your computers keep copies:

1. The app on your phone asks once, under **Settings**, when a computer with `tsyn` is connected. Later you find the same choice under **Settings > Backup choices**.
2. From then on that computer fetches each new backup by itself, only what it does not have yet, and keeps the last 14. A connection that breaks costs nothing, it goes on where it stopped.
3. The app shows when the last copy was made. After 7 days without one you get a message.

The computer needs room for all files of the hub, and it leaves a part of its disk free. `tsyn copies` shows the copies there and their folder. `tsyn uninstall` leaves them, so delete the folder yourself when you do not need them. To take a computer out of the choice for good, install its node with `--keep-backups false`.

For one complete file that you can carry to another place yourself:

```bash
~/tsynapse/hub.sh backup
```

This writes it to `~/tsynapse/backups`, while the hub runs, and keeps the last 7. To keep another number of these files, run `~/tsynapse/hub.sh keep 30` once. `hub.sh restore <file>` puts it back, also on a [new server](#a-new-server).

**A backup is private and not encrypted.** It contains your notes and files, the notifications of your phones, what you asked coding agents and what they answered, and the tokens for push messages. So does a copy on another computer: only your account there can read it, and an encrypted disk protects it when the computer is stolen.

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

If a computer writes `another computer answers at the address of the hub` instead, it never got the key, because the backup or its `tsyn` is from an older version. Run the command from [step 3](#3-a-computer) there again, with the same `--capabilities` as before. In the desktop app, turn off what the hub may do there and turn it on again.

**An app for macOS that was added later** is not in a backup. Copy the folder `~/tsynapse/macos` as well, or add the app once more from a Mac.

**Check it** in the app: **Settings > Computers** shows every computer as connected, and **Settings** shows a new backup after some minutes and a new copy after that.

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
| Something is slow, silent or full | **Settings > Needs attention** and **Settings > Hub** in the app, or `~/tsynapse/hub.sh status`, which also says how much room Docker takes for the hub |
| The hub does not start | `~/tsynapse/hub.sh logs` |
| `Update failed` at a computer | It goes on with the old version and tries again after an hour, three times at most. After that, turn **Update by itself** off and on for another try. `node.log` there has the whole story |
| The app on the phone does not update | **Settings > Version** says why. `INSTALL_FAILED_…` is the word of Android. After a refusal the app tries again within a day, and at once with **Install now** |
| The desktop app came back in the old version | **Settings > Desktop app** says why. It tries that version again only when you press **Install and start again** |
| A node does not link | Read its log: `node.log` in `~/.config/tsynapse`, in `~/Library/Application Support/tsynapse` or in `%APPDATA%\tsynapse` |

## Remove everything

1. **On each computer,** run `~/.local/bin/tsyn uninstall`, as in [step 3](#3-a-computer). It keeps the copies of the backups when the computer has some, and says where they are. The desktop app and the phone app go like any other app.
2. **On the computer of the hub,** run `~/tsynapse/hub.sh remove`. The hub is gone then, and its data stays: `~/tsynapse/hub.sh start` brings everything back.
3. **To delete the data too,** run `~/tsynapse/hub.sh remove --with-data`. This also deletes the backups on that computer, and nothing brings them back.

If you have a line with `hub.sh backup` in `crontab -e`, take it out too.
