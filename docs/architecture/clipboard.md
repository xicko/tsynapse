# One clipboard

A text that is shared on one device can be taken on every other one. It is off until somebody turns on **Share what I copy** on the page **Copied**, which is the setting `clipboardShared`.

## On the hub and in a terminal

- **The hub keeps what is not pinned in memory only** (`clipboard`), for one day, and for each login at most 200 of them and 4 MiB. The oldest give way. No table, log, event or push message has them. A restart of the hub empties the list, and so does turning the setting off, at once. What a device sends at that moment is refused.
- **`POST /clips`** takes a text of up to 100 KB. It refuses one that looks like a secret with the problem `urn:tsynapse:clip-held` and the kind, unless the request says `sensitive`. A sensitive text is forgotten after 10 minutes, no search finds it, and an app hides it and marks it as sensitive when it puts it into a clipboard.
- **`GET /clips/latest`** is what a device reads after the event `clipboard.updated`. The event has no data, because a clipboard belongs to one person.
- **The same text from anybody within a minute is an echo.** The hub answers with the clip that it has and tells nobody. So two devices that both watch their clipboard cannot send a text around for ever. Later it is a new copy, and the older entry goes.
- **A pinned text stays until somebody removes it.** `POST /clips/{clipId}/pin` writes a text of the list into the table `clip_pins`, at most 50 for each login, and the same text once. A text that looks like a secret or was sent as one is refused. `DELETE /clips/pins/{pinId}` deletes the row. `DELETE /clips` and turning the setting off leave the pins, and they can be read and removed while nothing is shared.
- **`tsyn copy` and `tsyn paste`** do the same in a terminal, also on a computer without a screen. They find the hub like `tsyn send`.

## On a computer with the app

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

## The panel of the desktop app

A small window shows the pins and the copied texts on top of any app. It searches while somebody types, and Enter puts the chosen text into the clipboard. `src-tauri/src/panel` opens and places it, and `features/panel` is its page.

- **Opening.** Shift+Cmd+C on a Mac and Alt+Shift+C elsewhere, or the keys chosen in the settings. On a Mac a left click on the icon in the menu bar opens it too, and a right click opens the menu. On Windows and Linux it is in the menu of the icon. It stands at the icon, or at the pointer when nobody knows where the icon is or a Mac hides it, and always on the free part of that screen.
- **The keys belong to other apps** until the hub says that the clipboard is shared. After a start the app goes by what the hub said last. A pause leaves them, because the panel is where the pause ends. All of this happens on the main thread, because the library waits for it with a lock in its hand.
- **On a Mac the app in front stays in front.** The panel is an `NSPanel` that takes the keyboard without making tsynapse the active app, so the next Cmd+V goes where somebody was typing. Its page is made without the wish for focus, because that wish would bring tsynapse forward. The page gets the keyboard each time the panel opens, because on a Mac it cannot take it by itself. The panel also opens while tsynapse is hidden with Cmd+H.
- **It hides** after a text was taken, with Escape, with a second press and when another window gets the keyboard. The page is closed an hour after the last use. Until then it listens to the hub, and it asks again when it opens.
- **A pointer that rests** where the panel opens chooses nothing. A web view reports it as a move, and Enter would take the text under it and not the newest one.
- **A pause** is the switch of this computer. **Ignore the next copy** passes over one change without reading it, and lasts until then, a pause or the end of the app.
- **On Wayland** no app can wait for keys or place its own window. There the entry in the menu opens the page **Copied**.

## What looks like a secret

This is decided in `secrecy`, before a text leaves the device. Its words and patterns are in `rules.json`, and `cases.json` says what each text has to be taken for. The rule for one-time codes is the one that keeps such messages out of summaries. A text is held when it is a short number alone, has the shape of a known key, is one word that mixes three of small letters, capitals, digits and signs, looks scrambled, or is a short message that names a password or a code. Addresses, paths, ids and commits are free.
