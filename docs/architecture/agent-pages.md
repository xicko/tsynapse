# The pages of agents

How the app shows a session and accepts messages. The server side is described in [agents.md](agents.md), the reasons in [agent-pages.md](../decisions/agent-pages.md) of the decisions. The code is in `apps/mobile/src/features/agents`.

- **A session opens at its end.** Every event, a new socket and the return from the background trigger the same request for everything after the last known event. So nothing is missing or duplicated.
- **Memory use is bounded.** While the page follows the end, it drops the oldest events, which load again when the user scrolls up. While the user reads further up, nothing is dropped and new events wait. The list requests shortened steps, and an expanded step loads its full output.
- **Rows keep their position.** The key of a row never changes when older rows load, when live text becomes a stored event, or when steps are grouped.
- **The level of detail** is one setting for all sessions, stored on the device (`shown-work.ts`): answers, steps or everything. It is at the top of the details of a session, and Ctrl+O or ⌘O switches to the next level. Requests, the step that a link points to, errors and questions are always shown. In "everything" the full output of a step is only requested if its row stays visible, because scrolling through a long session would load all of it.
- **The scroll position stays when the level changes.** The list records which rows are visible before the change. The first of them that still exists, or the row that contains it now, returns to the same height. If its row is hidden, the next text is used. A user at the end stays at the end.
- **The message field is always visible.** Everything else gets smaller before it does. The queue above the field shrinks first, then the conversation and an open request share the remaining height. The project, the goal, the loops and the tasks are in the details of the session, and the title says how many tasks are done (`sessions/session-head.tsx`). A press on the title opens the details. Only a session whose worktree was removed has no message field.
- **One line above the field names what is there:** messages that wait, planned prompts, a phone in use, local addresses and the number of changed files (`glances/use-glances.tsx`). A press opens the entry above the line, one at a time, and the changed files open their page. Only what needs an answer or a decision is a card: a request, a computer that is not connected, a queue that is on hold, and that everything is allowed.
- **Stop and send share one place** (`sessions/send-or-stop.tsx`). Without text it stops the turn. With text it sends into the running turn, and the arrow beside it opens a menu that sends after the turn or later, or stops the turn. The place has the same width in both states, so nothing beside it moves. Directly after a change a press on stop does not count, because it can be the second press on send.
- **At a keyboard Enter sends,** Alt+Enter (⌥↵ on a Mac) sends after the turn, and Shift+Enter begins a new line, also while suggestions are open. Escape in the field stops the turn. An open list of suggestions gets every key without Ctrl, ⌘ or Shift first. In every other field of several lines, such as the one for a new agent, an answer or the chat, Enter begins a new line, and Ctrl+Enter or ⌘↵ sends. That pair sends in the message field too. On a phone, Enter is always a new line.
- **Ctrl+J begins a new line too,** as in a terminal, in every field of several lines. It does so in browsers on a Mac and in the desktop app. In other browsers Ctrl+J opens the downloads, so it stays theirs (`new-line.web.ts` in `packages/ui`). The menu beside send has the new line with its keys, and the list of shortcuts shows only the keys that count on this computer.
- **A field grows smoothly with its text** in a browser and in the desktop app. Its height moves to the new line, the caret stays visible. The height changes at once with reduced motion, and where the new line is past the edge of the page, because the browser scrolls to it then (`smooth-field.ts` in `packages/ui`).
- **Animations are driven by data and stop automatically.** Nothing animates outside of the viewport, and with reduced motion only fades are left.
- **A draft is stored on the device** with its attachments and its key, until the hub has the message.
- **Shared text or files become a draft,** never a sent message.

**Speech** is converted to text on the phone, only in English, and on Android from version 13 on. The recording is written to a file, and the text is created from that file. The live words during the recording come from a second session of the same recognizer and are only a preview. Two sessions of the recognizer must never overlap. The recording and the text never leave the phone. (`only the recognizer on the phone hears it, in English`)

**An answer is read aloud** by a voice of the device, one answer at a time (`features/agents/aloud`). The language is found from the text on the device, without code and without the English words between those of another script. It ends when the page is left, the app locks, somebody speaks to an agent, or another app takes the sound, as a call does. On a phone it also ends when the app is left. In a browser and in the desktop app it goes on behind other windows. The screen stays on meanwhile. Nothing runs when nothing is read.

**Markdown** is parsed by our own parser, which can render text that is still being written. It delays what it cannot decide yet, such as the header of a table.

## The side panel

In a wide window the changes of a session, a terminal in its folder or a page of the agent open next to the conversation, one at a time. On a phone each is a separate page. Comments on changes are sent with the message field of the conversation.

## Two sessions side by side

A second session opens next to the current one from its menu, by dragging it from the list, or with Ctrl+click or Ctrl+Enter (⌘ on a Mac). Alt with an arrow switches the side (⌘⌥ on a Mac). This is available on the web and in the desktop app. The code is in `features/agents/sides`. Split terminals use the same view, `navigation/split`.

- **The URL contains the complete state.** `show` and the related parameters are the side with the keyboard focus, as for one session. The other side is in `left` or `right`, in the same format. So links, the list and a narrow window do not need to know about a second side.
- **Each side reads its own part of the URL** with `useShownItem`, so it has its own panel, position and draft. Something that opens later, such as a terminal that is starting, opens in the side of its session.
- **A click or touch moves the focus to that side.** Its name is bold, the list changes this side, and content that is pasted outside of a field goes there.
- **A dragged session opens where it is dropped:** in the half under the pointer, or instead of the session that is there. If there is no space for two, it opens as with a click. This uses the drag and drop of the browser (`drag-session.web.tsx`, `drop-session.web.tsx`), and only with a mouse, since a long press opens the menu of a row. The drop indicator disappears automatically when drag events stop, because a row that is removed from the list during the drag ends it without an event.
- **A hidden side is suspended.** If there is not enough space for both, the list shrinks first, and then only the side with the focus is visible. The other one behaves like a page in the background: it has no live connection and sends no requests. It returns in the same state.
- **In a narrow window** the session with the focus opens as a separate page, and both sides return when the window grows.

## A session in a separate window

"Open in a new window" is in the menu of a session and in its details, in the desktop app and in a browser with a mouse. The window contains the whole app in a small size and starts with the session. The code is in `features/agents/window`, and `session_window.rs` in the desktop app.

- **Each session has at most one window.** Opening it again brings the existing one to the front. Its title starts with the name of the session.
- **New windows are cascaded.** On a Mac every window would open in the center of the screen, so the app uses the offset of AppKit (`session_window/cascade.rs`). Windows and Linux do this themselves.
- **The windows share their storage.** Drafts and the theme change in all of them immediately (`storage/other-windows.web.ts`). So a message that was sent in one window does not appear as a draft in another.
- **Only the main window of the desktop app** configures the hub and accepts files from the file manager. The menu controls it, too, but zoom, **Back**, reloading and closing apply to the active window. The zoom level is the same for all windows. Code that must only run in one window checks `isOwnWindow()`.
- **A closed window releases its memory.** The desktop app hides it immediately and destroys it when no file and no message is being sent any more. If it is opened again before that, the same window returns.
- **An automatic update waits for every window,** and a message about the session of the active window is not shown.
