# Mobile app

The Expo app for Android and iOS. Its web export is served by the hub and shown by the desktop app.

```bash
pnpm --filter @tsynapse/mobile start    # Metro, for a development build or the browser
pnpm --filter @tsynapse/mobile test
pnpm --filter @tsynapse/mobile build    # the web export in dist/, then a check of it
```

To see the export on a real hub, build it and run the hub with `TSYN_WEB_DIR` set to the full path of `apps/mobile/dist`.

## Seeing a page

```bash
pnpm look                                             # the names of all pages
pnpm look crons                                       # on a phone and in a window, light and dark
pnpm look crons --size phone --data empty,failed      # without jobs, and when the hub fails
pnpm look messages --language mn                       # in Mongolian
pnpm look crons --press "New job" --press "Name" --type "Stretch"
```

It opens the real app in the Chrome of this computer with the made-up answers of `scripts/all-pages`, and saves each picture and one sheet of all of them in `.look/`. It ends with 1 and says what is wrong when the page breaks, writes an error into the console, asks for something without an answer, is wider than the window or does not show its words. The web export is built only when the app has changed.

## Pictures

```bash
pnpm --filter @tsynapse/mobile build
pnpm --filter @tsynapse/mobile pictures             # all of them, light and dark, into docs/pictures
pnpm --filter @tsynapse/mobile pictures devices     # only one
```

They show the real app with the made-up home in `src/testing/pictured-home.ts`, at a fixed time, in the Chrome of this computer. Take them again when a page in them has changed. Nothing real belongs into that file.

## Where things are

| Path                       | What                                                                                                |
| -------------------------- | --------------------------------------------------------------------------------------------------- |
| `src/app/`                 | routes only. Each file re-exports a screen                                                          |
| `src/features/<name>/`     | screens, queries, query keys and sheets of one feature                                              |
| `src/hub/`                 | the hub address, the check of it, and the session: API client, query cache and socket               |
| `src/events/`              | the events socket and the map from events to queries                                                |
| `src/desktop/`             | the link to the desktop app. `findShell()` is undefined in a browser and on a phone                 |
| `src/queries/`             | screens and helpers for loading, empty, error, offline and paged data                               |
| `src/testing/`             | the fake hub, phone, network and app state. `src/features/agents/testing/` has a hub with agents    |
| `modules/tsynapse-native/` | the Android background services, and the empty versions for the web and iOS                         |
| `modules/file-digest/`     | the SHA-256 of a file on a phone, read in pieces                                                    |
| `modules/sprite/`          | a view that plays the cells of a small picture with sharp pixels, for the characters of the devices |
| `packages/ui`              | theme, fonts, shared components and toasts                                                          |

## Adding a screen

`src/features/jobs` is the example to copy.

1. **Keys** go in `keys.ts`. Every query and `src/events/event-queries.ts` use them, so an event finds the query it refreshes. The compiler and `event-queries.test.ts` fail when an event has no entry.
2. **Queries** take `api` from `useHub()` and go through `unwrap`, with the `signal` passed on. Lists with a cursor use `pagedQueryOptions`.
3. **Lists** use `QueryList`, anything else `QueryView`. They show loading, empty, error, offline and stale data. A list that grows without end and gets new items while somebody reads it uses `useFeed` with `FeedList`: a refresh reads only the first page, the reading position stays, and a button leads to what is new.
4. **Changes** use a mutation. Show the pending value from the mutation instead of writing it into the cache, as `settings-queries.ts` does, so a failure needs no undo. Mark it as busy until the hub answers. A second press before the button turns busy would send it again: `useSingleMutation` drops it, and stays busy when the row or sheet is drawn again before the answer.
5. **Forms** keep what was typed after a failure and show `fieldErrors(error)` under each `TextField`. A toast shows above an open sheet but goes away after a few seconds, so inside a sheet the error goes in the sheet. `useSheetForm` does all of this, sends once however often the button is pressed, and uses a toast when the sheet was closed before the answer came. For a change that is not a form, `showFailure` shows that toast.
6. **Sheets** are added to `src/sheets/app-sheets.tsx`, and for browsers to `app-sheets.web.tsx`, where they load when somebody opens them. What cannot be taken back, opens a door or leaves the app asks first with `confirm()`. Everything else happens at once and offers Undo, as [places.md](../../docs/architecture/places.md#the-kind) says. `Alert.alert` does nothing on the web.

## Adding a tab

Add it to `src/navigation/tabs.ts` and give it a route in `src/app/(hub)/(tabs)/`. The bar does the rest: it scrolls when not every tab fits, cuts one in half at the edge so that this can be seen, and puts the tabs that are used most first. `bar-places.ts` counts how wide each one is, `rank-tabs.ts` in which order they stand.

The types allow eight tabs. Keep a title short, in Mongolian too: a long one pushes another tab out of sight.

## Opening a page from a notification

`screenFor` in `src/features/services/opened-message.ts` picks the screen from the category of the message. The route is behind the app lock like every other page.

A message about one item needs a function of its feature that turns the data into a route and checks the ids, because the data comes from outside. `agentPushHref` in `src/features/agents/agent-routes.ts` does that for the agents. A tap only opens the request. Allowing or denying it takes a press on that page.

## Waiting for the hub

A read fails after 20 seconds and a change after 60. The app cannot know whether a change without an answer was made, so `failureMessage` says that. A call that needs another limit, such as a long command or an upload, passes `fetch: hubFetchWithin(milliseconds)`. The contents of a file are only limited until they start to arrive.

A part that appears asks again for a read that failed before. A page that hides the part while that read runs has to wait only for the first answer (`isLoading && !isFetched`), or keep what it chose. Otherwise the part comes and goes without end, and each time the hub is asked again.

## Testing a screen

```tsx
const hub = installFakeHub();

test('refetches when a computer changes', async () => {
  hub.answer('get', '/nodes', { items: [desktop] });
  renderWithHub(hub, <ComputerSection device={desktop} now={Date.now()} />);
  await screen.findByText('Connected');
  await hub.connect();
  hub.answer('get', '/nodes', { items: [{ ...desktop, connected: false }] });
  hub.publish({ type: 'node.updated', data: { nodeId: 'node-1' } });
  expect(await screen.findByText('Not connected')).toBeOnTheScreen();
});
```

Answers are typed from the API contract. `hub.connect()` also waits for the refetch that follows a new socket. `hub.fail` sends a problem, `hub.reachable = false` cuts the connection, `hub.requests` lists what was sent, and a route without an answer replies 501 as the hub does.

A screen that navigates needs the routes around it: `openApp(hub, '/devices')` starts the whole app there with a saved hub, and uses fake timers.

`paintedText(background)` lists every text of the rendered tree with its contrast, including fills and opacity around it, as `device-row.test.tsx` shows. With a test id as the second argument it reads only that part, such as an open sheet.

A test that needs a document, such as those of the terminal emulator, is named `*.test.web.ts` and runs in jsdom with the web build of the app. jsdom has no layout, so `src/features/terminals/testing/create-host.ts` gives elements a size.

Wait for something to go away with `not.toBeOnTheScreen()`. A failing `toBeNull()` prints the whole screen on every try and makes a test slow.

## Terminals

`src/features/terminals` has the socket of one terminal (`connection/`), xterm.js with touch and keyboards (`emulator/`), the keys that a phone lacks (`key-bar/`), and what puts them together (`pane/`).

- **Code in `emulator/` runs in a web view on a phone.** Only JSON passes, so bytes travel as Base64.
- **`strict-field.ts` decides which keyboard Android shows.** Its field has to be a password field first and a text field after. Without that, or as a `textarea`, the keyboard corrects commands.
- **`limit-memory.ts` uses parts of xterm.js that are not public.** Its test fails when an update moves them.
- **After a change of the emulator,** open `vim` and `less` in the web export with a touch screen and with a mouse, and then on a real phone: what a keyboard sends differs from one keyboard to the next.

## File transfers

`src/features/files/transfers` sends and fetches files in pieces. Every transfer is saved, so it continues after a restart, and the app asks the hub how far it came. `on-device/` is all that touches files, with a `.web.ts` file beside each native one. A browser cannot reopen a file after a reload, so the owner chooses it again, and the hash decides whether it is the same one.

In tests, `testing/fake-files.ts` is a hub that stores files and can be interrupted, and `testing/fake-computer.ts` is a computer that receives them.

## The web export on an old Mac

The desktop app shows the export in the WebKit of the system, on macOS 12 as old as Safari 15.6. `scripts/check-webkit.mjs` runs at the end of `build` and names every line of the bundle and of the styles that uses something newer without looking for it first.

- `scripts/webkit-gaps.mjs` lists the names and the version of Safari that has them. Add a name there when it is new to browsers and missing from the list, because the check knows nothing else.
- When it finds something, use an older way or test for it. `exceptions` is for code that never runs on such a Mac, or that copes with what is missing automatically. Each has its reason.

## Checks that open every page

`scripts/all-pages` is one set of pages and answers for every check that looks at all of them:

- **`pages.mjs`** names every page. A test fails when a route has neither a page there nor a reason in `leftOut`.
- **`src/testing/every-answer`** has a filled answer for every `GET` of the contract. A new one is an error of the types until it has its answer. Changes are answered with the value that they change.
- **`openPage`** opens one page with a size, a theme and a rule from `rules.mjs` for the answers: good, late, empty, failed, refused, unreachable, or `only` one of them. The clock always starts at the same time, and runs, because some pages never finish loading while it stands still.
- **`pnpm --filter @tsynapse/mobile check:states`** opens every page of the export once for each answer that it asks for, with only that one failing. A page that then lacks something must say so. `useTellMissing` names a part in the line "Did not load". A name after the folder looks at one page. The full `pnpm verify` runs it, GitHub Actions does not.
- **`pnpm --filter @tsynapse/mobile check:accessibility`** reads every page and every sheet with axe-core, in the light and the dark theme, for the rules A and AA of WCAG 2.2. It also fails when a part is read after what stands below or right of it. At the width of a window it presses Tab through the page: each stop needs a mark, no button may be left out, and arrow keys move through a row of tabs. Names after the folder, such as `dist devices,files`, look at those pages. `scripts/accessibility/sheets.mjs` says how each sheet opens. A sheet that nothing there opens fails, or needs a reason in `onlyOnPhones`.
- **`pnpm --filter @tsynapse/mobile check:hermes`** loads every page of the Android app in Hermes, and also the files that a page loads only later. It names the page and the line that throws, for example when Hermes lacks something that Node and browsers have. The first run builds Hermes, which takes some minutes, and keeps it in the folder for caches. It needs the CMake of the Android SDK or one of the system, a C++ compiler, and on Linux `libicu-dev`. When a library asks the native side for something new while it loads, add it to `scripts/hermes/surroundings.js`.

## Long lists and scrollbars

- **`VirtualList`** in `src/virtual-list` mounts only the rows near what is seen, because every mounted row takes memory. What must last, such as an unfolded text, belongs in a store. On a phone the output of an agent is drawn by `LegendList` and `FeedList` by `FlatList`.
- **Computers show the scrollbar of `packages/ui/src/scrollbar`.** It finds everything that scrolls automatically. To show none, as on a row of tabs, give the list `showsHorizontalScrollIndicator={false}`. A dialog that scrolls puts its content in `ScrollingBody`.
- **`pnpm --filter @tsynapse/mobile check:scrolling`** opens the export in the installed Chrome at three widths. It fails when a page scrolls sideways without a reason, when a scrollbar takes up space, and when a row moves by anything else than the wheel. It also presses a menu that a sheet opened, and one of a sheet above a sheet. Add new pages and dialogs to `scripts/scrolling/needless.mjs`, and what they load to `src/testing/example-hub.ts`.
- **`pnpm --filter @tsynapse/mobile measure:jumps`** opens the export with slow answers and tells which parts of a page move automatically. It fails above 0.1, which [web.dev](https://web.dev/articles/cls) calls good for the largest burst of moves. Only the requests of agents answer at once, because their line above every page is meant to push the page down. It is run by hand and takes about 7 minutes. A folder and a name such as `settings-agents` look at one page.
- **`pnpm --filter @tsynapse/mobile measure:memory`** measures the memory in WebKit, see [macos-12.md](../../docs/macos-12.md#how-much-memory-the-page-takes).

## Android background services

`modules/tsynapse-native` runs without the app: WorkManager starts it about every 15 minutes, and Android starts the notification listener. The app shows its state under **Settings > This phone > Background services**.

One SQLite file in `storage/`, left out of backups, holds the address of the hub, the choices and what waits. Each other folder is one service, such as `mirror/`, `push/`, `update/`, `bubble/` or `wireless/`.

`tsynapseNative` from `tsynapse-native` has one entry for each feature. An entry is `null` where the platform does not have it, so a screen hides what it cannot do. On Android the module holds the hub address, because the services need it while the app is closed.

The generated `android/` folder is not committed. The Kotlin tests, ktlint and Android Lint need the Android SDK in `ANDROID_HOME` and Java 17 or newer:

```bash
pnpm --filter @tsynapse/mobile test:android
```

`format:android` repairs most of what ktlint finds. Its settings are in the `.editorconfig` of the repository.

An error of Android Lint fails `test:android`. The warnings that were there before are in `lint-baseline.xml` of `tsynapse-native`. After some of them are repaired, `android/gradlew -p android :tsynapse-native:updateLintBaselineDebug` in this folder writes the file anew.

### What the owner has to allow

Notification access, notifications and unrestricted battery use are chosen on that screen. Android 13 and newer refuse notification access to an app that came from a file: open App info, then the menu at the top right, and choose **Allow restricted settings**.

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
