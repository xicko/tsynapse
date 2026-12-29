# The app

What would do harm when somebody changed it by mistake: whose data shows up where, what a phone and a browser cannot do, and what we patch.

## The hub and what belongs to it

| Decision | Why |
| --- | --- |
| The app has one query cache for each address of the hub. Drafts and waiting changes go along to another address only when the hub named it or the owner said that it is the same hub | Data of one hub must never show up under another. The id of the hub proves nothing, because every device in the tailnet can read it and claim it |
| The apps look for another address of the hub with a new socket, in the page itself | A connection from before the VPN goes on while every new one hangs, so an answer over an old one proves nothing. A relay on loopback would open the hub to every program on the computer |
| A change goes to the other address of the hub automatically only with an `Idempotency-Key`, and only once | It may have been made although its answer got lost. Also a second `DELETE` can get a 404, which looks like a failure |
| While the hub is away, only switches, choices, small deletions and messages wait on the device. Waking, ADB, terminals, runs, broadcasts and approvals never do | They would happen hours later, when nobody expects them |
| Messages between two devices have a separate table in the hub (`notes_direct`) and a separate place in the storage of the app | An older hub or app knows only the room for all devices, and would show or send them there |
| The app reads the network state with `expo-network` (58.0.6), not NetInfo | NetInfo asks a public server whether the internet works |

## Android

| Decision | Why |
| --- | --- |
| For a hub on the tailnet, the Android services send only to a tailnet address, and only while Tailscale is a VPN of Android or has made its own interface | The hub uses plain HTTP, so a network that answers for its name could read the request. An address from 100.64.0.0/10 proves nothing, because mobile networks use them too, but they cannot choose the name of an interface |
| On Android a change without an `Idempotency-Key` leaves only once, natively and from the page, and after 10 quiet seconds over a new connection. What could not connect is tried again | OkHttp (4.9.2) repeats a request when the connection breaks, also when the hub already has it, so one press could run a command twice. Its repeat also hid connections that the hub had closed while the phone slept |
| `expo-tailscale-check` (0.2.0) does not decide on Android whether Tailscale is on | On a rooted phone Tailscale can run without a VPN. The package then says `NONE` although it works |
| The background work has no foreground service, except while files are moved, while a shell of the phone is open, and for at most 3 minutes while the owner pairs a computer | Android ends a `dataSync` service after 6 hours a day and does not let it start after a restart |
| The app lock closes with a cover above the running app instead of ending it | Ending it stops uploads and closes terminals each time |
| Android does not back up the data of the app | Drafts and waiting messages are private text, and everything else comes from the hub |
| The interface starts again when an old screen of the app closes after a new one opened | Expo Router (Expo 58) has one navigation state for the whole app, and the closing screen empties the state of the new one. After an update of an open app its window stayed empty about every second time |
| The Android app keeps its own SQL, without Room | Room opens a database only when each table is as Room would have made it. Most of ours are not, so every phone would have to rebuild tables in which notifications wait for the hub. For a separate new database the answer can be another one |

## What Hermes and React Native do differently

Jest runs in Node and most checks in Chrome, so neither sees these. `pnpm check:hermes` loads every page in Hermes itself.

| Decision | Why |
| --- | --- |
| `intl-pluralrules` is loaded before anything else of the app. `NumberField` reads numbers itself, and time zones come from `@vvo/tzdb` | Hermes (React Native 0.88) has no `Intl.PluralRules`, `Intl.ListFormat` and `Intl.supportedValuesOf`, and [on iOS](https://github.com/facebook/hermes/blob/main/doc/IntlAPIs.md) no `formatToParts`. A release ended when Agents opened, because of one of them |
| The English stays in a release (`descriptorFields: 'message'`) | Otherwise Lingui (6.13) shows the key of a text that has no translation |
| A day is `2026-12-26` and a time is `07:30`, as text, in every field | A schedule has its own time zone. A `Date` would carry the one of the device into it, and the day could move by one |
| On phones, the frame of `Reveal` has `overflow: scroll` as long as it has a height | It looks like a mistake, because nothing scrolls there. With any other value the layout of React Native (0.88) measures the content of a closed frame as 0, and it never opens |
| Lists with headings that stick have `removeClippedSubviews={false}` | Without it React Native on Android forgets the rows outside of the screen, and the next row ends the app (`addViewAt: failed to insert view`) |
| With a screen reader on, `Spoken` becomes a live region 200 ms after it is there | TalkBack speaks when a region changes, and stays silent about one that is there from its first moment |
| `Popover` is a `Modal` of React Native, not the one of Tamagui (1.127) | On phones that one draws its content at the root of the app, without the connection to the hub, and TalkBack can wander into the page behind it |
| On phones the slider is our own | The one of Tamagui (1.127) takes every touch, so the page does not scroll when a finger starts on it, and a screen reader cannot move it |

## In a browser

| Decision | Why |
| --- | --- |
| `copy-to-clipboard` (4.0.2) copies a text, not `expo-clipboard` | The hub uses plain HTTP, where a browser has no `navigator.clipboard`. Inside of an open sheet `expo-clipboard` then copied nothing, and the app said that it had |
| A page loads only what it shows first (`experiments.chunking`, `*.web.ts` with `import()`). Sheets, charts, tables and the parts beside a list come when they are shown | All that two pages shared was one script of 1.3 MB with gzip, and every first opening waited for it. One plain `import` brings it back, and nothing but the size shows it |
| Long lists are drawn by `VirtualList` with TanStack Virtual (3.15) | A session that was 4,000 events behind took up to 1,000 MB in WebKit, now 361 MB |
| A tab that is not shown stays mounted and gets `content-visibility: hidden` | With `visibility: hidden` alone WebKit kept the pictures of each tab that was once open, 362 MB instead of 50. When its effects stop instead, its lists are old on return |
| A timer turns the characters, all in the same moment, and stops after two minutes without a sign of somebody. There is no CSS animation | A browser works for every picture of the screen while one runs, also when nothing changes. An open page woke the computer 53 times a second, and 16 times without the characters |
| The scrollbar is our own and only draws. The browser scrolls | `overlayscrollbars` (2.17.1) draws nothing in a text field and puts the bar of a mirrored list outside of it |
| Inter is cut into three files with `fonttools`, from `Inter[opsz,wght].ttf` 4.001 of Google Fonts: optical size 18, weights 300 to 700, and the features `calt`, `ccmp`, `kern`, `locl`, `mark`, `mkmk` and `tnum` | One weight was 344 kB. The cut files of `@fontsource/inter` have the Mongolian ө and ү in another file than the other letters, which breaks the spacing inside of a word |

## Patches and own code

`pnpm install` fails when a patch no longer fits. Each can go when a new version does the same by itself.

| Decision | Why |
| --- | --- |
| `@tamagui/core` (1.127.1): the loop that measures elements rests while no element asks for it | It asked for a new picture 60 times a second on every page, forever |
| `@tamagui/web` (1.127.1) has three changes: `asChild` hands on `onFocus` and `onBlur`, the ring of the focus asks first whether the focus is still there, and the rule of a style value is written once | Without the first, Tab stops at a group of tabs and the arrow keys do nothing. Without the second, two buttons look chosen after a quick Shift+Tab and Tab. The third halves the memory of each box |
| `@expo/cli` (Expo 58): a file that throws while it is loaded throws to whoever asked for it | The loader called it fatal before the guard of the page could see it, and Android ended the app |
| `@expo/metro-config` (58.0.29) lets `bundler/merge-small-chunks.js` join small shared scripts, and `bundler/module-ids.js` numbers a module by its folder | Without the first, the list of devices made 348 requests. Without the second, one new file changed every script, and each release was loaded again as a whole |
| `@testing-library/react-native` (13.3.3) looks for an open dialog only beside real elements | It walked through the whole page for each component, 32 of 308 seconds in a sample of the tests |
| Stores that outlive a restart read and write their own JSON, without `persist` of Zustand (5.1) | `persist` takes what it reads without a check, and another version of the app may have written it |
| The pictures of the animals were made on 26 December 2026 with the image generation of Codex, from descriptions written for tsynapse, and a script of ours cut them down to frames of 64 pixels | Whoever uses the repository should see where its pictures come from. The chinchilla was described after photos of a real animal, which are not in the repository |
