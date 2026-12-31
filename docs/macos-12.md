# macOS 12 Monterey

The node and the desktop app run on macOS 12 and newer, on Intel and Apple silicon. The hub is not supported there.

## What is different

- **Its own `tsyn`.** The hub offers a Mac the newest build that its system can run, so a Mac on macOS 12 gets the one below. See [setup.md](setup.md).
- **An older Go.** Programs built with Go 1.27 need macOS 13. The `tsyn` for macOS 12 and the one inside of the desktop app are therefore built with Go 1.26 and the last Tailscale library that Go 1.26 can build. The code is the same. Only `server/monterey/go.mod` and the `MONTEREY_` lines at the top of `server/Makefile` differ.
- **Suspended pages.** macOS 12 suspends a page some minutes after its window is hidden, and an app cannot turn that off before macOS 14. So nothing in the page may depend on running in the background. Messages come from `tsyn news` instead.
- **An older Syncthing.** Synced folders use version 2.1.3, which cannot accept connections here. So two Macs with macOS 12 cannot sync a folder directly with each other.
- **An old WebKit.** The page runs in the WebKit of the system: Safari 15.6 on a Mac without later updates, up to 17.6 with them.

## Checks that fail when something is too new

| Check | Fails when |
| --- | --- |
| `make -C server monterey-tidy` | `go.mod` changed and `monterey/go.mod` did not, or a new module needs a newer Go |
| `make -C server monterey-vet` | the code or a test uses something that only the newer Go supports, for example an embedded field that is set by its short name |
| `make -C server monterey-build` | the code does not build with Go 1.26, or the built `tsyn` requires a system newer than 12.0, for Intel or Apple silicon |
| `make -C server monterey-test` | a test of the node fails with the older versions, because the node is what runs on such a Mac. On a Mac with Apple silicon they also run as an Intel program, which needs Rosetta |
| `make -C server monterey-vuln` | the built `tsyn` contains a known vulnerability |
| `pnpm --filter @tsynapse/desktop app` | the built app or its `tsyn` requires a newer system than `minimumSystemVersion` in `tauri.conf.json` |
| `pnpm --filter @tsynapse/mobile build` | the web export uses syntax, an API or a style that Safari 15.6 lacks, without a check for support |

`make -C server tidy` includes the first check, `make -C server lint` the second, and `make -C server monterey` is the next three. So `pnpm verify --quick` already finds code that does not compile, in the packages that changed. `make -C server check` runs the checks of the server, and `pnpm verify` those of the page too. Go downloads its older version automatically and installs nothing system wide.

The minimum system in a program is only what its build tools declare. It does not prove that every system call exists there.

## Changing the versions

After a change of `go.mod`, run `make -C server monterey-modules` and commit `monterey/go.mod` and `monterey/go.sum`.

`MONTEREY_GO` takes every release of Go 1.26. `natural` stays at 1.3.0, because newer ones need Go 1.27. `MONTEREY_TAILSCALE` stays below v1.104, which needs Go 1.27.

**Go 1.26 gets no security fixes once Go 1.28 is out**, probably in February 2027. Then choose:

1. Drop macOS 12: remove `monterey/go.mod`, `monterey/go.sum`, the `MONTEREY_` lines, the `monterey` targets and everything that uses them. `git grep -il -e monterey -e macos12` finds it. Then set `minimumSystemVersion` to what the newest Go needs.
2. Keep it without fixes while `monterey-vuln` finds nothing. That check knows only published vulnerabilities in code that is in the program.

A Mac on macOS 12 gets no security updates from Apple either.

## Other programs

- **Tailscale** needs macOS 13 from version 1.104 on. A Mac on macOS 12 stays on 1.102, which works in a tailnet with newer versions.
- **Claude Code** needs macOS 13 according to its documentation, so it may not start. Codex names macOS 12.
- **`adb`** 37.0.3 needs macOS 11.

## Building the app for an Intel Mac

Go 1.27 needs macOS 13, so the app cannot be built on a Mac with macOS 12. Build it on a newer one:

```bash
rustup target add x86_64-apple-darwin
pnpm --filter @tsynapse/desktop app --target x86_64-apple-darwin
```

The disk image is in `apps/desktop/src-tauri/target/x86_64-apple-darwin/release/bundle/dmg`.

## Try it on macOS 12

The app and its updates are used on an Intel Mac with macOS 12. After a change that touches macOS, check this there:

1. **The start.** Run the command from **Devices > Add a computer** in Terminal and start the app from Applications. macOS should not ask whether to open it, because it did not come through a browser. The settings screen should say that the node is linked.
2. **The look.** Every tab, once in light and once in dark.
3. **Messages without a page.** Allow notifications and hide the window with the red button. After 10 minutes the web content process of the app should be gone from Activity Monitor. After 30, send a note from the phone: it should show once. A click on the icon in the Dock should open the app where it was.
4. **After sleep.** Close the lid for 10 minutes and open it. Within 15 seconds after Tailscale is connected the node should be linked, and messages from the meantime should show once.
5. **The screen of a phone.** Open the page of an Android phone and press **See the screen**. Safari 15.6 has no WebCodecs, so `player/source-player.ts` decodes there. The picture should show within 3 seconds, move smoothly while you scroll, and end on the last picture.
