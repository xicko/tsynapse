# The panel of the desktop app

A small window opens beside the icon of tsynapse, on top of any app. It has two parts: **Now** shows what agents ask and who works, **Copied** the [copied texts](clipboard.md). The reasons are in [desktop.md](../decisions/desktop.md) of the decisions.

- **It is one page of the app,** `/panel`, in a window of its own (`src-tauri/src/panel/`). It is drawn with the same cards, rows and pages as the big window.
- **What opens it says which part.** On a Mac a click on the icon opens **Now**. The keys of the clipboard and the entry **Copied texts** open **Copied**. The same press again closes it.
- **A new request is there at once.** The first one that nobody looked at opens with the panel, on the [page of the request](../security-of-agents.md#requests). After **Back** it waits in the list.
- **Everything else opens in the big window.** `navigation/elsewhere.ts` hands it over, so a row does not know where it is shown.
- **On a Mac the app in front stays in front,** so the next Cmd+V goes where somebody was typing. The panel is an `NSPanel` and takes the keyboard without making tsynapse the active app.
- **On Wayland** no app can place its own window. There the entries in the menu open the pages **Agents** and **Copied**.

## While it is closed

- **It has no connection to the hub** and asks for nothing. The number beside the icon comes from `tsyn news`.
- **The page stays for 10 minutes,** so that it opens at once the next time. Then it is closed and its memory is free.
- **A typed answer keeps the page,** also behind the other part.
