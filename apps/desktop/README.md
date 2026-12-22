# Desktop app

A Tauri window around the web export of `apps/mobile`, for macOS, Windows and Linux. It adds what a browser cannot do and runs `tsyn node` beside it. The screens themselves live in `apps/mobile`.

```bash
pnpm --filter @tsynapse/desktop dev          # the app on Metro, with reload
pnpm --filter @tsynapse/desktop app          # the installer in src-tauri/target/release/bundle
pnpm --filter @tsynapse/desktop app:debug    # the same without optimising, with the web inspector
pnpm --filter @tsynapse/desktop test
pnpm --filter @tsynapse/desktop rust:check   # fmt, clippy and cargo test
```

`dev` needs a hub that accepts `http://localhost:8081`, which the development hub does (`pnpm server:hub`).

You need Go, Rust 1.94 or newer and the [system packages of Tauri](https://v2.tauri.app/start/prerequisites/). `cargo` alone needs two things that the commands above make first: the node binary (`pnpm --filter @tsynapse/desktop node:build`) and the web export (`pnpm --filter @tsynapse/mobile build`).

## Where things are

| Path | What |
|---|---|
| `scripts/build-node.mjs` | builds `tsyn` for the target of the app |
| `src-tauri/src/node/` | starts, watches and ends the node |
| `src-tauri/src/desktop.rs` | the settings and the state that the page shows |
| `src-tauri/src/commands.rs` | everything that the page may ask for |
| `src-tauri/src/permission.rs` | the questions before a shell or agents are allowed |
| `src-tauri/src/window.rs`, `tray.rs` | the window, its links and the tray icon |
| `src-tauri/capabilities/main.json` | the commands that the page may call |
| `apps/mobile/src/desktop/` | the other side: the page's link to this app |

A command has five places: `commands.rs`, `lib.rs`, `build.rs`, `capabilities/main.json` and `shell.web.ts`. `scripts/commands.test.mjs` fails when one of them is missing.

## How it behaves

- **Window.** Closing it hides it, and the app stays in the tray. When the tray icon is hidden, closing quits on Windows and Linux, because nothing would bring the window back. macOS has the Dock. In full screen on a Mac the first close only leaves full screen. Size and position are kept.
- **One instance.** Starting the app again shows the window that is there.
- **Start at login** is off until it is switched on. It starts without a window.
- **Links** to other addresses open in the browser. The window only ever shows the app.
- **Notifications** come from the hub's events while the window is not in front: mirrored notifications, notes, files, reminders and agent approvals. More than three at once become one. Device alerts, broadcasts and health checks only travel by push, so they do not show here yet.
- **The node** gets the hub of the app and nothing from the environment. It starts again after 1 second, then after 2, 4 and up to 60. It ends when its input closes, so it also ends when the app is killed. The settings screen shows its state and why a capability is missing.
- **Shell and agents** are off. Switching one on asks in a window of the system that the page cannot answer, and changing the hub switches both off. The hub uses them only when its `TSYN_TRUSTED_NODES` names this computer. Until then the switch is on and nothing can use it.
- **Files.** Settings are in `settings.json` in the config folder of the app, `com.xicko.tsynapse.desktop`. Logs are in its log folder, at most 1 MB.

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

The app is not signed for macOS or Windows either. macOS refuses a downloaded copy until it is [signed and notarised](https://v2.tauri.app/distribute/sign/macos/) or allowed by hand under Privacy & Security.

## Memory

Measured on 2026-12-22 on an Apple silicon Mac with macOS 15 and 16 GB of memory, 15 seconds after the start, with the window open, connected to a hub and the node running. The size is the physical footprint, which is what Activity Monitor shows and includes compressed and swapped memory.

| Process | Release build |
|---|---|
| `tsynapse` | 26 MB |
| `tsyn node` | 8 MB |
| WebKit, page | 126 MB |
| WebKit, graphics | 20 MB |
| WebKit, network | 7 MB |
| Together | 186 MB |

The page showed the Devices tab while that was still an empty placeholder, so expect more once the screens are filled in. A debug build, started hidden, took 182 MB. The release app is 22 MB on disk. tsync's Electron app is 278 MB.

**There is no fair comparison of memory with the Electron app yet.** It was running without a window, so it had no page process, and only its resident size was read. That was 17 MB for its three processes. In the same minute the resident size of all of tsynapse was 31 MB, a sixth of its footprint, and the computer had about 12 GB in swap. Resident sizes leave out what is swapped or compressed, so they say little in that state.

To compare them, open the windows of both apps and close Safari and other apps that use WebKit. Then run:

```bash
footprint -p tsynapse -p tsyn -p com.apple.WebKit.WebContent -p com.apple.WebKit.GPU -p com.apple.WebKit.Networking
footprint -p tsync-electron -p "tsync-electron Helper" -p "tsync-electron Helper (Renderer)"
```
