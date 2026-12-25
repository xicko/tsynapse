# macOS 12 Monterey

The node and the desktop app run on macOS 12 and newer, on Intel and Apple silicon. The hub is not meant to run there.

## What is different

- **Its own `tsyn`.** The hub gives a Mac the newest program that its system can run, so a Mac on macOS 12 gets the one below. See [setup.md](setup.md).
- **An older Go.** Programs made with Go 1.27 need macOS 13. `tsyn` for a Mac is therefore built with Go 1.26 and the last Tailscale library that Go 1.26 can build. The code is the same. Only `server/monterey/go.mod` and the `MONTEREY_` lines at the top of `server/Makefile` differ.
- **A page that stops.** macOS 12 stops a page some minutes after its window is hidden, and an app cannot switch that off before macOS 14. Nothing that must go on may live in the page. Messages come from `tsyn news` instead.
- **An old WebKit.** The page runs in the WebKit of the system: Safari 15.6 on a Mac without later updates, up to 17.6 with them.

## What fails when something gets too new

| Check | Fails when |
|---|---|
| `make -C server monterey-tidy` | `go.mod` changed and `monterey/go.mod` did not, or a new module needs a newer Go |
| `make -C server monterey-build` | the code does not build with Go 1.26, or the finished `tsyn` names a system newer than 12.0, for Intel or Apple silicon |
| `make -C server monterey-test` | a test fails with the older versions. On a Mac with Apple silicon the tests of the node also run as an Intel program, which needs Rosetta |
| `make -C server monterey-vuln` | the finished `tsyn` contains a known vulnerability |
| `pnpm --filter @tsynapse/desktop app` | the finished app or its `tsyn` names a newer system than `minimumSystemVersion` in `tauri.conf.json` |
| `pnpm --filter @tsynapse/mobile build` | the web export uses syntax, an API or a style that Safari 15.6 lacks, and does not look for it first |

`make -C server tidy` includes the first check, and `make -C server monterey` is the next three. `make -C server check` and `pnpm verify` run all of them. Go downloads its older version by itself and installs nothing system wide.

The system that a program names is only what its tools promise. It does not prove that every call exists there.

## Changing the versions

After a change of `go.mod`, run `make -C server monterey-modules` and commit `monterey/go.mod` and `monterey/go.sum`.

`MONTEREY_GO` takes every release of Go 1.26. `MONTEREY_TAILSCALE` stays below v1.104, which needs Go 1.27.

**Go 1.26 gets no security fixes once Go 1.28 is out**, probably in February 2027. Then choose:

1. Drop macOS 12: remove `monterey/go.mod`, `monterey/go.sum`, the `MONTEREY_` lines and the `monterey` targets, and set `minimumSystemVersion` to what the newest Go needs.
2. Keep it without fixes while `monterey-vuln` finds nothing. That check knows only published vulnerabilities in code that is in the program.

A Mac on macOS 12 gets no security updates from Apple either.

## Programs that tsyn calls on a Mac

| Program | For | On macOS 12 |
|---|---|---|
| `/usr/bin/pmset -g batt` | the battery | same options and same text in Apple's source for macOS 12.5 (`PowerManagement-1303.140.2`) |
| `/usr/bin/id -P` | the login shell | same option and same fields in Apple's source for macOS 12.5 (`shell_cmds-240.100.15`) |
| `lsof -n -a -u -c -F` | the Tailscale library finds the App Store version of Tailscale with it | same options in Apple's source for macOS 12.5 (`lsof-70`) |
| `launchctl list` | the Tailscale library explains with it why Tailscale does not answer | not checked, Apple does not publish the source |
| `launchctl print`, `bootstrap`, `bootout`, `enable`, `kickstart` | `tsyn install` starts the node with them | not tried. Apple added them before macOS 12 |
| `sw_vers`, `sysctl`, `curl`, `shasum` | the install script picks and checks `tsyn` with them | not tried. The script uses only old options |
| `adb` | wireless ADB | version 37.0.3 names macOS 11 |
| `codex` | agents | its documentation names macOS 12 |
| `claude` | agents | **its documentation names macOS 13**, so it may not start |

Tailscale itself matters most: from version 1.104 it needs macOS 13. A Mac on macOS 12 stays on 1.102, which speaks to a tailnet with newer versions.

## How much memory the page takes

An old Mac has 8 GB for everything, so the page may not keep what nobody looks at.

- **Long lists** mount only the rows near the window: the output of an agent, notes and notifications. They use `VirtualList` in `apps/mobile/src/virtual-list`. Phones use `LegendList` for the output of an agent and `FlatList` for the others.
- **A tab that is not shown** stays mounted, so it opens where it was, but it is not drawn. `PageFrame` hides it after the fade.
- **Earlier events of a session** go 5 minutes after the reader left the page or went back to its end. They load again on the way up.
- **An animation in a row** takes its frames from `css.keyframes`, once for all rows. Frames written in the style insert a rule into the style sheet for each row that is mounted.

`pnpm --filter @tsynapse/mobile measure:memory` measures the export in `dist` in WebKit with made-up data: the tabs 20 times, 4,000 events, an agent that writes 3,600 more, 1,000 notifications and 2,000 notes. Add a folder to measure another export, and a name such as `notes` to measure one part. It takes about 7 minutes, works only on a Mac and is not part of `pnpm verify`. The first time it needs `pnpm --filter @tsynapse/mobile exec playwright-core install webkit`.

It fails when reading a list takes more than 400 MB, or when the page keeps 15 % more after 20 rounds through the tabs than after 2. The same build differs from run to run: the peak of notes was between 303 and 424 MB in seven runs. When a list is over the limit, run it again and look at the number of elements, which hardly changes.

**Never force a collection before the last number.** After a forced collection the same reading took 580 to 950 MB instead of 300, in four runs out of four. We do not know why. That is why only the last line of each part is collected.

## Building the app for an Intel Mac

Go 1.27 needs macOS 13, so the app cannot be built on the Mac with macOS 12. Build it on a newer one:

```bash
rustup target add x86_64-apple-darwin
pnpm --filter @tsynapse/desktop app --target x86_64-apple-darwin
```

The disk image is in `apps/desktop/src-tauri/target/x86_64-apple-darwin/release/bundle/dmg`.

## Trying it on the Mac

No Mac with macOS 12 was at hand when this was built. On macOS 15, `tsyn news` by itself, also the Intel one, was quiet for 31 minutes and then showed a message once. After it was frozen for 10 minutes, it linked again and showed what it had missed once. The finished app was never seen closing its page after 10 minutes, or showing a message after 30, on any Mac. These steps are what is left to try:

1. Run the command from **Settings > Computers > Add a computer** in Terminal. It puts the app into Applications. Start it there. macOS should not ask whether to open it, because it did not come through a browser.
2. Press **Connect to** and the name of the hub that the app found, or enter its address. The settings screen should say that the node is linked, and the devices should show.
3. Look through every tab once in light and in dark, and send a note.
4. Allow notifications when macOS asks. Hide the window with the red button, wait 30 minutes, and send a note from the phone. It should show once.
5. Before step 4 ends, look in Activity Monitor: 10 minutes after the window was hidden, the web content process of the app should be gone. Then click the icon in the Dock. The app should open where it was.
6. Close the lid for 10 minutes and open it again. Within 15 seconds after Tailscale is connected the node should be linked, and what came in between should show once.
7. Switch on the shell and open a terminal to this Mac from the phone.
8. Open the page of an Android phone and press **See the screen**. Safari 15.6 has no WebCodecs, so this is the other way to decode, `player/source-player.ts`. The picture should show within 3 seconds, move without jumps while you scroll, and end on the last picture. The WebKit 15.4 that we could run on macOS 15 took the video and played it without an error, but paints no video of this kind in a hidden window, so nobody has seen the picture there yet.
