# Desktop app

What would do harm on one of the three systems when somebody changed it by mistake.

| Decision | Why |
| --- | --- |
| The app starts the node itself, without Tauri's shell plugin | The plugin would give the page a command that starts programs. The node also has to end when the app is killed |
| Nothing that must go on lives in the page. Messages come from `tsyn news` and files leave with `tsyn deliver`, two programs beside the node | Before macOS 14 the system stops a page a few minutes after its window is hidden. As a part of the node, a switch for messages would restart it and end its terminals |
| `tsyn` for macOS 12 is built from `server/monterey/go.mod`, with Go 1.26 and an older Tailscale library | Programs made with Go 1.27 need macOS 13. Until when this holds is in [macos-12.md](../macos-12.md) |
| On a Mac at most 20 messages wait for a click | Each one holds a thread, and a computer that is alone for a week collects hundreds |
| The page is closed 10 minutes after its window was hidden, but not while it holds typed text, an upload or a download | The page takes most of the memory. Only the page has the file of an upload, so closing it would lose that |
| "Quit" in the menu of a Mac is an entry of the app, and so is "Close" | The ones of the system ask nobody: one press would end agents, terminals and transfers, or close the window instead of a tab |
| On a Mac AppKit places the panel and remembers the main window, not Tauri (2.13) or `tauri-plugin-window-state` (2.5.1) | They mix pixels and points. With a sharp screen and a second one beside it, the panel opened on the wrong screen and the window came back at half its size (plugins-workspace#3521) |
| The place of a session's window is not remembered | `tauri-plugin-window-state` keeps an entry for each name, so every session would leave one forever |
| The panel has keys only on a Mac. On Windows and Linux there are none until somebody chooses them | On Windows Ctrl+Alt types letters on many keyboards. On X11 the library looks for keys 20 times a second |
