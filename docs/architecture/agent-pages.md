# The pages of agents

How the app shows a session and accepts messages. The server side is described in [agents.md](agents.md), the reasons in [agent-pages.md](../decisions/agent-pages.md) of the decisions. The code is in `apps/mobile/src/features/agents`.

- **A session opens at its end.** Every event, a new socket and the return from the background lead to the same request for what comes after the last known event. So nothing is missing, and nothing comes twice.
- **The memory stays small.** While the page follows the end it drops the oldest events, which load again on the way up. While the owner reads further up, nothing is dropped and new ones wait. The list asks for short steps, and an opened step loads its whole output.
- **Rows keep their place.** The key of a row never changes when something loads above it, when live text becomes a stored event, or when steps join.
- **How much of the work is shown** is one choice for all sessions, kept on the device (`shown-work.ts`): answers, steps or everything. It stands on top of the details of a session, and Ctrl+O or ⌘O goes to the next one. What waits for the owner, the step that a link leads to, an error and a question are always shown. In "everything" a step asks for its whole output only when its row stays in sight, because a quick look through a long session would load all of it.
- **The place stays when the choice changes.** The list says before the change which rows are in view. The first of them that is still there, or the row that holds it now, goes back to the same height. When its row is left out, the next text takes the place. Who was at the end stays at the end.
- **The message field never leaves the page.** Everything else gives way before it. First goes what waits above the field, then the conversation and a request share what is left. The project, the tasks and a running site fold into the line of the state before that (`room/folding-head.ts`).
- **What moves is told by the data and stops by itself.** Nothing turns that nobody sees, and with reduced motion only fades are left.
- **A draft is kept on the device** with its attachments and its key, until the hub has the message.
- **A shared text or file becomes a draft,** never a sent message.

**Speech** is converted to text on the phone, on Android from version 13 on, in English. The recording is written to a file, and the text is created from that file. The live words during the recording come from a second session of the same recognizer and are only a preview. Two sessions of the recognizer must never overlap. The recording and the text never leave the phone.

**Markdown** is parsed by our own parser, which can render text that is still being written. It delays what it cannot decide yet, such as the header of a table.

## The side panel

In a wide window the changes of a session, a terminal in its folder or a page of the agent open next to the conversation, one at a time. On a phone each is a separate page. Comments on changes are sent with the message field of the conversation.

## Two sessions side by side

A second session opens next to the current one from its menu, by dragging it from the list, or with Ctrl+click or Ctrl+Enter (⌘ on a Mac). Alt with an arrow switches the side (⌘⌥ on a Mac). This is available on the web and in the desktop app. The code is in `features/agents/sides`. Split terminals use the same view, `navigation/split`.

- **The address says all of it.** `show` and its neighbours are the side with the keyboard, as with one session. The other side stands in `left` or `right`, written the same way. So a link, the list and a narrow window need to know nothing of a second side.
- **Each side reads its own address** with `useShownItem`, so its panel, its place in the chat and its draft are its own. What comes late, such as a terminal that starts, opens in the side of its session.
- **The side that is touched gets the keyboard.** Its name is bold, the list changes this side, and what is pasted beside every field goes there.
- **A dragged session opens where it is let go**: in the half under the pointer, or in the place of the side that is there. Without room for two it opens as with a click. The browser does the dragging (`drag-session.web.tsx`, `drop-session.web.tsx`), and only with a mouse, since a finger that holds a row gets its menu. The frame that says where goes by itself when no more is heard of the drag, because a row that leaves the list in the meantime ends it without a word.
- **A hidden side stays and rests.** When two have no room beside each other, the list gives way first, and then only the side with the keyboard is seen. The other one counts as a page that is not in front: it has no live connection and asks for nothing. It comes back as it was.
- **In a narrow window** the session with the keyboard opens as a page of its own, and both sides are there again when the window grows.

## A session in a separate window

"Open in a new window" is in the menu of a session and in its details, in the desktop app and in a browser with a mouse. The window contains the whole app in a small size and starts with the session. The code is in `features/agents/window`, and `session_window.rs` in the desktop app.

- **Each session has at most one.** Opened again, it comes to the front as it is. Its title begins with the name of the session.
- **A new one covers no other.** On a Mac every window would open in the middle of the screen, so it steps aside the way AppKit does it (`session_window/cascade.rs`). Windows and Linux do that themselves.
- **The windows share what is stored.** A draft and the theme change in all of them at once (`storage/other-windows.web.ts`). So a message that was sent in one does not stand unsent in another.
- **The main window of the desktop app keeps its tasks:** it alone names the hub and takes files from the file manager. The menu speaks to it too, but the size, **Back**, loading again and closing belong to the window in front. The size counts for all of them. Whatever only one window may do asks `isOwnWindow()`.
- **A closed window is gone, with its memory.** The desktop app hides it at once and ends it when no file and no note is on its way any more. Opened before that, the same window comes back.
- **An update by itself waits for every window,** and there is no message about what stands in the one in front.
