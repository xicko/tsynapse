# Shared clipboard

Text that is copied on one device can be pasted on every other one. This is off until somebody enables **Share clipboard** on the page **Copied**. The reasons are in [clipboard.md](../decisions/clipboard.md) of the decisions, and the security guarantees in [security.md](../security.md#what-is-stored).

- **The hub keeps a text in memory only,** for a day, and a sensitive one for 10 minutes. A restart empties the list, and so does turning the setting off. A pinned text is in the database until somebody removes the pin.
- **A clipboard belongs to one login.** The event `clipboard.updated` has no data, and devices read the text after it.
- **What looks like a secret is held back** on a computer, for 10 minutes. The page there says of which kind it is, and a press sends it as sensitive. A phone and a browser do not know the rules, so there the hub refuses the text. The rules are `secrecy/rules.json`, and `cases.json` says what each text has to be taken for.
- **The same text within a minute is an echo,** counted from the copy and again from each time that a device fetched it. Otherwise two devices that watch their clipboard would send it around for ever.
- **The newer copy wins.** A text of another device never replaces one that was copied here later.

## Pictures

**Pictures, too** on the page **Copied** shares copied pictures. It is off by default, because no rule can detect a password in a picture.

- **PNG and JPEG only.** Every other file goes with **Send to**.
- **The hub keeps the last few in memory, for an hour.** They are never on its disk and cannot be pinned. Turning the switch off deletes them, and so does a restart.
- **An app gets pictures only when it asks for them** with `pictures=true`. An older one, and `tsyn paste`, get the newest text as before.
- **The list shows small ones.** `/clips/{clipId}/thumbnail` has at most 320 pixels on each side and is drawn when the first app asks. The whole picture is loaded with a press.
- **They leave by hand** at first: with **Send what I copied here**, or with Ctrl+V on the page in a browser.
- **New pictures, too** is a switch of its own, off at first, so an update never sends more than before. With it a computer with the desktop app shares them like texts, with the same marks, and puts those of other devices into its clipboard. Each computer says once that it begins. The hub names a picture as the newest copy only while the switch is on.
- **When something has a text and a picture,** such as cells of a table, only the text goes. When that text cannot be read, nothing goes, because nobody could look for a password in it. With a copied file in the clipboard nothing goes either.
- **A picture that the page puts into the clipboard comes back in another encoding** when the desktop app runs there, too. The page asks for it with `copying=true`, and for a minute the hub compares what that device sends with it. It compares how the two small pictures look, because their bytes always differ.
- **They go between the app and `tsyn news` as base64 in a line,** never through a file. While the hub is away, only the newest waits.

## Supported platforms

| Platform | How it works |
| --- | --- |
| macOS, Windows, Linux with X11 | The desktop app shares what is copied by itself, unless its own switch is off. The node cannot do it, because on Windows it runs without the desktop of the user |
| Linux with Wayland, and a Mac that asks before each reading | Only by hand. The app says why |
| A terminal | `tsyn copy` and `tsyn paste` |
| Android | A text from elsewhere arrives by itself. One leaves only with a press, because no app may read the clipboard in the background: in the share menu, in the menu of a marked text, on a tile or on the page **Copied** |

Programs mark text that should not be stored, with the markers of [nspasteboard.org](https://nspasteboard.org), of Windows or of KDE. Such text is ignored, and the app sets the same markers for sensitive text that it copies. The app removes such text from the clipboard after 10 minutes, or earlier when the app quits.

## Sending from Android

- **The menu of a marked text and the tile are there only while the clipboard is shared.** The app switches them on and off when it hears from the hub.
- **Another app is asked about** until somebody ticks **Do not ask again**, because every app can open the window behind the menu with a text of its own. That ends with **Ask again** in the settings, when that app is installed again, and with another hub.
- **Android names only an app that waits for an answer,** as Chrome does and Firefox does not. One without a name is asked about every time.
- **Android cuts a marked text at 100,000 characters** and does not say so. Such a text is not sent.
- **A picture leaves with the tile, or with Clipboard in the share menu** when one PNG or JPEG is shared. One that its app marked as private stays on the phone, because nothing in the list could hide it.
- **The clipboard of the phone stays as it is.** Android shows a preview at each write, which would cover the answer.

## Arriving on Android

- **A push message without a text wakes the app,** and the app reads the text from the hub. **Copy it to this phone, too** turns that off for one phone. Without Firebase nothing arrives by itself.
- **When the hub is out of reach, the phone looks again** up to 5 times in the next 5 minutes, and at once when Tailscale connects. A phone that sleeps does it when it wakes up. Then it stops until the next message.
- **A picture arrives by itself only where the network costs nothing.** Elsewhere it waits on the page **Copied** for a press. When Wi-Fi ends in the middle, the phone stops loading it.
- **The phone keeps one picture,** the one in its clipboard, as a file that only a program that pastes can read. The next copy takes its place. It is deleted after an hour at the next tidying up, and at once when the phone takes no more copies.
- **Now or not at all.** A text that is older than 10 minutes is left alone, so nobody finds something from this morning in the clipboard. It is on the page **Copied**.
- **A sensitive text does not arrive by itself.** The phone could not take it out again when its time is over.
- **The phone cannot see what it replaces.** The newer copy wins by the time of the text alone.
- **Android shows a small preview** at each text that arrives while the phone is unlocked, from Android 13 on. No app can turn that off.

## In the panel of the desktop app

A tab of the [panel](panel.md) shows the shared clipboard on top of any app. Enter copies the selected entry into the clipboard. On Windows and Linux it can also be pasted into the active program.

- **Pasting is off** until somebody turns on **Paste when chosen** and says yes to the system. The footer says **Paste** or **Copy** before the press.
- **The text is always in the clipboard first,** so what does not land is one Ctrl+V away. A sensitive text is only copied. A text that is pasted loses the line breaks at its end, so a command does not run before Enter.
- **A picture is loaded whole only after Enter.** Until then its row says so, and leaving the panel stops it, so nothing reaches the clipboard later. A picture cannot be pinned, because the hub keeps none longer than an hour.
- **It goes only into the window that was in front when the panel opened** (`src-tauri/src/panel/front/`). The app waits until every key is up, so a held Enter sends no message there. When anything changed since, nothing is pressed.
- **A terminal on Linux gets no keys,** because it wants Ctrl+Shift+V. The X server names the process of a window, and one that holds a terminal (`/dev/ptmx`) or that the app may not look at is only copied to. The app cannot see the terminal inside an editor when another process runs it.
- **A lock screen gets no keys.** On Windows it is another window. On X11 the old window stays the one in front, but the lock screen holds the keyboard. So the app holds the X server for a moment, looks at both, and presses.
- **A program that runs as administrator on Windows takes nothing,** and the system does not tell the app.
- **A Mac only copies.** The app in front stays there, so Cmd+V is enough.

- **The keys of the copied texts belong to other apps** until the clipboard is shared.
- **A pointer that rests** where the panel opens chooses nothing. A web view reports it as a move, and Enter would take the wrong text.
