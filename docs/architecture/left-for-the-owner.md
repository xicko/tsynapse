# Items that agents leave for the owner

Agents often end with questions that can wait, things to try and things that only the owner can do. These are collected in one short list, per project and for all projects, instead of at the end of many long answers.

- **Only an agent creates an item,** with the tool `leave_for_owner`. Nothing is extracted from its text. An agent can access its own items, a manager also those of its workers.
- **An answer is sent as a message of the owner,** with the item quoted above it. It uses the normal message queue, so it waits while the computer is offline. If the session cannot continue, the manager receives it.
- **Without an answer** the owner can check an item off, open it again, or postpone it. The agent is not told about this.
- **The item is closed in the same transaction that stores the message.** Of two simultaneous answers only one is sent. If the message is taken back, the item is open again.
- **An answer contains the `revision` that the owner has read,** so it never applies to a changed item.
- **There are no push messages.** The list only shows a counter.
- **An item belongs to its session** and is deleted with it.
