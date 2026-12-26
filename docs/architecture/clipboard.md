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

A program marks a text that nobody else should keep, with the marks of [nspasteboard.org](https://nspasteboard.org), of Windows or of KDE. Such a text is left alone, and the app sets the same marks for a sensitive text that it puts there.

## The panel of the desktop app

A small window shows the copied texts on top of any app. Enter puts the chosen one into the clipboard.

- **Its keys belong to other apps** until the clipboard is shared.
- **On a Mac the app in front stays in front,** so the next Cmd+V goes where somebody was typing. The panel is an `NSPanel` and takes the keyboard without making tsynapse the active app.
- **A pointer that rests** where the panel opens chooses nothing. A web view reports it as a move, and Enter would take the wrong text.
- **On Wayland** no app can wait for keys or place its own window. There the entry in the menu opens the page **Copied**.
