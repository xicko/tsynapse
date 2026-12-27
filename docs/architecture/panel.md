# The panel of the desktop app

A small window that opens from the tray icon of tsynapse, on top of any app. It has two tabs: **Now** shows requests of agents, new messages, active agents, usage limits and devices. **Copied** shows the [shared clipboard](clipboard.md). The reasons are in [desktop.md](../decisions/desktop.md) of the decisions.

- **It is one page of the app,** `/panel`, in a window of its own (`src-tauri/src/panel/`). It is drawn with the same cards, rows and pages as the big window.
- **What opens it says which part.** On a Mac a click on the icon opens **Now**, elsewhere it opens the big window, and the entry **Open the panel** opens **Now**. The entry **Copied texts** opens **Copied**. Each part can have keys of its own, which are chosen in the settings. The same press again closes it.
- **A new request is there at once.** The first one that nobody looked at opens with the panel, on the [page of the request](../security-of-agents.md#requests). After **Back** it waits in the list.
- **Of the agents at work the first ones have a line,** so that the limits stay in sight. The last line says how many more there are and opens **Agents**. Requests are never cut.
- **A chat has a line** while its last message is from another device and was not read on this computer. A press opens it in the big window, where it counts as read.
- **A device has a line** when it is on, when its battery is known, or when it can be woken. The others are counted in the last line, which opens **Devices**.
- **Each part says how it stands.** Limits and devices that take long have a line in their place, and the devices wait for the limits above them, so nothing moves under the pointer. What failed is named at the top. The panel has no header, so a line of its own says when the hub is away and how old the page is.
- **Everything else opens in the big window.** `navigation/elsewhere.ts` hands it over, so a row does not know where it is shown.
- **On a Mac the app in front stays in front,** so the next Cmd+V goes where somebody was typing. The panel is an `NSPanel` and takes the keyboard without making tsynapse the active app. Elsewhere the panel takes the focus, and [pasting](clipboard.md#in-the-panel-of-the-desktop-app) gives it back.
- **On Wayland** no app can place its own window. There the entries in the menu open the pages **Agents** and **Copied**.

## While it is closed

- **It has no connection to the hub** and asks for nothing. How many requests wait comes from `tsyn news`. A Mac shows it beside the icon, the others in its menu.
- **The page stays for 10 minutes,** so that it opens at once the next time. Then it is closed and its memory is free.
- **The limits are what the hub knows.** The panel asks the computers only while it is open and the values are older than 15 minutes, because each of them starts its agents for that.
- **A typed answer keeps the page,** also behind the other part.
