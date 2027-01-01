# Updates

How a new version gets to the hub and to every device, how to go back, and the keys that sign it.

## Update

On the computer with this repository:

```bash
pnpm release --install --host me@hub
```

`me@hub` is an SSH destination: a user and the computer of the hub, or a host in `~/.ssh/config`. It is stored next to the key, so the next time `pnpm release --install` is enough. `TSYN_RELEASE_HOST` overrides it for a single run. The command checks the SSH connection, builds, copies the release and installs it.

Without SSH, build a release, copy it to the hub and run `hub.sh install` in it, without a login.

Both ways create a backup first and stop the hub for some seconds. If the new version cannot use the existing data, or you press Ctrl+C, the old version keeps running. Only after a power failure during the update you have to run `~/tsynapse/hub.sh start` yourself. If the SSH connection is lost, `~/tsynapse/hub.sh status` shows which version runs.

**Nodes update automatically.** Each node installs the new `tsyn` when no terminal, agent or file transfer is active. An agent that waits for your answer counts as active. If the new version does not stay connected for a minute, the node rolls back to the old one. The page of each computer under **Devices** shows the state of the update and has a switch for it. To disable updates on the computer itself, install the node with `--update false`.

**Run the command from [step 3](setup.md#3-a-computer) again on a computer**

- when you lost the signing key without a spare one, and `pnpm release` created a new key, or
- when the app says that it does not update automatically. The reason is next to it.

It keeps the settings of the computer. The node of the desktop app changes only with the app.

After an update, macOS may ask again whether `tsyn` may open a folder such as Downloads or find devices on the local network, because it identifies a program by its hash.

An open page of the web app reloads automatically. With unsaved text, an upload or an open terminal it asks first. The first time you open the web app after an update, it starts with the old version and changes to the new one when its files are there.

**The Android app updates automatically** when it was installed from the hub. It checks every hour, when you open it and when the hub has another version, downloads over Wi-Fi, or over mobile data if you allowed that for large files, and installs when it has been in the background for 10 minutes without active work. Before that, a notification asks, and without an answer it is installed. With more than one phone, the update is staged: one phone installs the new version first. The others follow after it has run there for 5 minutes on the screen or for 12 hours. After the update, notifications, transfers and the connection resume without opening the app. **Settings > About** shows both versions, the state of the update, a switch and **Install now**, which also uses mobile data.

- Press **Allow to install updates** there once. Without it, and on Android 11 and older, you have to confirm each update in a notification.
- **An app that was installed over USB has a different signing key**, and Android does not accept an update with another key. Uninstall the app once, then install it as in [step 4](setup.md#4-the-phone). This deletes its settings and unsent data, so check **Files** and **Chat** first.

**The open app asks with the sheet New update,** on Android and in the desktop app, as soon as you can install a version. It also asks while another phone tries the version first, and over mobile data. It does not ask about a version that failed on the other phone. It waits while you type, use a terminal, have a dialog open or are in a call on the phone. **Update now** installs at once. **Later** closes the sheet, and it comes back when you open the app again after an hour or more. An update that is ready is then not installed automatically for a day. One that still waits for Wi-Fi or for the other phone is installed automatically as before. After **Update now** the app opens on the page where you were. Without root, Android does not let an app open itself, so press the notification.

**The desktop app updates automatically on a Mac** when `pnpm release` built it with `--desktop` or `--only-macos`. It installs a new version while its window is closed and no terminal, agent or transfer is active on that computer. **Settings > About** shows the state of the update. The app keeps the previous version until the new one has connected to the hub, and rolls back when the new one does not start. On Linux and Windows you have to confirm the update there, because the app cannot roll back automatically. While its window is closed, a notification asks once a day. On a Mac and on Windows, the command that adds a computer installs the app the first time.

## Roll back

```bash
~/tsynapse/hub.sh back
```

This starts the previous version and keeps the data. The nodes roll back too, to the previous binary that each of them kept. Most updates only add to the database schema, and the older version works with that. If an update is not backward compatible, the script says so and changes nothing. Then you can roll back together with the data from before the update:

```bash
~/tsynapse/hub.sh back --restore
```

**The hub loses all data since the update**, but the script saves it in a separate backup first.

## The keys

They are in `~/.tsynapse-release` on the computer where you build. To build on another computer, copy the folder there. `TSYN_RELEASE_DIR` sets another location outside of the repository. Nothing else needs these keys, not even the hub.

| File | What it signs |
| --- | --- |
| `signing-key.pem` | the release: the list of all binaries and apps with their checksums |
| `release-keys.json` | nothing. It lists the keys that your nodes accept, once there is a spare one |
| `android.keystore`, `android-password` | the Android app |
| `desktop.key`, `desktop.key.pub` | the desktop app |
| `mac-certificate.pem` | the desktop app for macOS, so that macOS knows each update as the same app and keeps its permissions. Apple does not know this certificate. Without it, a release gets a new one, and macOS asks for the permissions once more |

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

**The desktop app is not code-signed** by Apple or Microsoft, because you build it yourself. macOS refuses a copy that came through a browser until you allow it under **System Settings > Privacy & Security**, and Windows warns about one until you choose **More info > Run anyway**. The command of [step 3](setup.md#3-a-computer) downloads the app without a browser, so it does not get the mark that causes these warnings.

**The macOS app can only be built on a Mac.** After a release from Linux, the hub keeps offering its last macOS app, which works with the new hub. You can add a new one from a Mac at any time, from the same commit and with the same signing keys:

```bash
pnpm release --only-macos --install
```

This does not restart the hub. Without SSH, omit `--install`, copy `tsynapse-macos-<version>.tar.gz` to the hub, unpack it there and run `hub.sh install` in it. A later release with its own macOS app replaces it.
