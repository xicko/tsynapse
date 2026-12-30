# Shared clipboard

Text that is copied on one device can be pasted on every other one. This is off until somebody enables **Share clipboard** on the page **Copied**. The reasons are in [clipboard.md](../decisions/clipboard.md) of the decisions, and the security guarantees in [security.md](../security.md#what-is-stored).

- **The hub keeps text only in memory,** for a day, and sensitive text for 10 minutes. A restart or disabling the setting clears the list. Pinned text is stored in the database until it is unpinned.
- **A clipboard belongs to one login.** The event `clipboard.updated` contains no data, and devices fetch the text after it. (`TestNobodyElseSeesIt`)
- **Text that looks like a secret is held back** on a computer, for 10 minutes. The page there shows what kind of secret it is, and a press sends it as sensitive. A phone and a browser do not have the rules, so there the hub rejects the text. The rules are in `secrecy/rules.json`, and `cases.json` contains the expected result for each test text. (`TestSecretsStayUntilSomebodySendsThem`, `TestASecretStaysHereUntilTheOwnerSendsIt`)
- **The same text within a minute is an echo,** counted from the copy and again from each time that a device fetched it. Otherwise two devices that watch their clipboard would send it back and forth forever.
- **The newest copy wins.** Text from another device never replaces text that was copied later on this device.

## Pictures

**Pictures, too** on the page **Copied** shares copied pictures. It is off by default, because no rule can detect a password in a picture. (`TestCopiedPicturesAreSharedOnlyAfterTheOwnerTurnsThemOn`)

- **Only PNG and JPEG.** Use **Send to** for other files.
- **The hub keeps the last few in memory for an hour.** They are never written to its disk and cannot be pinned. Disabling the switch or a restart deletes them.
- **An app only gets pictures when it requests them** with `pictures=true`. Older versions, and `tsyn paste`, get the newest text as before.
- **The list shows thumbnails.** `/clips/{clipId}/thumbnail` has at most 320 pixels on each side and is created for the first request. The full picture is loaded after a press.
- **By default they are sent manually:** with **Send what I copied here**, or with Ctrl+V on the page in a browser.
- **New pictures, too** is a separate switch, off by default, so that an update never sends more than before. With it, a computer with the desktop app shares pictures like text, with the same exclusion markers, and copies pictures of other devices into its clipboard. Each computer shows a message when it starts to do this. The hub only offers a picture as the newest copy while the switch is on.
- **If a copy contains text and a picture,** such as cells of a table, only the text is shared. If that text cannot be read, nothing is shared, because it could not be checked for a password. If the clipboard contains a copied file, nothing is shared either. (`a_picture_stays_when_the_text_beside_it_cannot_be_read`, `a_file_and_a_clipboard_that_does_not_open_have_no_text_to_share`)
- **A picture that the page copies is not shared a second time.** The desktop app on the same computer sees it in the clipboard, too, in another encoding. So the page announces it with `copying=true`, and for a minute the hub compares what that device sends with it. It compares the pixels of the two thumbnails, because the encoded files always differ.
- **The app and `tsyn news` exchange pictures as base64 in a line,** never through a file. While the hub is offline, only the newest one is kept.

## Supported platforms

| Platform | How it works |
| --- | --- |
| macOS, Windows, Linux with X11 | The desktop app shares copies automatically, unless its own switch is off. The node cannot do it, because on Windows it runs outside of the desktop session |
| Linux with Wayland, and a Mac that asks for each access | Only manually. The app shows the reason |
| Terminal | `tsyn copy` and `tsyn paste` |
| Android | Text from other devices arrives automatically. Sending needs a press, because no app may read the clipboard in the background: in the share menu, in the text selection menu, with a tile or on the page **Copied**. On a rooted phone [copying is enough](#copying-is-enough-on-a-rooted-phone) |

Programs mark text that should not be stored, with the markers of [nspasteboard.org](https://nspasteboard.org), of Windows or of KDE. Such text is ignored, and the app sets the same markers for sensitive text that it copies. The app removes such text from the clipboard after 10 minutes, or earlier when the app quits.

## Sending from Android

- **The entry in the text selection menu and the tile are only available while the clipboard is shared.** The app enables and disables them when the hub reports a change.
- **The owner is asked for each app** until they select **Do not ask again for** this app, because every app can open the window behind the menu with its own text. **Ask again** in the settings revokes this. It is also revoked when that app is reinstalled, or for another hub.
- **Android only names an app that waits for a result,** as Chrome does and Firefox does not. For an unknown app the question appears every time.
- **Android truncates selected text at 100,000 characters** without notice. Such text is not sent.
- **A picture is sent with the tile, or with Clipboard in the share menu** when a single PNG or JPEG is shared. A picture that its app marked as private stays on the phone, because the list could not hide it. (`a picture that is private, too large or gone does not leave the phone`)
- **The clipboard of the phone does not change.** Android shows a preview after each write, which would cover the result.

## Copying is enough on a rooted phone

**Send from this phone** on the page **Copied** shares each copied text by itself. It is off by default, needs Android 12 or newer, and is only shown while [**Use root**](../security.md#root-on-android) is on.

- **Nothing runs while nobody copies.** Android gives its own shell the right to read the clipboard in the background. A command as this shell registers a listener of the app and ends. From then on Android itself calls the app for each copy.
- **One short command reads each copy.** It starts as root, gives root away before anything else, and reads as the shell. It looks at the marker for sensitive text first, and does not read a marked text. Several copies within 0.3 seconds are read once.
- **Only text is sent,** up to 100 KB. The hub rejects a one-time code or a key, as for every text from a phone, and the phone says nothing about it.
- **What arrived from another device is not sent back.** The app marks it in the clipboard, and does not start a command for it.
- **If the hub is not reachable, the phone retries** after 5 and 35 seconds, unless something else was copied in the meantime.
- **The app has to be alive to be called.** The access to notifications keeps it alive. When Android ended it, it registers again with its next start, and what was copied in between stays on the phone.
- **It ends** with the switch, with **Use root**, when the root app refuses a command, or with another hub. None of these turns it on again later, only the switch does. When the app is removed, Android drops the listener.
- **Two short messages appear for each copy.** Android says that **Shell** read the clipboard, and Magisk that tsynapse used root. The app hides neither. The settings of Android and of Magisk can.

## Arriving on Android

- **A push message without a text wakes the app,** and the app fetches the text from the hub. **Copy to this phone** disables this for one phone. Without Firebase nothing arrives automatically.
- **If the hub is not reachable, the phone retries** up to 5 times in the next 5 minutes, and immediately when Tailscale connects. A sleeping phone does it when it wakes up. After that it waits for the next message.
- **A picture is only fetched automatically with "New pictures, too",** and only on an unmetered network. Otherwise it is on the page **Copied** and is loaded after a press. When Wi-Fi ends during the download, the phone cancels it.
- **The phone keeps one picture,** the one in its clipboard, as a file that only a pasting app can read. The next copy replaces it. It is deleted at the next cleanup after an hour, and immediately when the phone stops receiving copies.
- **Old text is not copied.** Text that is older than 10 minutes is ignored, so that nobody finds something from this morning in the clipboard. It is still on the page **Copied**.
- **Sensitive text is not copied automatically.** The phone could not remove it from the clipboard when it expires.
- **The phone cannot read the clipboard before it writes.** Only the timestamps decide which copy is newer.
- **Android shows a small preview** for each text that arrives while the phone is unlocked, from Android 13 on. Apps cannot disable that.

## In the panel of the desktop app

A tab of the [panel](panel.md) shows the shared clipboard on top of any app. Enter copies the selected entry into the clipboard. On Windows and Linux it can also be pasted into the active program.

- **Pasting is off** until somebody enables **Paste when chosen** and confirms the system dialog. The footer shows **Paste** or **Copy** before the press.
- **The text is always copied into the clipboard first,** so if pasting fails, Ctrl+V still works. Sensitive text is only copied. Trailing line breaks are removed from pasted text, so that a command does not run before Enter.
- **The full picture is only loaded after Enter.** Its row shows this, and closing the panel cancels it, so that nothing reaches the clipboard later. Pictures cannot be pinned, because the hub keeps none longer than an hour.
- **It only pastes into the window that was active when the panel opened** (`src-tauri/src/panel/front/`). The app waits until all keys are released, so that a held Enter does not send a message there. If anything changed in the meantime, nothing is pasted.
- **Terminals on Linux are excluded,** because they need Ctrl+Shift+V. The X server names the process of a window. If that process has a terminal open (`/dev/ptmx`), or if the app may not inspect it, the text is only copied. The app cannot detect a terminal inside of an editor when another process runs it.
- **Lock screens are excluded.** On Windows the lock screen is another window. On X11 the old window stays active, but the lock screen grabs the keyboard. So the app grabs the X server for a moment, checks both, and then sends the keys.
- **A program that runs as administrator on Windows ignores the keys,** and the system does not tell the app.
- **On a Mac the text is only copied.** The active app stays active, so Cmd+V is enough.
- **The global shortcuts of the clipboard are not registered** until the clipboard is shared.
- **A pointer that does not move** never selects the entry under it when the panel opens. A web view reports it as a movement, and Enter would take the wrong text.
