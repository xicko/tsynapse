# macOS 12 Monterey

The node and the desktop app run on macOS 12 and newer, on Intel and Apple silicon. The hub is not meant to run there.

## What is different

- **Its own `tsyn`.** The hub gives a Mac the newest program that its system can run, so a Mac on macOS 12 gets the one below. See [setup.md](setup.md).
- **An older Go.** Programs made with Go 1.27 need macOS 13. `tsyn` for a Mac is therefore built with Go 1.26 and the last Tailscale library that Go 1.26 can build. The code is the same. Only `server/monterey/go.mod` and the `MONTEREY_` lines at the top of `server/Makefile` differ.
- **A page that stops.** macOS 12 stops a page some minutes after its window is hidden, and an app cannot switch that off before macOS 14. Nothing that must continue may live in the page. Messages come from `tsyn news` instead.
- **An old WebKit.** The page runs in the WebKit of the system: Safari 15.6 on a Mac without later updates, up to 17.6 with them.

## What fails when something gets too new

| Check | Fails when |
|---|---|
| `make -C server monterey-tidy` | `go.mod` changed and `monterey/go.mod` did not, or a new module needs a newer Go |
| `make -C server monterey-vet` | the code or a test uses something that only the newer Go knows, for example an embedded field that is set by its short name |
| `make -C server monterey-build` | the code does not build with Go 1.26, or the finished `tsyn` names a system newer than 12.0, for Intel or Apple silicon |
| `make -C server monterey-test` | a test fails with the older versions. On a Mac with Apple silicon the tests of the node also run as an Intel program, which needs Rosetta |
| `make -C server monterey-vuln` | the finished `tsyn` contains a known vulnerability |
| `pnpm --filter @tsynapse/desktop app` | the finished app or its `tsyn` names a newer system than `minimumSystemVersion` in `tauri.conf.json` |
| `pnpm --filter @tsynapse/mobile build` | the web export uses syntax, an API or a style that Safari 15.6 lacks, and does not look for it first |

`make -C server tidy` includes the first check, `make -C server lint` the second, and `make -C server monterey` is the next three. So `pnpm verify --quick` already finds code that does not compile, in the packages that changed. `make -C server check` and `pnpm verify` run all of them. Go downloads its older version automatically and installs nothing system wide.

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
- **A tab that is not shown** stays mounted, so it opens where it was, but it is not drawn. `useTabScenes` hides it after the fade. On macOS 12 the page still keeps its pictures: only Safari 18 and newer know `content-visibility`.
- **Earlier events of a session** go 5 minutes after the reader left the page or went back to its end. They load again on the way up.
- **An animation in a row** takes its frames from `css.keyframes`, once for all rows. Frames written in the style insert a rule into the style sheet for each row that is mounted.

`pnpm --filter @tsynapse/mobile measure:memory` measures the export in `dist` in WebKit with made-up data: the tabs 20 and 40 times, 4,000 events, an agent that writes 3,600 more, 1,000 notifications and 2,000 notes. Add a folder to measure another export, and a name such as `notes` to measure one part. It takes about 10 minutes, works only on a Mac and is not part of `pnpm verify`. The first time it needs `pnpm --filter @tsynapse/mobile exec playwright-core install webkit`.

It fails when reading a list takes more than 400 MB, or when the page keeps 10 % more after 40 rounds through the tabs than after 20. Until about 20 rounds it grows also without a leak. The peak of the same build differs by up to 40 % from run to run. When a list is over the limit, run it again and look at the number of elements, which hardly changes.

**Never force a collection before the last number.** After a forced one, the same reading takes two to three times as much. We do not know why. So only the last line of each part is collected.

## Building the app for an Intel Mac

Go 1.27 needs macOS 13, so the app cannot be built on a Mac with macOS 12. Build it on a newer one:

```bash
rustup target add x86_64-apple-darwin
pnpm --filter @tsynapse/desktop app --target x86_64-apple-darwin
```

The disk image is in `apps/desktop/src-tauri/target/x86_64-apple-darwin/release/bundle/dmg`.

## What nobody has tried yet

There was no Mac with macOS 12 when this was built. The programs were tried on macOS 15, also the ones for Intel. If you have such a Mac, please look at these and open an issue, also when all is well:

1. **The start.** Run the command from **Devices > Add a computer** in Terminal and start the app from Applications. macOS should not ask whether to open it, because it did not come through a browser. The settings screen should say that the node is linked.
2. **The look.** Every tab, once in light and once in dark.
3. **Messages without a page.** Allow notifications and hide the window with the red button. After 10 minutes the web content process of the app should be gone from Activity Monitor. After 30, send a note from the phone: it should show once. A click on the icon in the Dock should open the app where it was.
4. **After sleep.** Close the lid for 10 minutes and open it. Within 15 seconds after Tailscale is connected the node should be linked, and what came in between should show once.
5. **The screen of a phone.** Open the page of an Android phone and press **See the screen**. Safari 15.6 has no WebCodecs, so `player/source-player.ts` decodes there. The picture should show within 3 seconds, move without jumps while you scroll, and end on the last picture.
