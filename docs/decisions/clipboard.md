# Clipboard

What is shared between the clipboards of the devices, where it is kept, and what never travels.

| Decision | Why |
| --- | --- |
| What is copied stays in the memory of the hub, for a day, and never in the database | The nightly backup would keep every copied text for weeks. A restart that empties the list costs little, because a clipboard is about the last minutes |
| Copied pictures have a switch of their own, off at first | A text that looks like a password is held back. In a picture nobody sees one, and a screenshot often shows more than its owner thinks of |
| A copied picture is in the memory of the hub too, not in a file, and the limits are small: 5, 10 MB each, 20 MB together, an hour | A file would need a cleanup after a crash, and would be on a disk that somebody copies. Windows takes 4 MB for each picture, but the PNG of a large screen is often larger. The other pictures of tsynapse have 10 MB, too |
| An app asks for pictures with `pictures=true` | An older app would show an empty text and put it into the clipboard |
| Only a pinned text is in the database of the hub, and so in its backups | A pin is a press of the owner. It has to outlive a restart and be on every device. The app says so before the first pin, a secret cannot be pinned, and removing the pin deletes the row |
| Our own short list of rules finds secrets in a copied text (`secrecy`), not Betterleaks (`github.com/betterleaks/betterleaks` 2.0.3, MIT) | It looks for keys in source code and knows no one-time code and no password alone. It brings about 60 modules and 12 MB, and it does not run in Kotlin. The rules are one JSON file that a phone can read too |
| A text that looks like a secret is refused by the hub too, not only held on its device | The app in a browser and an older program do not know the rule. The refusal costs one more press and closes that gap |
| `clipboard-rs` 0.3.6 (MIT, December 2026) reads and follows the clipboard of a computer | It waits for the system on Windows and X11, compares a counter on macOS, and reads and writes formats of any name, which the marks need. `arboard` 3.7.0 cannot follow the clipboard and knows no other formats |
| The desktop app does not follow the clipboard on Wayland | There `clipboard-rs` reads the whole text twice a second, also what a password manager marks. `wayland-clipboard-listener` waits as it should, but it is under GPL-3.0 |
| One switch turns the shared clipboard on for all computers with the app, and each has its own switch to leave | The owner agreed to one clipboard, not to one for each computer. So that nobody is surprised, each computer says once that it takes part |
| On Android a text leaves the phone with a press, and no accessibility service or keyboard of our own reads the clipboard | Those are the ways around the rule that only the app in front reads it. A service for accessibility sees everything on the screen, and a keyboard everything that is typed. Neither is worth one press less |
| The menu of a marked text asks once for each app that sends, and not each time | Android lets every app open that window. A question for each text would make it slower than copying and opening tsynapse, and one for each app stops a text that nobody marked |
| The two ways into the menus of Android are off until the clipboard is shared | An entry in the menu of every app belongs there only for somebody who uses it |
| A push message without a text tells an Android phone that something was copied, and no connection stays open for it | Android stops an app in the background that keeps one open, and Google reads what a push message has in it. The phone asks the hub itself |
| A phone that did not reach the hub looks again a few times, each time after a longer wait. No job of Android waits for a VPN | Such a job begins when the VPN is there, but Tailscale often needs longer until something goes through. A phone whose Tailscale has root has no VPN at all |
| The page learns the kind of a text that was kept back, never the text. It is only in the memory of `tsyn news`, for 10 minutes | What must not leave the computer should be in as few places as possible. A press sends an id, and the program knows which text it means |
| `tauri-plugin-global-shortcut` 2.4.1 (MIT or Apache-2.0) waits for the keys, and is loaded when they are first wanted | It is Tauri's own and works on macOS, Windows and X11. On X11 it looks for keys 20 times a second, so a computer that shares nothing should not run it |
| Shift+Cmd+C and Alt+Shift+C are taken from other apps only while the clipboard is shared, and can be changed or left out | Some apps use the same keys, such as the Finder for the folder of the computer. Who does not use the panel should not notice it |
