# The pages of agents

How the app shows a session, keeps its memory small and takes messages. The other side is in [agents.md](agents.md).

The app uploads a picture as soon as it is attached (`features/agents/attachments`), so the prompt itself is short. Before that the device makes it smaller: at most 2,000 pixels on the longer side, photos and HEIC as JPEG. A phone uses `expo-image-manipulator`, a browser its canvas. A message cannot be sent while one of its attachments is still on its way or has failed. The draft remembers what is attached. After the page was closed, a phone goes on from its copy, and a browser asks for a file again that had not arrived. When the hub no longer has an attachment of an old draft, the app uploads its copy again before the next try.

The app opens a session at its end: it reads `lastSequence` and asks for the 50 events before it, then only for what comes after the last event it has. Every event, a new socket and the return from the background lead to the same request, so nothing is missing and nothing comes twice. What is older loads when the owner scrolls up. While the socket is away the app asks every few seconds.

While an agent works and its page is in front, the app also has the live socket open. A message that is being written is the last row of the page. When its stored event arrives, the event takes that row, with the same key and in the same drawing, whether `done` came before or after it. If the connection was lost, the event is found by its text. Text that arrives in bursts is shown over about a quarter of a second, word by word. What the agent thinks is one line that can be opened, and the last six lines of a command show below it.

Steps that follow each other are one row (`sessions/timeline-rows.ts`). A row has the number of its first event as its key, or the number where its page starts. A page that loads on the way up therefore never becomes a part of the rows below it, and the reader stays in place. Each page and the line "Since you looked" begin a new row for the same reason. A long answer is several rows, so a phone draws only what is near.

"Quote" below an answer (`features/agents/text/quote`) opens a sheet with its paragraphs, its list items and its code. One press puts a part into the message field as a Markdown quote, below what is already typed there. In a browser the marked text is quoted at once, without the sheet.

A helper is one row of its own (`features/agents/helpers`), with its newest step, the number of its steps and its time. The app asks for helpers that changed after the last `revision` it has, so a session with hundreds of helpers costs one small answer for each change. A press opens the page of the helper, which uses the same list, the same rows and the same way to load as the session. A prompt in it is drawn as a task from the agent, never as a message of the owner. The line at the end of the session says how many helpers work, also between two turns.

Below an answer the app offers to go on from it in a new session (`features/agents/forks`), when the turn is over and `offers` names it: at the newest answer while the agent rests, and at each `forkable` one with `fork_earlier`. A button that was shown and is no longer offered dims in its place, because its row would close a moment before the next message opens. The sheet asks the computer when it opens. A first message that was not sent stays as a draft of that answer, and a second try carries the same `Idempotency-Key`. The new session links to the answer at its start, the old one to the new session below the answer, and both in their details. How the hub does it is in [agents.md](agents.md#sessions).

What moves on the page of an agent is told by its data and stops by itself:

- **One sign for a state.** `StateRing` in `packages/ui` turns while something works, closes when it ends and gets a check, a cross or a square in the same drawing. Rings that turn at the same time turn in step. After a second and a half it is a plain picture.
- **Words and numbers roll in their line** (`RollingText`). The new text is in the line at once, for a screen reader and for the layout. Only pictures of the old and the new words move above it.
- **The line at the end** (`live/use-work.ts`) says what the agent does, from the state of the session, the live text and the newest step that runs. At the end of a turn it says how long the turn took, from the events of the turn. A session that ended before it was opened has no line.
- **A row at the end opens its height only while you look** (`sessions/arrivals.ts`). Rows of a page that loads, and more than three rows at once, are drawn at once.
- **An answered request** (`approvals/waiting-card.tsx`) can no longer be pressed from the moment the answer is known. It says what was decided and folds away. The next request is there at once.
- **Nothing turns that nobody sees**: not in another tab or app, not outside of the screen, and not after the turn. With reduced motion only fades are left.

While an agent works and there is something to send, buttons above the message field choose between "Now", "After this turn" and "Later…" (`features/agents/queue`, `features/later`). The device remembers the choice, and an agent that rests always gets a message at once. The queue is in a box above, in its order, with the reason when it does not go on. More than one message, or more than one planned prompt, is one line that opens (`folded-list.tsx`). A queue that is held is open by itself, because it waits for a press. A press on a message opens it to change its text and pictures. When it went out in the meantime, the changed text goes into the message field. A message that was removed can stay there as a draft too.

Below the message field is a line with the model, the effort and the policy, and a ring for the room (`features/agents/steering`). After `/` and `@` a list opens above the field (`features/agents/suggestions`). It lies over the conversation, so nothing moves, and it takes only the space that the keyboard leaves. In a browser the field is a combobox while the list is open: the arrows, Enter, Tab and Escape belong to the list, and the shortcut to send still sends.

The tasks of an agent are one line below the title: how many are done and what is in work (`features/agents/tasks`). It opens to the list and leaves with it. The card in the list of agents has the number too.

The first prompt of a new session has the same list. There is no session yet, so `GET /agent-commands` and `GET /agent-files` take the computer, the agent and the folder that is chosen first in the form. The field is at the top of the page, so the list opens below it, scrolls with it and lies over the rest of the form.

On Android the message field has a microphone (`features/agents/voice`). `dictation.ts` records to a file and hands it to the recognizer of the phone after "Stop". The page shows at once that it becomes text, while the microphone stays on for another half second for the last word. The text goes into the draft at the cursor and is never sent by itself. A recording can have several parts, one for each "Go on". Its state is stored before the microphone starts, with the reason "the app was closed", so after a crash the page shows what is still there without any repair. What the phone does is behind `on-device/engine.ts`, which is empty on the web, on computers and on the iPhone, so there is no button.

While somebody speaks, `live-text.ts` listens beside the recording and shows the words (`live-words.tsx`). It is a second session of the same recognizer with its own capture of the microphone, and the recording does not know about it. Words that may still change are lighter than settled ones. The words are only in memory, so after a restart "…" stands for the earlier parts. `on-device/session.ts` keeps the sessions of the recognizer apart: each one starts when the one before it has ended. `turns.ts` lets files go first, so words of a new recording wait while the file of another message is read. After "Stop" the live session ends before the file is read.

The page "Changes" of a session (`features/agents/changes`) lists the changed files and loads a diff when its row is opened. It asks again when the state of the session changes and every 15 seconds while the agent works. A tap on a line opens a comment. Comments stay on the device, for each session, and go to the agent with the next message as text: file, line, the text of the line and the comment. The hub knows nothing about them, so an old hub and an old node take them too.

Above the list the owner chooses between everything, what is new since they last looked, and each turn. The device remembers for each session the last turn that was over when the page was open. "Since you last looked" is what changed after that turn. It counts anew when the owner comes back to the page, also from another app, and only if a turn ended in the meantime. A comment on a turn says which one, and is marked only there, because the same line has another number in another state of the file.

The text of an answer goes through `AnswerText` in `features/agents/text`. With `live` it takes text that grows. It draws only the last block again, and waits with what it cannot know yet: a line that is only a mark, the head of a table until the line below it, a row of a table and a link until they are complete.

A page that stays open must not fill the memory of the device that would stop the agent. While the page follows the end it keeps 200 to 600 events and drops the oldest, which load again on the way up. While the owner reads further up, nothing is dropped, and from 600 events on the new ones wait. A page that is more than 600 events behind opens at the end again, and one that was left keeps only its last 50 events.

The page asks for `steps=short`, so the input and the output of a tool end after 200 characters. When a step is opened, the app reads that one event whole.

The list of agents asks for `order=updated`, so an old session that just finished is on the first page.

In that order the hub puts the pinned sessions first, so they are on the first page, too, however old they are. The app shows them in a group of their own below the requests that wait for an answer.

The field above the list asks the hub (`features/agents/search`) once typing pauses. A hit in a text opens the session with `at`, the sequence of the event: the timeline then starts at that event, reads 500 from there and goes on in both directions. It has its own entry in the memory of the app, so the end of the session stays as it was. A hub without the search answers 404, and the page says that it needs an update.
