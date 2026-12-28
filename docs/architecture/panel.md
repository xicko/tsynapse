# The panel of the desktop app

A small window that opens from the tray icon of tsynapse, on top of any app. It has two tabs: **Now** shows requests of agents, new messages, active agents, usage limits and devices. **Copied** shows the [shared clipboard](clipboard.md). The reasons are in [desktop.md](../decisions/desktop.md) of the decisions.

- **It is a page of the app,** `/panel`, in a separate window (`src-tauri/src/panel/`). It uses the same cards, rows and pages as the main window.
- **How it is opened selects the tab.** On a Mac a click on the icon opens **Now**. On other systems it opens the main window, and the menu item **Open the panel** opens **Now**. The menu item **Copied texts** opens **Copied**. Each tab can have its own global shortcut, which is set in the settings. The same shortcut closes the panel.
- **A new request is shown immediately.** The panel opens with the first unseen request, on the [page of the request](../security-of-agents.md#requests). After **Back** it stays in the list.
- **Only the first active agents have a row,** so that the limits stay visible. The last row shows how many more there are and opens **Agents**. Requests are never cut.
- **A chat has a row** while its last message is from another device and unread on this computer. A click opens it in the main window, where it is marked as read.
- **A device has a row** if it is online, if its battery level is known, or if it can be woken. The last row counts the others and opens **Devices**.
- **Each section shows its loading state.** Limits and devices show a placeholder while they load, and the devices wait for the limits above them, so that nothing moves under the pointer. Errors are shown at the top. The panel has no header, so a separate line says when the hub is offline and how old the data is.
- **Everything else opens in the main window.** `navigation/elsewhere.ts` does this, so a row does not need to know where it is shown.
- **On a Mac the active app stays active,** so the next Cmd+V goes to the field where the user was typing. The panel is an `NSPanel` and receives keyboard input without activating tsynapse. On other systems the panel takes the focus, and [pasting](clipboard.md#in-the-panel-of-the-desktop-app) returns it.
- **On Wayland** an app cannot position its own window. There the menu items open the pages **Agents** and **Copied**.

## While it is closed

- **It has no connection to the hub** and sends no requests. The number of waiting requests comes from `tsyn news`. On a Mac it is a badge of the icon, on other systems it is in its menu.
- **The page stays loaded for 10 minutes,** so that it opens quickly the next time. Then it is closed to free its memory.
- **Usage limits come from the cache of the hub.** The panel only asks the computers while it is open and the values are older than 15 minutes, because each computer has to start its agents for that.
- **Unsent text keeps the page loaded,** also on the other tab.
