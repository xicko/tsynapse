# What is left for the owner

Agents end with questions that can wait, things to try and things that only the owner can do. They are one short list, for a project and for all of them, instead of the end of many long answers. The code is in `agents/todo*.go` and `node/agent/crew/left.go`.

## How an entry gets there

Only an agent makes one, with a tool. Nothing is guessed out of its text. The tools are in the MCP server that [managers and workers](projects.md#the-tools-of-a-manager) have already, and every session gets them, except one that may only read.

| Tool | What it does |
| --- | --- |
| `leave_for_owner` | leaves one entry: `question`, `try` or `do`, one sentence, up to 6 choices for a question, and `goes_on` when the agent wants to know as soon as it is done |
| `list_left_for_owner` | the open entries, and what the owner settled within the last day |
| `replace_left_for_owner` | puts one sentence in place of one or several entries, or takes them away |

- **An agent reaches its own entries, a manager also those of its workers.** After a hand-over the next agent of the task reaches those of the one before. The hub decides this for each call.
- **An entry with new words stays with the agent that left it.** One that joins several belongs to the agent that joined them, and so does the answer.
- **The news of a worker say how many entries it left,** so its manager tidies them up when it hears of the worker.
- **At most 20 entries of a session are open.** The same sentence again is the same entry. A sentence has at most 300 characters, a choice 100.

## What the owner does with it

| Request | What it does |
| --- | --- |
| `GET /agent-todos` | the open entries, or with `state` those put away until later or settled, for all or for one project or session |
| `POST /agent-todos/{todoId}/answer` | sends an answer to the agent. Without a choice and a text, something to try or to do is done |
| `PATCH /agent-todos/{todoId}` | ticks it off without a word to the agent, opens it again, or puts it away until a time |

- **An answer is a message of the owner** with the sentence quoted above it. It takes the usual way, so it waits while the computer is away, and waits for the end of the turn while the agent waits for a permission.
- **When the session cannot go on,** because its worktree is gone or its conversation cannot be continued, the manager of the project gets the answer, with the name of the session.
- **The entry is settled in the transaction that keeps the message.** So of two answers at once one is sent, and the other one gets 409. When the message is refused, given up or taken back, the same query opens the entry again.
- **An answer names the `revision` that the owner read.** When an agent changed the words in the meantime, the hub refuses it, so no yes ever counts for another sentence. An answer that did not get through gives the entry a new `revision`, too.
- **Nothing rings.** `todos` of a project counts what is open now, and the hub publishes `agent.todos.updated`, also within half a minute after the time of a "Later" has come.
- An entry belongs to its session: it goes when the session is deleted, and moves to another project with it.

## In the app

The code is in `features/agents/todos`. One quiet line above the agents and on the page of the morning opens the list of all, and the page of a project shows its own. The card of a project has the number. An entry is one sentence with who said it, and a press on it opens the conversation at that place.

- **Choices and "Done" need one press.** After an entry has left the list, presses do not count for half a second, so a double press does not settle the next one.
- **"Done" is quiet and has "Undo".** With `goesOn` it is an answer, because the agent waits for it.
- **"Later" offers tonight, tomorrow and in a week,** and for a question that it needs no answer.
- The text of an agent is shown in full and as plain text, also in a choice, because a press sends it.

**Older versions:** an older node does not offer the tools. An older hub does not ask for them, and answers 404 for the list, and the app shows neither line nor number.
