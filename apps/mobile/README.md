# Mobile app

The Expo app for Android and iOS. Its web export is served by the hub and shown by the desktop app.

```bash
pnpm --filter @tsynapse/mobile start    # Metro, for a development build or the browser
pnpm --filter @tsynapse/mobile test
pnpm --filter @tsynapse/mobile build    # the web export in dist/, then a check of it
```

To see the export on a real hub, build it and run the hub with `TSYN_WEB_DIR` set to the full path of `apps/mobile/dist`.

## Pictures

```bash
pnpm --filter @tsynapse/mobile build
pnpm --filter @tsynapse/mobile pictures             # all of them, light and dark, into docs/pictures
pnpm --filter @tsynapse/mobile pictures devices     # only one
```

They show the real app with the made-up home in `src/testing/pictured-home.ts`, at a fixed time, in the Chrome of this computer. Take them again when a page in them has changed. Nothing real belongs into that file.

## Where things are

| Path                       | What                                                                                             |
| -------------------------- | ------------------------------------------------------------------------------------------------ |
| `src/app/`                 | routes only. Each file re-exports a screen                                                       |
| `src/features/<name>/`     | screens, queries, query keys and sheets of one feature                                           |
| `src/hub/`                 | the hub address, the check of it, and the session: API client, query cache and socket            |
| `src/events/`              | the events socket and the map from events to queries                                             |
| `src/desktop/`             | the link to the desktop app. `findShell()` is undefined in a browser and on a phone              |
| `src/queries/`             | screens and helpers for loading, empty, error, offline and paged data                            |
| `src/testing/`             | the fake hub, phone, network and app state. `src/features/agents/testing/` has a hub with agents |
| `modules/tsynapse-native/` | the Android background services, and the empty versions for the web and iOS                      |
| `modules/file-digest/`     | the SHA-256 of a file on a phone, read in pieces                                                 |
| `packages/ui`              | theme, fonts, shared components and toasts                                                       |

## Adding a screen

`src/features/nodes` is the example to copy.

1. **Keys** go in `keys.ts`. Every query and `src/events/event-queries.ts` use them, so an event finds the query it refreshes. The compiler and `event-queries.test.ts` fail when an event has no entry.
2. **Queries** take `api` from `useHub()` and go through `unwrap`, with the `signal` passed on. Lists with a cursor use `pagedQueryOptions`.
3. **Lists** use `QueryList`, anything else `QueryView`. They show loading, empty, error, offline and stale data. A list that grows without end and gets new items while somebody reads it uses `useFeed` with `FeedList`: a refresh reads only the first page, the reading position stays, and a button leads to what is new.
4. **Changes** use a mutation. Show the pending value from the mutation instead of writing it into the cache, as `settings-queries.ts` does, so a failure needs no undo. Mark it as busy until the hub answers. A second press before the button turns busy would send it again: `useSingleMutation` drops it, and stays busy when the row or sheet is drawn again before the answer.
5. **Forms** keep what was typed after a failure and show `fieldErrors(error)` under each `TextField`. A toast shows above an open sheet but goes away after a few seconds, so inside a sheet the error goes in the sheet. `useSheetForm` does all of this, sends once however often the button is pressed, and uses a toast when the sheet was closed before the answer came. For a change that is not a form, `useLateFailure` shows that toast.
6. **Sheets** are added to `src/sheets/app-sheets.tsx`. Ask before anything destructive with `confirm()`: `Alert.alert` does nothing on the web.

## Adding a tab

Add it to `src/navigation/tabs.ts` and give it a route in `src/app/(hub)/(tabs)/`. The bar does the rest: `arrange-tabs.ts` keeps as many tabs as fit, with the open one and Agents always among them, and puts the others behind **More**.

Keep a title short: the bar counts with the widest label, so a long one costs every page a tab.

## Opening a page from a notification

`screenFor` in `src/features/services/opened-message.ts` picks the screen from the category of the message. The route is behind the app lock like every other page.

A message about one item needs a function of its feature that turns the data into a route and checks the ids, because the data comes from outside. `agentPushHref` in `src/features/agents/agent-routes.ts` does that for the agents. A tap only opens the request. Allowing or denying it takes a press on that page.

## Waiting for the hub

A read fails after 20 seconds and a change after 60. The app cannot know whether a change without an answer was made, so `failureMessage` says that. A call that needs another limit, such as a long command or an upload, passes `fetch: hubFetchWithin(milliseconds)`. The contents of a file are only limited until they start to arrive.

## Testing a screen

```tsx
const hub = installFakeHub();

test('refetches when a computer changes', async () => {
  hub.answer('get', '/nodes', { items: [desktop] });
  renderWithHub(hub, <NodesScreen />);
  await screen.findByText('Connected');
  await hub.connect();
  hub.answer('get', '/nodes', { items: [{ ...desktop, connected: false }] });
  hub.publish({ type: 'node.updated', data: { nodeId: 'node-1' } });
  expect(await screen.findByText('Not connected')).toBeOnTheScreen();
});
```

Answers are typed from the API contract. `hub.connect()` also waits for the refetch that follows a new socket. `hub.fail` sends a problem, `hub.reachable = false` cuts the connection, `hub.requests` lists what was sent, and a route without an answer replies 501 as the hub does.

A screen that navigates needs the routes around it: `openApp(hub, '/devices')` starts the whole app there with a saved hub, and uses fake timers.

`paintedText(background)` lists every text of the rendered tree with its contrast, including fills and opacity around it, as `device-card.test.tsx` shows. With a test id as the second argument it reads only that part, such as an open sheet.

A test that needs a document, such as those of the terminal emulator, is named `*.test.web.ts` and runs in jsdom with the web build of the app. jsdom has no layout, so `src/features/terminals/testing/create-host.ts` gives elements a size.

Wait for something to go away with `not.toBeOnTheScreen()`. A failing `toBeNull()` prints the whole screen on every try and makes a test slow.

## Terminals

`src/features/terminals` has the socket of one terminal (`connection/`), xterm.js with touch and keyboards (`emulator/`), the keys that a phone lacks (`key-bar/`), and what puts them together (`pane/`).

| Part          | What it does                                                                                                        |
| ------------- | ------------------------------------------------------------------------------------------------------------------- |
| `connection/` | the socket of one terminal: reconnects, tells the size, confirms the output. It knows nothing of the emulator       |
| `emulator/`   | xterm.js, touch, and the text field for keyboards on a screen. `emulator-view.tsx` is the DOM component             |
| `key-bar/`    | the keys that a phone lacks. Ctrl and Alt count for the next key. A second press locks them and a third one lets go |
| `pane/`       | puts the three together for one terminal, with paste, copy, links and what is said when the connection is lost      |

- **Code in `emulator/` runs in a web view on a phone.** It gets settings, sends events and has one function, `run(command)`. Only JSON passes, so bytes travel as Base64.
- **`strict-field.ts` decides which keyboard Android shows.** Its field has to be a password field first and a text field after. Without that, or as a `textarea`, the keyboard corrects commands.
- **`limit-memory.ts` uses parts of xterm.js that are not public.** Its test fails when an update moves them.
- **After a change of the emulator,** open `vim` and `less` in the web export with a touch screen and with a mouse, and then on a real phone: what a keyboard sends differs from one keyboard to the next.

## File transfers

`src/features/files/transfers` sends and fetches files in pieces. Every transfer is saved, so it goes on after a restart, and the app asks the hub how far it came. `on-device/` is all that touches files, with a `.web.ts` file beside each native one. A browser cannot reopen a file after a reload, so the owner chooses it again, and the hash decides whether it is the same one.

In tests, `testing/fake-files.ts` is a hub that stores files and can be interrupted, and `testing/fake-computer.ts` is a computer that receives them.

## The web export on an old Mac

The desktop app shows the export in the WebKit of the system, on macOS 12 as old as Safari 15.6. `scripts/check-webkit.mjs` runs at the end of `build` and names every line of the bundle and of the styles that uses something newer without looking for it first.

- `scripts/webkit-gaps.mjs` lists the names and the version of Safari that has them. Add a name there when it is new to browsers and missing from the list, because the check knows nothing else.
- When it finds something, use an older way or test for it. `exceptions` is for code that never runs on such a Mac, or that copes with what is missing by itself. Each has its reason.

## Long lists and scrollbars

Every mounted row takes memory. `VirtualList` in `src/virtual-list` mounts only the rows within 1,500 px of what is seen. It is built on TanStack Virtual and used by the output of an agent and by `FeedList`. On a phone the output of an agent is drawn by `LegendList` of `@legendapp/list`, which starts at the end, and `FeedList` by `FlatList`.

- Rows may have any height and may change it. What is read stays in its place when rows above it load or change.
- A list that `opensAt="end"` has its newest row at the bottom and loads older ones at the top. It is not mirrored.
- Rows are unmounted when they are far away. What must last, such as an unfolded text, belongs in a store.
- **`pnpm check:scrolling`** also reads long lists. It fails when a row moves by anything else than the wheel, or when too many rows are mounted.
- **`pnpm measure:jumps`** opens the pages of the export in `dist` with slow answers, in two sizes and in two orders, and tells which parts move by themselves. More than 0.05 is a jump that people notice, and fails. Add a folder and a path such as `/settings/agents` to look at one page. It takes about 4 minutes.
- **`pnpm measure:memory`** measures the memory in WebKit. See [docs/macos-12.md](../../docs/macos-12.md#how-much-memory-the-page-takes).

## Scrollbars

Computers show the scrollbar of `packages/ui/src/scrollbar`. `ScrollbarHost` in `_layout.tsx` finds everything that scrolls by itself, so a new screen needs nothing. The browser still does the scrolling. Phones and tablets keep the scrollbar of their system.

- **To show none,** as on a row of tabs, give the list `showsHorizontalScrollIndicator={false}`.
- **A dialog that scrolls** puts its content in `ScrollingBody`. `Reveal` and `SmoothHeight` are 4 px wider than their place on both sides, for the focus rings, and would make it scroll sideways.
- **`pnpm check:scrolling`** opens the export in the installed Chrome at 360, 768 and 1440 px. It fails when a page or a dialog scrolls sideways without a reason, when a scrollbar takes room, and when the scrollbar does not follow the pointer. Add new pages and dialogs to `scripts/scrolling/needless.mjs`, and what they load to `src/testing/example-hub.ts`.

## Android background services

`modules/tsynapse-native` runs without the app: WorkManager starts it about every 15 minutes, and Android starts the notification listener. The app shows its state under **Settings > Background Services**.

One SQLite file in `storage/`, left out of backups, holds the address of the hub, the choices and what waits. Each other folder is one service, such as `mirror/`, `push/`, `update/`, `bubble/` or `wireless/`.

`tsynapseNative` from `tsynapse-native` has one entry for each feature. An entry is `null` where the platform does not have it, so a screen hides what it cannot do. On Android the module holds the hub address, because the services need it while the app is closed.

The generated `android/` folder is not committed. The Kotlin tests need the Android SDK in `ANDROID_HOME` and Java 17 or newer:

```bash
pnpm --filter @tsynapse/mobile test:android
```

### What the owner has to allow

Notification access, notifications and unrestricted battery use are chosen on that screen. Android 13 and newer refuse notification access to an app that came from a file: open App Info, then the menu at the top right, and choose **Allow restricted settings**.

### Wireless ADB on a rooted phone

The section **Wireless ADB** is only there when the phone has `su`. What it opens, and why that way, is in [docs/security.md](../../docs/security.md#wireless-adb-on-a-rooted-phone).

`android/src/main/magisk/wireless-adb.sh` does all the work as root, for the app and for the Magisk module. Gradle packs that folder into `wireless-adb.zip`, always with the same bytes, and `BootModule.SHA256` names its hash. The app takes the script from the same file, so nothing runs as root that does not match.

After a change in that folder:

1. Raise `versionCode` in `module.prop`.
2. Run `test:android`. `BootModuleTest` fails and shows the new SHA-256. Put it into `BootModule.kt`.
3. A phone that has the module says that it is outdated until the owner turns the switch off and on.

`wireless-adb.test.mjs` and `wireless-adb-restart.test.mjs` run the script against a fake phone in `testing/`, with a firewall that is asked who gets through. They need no Android SDK and run with `test`. The fake phone follows the sources of Android and Magisk. On a real phone, with Android 17 and Magisk 31, only opening, limiting and closing the port were tried. **No restart was tried there yet.** After a change, try all of these on a rooted phone:

1. Open the port, then connect from a computer of the tailnet and from one on the same Wi-Fi without Tailscale. Only the first may get an answer.
2. Restart Android without the phone, for example with `stop; start` as root, and try both again.
3. Turn on **Open it again after a restart**, restart the phone and try both again.
4. Close the port and restart once more. The port stays closed and Magisk no longer lists the module.

### Push messages

A phone whose app was stopped with **Force stop** gets no messages until the app is opened again.

The app builds and runs without Firebase, and then push messages are off. To turn them on:

1. Create a project of your own in the [Firebase console](https://console.firebase.google.com). It is free, and Analytics is not needed.
2. In **Project settings > General**, add an Android app with the package `com.xicko.tsynapse`. Download its `google-services.json` and save it as `apps/mobile/google-services.json`. Git ignores it.
3. In **Project settings > Service accounts**, press **Generate new private key**. This file lets the hub send messages, so give it to nobody.
4. On the computer of the hub, put that file into `~/tsynapse/credentials/` and run `~/tsynapse/hub.sh stop` and then `~/tsynapse/hub.sh start`.
5. Build a release with `pnpm release` and install it. For a test build with a cable, start with `npx expo prebuild --platform android --clean`.
