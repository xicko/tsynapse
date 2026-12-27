# Shared clipboard

Text that is copied on one device can be pasted on every other one. This is off until somebody enables **Share clipboard** on the page **Copied**. The reasons are in [clipboard.md](../decisions/clipboard.md) of the decisions, and the security guarantees in [security.md](../security.md#what-is-stored).

- **The hub keeps text only in memory,** for a day. A restart or disabling the setting clears the list. Pinned text is stored in the database until it is unpinned.
- **A clipboard belongs to one login.** The event `clipboard.updated` contains no data, and devices fetch the text after it.
- **Text that looks like a secret is held back** on the device where it was copied, and the hub rejects it, too. The rules are in `secrecy/rules.json`, and `cases.json` contains the expected result for each test text.
- **The same text within a minute is an echo,** counted from the copy and again from each time that a device fetched it. Otherwise two devices that watch their clipboard would send it back and forth forever.
- **The newest copy wins.** Text from another device never replaces text that was copied later on this device.

## Pictures

**Pictures, too** on the page **Copied** shares copied pictures. It is off by default, because no rule can detect a password in a picture.

- **PNG and JPEG, at most 10 MB and 40 million pixels.** Use **Send to** for other files.
- **The hub keeps the last 5 in memory for an hour,** and at most 20 MB in total. They are never written to its disk and cannot be pinned. Disabling the switch or a restart deletes them.
- **An app only gets pictures when it requests them** with `pictures=true`. Older versions, and `tsyn paste`, get the newest text as before.
- **The list shows thumbnails.** `/clips/{clipId}/thumbnail` has at most 320 pixels on each side and is created for the first request. The full picture is loaded after a press.
- **By default they are sent manually:** with **Send what I copied here**, or with Ctrl+V on the page in a browser.
- **New pictures, too** is a separate switch, off by default, so that an update never sends more than before. With it, a computer with the desktop app shares pictures like text, with the same exclusion markers, and copies pictures of other devices into its clipboard. Each computer shows a message when it starts to do this. The hub only offers a picture as the newest copy while the switch is on.
- **If a copy contains text and a picture,** such as cells of a table, only the text is shared. If that text cannot be read, nothing is shared, because it could not be checked for a password. The icon of a copied file is not shared.
- **A picture that the page copies into the clipboard comes back in another encoding** if the desktop app runs there, too. The page requests it with `copying=true`, and for a minute the hub compares it with what that device sends. Two pictures are the same if no pixel of their thumbnails differs by more than 12 of 255. Another encoding causes a difference of up to 10, one changed letter 15 and more.
- **The app and `tsyn news` exchange pictures as base64 in a line,** never through a file. While the hub is offline, only the newest one is kept.

## Supported platforms

| Platform | How it works |
| --- | --- |
| macOS, Windows, Linux with X11 | The desktop app shares copies automatically. The node cannot do it, because on Windows it runs outside of the desktop session |
| Linux with Wayland, and a Mac that asks for each access | Only manually. The app shows the reason |
| Terminal | `tsyn copy` and `tsyn paste` |
| Android | Text from other devices arrives automatically. Sending needs a press, because no app may read the clipboard in the background: in the share menu, in the text selection menu, with a tile or on the page **Copied** |

Programs mark text that should not be stored, with the markers of [nspasteboard.org](https://nspasteboard.org), of Windows or of KDE. Such text is ignored, and the app sets the same markers for sensitive text that it copies. The app removes such text from the clipboard after 10 minutes, or earlier when the app quits.

## Sending from Android

- **The menu of a marked text and the tile are there only while the clipboard is shared.** The app switches them on and off when it hears from the hub.
- **Another app is asked about once,** because every app can open the window behind the menu with a text of its own. The yes ends with **Ask again** in the settings, when that app is installed again, and with another hub.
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

- **Pasting is off** until somebody enables **Paste when chosen** and confirms the system dialog. The footer shows **Paste** or **Copy** before the press.
- **The text is always copied into the clipboard first,** so if pasting fails, Ctrl+V still works. Sensitive text is only copied. Trailing line breaks are removed from pasted text, so that a command does not run before Enter.
- **The full picture is only loaded after Enter.** Its row shows this, and closing the panel cancels it, so that nothing reaches the clipboard later. Pictures cannot be pinned, because the hub keeps none longer than an hour.
- **It only pastes into the window that was active when the panel opened** (`src-tauri/src/panel/front/`). The app waits until all keys are released, so that a held Enter does not send a message there. If a key stays down for 2 seconds, another window becomes active, or the clipboard changes, nothing is pasted.
- **Terminals on Linux are excluded,** because they need Ctrl+Shift+V. The X server names the process of a window. If that process has a terminal open (`/dev/ptmx`), or if the app may not inspect it, the text is only copied. The app cannot detect a terminal inside of an editor when another process runs it.
- **Lock screens are excluded.** On Windows the lock screen is another window. On X11 the old window stays active, but the lock screen grabs the keyboard. So the app grabs the X server for a moment, checks both, and then sends the keys.
- **A program that runs as administrator on Windows ignores the keys,** and the system does not tell the app.
- **On a Mac the text is only copied.** The active app stays active, so Cmd+V is enough.
- **The global shortcuts of the clipboard are not registered** until the clipboard is shared.
- **A pointer that does not move** never selects the entry under it when the panel opens. A web view reports it as a movement, and Enter would take the wrong text.
