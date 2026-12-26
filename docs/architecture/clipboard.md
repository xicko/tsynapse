# One clipboard

A text that is shared on one device can be taken on every other one. It is off until somebody turns on **Share what I copy** on the page **Copied**. The reasons are in [clipboard.md](../decisions/clipboard.md) of the decisions, and the promises in [security.md](../security.md#what-is-stored).

- **The hub keeps a text in memory only,** for a day. A restart empties the list, and so does turning the setting off. A pinned text is in the database until somebody removes the pin.
- **A clipboard belongs to one login.** The event `clipboard.updated` has no data, and devices read the text after it.
- **What looks like a secret is held back** on the device that copied it, and the hub refuses it, too. The rules are `secrecy/rules.json`, and `cases.json` says what each text has to be taken for.
- **The same text within a minute is an echo.** Otherwise two devices that watch their clipboard would send it around for ever.
- **The newer copy wins.** A text of another device never replaces one that was copied here later.

## Where it works

| Where | How |
| --- | --- |
| macOS, Windows, Linux with X11 | The desktop app shares what is copied by itself. The node cannot do it, because on Windows it runs without the desktop of the user |
| Linux with Wayland, and a Mac that asks before each reading | Only by hand. The app says why |
| A terminal | `tsyn copy` and `tsyn paste` |
| Android | Only with a press, because no app may read the clipboard in the background |

The desktop app shares what is copied by itself, on macOS, Windows and Linux with X11. The node cannot do it, because on Windows it runs without the desktop of the user.

- **Two switches.** Nothing is read before **Share what I copy** is on. Then every computer with the app takes part, and each says so once in a message. **Share the clipboard of this computer** in the settings of the app turns one of them off.
- **The way of a text.** `src-tauri/src/clipboard` waits until the system says that something was copied, looks at the marks, and reads the text only when none of them forbids it. It passes the text to `tsyn news` as a line on its input. `node/news` checks it with `secrecy` and sends it. A text of another device comes back as a line on the output, and the app puts it into the clipboard.
- **Marks.** A text that its program marks as secret, passing or made by a machine is left alone, with the marks of [nspasteboard.org](https://nspasteboard.org), of Windows and of KDE. So are files and what a Mac gets from an iPhone nearby. The app marks what it puts there with `com.xicko.tsynapse.clip`, so it does not come back, and gives a sensitive text the same marks as a password manager does.
- **The newer copy wins.** A text of another device does not replace one that was copied here later, and one that is older than 10 minutes replaces nothing. A sensitive one leaves the clipboard when its time is over, unless something else was copied since.
- **Kept here.** A text that looks like a secret stays in the memory of `tsyn news` for 10 minutes. The app learns only its kind. A message and the page **Copied** say so, and **Send this one** sends it as sensitive.
- **Without the hub** the last 20 texts of 10 minutes wait in memory and then go out in order.
- **Where it does not work, the app says why:** on a Mac that asks before each reading, and on Linux with Wayland. There `tsyn copy`, `tsyn paste` and the page **Copied** do it.

## On an Android phone

Android lets no app read the clipboard in the background. So a text leaves the phone only with a press.

- **In the share menu.** A text that another app shares with tsynapse can go to the **Clipboard**, beside the notes and the agents, while the shared clipboard is on. The title that a browser sends along stays out of it, so that a page arrives as its address. What looks like a secret is asked about, as on the page **Copied**.
- **In the menu of a marked text.** Most apps show **Copy to other devices** there (`ACTION_PROCESS_TEXT`). The phone gets the marked text itself and does not read the clipboard. Some apps draw a menu of their own and leave it out.
- **An app is asked about once** (`clipboard/TrustedApps.kt`), because every app can open this window with a text of its own. The window names the app, shows the beginning of the text and waits for **Send**. With the mark at **Do not ask again** the next text of that app goes without a press. The settings list these apps under **Apps That Send Without Asking**, and each can be taken back there. An app that was removed and installed again is asked about again, and all of them are after a change of the hub.
- **An app without a name is asked about every time.** Android names only an app that waits for an answer from the window, as Chrome and the text fields of Android do. Firefox does not wait. A name that another app passed on (`FLAG_ACTIVITY_FORWARD_RESULT`) counts as none.
- **A text that was cut on the way is not sent.** Android and Chrome pass on at most 100,000 characters, and say nothing when there were more. The window and the share menu say it and leave the clipboard alone.
- **With a tile in the quick settings.** **Send what I copied** opens a small window, because only an app in front may read the clipboard, and a tile is none. The page **Copied** offers to add the tile. On a locked phone the press asks to unlock first.
- **Both are there only while the clipboard is shared.** They are switched off in the app until it hears from the hub that the clipboard is shared, and again when that ends or the phone uses another hub.
- **The window says what became of the text** and closes by itself (`clipboard/SendingActivity.kt`). It asks before it sends what the hub held back, and what an app on the phone marked as sensitive is not even sent to the hub before a yes. A question that is left without an answer is gone, so a later yes never sends an older text. Nothing is kept for later.
- **The clipboard of the phone stays as it is.** The marked text goes to the other devices only. Android shows a preview at each write, which would cover the answer.

## The panel of the desktop app

A small window shows the copied texts on top of any app. Enter puts the chosen one into the clipboard.

- **Its keys belong to other apps** until the clipboard is shared.
- **On a Mac the app in front stays in front,** so the next Cmd+V goes where somebody was typing. The panel is an `NSPanel` and takes the keyboard without making tsynapse the active app.
- **A pointer that rests** where the panel opens chooses nothing. A web view reports it as a move, and Enter would take the wrong text.
- **On Wayland** no app can wait for keys or place its own window. There the entry in the menu opens the page **Copied**.
