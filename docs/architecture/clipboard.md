# One clipboard

A text that is shared on one device can be taken on every other one. It is off until somebody turns on **Share clipboard** on the page **Copied**. The reasons are in [clipboard.md](../decisions/clipboard.md) of the decisions, and the promises in [security.md](../security.md#what-is-stored).

- **The hub keeps a text in memory only,** for a day. A restart empties the list, and so does turning the setting off. A pinned text is in the database until somebody removes the pin.
- **A clipboard belongs to one login.** The event `clipboard.updated` has no data, and devices read the text after it.
- **What looks like a secret is held back** on the device that copied it, and the hub refuses it, too. The rules are `secrecy/rules.json`, and `cases.json` says what each text has to be taken for.
- **The same text within a minute is an echo,** counted from the copy and again from each time that a device fetched it. Otherwise two devices that watch their clipboard would send it around for ever.
- **The newer copy wins.** A text of another device never replaces one that was copied here later.

## Pictures

**Pictures, too** on the page **Copied** lets copied pictures go along. It is off at first, because no rule finds a password in a picture.

- **PNG and JPEG, at most 10 MB and 40 million pixels.** Every other file goes with **Send to**.
- **The hub keeps the last 5 in memory, for an hour,** and at most 20 MB together. They are never on its disk and cannot be pinned. Turning the switch off deletes them, and so does a restart.
- **An app gets pictures only when it asks for them** with `pictures=true`. An older one, and `tsyn paste`, get the newest text as before.
- **The list shows small ones.** `/clips/{clipId}/thumbnail` has at most 320 pixels on each side and is drawn when the first app asks. The whole picture is loaded with a press.
- **They leave by hand** at first: with **Send what I copied here**, or with Ctrl+V on the page in a browser.
- **New pictures, too** is a switch of its own, off at first, so an update never sends more than before. With it a computer with the desktop app shares them like texts, with the same marks, and puts those of other devices into its clipboard. Each computer says once that it begins. The hub names a picture as the newest copy only while the switch is on.
- **When something has a text and a picture,** such as cells of a table, only the text goes. When that text cannot be read, nothing goes, because nobody could look for a password in it. The sign of a copied file stays.
- **A picture that the page puts into the clipboard comes back in another encoding** when the desktop app runs there, too. The page asks for it with `copying=true`, and for a minute the hub compares what that device sends with it. It is the same one when no point of the two small pictures differs by more than 12 of 255. Another encoding makes up to 10, one changed letter 15 and more.
- **They go between the app and `tsyn news` as base64 in a line,** never through a file. While the hub is away, only the newest waits.

## Where it works

| Where | How |
| --- | --- |
| macOS, Windows, Linux with X11 | The desktop app shares what is copied by itself. The node cannot do it, because on Windows it runs without the desktop of the user |
| Linux with Wayland, and a Mac that asks before each reading | Only by hand. The app says why |
| A terminal | `tsyn copy` and `tsyn paste` |
| Android | A text from elsewhere arrives by itself. One leaves only with a press, because no app may read the clipboard in the background: in the share menu, in the menu of a marked text, on a tile or on the page **Copied** |

A program marks a text that nobody else should keep, with the marks of [nspasteboard.org](https://nspasteboard.org), of Windows or of KDE. Such a text is left alone, and the app sets the same marks for a sensitive text that it puts there. The app takes such a text out again when its 10 minutes are over, or earlier when the app ends.

## Sending from Android

- **The menu of a marked text and the tile are there only while the clipboard is shared.** The app switches them on and off when it hears from the hub.
- **Another app is asked about once,** because every app can open the window behind the menu with a text of its own. The yes ends with **Ask again** in the settings, when that app is installed again, and with another hub.
- **Android names only an app that waits for an answer,** as Chrome does and Firefox does not. One without a name is asked about every time.
- **Android cuts a marked text at 100,000 characters** and does not say so. Such a text is not sent.
- **The clipboard of the phone stays as it is.** Android shows a preview at each write, which would cover the answer.

## Arriving on Android

- **A push message without a text wakes the app,** and the app reads the text from the hub. **Copy to this phone** turns that off for one phone. Without Firebase nothing arrives by itself.
- **When the hub is out of reach, the phone looks again** up to 5 times in the next 5 minutes, and at once when Tailscale connects. A phone that sleeps does it when it wakes up. Then it stops until the next message.
- **Now or not at all.** A text that is older than 10 minutes is left alone, so nobody finds something from this morning in the clipboard. It is on the page **Copied**.
- **A sensitive text does not arrive by itself.** The phone could not take it out again when its time is over.
- **The phone cannot see what it replaces.** The newer copy wins by the time of the text alone.
- **Android shows a small preview** at each text that arrives while the phone is unlocked, from Android 13 on. No app can turn that off.

## In the panel of the desktop app

One part of the [panel](panel.md) shows the copied texts and pictures on top of any app. Enter puts the chosen one into the clipboard. On Windows and Linux it can go straight into the program in front, too.

- **Pasting is off** until somebody turns on **Paste when chosen** and says yes to the system. The footer says **Paste** or **Copy** before the press.
- **The text is always in the clipboard first,** so what does not land is one Ctrl+V away. A sensitive text is only copied. A text that is pasted loses the line breaks at its end, so a command does not run before Enter.
- **A picture is loaded whole only after Enter.** Until then its row says so, and leaving the panel stops it, so nothing reaches the clipboard later. A picture cannot be pinned, because the hub keeps none longer than an hour.
- **It goes only into the window that was in front when the panel opened** (`src-tauri/src/panel/front/`). The app waits until every key is up, so a held Enter sends no message there. When a key stays down for 2 seconds, another window comes to the front, or something else is in the clipboard by then, nothing is pressed.
- **A terminal on Linux gets no keys,** because it wants Ctrl+Shift+V. The X server names the process of a window, and one that holds a terminal (`/dev/ptmx`) or that the app may not look at is only copied to. The app cannot see the terminal inside an editor when another process runs it.
- **A lock screen gets no keys.** On Windows it is another window. On X11 the old window stays the one in front, but the lock screen holds the keyboard. So the app holds the X server for a moment, looks at both, and presses.
- **A program that runs as administrator on Windows takes nothing,** and the system does not tell the app.
- **A Mac only copies.** The app in front stays there, so Cmd+V is enough.

- **The keys of the copied texts belong to other apps** until the clipboard is shared.
- **A pointer that rests** where the panel opens chooses nothing. A web view reports it as a move, and Enter would take the wrong text.
