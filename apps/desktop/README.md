# Desktop app

A Tauri window around the web export of `apps/mobile`, for macOS, Windows and Linux. It adds what a browser cannot do and runs `tsyn node`, `tsyn news` and `tsyn deliver` beside it. The screens themselves live in `apps/mobile`. What the app must never do is in [security.md](../../docs/security.md#the-desktop-app), and why it is built like this in [desktop.md](../../docs/decisions/desktop.md) of the decisions.

```bash
pnpm --filter @tsynapse/desktop dev          # the app on Metro, with reload
pnpm --filter @tsynapse/desktop app          # the installer in src-tauri/target/release/bundle
pnpm --filter @tsynapse/desktop app:debug    # the same without optimising, with the web inspector
pnpm --filter @tsynapse/desktop test
pnpm --filter @tsynapse/desktop rust:check   # fmt, clippy and cargo test
```

`dev` needs a hub that accepts `http://localhost:8081`, which the development hub does (`pnpm server:hub`).

To build it you need Go, Rust 1.94 or newer and the [system packages of Tauri](https://v2.tauri.app/start/prerequisites/). `cargo` alone needs two things that the commands above make first: the node binary (`pnpm --filter @tsynapse/desktop node:build`) and the web export (`pnpm --filter @tsynapse/mobile build`).

The app runs on macOS 12 and newer. A build for a Mac fails when the app or `tsyn` would need a newer system, see [macos-12.md](../../docs/macos-12.md).

## Where things are

| Path | What |
|---|---|
| `scripts/` | builds `tsyn` for the target of the app, adds the licenses, checks the oldest macOS |
| `src-tauri/src/node/` | starts, watches and ends `tsyn node`, `tsyn news` and `tsyn deliver` |
| `src-tauri/src/commands.rs`, `commands/files.rs` | everything that the page may ask for |
| `src-tauri/src/permission.rs` | the questions before a shell, agents or notifications are allowed |
| `src-tauri/src/notify.rs`, `click.rs`, `shown.rs`, `closing.rs`, `center.rs`, `toast.rs` | messages: showing them, taking them away, and hearing a click or a close |
| `src-tauri/src/page.rs`, `stage.rs`, `dead_page.rs` | when a hidden page is closed, and what happens when its process dies |
| `src-tauri/src/to_send.rs`, `finder.rs`, `src-tauri/send-to.nsh` | files that come from the Finder or the Explorer: read for the page, and the entry in both menus |
| `src-tauri/src/to_send/copies.rs` | copies of dropped and pasted files, so that they can go straight to a phone |
| `src-tauri/src/mirror/` | reads the notifications of Windows for the node |
| `src-tauri/src/update/`, `comeback.rs` | following the hub to a newer app, and the way back |
| `src-tauri/src/panel/` | the [panel](../../docs/architecture/panel.md) beside the icon |
| `src-tauri/capabilities/` | the commands that the page may call, and the fewer ones of the panel |
| `apps/mobile/src/desktop/` | the other side: the page's link to this app |

**A new command has five places:** `commands.rs` or a file in `commands/`, `lib.rs`, `build.rs`, `shell.web.ts`, and `main.json` or `panel.json` in `capabilities/`. `scripts/commands.test.mjs` fails when one is missing.

## What to know

- **Closing the window hides it.** After 10 minutes the page is closed too, because it takes most of the memory. Typed text and running transfers keep it open. Without a tray icon, closing quits on Windows and Linux.
- **The node gets its settings from the app** and nothing from the environment. It ends when its input closes, so also when the app is killed.
- **A node that the install command set up** works instead of the one of the app, and the app hides the switches that are set there.
- **What reaches further is off at first:** the shell, agents, received files and notifications. Another hub switches them off again.
- **A hub that moved** under the same address is refused while one of them is on: "another computer answers at the address of the hub". Switch them off, wait for the connection, and switch them on again.
- **The page on Linux** runs in a process of its own, which the app ends itself. WebKit would end a busy one as a crash and write all of its memory to the disk.
- **Settings** are in `settings.json` in the config folder of the app, `com.xicko.tsynapse.desktop`. Logs are in its log folder, at most 1 MB.

## Taking messages away

A message that was read, answered or deleted on another device leaves this computer. A click, or closing a message, takes it from the other devices. What the systems allow:

| System | Taking away | What counts as closed |
|---|---|---|
| macOS | found by its text, because the library passes no name on. One from before a restart of the app stays | gone from the notification center, and only after a message once stayed for 10 seconds. Otherwise the list may be switched off for the app, and every message would look closed |
| Windows | by a tag, also after a restart | the cross, while the message is on the screen |
| Linux | by its number. One from before a restart stays, and some desktops keep a list of their own | only a click |

## Notifications on Windows

`UserNotificationListener` is documented for apps with a package, and the installer of this app makes none. On Windows 10 (build 19045) it works without one. On some computers Windows says yes and shows an empty list. The app finds that out when the switch is turned on, and the switch then stays off. For those computers this is missing:

1. A certificate that those computers trust.
2. A [package with an external location](https://learn.microsoft.com/windows/apps/desktop/modernize/grant-identity-to-nonpackaged-apps) signed with it, whose manifest names `tsynapse.exe` and `uap3:Capability Name="userNotificationListener"`.
3. An installer that registers this package, and the matching `msix` element in the manifest of `tsynapse.exe`.

macOS lets no app read the notifications of others. Linux does over D-Bus, but not from inside of Flatpak.

## Updates

The app follows its hub when it was built with `pnpm release --desktop`, or with `--only-macos` on a Mac, see [setup.md](../../docs/setup.md#1-build-a-release). An app from `pnpm --filter @tsynapse/desktop app` has no key and offers no update.

- **On macOS it installs by itself** while nothing is unfinished, if it can replace itself without a password. **On Linux and Windows it only offers the press,** because a new version that does not start could not be taken back there.
- **The way back on macOS:** the old app stays in `update/previous` in the config folder until the new one has reached the hub. When the new one does not start within 90 seconds, it is ended, and the old one is put back and says so. When that is not possible, the old one opens where it is kept.
- **The app has no certificate, for macOS or for Windows.** macOS refuses a copy from another computer until you allow it under Privacy & Security, or until the app is [signed and notarised](https://v2.tauri.app/distribute/sign/macos/). Notarising needs the hardened runtime, so take `hardenedRuntime` out of `src-tauri/tauri.conf.json` then.

## Memory

With a page the app takes about as much memory as an Electron app. Without one, the app, `tsyn news` and `tsyn node` take about 28 MB together. To measure it on a Mac, close Safari and other apps that use WebKit, and run this. `footprint` would ask for a password:

```bash
top -l 1 -stats mem,command | grep -E 'tsyn|com.apple.WebKit'
```
