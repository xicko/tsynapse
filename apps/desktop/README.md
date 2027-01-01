# Desktop app

A Tauri window around the web export of `apps/mobile`, for macOS, Windows and Linux. It adds what a browser cannot do and runs `tsyn node`, `tsyn news` and `tsyn deliver` beside it. The screens themselves are in `apps/mobile`. What the app must never do is in [security.md](../../docs/security.md#the-desktop-app), and the reasons for its design are in [decisions/desktop.md](../../docs/decisions/desktop.md).

```bash
pnpm --filter @tsynapse/desktop dev          # the app on Metro, with reload
pnpm --filter @tsynapse/desktop app          # the installer in src-tauri/target/release/bundle
pnpm --filter @tsynapse/desktop app:debug    # the same without optimizations, with the web inspector
pnpm --filter @tsynapse/desktop test
pnpm --filter @tsynapse/desktop rust:check   # tsyn, fmt, clippy and cargo test
```

`dev` needs a hub that accepts `http://localhost:8081`, which the development hub does (`pnpm server:hub`).

To build it you need Go, Rust 1.94 or newer and the [system packages of Tauri](https://v2.tauri.app/start/prerequisites/). `cargo` alone needs two things that the commands above build first: the node binary (`pnpm --filter @tsynapse/desktop node:build`) and the web export (`pnpm --filter @tsynapse/mobile build`).

The app runs on macOS 12 and newer. A build for a Mac fails when the app or `tsyn` would need a newer system, see [macos-12.md](../../docs/macos-12.md).

## Where things are

| Path | What |
|---|---|
| `scripts/` | builds `tsyn` without the hub for the target of the app, adds the licenses, checks the oldest macOS |
| `src-tauri/src/node/` | starts, monitors and stops `tsyn node`, `tsyn news` and `tsyn deliver` |
| `src-tauri/src/commands.rs`, `commands/files.rs` | every command that the page may call |
| `src-tauri/src/permission.rs` | the questions before a shell, agents or notifications are allowed |
| `src-tauri/src/notify.rs`, `click.rs`, `shown.rs`, `closing.rs`, `center.rs`, `toast.rs` | messages: showing and removing them, and reacting when one is clicked or closed |
| `src-tauri/src/page.rs`, `stage.rs`, `dead_page.rs` | when a hidden page is closed, and what happens when its process dies |
| `src-tauri/src/to_send.rs`, `finder.rs`, `src-tauri/send-to.nsh` | files that come from the Finder or the Explorer: read for the page, and the entry in both menus |
| `src-tauri/src/to_send/copies.rs` | copies of dropped and pasted files, so that they can be sent directly to a phone |
| `src-tauri/src/mirror/` | reads the notifications of Windows for the node |
| `src-tauri/src/camera/` | gives the cameras of macOS and Windows to the node, as in [cameras.md](../../docs/architecture/cameras.md#between-the-desktop-app-and-the-node), and shows who looks |
| `src-tauri/src/update/`, `comeback.rs` | updates from the hub, and the rollback |
| `src-tauri/src/panel/` | the [panel](../../docs/architecture/panel.md) beside the icon |
| `src-tauri/capabilities/` | the commands that the page may call, and the smaller set of the panel |
| `apps/mobile/src/desktop/` | the other side: the page's link to this app |

**A new command needs changes in five places:** `commands.rs` or a file in `commands/`, `lib.rs`, `build.rs`, `shell.web.ts`, and `main.json` or `panel.json` in `capabilities/`. `scripts/commands.test.mjs` fails when one is missing.

## What to know

- **Closing the window hides it.** After 10 minutes the page is closed too, because it uses most of the memory. Unsent text and running transfers keep it open. Without a tray icon, closing quits on Windows and Linux.
- **On a Mac the page of a window that nobody saw for an hour is closed too,** when other windows cover it, when it is minimized or when the screen is off. The window stays where it is, and the page loads again as soon as a part of it is seen, at the same address and the same scroll position. Typed text, an open sheet, a terminal, output in the Shell tab, a transfer, a recording and an agent that writes in the shown session keep it open. The app then looks again every minute.
- **The node gets its settings from the app** and nothing from the environment. It exits when its standard input closes, so also when the app is killed.
- **A node that was installed with the install command** is used instead of the one of the app, and the app hides the switches that are set there.
- **Powerful features are off by default:** the shell, agents, received files, notifications and the camera. They are turned off again when the hub changes.
- **A hub that moved** to another computer under the same address is refused while one of them is on: "another computer answers at the address of the hub". Turn them off, wait for the connection, and turn them on again.
- **The page on Linux** runs in a separate process, which the app stops itself. WebKit would crash a busy one on purpose and write a core dump of its whole memory to the disk.
- **Settings** are in `settings.json` in the config folder of the app, `com.xicko.tsynapse.desktop`. Logs are in its log folder, at most 1 MB.

## The camera

On macOS and Windows the app reads the camera, also beside a node that was installed with the install command. That node offers the capability `camera` as long as the switch is on, without a change of its settings. On Linux the node reads it, and the app only passes the switch on.

- **The app connects to the node only while the switch is on,** and again every 5 seconds when the connection ended.
- **A camera is read by a child, `tsynapse read-camera`,** so that a crash in a driver does not end the app. It ends with its input.
- **The message is a small window of its own,** always on top, without the page of the app and without scripts. Closing it does the same as its button.
- **The camera is off as soon as nobody would see the message.** On Windows it stays on the virtual desktop where it came up, so a change of the desktop ends the views, and so does dragging it off the screen. The next look brings it up in front again.
- **macOS asks for the camera** when the switch is turned on, or when the window comes to the front and nobody has answered yet. Windows asks nothing. Its privacy settings can refuse the camera to all desktop apps.
- **With the hardened runtime, which is off,** the app would also need the entitlement `com.apple.security.device.camera`.
- **To try it without a camera,** build with `--features made-up-camera`. The app then offers a moving picture and two cameras that are in use, one from the start and one only at the first picture, and never touches a real one.

## Removing messages

A message that was read, answered or deleted on another device is removed from this computer. Clicking or closing a message removes it from the other devices. What the systems allow:

| System | Removing | What counts as closed |
|---|---|---|
| macOS | by its ID. One from before a restart of the app stays | no longer in the notification center, and only after a message once stayed there for 10 seconds. Otherwise the notification center may be turned off for the app, and every message would look closed |
| Windows | by a tag, also after a restart | the cross, while the message is on the screen |
| Linux | by its ID. One from before a restart stays, and some desktops keep a separate list | only a click |

A message with a one-time code has a Copy button. On a Mac it appears under the pointer, and only while fewer than 20 messages wait for a click. On Linux the desktop has to support buttons.

## Notifications on Windows

`UserNotificationListener` is documented for apps with a package, and the installer of this app creates none. It often works without one, but some installations of Windows grant the access and return an empty list. The app detects that when the switch is turned on, and the switch then stays off. These computers would need:

1. A certificate that those computers trust.
2. A [package with an external location](https://learn.microsoft.com/windows/apps/desktop/modernize/grant-identity-to-nonpackaged-apps) signed with it, whose manifest names `tsynapse.exe` and `uap3:Capability Name="userNotificationListener"`.
3. An installer that registers this package, and the matching `msix` element in the manifest of `tsynapse.exe`.

macOS does not let an app read the notifications of other apps. Linux does over D-Bus, but not inside of Flatpak.

## Updates

The app gets its updates from the hub when it was built with `pnpm release --desktop`, or with `--only-macos` on a Mac, see [setup.md](../../docs/setup.md#1-build-a-release). An app from `pnpm --filter @tsynapse/desktop app` has no key and offers no update.

- **On macOS it installs updates automatically** when no window is open and no work is in progress, if it can replace itself without a password. A minimized window counts as open, and so does the window of a hidden app. **On Linux and Windows it only asks,** once a day, because there is no rollback for a new version that does not start.
- **The rollback on macOS:** the old app stays in `update/previous` in the config folder until the new one has reached the hub. When the new one does not start within 90 seconds, it is stopped, and the old one is restored and says so. When that is not possible, the old one is started from that folder.
- **The app has no certificate, for macOS or for Windows.** macOS refuses a copy from another computer until you allow it under Privacy & Security, or until the app is [signed and notarized](https://v2.tauri.app/distribute/sign/macos/). Notarization needs the hardened runtime, so remove `hardenedRuntime` from `src-tauri/tauri.conf.json` then.

## Memory

With an open page the app uses about as much memory as an Electron app. Without one, only the app, `tsyn news` and `tsyn node` run. To measure it on a Mac, close Safari and other apps that use WebKit, and run this command. It needs no password, unlike `footprint`:

```bash
top -l 1 -stats mem,command | grep -E 'tsyn|com.apple.WebKit'
```
