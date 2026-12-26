# The pages of agents

How the app shows a session and takes messages. The other side is in [agents.md](agents.md), the reasons in [agent-pages.md](../decisions/agent-pages.md) of the decisions. The code is in `apps/mobile/src/features/agents`.

- **A session opens at its end.** Every event, a new socket and the return from the background lead to the same request for what comes after the last known event. So nothing is missing, and nothing comes twice.
- **The memory stays small.** While the page follows the end it drops the oldest events, which load again on the way up. While the owner reads further up, nothing is dropped and new ones wait. The list asks for short steps, and an opened step loads its whole output.
- **Rows keep their place.** The key of a row never changes when something loads above it, when live text becomes a stored event, or when steps join.
- **The message field never leaves the page.** Everything else gives way before it.
- **What moves is told by the data and stops by itself.** Nothing turns that nobody sees, and with reduced motion only fades are left.
- **A draft is kept on the device** with its attachments and its key, until the hub has the message.
- **A shared text or file becomes a draft,** never a sent message.

**Speech** becomes text on the phone itself, on Android from version 13 on. The recording goes to a file, and the text is made from that file. The words that are shown while somebody speaks come from a second session of the same recognizer and are only a preview. Two sessions of the recognizer must never overlap. The recording and the words never leave the phone.

**Markdown** is read by a parser of our own, which can draw a text that still grows. It waits with what it cannot know yet, such as the head of a table.

## The panel beside the chat

In a wide window the changes of a session, a terminal in its folder or a page of the agent stand beside the chat, one at a time. On a phone each is a page of its own. The message field of the chat takes the comments on changes along.
