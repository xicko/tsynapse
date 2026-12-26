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
| Android | Only with a press, because no app may read the clipboard in the background: in the share menu, in the menu of a marked text, on a tile or on the page **Copied** |

A program marks a text that nobody else should keep, with the marks of [nspasteboard.org](https://nspasteboard.org), of Windows or of KDE. Such a text is left alone, and the app sets the same marks for a sensitive text that it puts there.

## Sending from Android

## On an Android phone

Android lets no app read the clipboard in the background, but it lets one write. So a text leaves the phone only with a press, and one from another device arrives by itself.

- **In the share menu.** A text that another app shares with tsynapse can go to the **Clipboard**, beside the notes and the agents, while the shared clipboard is on. The title that a browser sends along stays out of it, so that a page arrives as its address. What looks like a secret is asked about, as on the page **Copied**.
- **In the menu of a marked text.** Most apps show **Copy to other devices** there (`ACTION_PROCESS_TEXT`). The phone gets the marked text itself and does not read the clipboard. Some apps draw a menu of their own and leave it out.
- **With a tile in the quick settings.** **Send what I copied** opens a small window, because only an app in front may read the clipboard, and a tile is none. The page **Copied** offers to add the tile. On a locked phone the press asks to unlock first.
- **Both are there only while the clipboard is shared.** They are switched off until the app hears from the hub that the clipboard is shared, with the first text that arrives or when somebody opens the app, and again when that ends or the phone uses another hub.
- **The window says what became of the text** and closes by itself (`clipboard/SendingActivity.kt`). It asks before it sends what the hub held back, and what an app on the phone marked as sensitive is not even sent to the hub before a yes. Nothing is kept for later.
- **The clipboard of the phone stays as it is.** The marked text goes to the other devices only. Android shows a preview at each write, which would cover the answer.

### What was copied elsewhere arrives

1. The phone reports `receivesCopies` with its facts. **Copy it to this phone, too** on the page **Copied** turns it off for one phone.
2. After a new copy the hub sends each phone of that person, except the one that sent it, a push message with nothing but `nudge: clipboard`.
3. The phone asks `GET /clips/latest` and puts the text into its clipboard (`clipboard/Arrivals.kt`). The first time it says so in a message.

- **Now or not at all.** The message lives for 10 minutes and a text that is older is left alone, so nobody finds something from this morning in the clipboard. What did not arrive is on the page **Copied**.
- **A sensitive text does not arrive by itself.** The phone could not take it out again when its time is over, because it cannot see whether something else was copied since. It is on the page **Copied**.
- **The phone cannot see what it replaces,** for the same reason. The newer copy wins, as on a computer, but here the hub goes by the time of the text alone.
- **From Android 13 on the system shows its own small preview** at each text that arrives while the phone is unlocked. An app cannot turn that off.
- **It needs Firebase,** like every message to the app. Without it a text is taken on the page **Copied**.

## The panel of the desktop app

A small window shows the copied texts on top of any app. Enter puts the chosen one into the clipboard.

- **Its keys belong to other apps** until the clipboard is shared.
- **On a Mac the app in front stays in front,** so the next Cmd+V goes where somebody was typing. The panel is an `NSPanel` and takes the keyboard without making tsynapse the active app.
- **A pointer that rests** where the panel opens chooses nothing. A web view reports it as a move, and Enter would take the wrong text.
- **On Wayland** no app can wait for keys or place its own window. There the entry in the menu opens the page **Copied**.
