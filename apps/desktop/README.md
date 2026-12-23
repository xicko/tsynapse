# Desktop app

A Tauri window around the web export of `apps/mobile`, for macOS, Windows and Linux. It adds what a browser cannot do and runs `tsyn node` and `tsyn news` beside it. The screens themselves live in `apps/mobile`.

```bash
pnpm --filter @tsynapse/desktop dev          # the app on Metro, with reload
pnpm --filter @tsynapse/desktop app          # the installer in src-tauri/target/release/bundle
pnpm --filter @tsynapse/desktop app:debug    # the same without optimising, with the web inspector
pnpm --filter @tsynapse/desktop test
pnpm --filter @tsynapse/desktop rust:check   # fmt, clippy and cargo test
```

`dev` needs a hub that accepts `http://localhost:8081`, which the development hub does (`pnpm server:hub`).

The app runs on macOS 12 and newer. A build for a Mac fails when the app or `tsyn` would need a newer system. See [macos-12.md](../../docs/macos-12.md) for what that takes and for the build for an Intel Mac.

To build it you need Go, Rust 1.94 or newer and the [system packages of Tauri](https://v2.tauri.app/start/prerequisites/). `cargo` alone needs two things that the commands above make first: the node binary (`pnpm --filter @tsynapse/desktop node:build`) and the web export (`pnpm --filter @tsynapse/mobile build`).

## Where things are

| Path | What |
|---|---|
| `scripts/build-node.mjs` | builds `tsyn` for the target of the app |
| `scripts/check-minimum.mjs` | reads the oldest macOS out of the finished app and `tsyn` |
| `src-tauri/src/node/` | starts, watches and ends `tsyn node` and `tsyn news` |
| `src-tauri/src/notify.rs` | shows a message |
| `src-tauri/src/page.rs`, `stage.rs` | when a hidden page is closed, and how |
| `src-tauri/src/desktop.rs` | the settings and the state that the page shows |
| `src-tauri/src/commands.rs` | everything that the page may ask for |
| `src-tauri/src/permission.rs` | the questions before a shell, agents or mirroring are allowed |
| `src-tauri/src/mirror/` | reads the notifications of Windows for the node |
| `src-tauri/src/update.rs`, `comeback.rs` | the updater, and showing the window again after it |
| `src-tauri/src/window.rs`, `tray.rs` | the window, its links and the tray icon |
| `src-tauri/capabilities/main.json` | the commands that the page may call |
| `apps/mobile/src/desktop/` | the other side: the page's link to this app |

A command has five places: `commands.rs`, `lib.rs`, `build.rs`, `capabilities/main.json` and `shell.web.ts`. `scripts/commands.test.mjs` fails when one of them is missing.

## How it behaves

- **Window.** Closing it hides it, and the app stays in the tray. After 10 minutes the page is closed as well to free its memory, and the next click opens it where it was. Typed text, a running download and an upload that is not finished keep it open. The output in the Shell tab, filters and the scroll position do not. When the tray icon is hidden, closing quits on Windows and Linux, because nothing would bring the window back. macOS has the Dock. In full screen on a Mac the first close only leaves full screen. Size and position are kept.
- **One instance.** Starting the app again shows the window that is there.
- **Start at login** switches itself on after the first connection to a hub, and one message says so. Somebody who used the switch before that, or uses it later, has decided for good. A copy that runs from a disk image leaves it alone until it is installed. The app then starts without a window and without a page.
- **Links** to other addresses open in the browser. The window only ever shows the app.
- **Notifications** come from `tsyn news`, also when the page is closed and when the node is off. What the window in front shows already is left out: a note on the page of notes, and a request of an agent anywhere, because it has a line on every page. They are about mirrored notifications, notes, files, reminders, health changes, agent approvals and the end of an agent session. When the program cannot reach the hub, the settings screen says so under the switch. Approvals come first and always by themselves. More than three mirrored notifications and files at once are joined by where they come from, such as "Pixel: WhatsApp, 6 new messages". What came while the hub was out of reach or the computer was off shows when it is back: up to 7 days old, reminders up to 12 hours, and every approval that still waits. The very first start shows nothing. Device alerts and broadcasts only travel by push, so they do not show here yet.
- **The node** gets the hub of the app and nothing from the environment. It links only through Tailscale, or to a hub on the same computer. It starts again after 1 second, then after 2, 4 and up to 60. It ends when its input closes, so it also ends when the app is killed. It gets 20 seconds for that, because it stops running agents first. A changed switch or folder reaches it while it runs, so other terminals and agents go on. Only another hub starts it again. The settings screen shows its state, why a capability is missing and what the hub does not use it for.
- **A node that the install command set up** works instead of the one of the app. The settings screen says so and hides the switches for files, the shell, agents and notifications, because they are set there. The app takes over about 10 seconds after the other one stopped.
- **Shell and agents** are off. Switching one on needs a connection to the hub and asks in a window of the system. Changing the hub switches both off. The hub uses them only when it [trusts this computer](../../docs/security.md#nodes) with them.
- **Stay awake while working** is on. While an agent works, a terminal is in use or a file arrives, the system does not go to sleep by itself. The rules are in [architecture.md](../../docs/architecture.md#the-node-link).
- **Receiving files** is off. Switching it on needs a connection to the hub and opens the folder picker of the system, and the chosen folder is the one that other devices send files to. The settings screen shows it. Changing the hub switches it off.
- **Sending this computer's notifications** is off. Switching it on needs a connection to the hub and asks in a window of the system. Changing the hub switches it off. The rules are in [architecture.md](../../docs/architecture.md#notifications-of-a-computer).
  - **Linux** works with every desktop that shows notifications over D-Bus, on X11 and on Wayland. It does not work from inside Flatpak, whose bus proxy hides other apps.
  - **Windows** asks for its own consent and then the app checks that it can read a notification, if need be one that it shows itself. If it sees none, the switch stays off and the app says why. See [below](#notifications-on-windows).
  - **macOS** does not let any app read the notifications of other apps. The app says so and shows no switch.
- **A hub that moves to another computer** under the same address is refused while the shell, agents, receiving files or mirroring are on, by the node and for messages: "another computer answers at the address of the hub". Switch them off, which needs the switch of the node to be on, wait for the connection, and switch them on again.
- **Files.** Settings are in `settings.json` in the config folder of the app, `com.xicko.tsynapse.desktop`. Logs are in its log folder, at most 1 MB.

## Notifications on Windows

`UserNotificationListener` is documented for apps with a package and the capability `userNotificationListener` in its manifest. The installer of this app makes no package. Reports differ on what happens then: on some computers the listener works, on others Windows says yes and shows an empty list. The app finds out when the switch is turned on. None of this has run on a real Windows computer yet.

For the computers where it stays empty, this is missing:

1. A certificate that those computers trust.
2. A [package with an external location](https://learn.microsoft.com/windows/apps/desktop/modernize/grant-identity-to-nonpackaged-apps) signed with it, whose manifest names `tsynapse.exe` and `uap3:Capability Name="userNotificationListener"`.
3. An installer that registers this package, and the matching `msix` element in the manifest of `tsynapse.exe`.

The code should not need a change for that.

## Turning the updater on

The updater is built in and off, because it needs a signing key that only the owner may have. Without it the settings screen shows the version and no update button.

1. Make the key once, on your own computer: `pnpm --filter @tsynapse/desktop tauri signer generate -w ~/.tauri/tsynapse.key`. Keep the private key and its password in a password manager. Whoever has them can put code on every desktop, and without them no installed app can be updated. Never commit them.
2. Create `src-tauri/tauri.updater.json` with the public key and an https address that every computer can read without a login. The release files of a private repository cannot be read without a token, so use a server of your own, for example one on the tailnet with a certificate from `tailscale cert`.

   ```json
   {
     "bundle": { "createUpdaterArtifacts": true },
     "plugins": {
       "updater": {
         "pubkey": "the contents of tsynapse.key.pub",
         "endpoints": ["https://updates.example.com/latest.json"]
       }
     }
   }
   ```

3. Build with `TAURI_SIGNING_PRIVATE_KEY`, the path of the private key, and `TAURI_SIGNING_PRIVATE_KEY_PASSWORD` set: `pnpm --filter @tsynapse/desktop app --config src-tauri/tauri.updater.json`.
4. Put the archive and a [`latest.json`](https://v2.tauri.app/plugin/updater/#static-json-file) with its signature on that server. The app checks the signature before it installs anything.

**The app has no certificate, for macOS or for Windows.** On macOS it is signed ad hoc, which only shows that nobody changed it after the build. macOS refuses a copy that came from another computer until you allow it by hand under Privacy & Security, or until the app is [signed and notarised](https://v2.tauri.app/distribute/sign/macos/). Notarising needs the hardened runtime, so take `hardenedRuntime` out of `src-tauri/tauri.conf.json` then.

## Memory

**The app does not use less memory than Electron.** On macOS the same page took more memory in this app than in a plain Electron window. The clear gain is the size on disk: 23 MB against 300 MB.

| Physical footprint | tsynapse, release build | Plain Electron 43.2.0 |
|---|---|---|
| App | 25 MB | 34 MB |
| `tsyn node` | 8 MB | none |
| Page | 126 MB | 58 MB |
| Graphics | 20 MB | 44 MB |
| Network | 7 MB | 8 MB |
| Together after 90 seconds | 186 MB | 144 MB |
| Together after 20 seconds, two runs | 180 and 186 MB | 167 and 167 MB |

Measured on 2026-12-22 on a Mac with an Apple chip. Both showed the same web export in a window of 1100 by 760, connected to the same hub on this computer. The screen was locked and the computer had about 11 GB in swap. The page was the Devices tab while that was still an empty placeholder, so expect more once the screens are filled in. The physical footprint is what Activity Monitor shows. It includes compressed and swapped memory, which the resident size of `ps` leaves out.

**tsync's own Electron app is not in this table.** It ran without a window during the test, so it had no page to compare. Plain Electron 43.2.0 is the version it uses, without tsync's code. It shows what Electron costs, not what tsync costs.

### With the page closed

Measured on 2026-12-22 on the same computer with a release build, after messages had moved to `tsyn news`. The Devices tab showed eight invented devices, and nobody had used the window yet.

| Physical footprint | Window open | Started at login, no page |
|---|---|---|
| App | 27 MB | 13 MB |
| `tsyn news` | 8 MB | 8 MB |
| Page | 171 MB | none |
| Graphics | 21 MB | none |
| Network | 7 MB | none |
| Together | 234 MB | 21 MB |

`tsyn node` adds 8 MB to both when it is on. Hiding the window alone gives nothing back: three minutes later it was still 234 MB. After some minutes of use the page took between 310 and 440 MB while hidden.

What the app takes after the page was closed at the 10 minute mark is not measured yet. A small Tauri program with the same export showed what to expect: the page's process ended within a second, the graphics process within two minutes, and the network process stayed with 7 MB.

To compare with tsync itself, open the windows of both apps and close Safari and other apps that use WebKit. Then run:

```bash
footprint -p tsynapse -p tsyn -p com.apple.WebKit.WebContent -p com.apple.WebKit.GPU -p com.apple.WebKit.Networking
footprint -p tsync-electron -p "tsync-electron Helper" -p "tsync-electron Helper (Renderer)"
```
