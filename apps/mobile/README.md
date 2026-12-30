# Mobile app

The Expo app for Android and the web. The hub serves its web export, and the desktop app shows it. The project is also configured for iOS, but there is no iPhone app yet.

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
pnpm look folder --menu "Photos" --press "Copy"       # a right click first
```

`crons` is the page **Schedules**. The command opens the real app in the installed Chrome with the mock data of `scripts/all-pages`, and saves each screenshot and an overview of all of them in `.look/`. It exits with 1 and says what is wrong when the page crashes, logs an error to the console, sends a request without a mocked answer, is wider than the window or does not show its text. The web export is built only when the app has changed.

## Pictures

```bash
pnpm --filter @tsynapse/mobile build
pnpm --filter @tsynapse/mobile pictures             # all of them, light and dark, into docs/pictures
pnpm --filter @tsynapse/mobile pictures devices     # only one
```

They show the real app with the mock data in `src/testing/pictured-home.ts`, at a fixed time, in the installed Chrome. Take them again when a page in them has changed. That file must not contain real data.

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
| `modules/tsynapse-native/` | the Android background services, and the empty stubs for the web and iOS                             |
| `modules/file-digest/`     | the SHA-256 of a file on a phone, read in pieces                                                    |
| `modules/sprite/`          | a view that plays the cells of a small picture with sharp pixels, for the characters of the devices |
| `packages/ui`              | theme, fonts, shared components and toasts                                                          |

## Adding a screen

`src/features/jobs` is the example to copy.

1. **Keys** go in `keys.ts`. Every query and `src/events/event-queries.ts` use them, so that an event finds the query that it refreshes. The compiler and `event-queries.test.ts` fail when an event has no entry.
2. **Queries** take `api` from `useHub()` and go through `unwrap`, with the `signal` passed on. Lists with a cursor use `pagedQueryOptions`.
3. **Lists** use `QueryList`, anything else `QueryView`. They show loading, empty, error, offline and stale data. A list that grows without end and gets new items while somebody reads it uses `useFeed` with `FeedList`: a refresh reads only the first page, the reading position stays, and a button leads to what is new.
4. **Changes** use a mutation. Show the pending value from the mutation instead of writing it into the cache, as `settings-queries.ts` does, so a failure needs no rollback. Mark it as busy until the hub answers. A second press before the button is busy would send it again: `useSingleMutation` ignores it, and stays busy when the row or sheet is mounted again before the answer.
5. **Forms** keep what was typed after a failure and show `fieldErrors(error)` under each `TextField`. A toast appears above an open sheet but disappears after a few seconds, so an error of a sheet belongs into the sheet. `useSheetForm` does all of this, sends once no matter how often the button is pressed, and uses a toast when the sheet was closed before the answer came. For a change that is not a form, `showFailure` shows that toast.
6. **Sheets** are added to `src/sheets/app-sheets.tsx`, and for browsers to `app-sheets.web.tsx`, where they load when somebody opens them. An action that cannot be undone, gives access or leaves the app asks first with `confirm()`. Everything else happens at once and offers Undo, as [places.md](../../docs/architecture/places.md#the-kind) says. `Alert.alert` does nothing on the web.

## Adding a tab

Add it to `src/navigation/tabs.ts` and give it a route in `src/app/(hub)/(tabs)/`. The bar does the rest: it scrolls when not every tab fits, cuts one in half at the edge so that users see this, and puts the most used tabs first. `bar-places.ts` calculates their widths, `rank-tabs.ts` their order.

The types allow eight tabs, and there are eight, so a new one has to replace another. Keep a title short, in Mongolian too: a long one pushes another tab out of the visible area.

## Opening a page from a notification

`screenFor` in `src/features/services/opened-message.ts` picks the screen from the category of the message. The route is behind the app lock like every other page.

A message about one item needs a function of its feature that turns the data into a route and checks the ids, because the data comes from outside. `agentPushHref` in `src/features/agents/agent-routes.ts` does that for the agents. A tap only opens the request. It is allowed or denied with a button on that page.

## Waiting for the hub

A read fails after 20 seconds and a change after 60. The app cannot know whether a change without an answer was made, so `failureMessage` says that. A call that needs another limit, such as a long command or an upload, passes `fetch: hubFetchWithin(milliseconds)`. The contents of a file are only limited until they start to arrive.

Do not hide a component while its own first read runs. When it mounts again, it repeats a read that failed, and this can loop without end, with a request to the hub each time. Wait only for the first answer (`isLoading && !isFetched`), or keep the decision.

## The React Compiler

It is on (`reactCompiler` in `app.json`) and remembers values and functions by itself, also in `packages/ui`. New code needs `useMemo` and `useCallback` only where an effect or a library depends on getting the same object again. `memo` still helps a row of a long list.

The compiler skips a component that it does not understand, and gives no warning. The most common reason is a default value in the parameters that is a call, an element or a function. Give it a name outside of the component, or set it in the body.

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

Answers are typed from the API contract. `hub.connect()` also waits for the refetch that follows a new socket. `hub.fail` returns a problem response, `hub.reachable = false` cuts the connection, `hub.requests` lists the requests, and a route without an answer returns 501 as the hub does.

A screen that navigates needs the routes around it: `openApp(hub, '/devices')` starts the whole app on that route with a saved hub, and uses fake timers.

`paintedText(background)` lists every text of the rendered tree with its contrast, including fills and opacity around it, as `device-row.test.tsx` shows. With a test id as the second argument it reads only that part, such as an open sheet.

A test that needs a document, such as those of the terminal emulator, is named `*.test.web.ts` and runs in jsdom with the web build of the app. jsdom has no layout, so `src/features/terminals/testing/create-host.ts` gives elements a size.

Wait for something to disappear with `not.toBeOnTheScreen()`. A failing `toBeNull()` prints the whole screen on every try and makes a test slow.

## Terminals

`src/features/terminals` has the socket of one terminal (`connection/`), xterm.js with touch and keyboards (`emulator/`), the keys that a phone lacks (`key-bar/`), and the component that combines them (`pane/`).

- **Code in `emulator/` runs in a web view on a phone.** Only JSON can be passed to it, so bytes are encoded as Base64.
- **`strict-field.ts` decides which keyboard Android shows.** Its field has to be a password field first and a text field afterwards. Otherwise, or as a `textarea`, the keyboard autocorrects commands.
- **`limit-memory.ts` uses parts of xterm.js that are not public.** Its test fails when an update changes them.
- **After a change of the emulator,** open `vim` and `less` in the web export with a touch screen and with a mouse, and then on a real phone: what a keyboard sends differs from one keyboard to the next.

## File transfers

`src/features/files/transfers` uploads and downloads files in chunks. Every transfer is saved, so it continues after a restart, and the app asks the hub for its progress. Only `on-device/` accesses files, with a `.web.ts` file next to each native one. A browser cannot reopen a file after a reload, so the user chooses it again, and the hash decides whether it is the same one.

In tests, `testing/fake-files.ts` is a hub that stores files and can be interrupted, and `testing/fake-computer.ts` is a computer that receives them.

## The web export on an old Mac

The desktop app shows the export in the WebKit of the system, on macOS 12 as old as Safari 15.6. `scripts/check-webkit.mjs` runs at the end of `build` and lists every line of the bundle and of the styles that uses a newer feature without checking for support.

- `scripts/webkit-gaps.mjs` lists features and the version of Safari that introduced them. Add a new browser feature there when it is missing, because the check knows no others.
- When it finds something, use an older API or check for support. `exceptions` is for code that never runs on such a Mac, or that has its own fallback. Each one states its reason.

## Checks that open every page

`scripts/all-pages` is one set of pages and mocked answers for every check that opens all of them:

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
- **`pnpm --filter @tsynapse/mobile measure:jumps`** opens the export with slow answers and reports layout shifts. It fails above a score of 0.1, the limit for a [good CLS](https://web.dev/articles/cls). Only the requests of agents are answered at once, because their banner above every page pushes the page down on purpose. Run it by hand, it takes about 7 minutes. Pass a folder and a name such as `settings-agents` to check one page.

## Memory of the page

An old Mac often has 8 GB of memory, so the page must not keep what is not visible.

- **A tab that is not shown** stays mounted, so it opens at the same position, but it is not rendered. `useTabScenes` hides it after the fade.
- **Earlier events of a session** are unloaded 5 minutes after the user left the page or scrolled back to the end. They load again when the user scrolls up.
- **An animation in a row** takes its frames from `css.keyframes`, once for all rows. Frames written in the style insert a rule into the style sheet for each row that is mounted.

`pnpm --filter @tsynapse/mobile measure:memory` measures the export in `dist` in WebKit with made-up data. It works only on a Mac, takes about 10 minutes and is not part of `pnpm verify`. The first time it needs `pnpm --filter @tsynapse/mobile exec playwright-core install webkit`. Add a folder to measure another export, and a name such as `notes` to measure one part.

It fails when reading a list takes more than 400 MB, or when the page keeps 10 % more after switching through the tabs 40 times than after 20. The peak of the same build differs by up to 40 % from run to run. When a list is over the limit, run it again and look at the number of elements, which hardly changes. Never force a garbage collection before the last measurement: after one, the same reading takes two to three times as much memory.

## Android background services

`modules/tsynapse-native` runs without the app: WorkManager starts it about every 15 minutes, and Android starts the notification listener. The app shows its state under **Settings > This phone > Background services**.

One SQLite file in `storage/`, excluded from backups, contains the address of the hub, the settings and the queue. Each other folder is one service, such as `mirror/`, `push/`, `update/`, `bubble/` or `wireless/`.

`tsynapseNative` from `tsynapse-native` has one entry for each feature. An entry is `null` where the platform does not have it, so a screen hides features that are not available. On Android the module holds the hub address, because the services need it while the app is closed.

The generated `android/` folder is not committed. The Kotlin tests, ktlint and Android Lint need the Android SDK in `ANDROID_HOME` and Java 17 or newer:

```bash
pnpm --filter @tsynapse/mobile test:android
```

`format:android` fixes most of the findings of ktlint. Its settings are in the `.editorconfig` of the repository.

A debug build writes to the log when its main thread reads a file or the network, and when something was not closed. `adb logcat -s StrictMode` shows it. The time of an entry includes everything that the main thread did after it until it was idle, and Android names at most ten at a time.

An error of Android Lint fails `test:android`. Older warnings are in `lint-baseline.xml` of `tsynapse-native`. After you fix some of them, run `android/gradlew -p android :tsynapse-native:updateLintBaselineDebug` in this folder to update the file.

### Permissions

Notification access, notifications and unrestricted battery use are granted on that screen. [Setup](../../docs/setup.md#android) says what to do when Android refuses one of them.

### Wireless ADB on a rooted phone

The section **Wireless ADB** appears only when the phone has `su`. What it opens, and why, is in [docs/security.md](../../docs/security.md#wireless-adb-on-a-rooted-phone).

`android/src/main/magisk/wireless-adb.sh` does all the work as root, for the app and for the Magisk module. Gradle packs that folder into `wireless-adb.zip`, as a reproducible build, and `BootModule.SHA256` is its hash. The app takes the script from the same file, so nothing with another hash runs as root.

After a change in that folder:

1. Increase `versionCode` in `module.prop`.
2. Run `test:android`. `BootModuleTest` fails and shows the new SHA-256. Put it into `BootModule.kt`.
3. A phone that has the module says that it is outdated until the owner turns the switch off and on.

`wireless-adb.test.mjs` and `wireless-adb-restart.test.mjs` run the script against a fake phone in `testing/`, and check which connections its firewall accepts. They need no Android SDK and run with `test`. The fake phone follows the sources of Android and Magisk. They do not replace a real phone, on which a restart was never tested. After a change, test all of these on a rooted phone:

1. Turn on **Open to your tailnet**, then connect from a computer of the tailnet and from one on the same Wi-Fi without Tailscale. Only the first may get an answer.
2. Restart Android without the phone, for example with `stop; start` as root, and try both again.
3. Restart the phone and try both again. The port opens by itself.
4. Turn the switch off and restart once more. The port stays closed and Magisk no longer lists the module.

### Push messages

The app builds and runs without Firebase, and then push messages are off. [docs/setup.md](../../docs/setup.md#push-messages-for-android) says how to turn them on. For a test build with a cable, put `google-services.json` there first and start with `npx expo prebuild --platform android --clean`.
