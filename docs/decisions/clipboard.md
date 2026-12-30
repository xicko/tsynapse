# Shared clipboard

What would send a secret away, lose a copy or type into the wrong window when somebody changed it by mistake. What is kept and for how long is in [clipboard.md](../architecture/clipboard.md) of the architecture.

## What is shared

| Decision | Why |
| --- | --- |
| Copies stay in the memory of the hub and never go into the database or a file. Only a pinned text does | The nightly backup would keep every copied text for weeks |
| Pictures have a switch of their own, and sending them without a press another one. Both are off at first | No rule finds a password in a picture. Whoever allowed pictures by hand did not agree to every screenshot |
| An app asks for pictures with `pictures=true` | An older app would show an empty text and put it into the clipboard |
| Whether a picture came back in another encoding is detected by its look, on the small pictures of the hub | By the size alone the next screenshot of the same screen would be lost silently. Two readers of a JPEG do not give exactly the same points |
| A text that looks like a secret is refused by the hub too, not only held back on its device | The app in a browser and an older program do not know the rules |
| Our own list of rules finds secrets (`secrecy`), not Betterleaks (2.0.3) | That one looks for keys in source code. It knows no one-time code and no password alone, and does not run in Kotlin |

## Computers

| Decision | Why |
| --- | --- |
| The desktop app does not follow the clipboard on Wayland | There `clipboard-rs` (0.3.6) reads the whole text twice a second, also what a password manager marks. `wayland-clipboard-listener` is under GPL-3.0 |
| GTK reads pictures on X11, and `clipboard-win` with `image` on Windows, not `clipboard-rs` (0.3.6) | On X11 it stops after half a second, too short for 3 MB. On Windows it cannot read every plain screenshot, and it loses our mark when it writes |
| `winsafe` and `x11rb` press the keys to paste, not `enigo` (0.6.1) | `enigo` does not know which window is in front, so a text could land in another one |
| Pasting from the panel is off until it is confirmed in a system dialog, for one hub | A text that goes into an open terminal can do what a shell can, and the texts come from every device |
| A terminal on Linux is known by the `/dev/ptmx` that its process holds, not by its name | A list of names is never complete, and a window can give itself another name |
| On a Mac the panel only copies | macOS knows an app without a certificate only by its content, so it would forget the permission for **Accessibility** with each update |
| The library for the keys (`tauri-plugin-global-shortcut` 2.4.1) is loaded only when they are wanted | On X11 it looks for keys 20 times a second |

## Android

| Decision | Why |
| --- | --- |
| Without root, a text leaves the phone with a press. No accessibility service and no keyboard of ours reads the clipboard | A service for accessibility sees everything on the screen, and a keyboard everything that is typed |
| With root, the shell of Android registers a listener of the app and reads each copy, and no process of ours waits for copies | Android gives the right to read in the background (`READ_CLIPBOARD_IN_BACKGROUND`) only to its own parts and its shell, and root cannot grant it to an app. A process that waits would cost memory all day |
| The message of Android for each copy stays, although another account such as the one of the system interface would avoid it | It is there so that nobody reads the clipboard unseen |
| The entry in the menu of a marked text asks for each app that sends | Android lets every app open that window with a text that nobody marked |
| A push message without a text says that something was copied | Google reads what a push message has in it |
| A picture is loaded before it goes into the clipboard, not at the moment of pasting | Keyboards with a list of copies, and the preview of Android, read each picture at once, also on mobile data |
| A phone that did not reach the hub tries again by time. No job of Android waits for a VPN | Such a job begins before anything goes through Tailscale. A phone whose Tailscale has root has no VPN at all |
