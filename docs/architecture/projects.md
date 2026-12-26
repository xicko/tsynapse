# Projects

How sessions are grouped into projects, and how an agent leads others.

## What a project is

A project is what the owner works on, wherever that happens. The list of agents has one card for each project, and one conversation behind it: the manager. The code is in `agents/project*.go` and `node/agent/places.go`.

**How a project is recognised.** The node says what a folder belongs to (`agent.places`), and the hub gives each answer up to two keys:

| Folder | Keys | The same on two computers |
| --- | --- | --- |
| In a Git repository with a remote | the address of the remote, and the folder | yes, by the address |
| In a Git repository without one | the main folder of the repository | no |
| Without Git | the folder itself | no |
| Without Git, with repositories below it | none, each session stays on its own | no |

- **The address** is the one of `origin`, or of the first remote. The node leaves out the login, the port, `.git` and the way (`ssh`, `https`), so `git@example.com:me/shop.git` and `https://token@example.com/me/shop` are both `example.com/me/shop`. A token in an address never leaves the computer. A remote that is a folder is no address.
- **A worktree belongs to its repository,** because the main folder comes from the common Git folder. For a worktree that was deleted, the node looks from the nearest folder that is still there, and only a repository around it counts.
- **The first key that is known decides,** and then the folder has all of its keys. So a repository that gets a remote stays the same project, and two projects that turn out to be one repository are joined by themselves.
- **A folder that holds many repositories is no project.** A session there has its own card, as before, until the owner moves it.
- **The owner wins.** A name, a move, a merge and the choice of a manager are kept, and no later answer of a computer changes them. An empty `projectId` gives a moved session back to its folder.

**What makes a session a manager or a worker.** `role` of a session says it, and only the hub decides it, never a text of an agent:

- **`manager`** is one session of the project. The owner chooses it, or the hub does: a session that the owner started goes before one of a schedule, then one that did not go on from an answer of another, one that did not end, a pinned one, one in the main folder instead of a worktree, and the one that changed last. The choice stays. It moves only when that session is archived, deleted or moved away, when it ended and the owner starts another one in the project, or at a hand-over, when the next agent takes the place of the first.
- **`worker`** is a session that the manager started, or that the owner gave to it. It is not in the list, but on the page of the project. It stays a worker for as long as it exists, unless the owner changes it.
- **No role** has every other conversation that the owner started in the project. It is on the page of the project, too.

**The API.** `GET /agent-projects` lists the projects, pinned ones first and then by the newest change, and `hidden=true` the hidden ones. A project has its manager, what that said last, how many requests wait, how many workers and other conversations it has and how many of them work, and for each computer its folders and how many agents work there. `GET /agent-sessions?projectId=` has all sessions of one.

| Request | What it changes |
| --- | --- |
| `PATCH /agent-projects/{projectId}` | the name, hidden or not, pinned or not (that is its manager), and `managerId` |
| `POST /agent-projects/{projectId}/merge` | puts the project into another one, which keeps its name and its manager |
| `PATCH /agent-sessions/{sessionId}` | `projectId` moves the session, `role` makes it the manager, a worker or neither |
| `POST /agent-sessions` with `asManager` | the new session leads the project, also when its manager still works |

All changes of the arrangement run one after another in one transaction, so a project never has two managers. Afterwards the hub publishes `agent.project.updated` for each project that changed.

**Sessions from before** get their place when the hub starts, first by their path. When a computer connects, the hub asks it for the folders that it has not told yet, and corrects the place. Nobody has to do anything.

**Older versions go on without it.**

- **An older node** does not know `agent.places`. The hub then reads its list of repositories (`agent.folders`) and takes the repository around a folder, without an address. The project of such a computer is therefore on its own until the node is updated, and is joined then.
- **An older app** knows no roles and shows all sessions in one list, as before.
- **An older hub** answers 404, and the app shows a card for each session as before.

**In the app** the code is in `features/agents/projects`. A tap on the card opens the manager, and a tap on the line with the computers opens the page of the project with its workers. A request of a worker is on the list, on that page and in the conversation of the manager. A worker that rests is no news, because its manager looks at it. `ProjectUsage` in the card and on the page shows what the sessions of the project take together. Shares of different computers are never added up: the card names the computers that are used most, and the page has a line for each. Without a running agent, or with an older hub, there is no line.

## The tools of a manager

The node offers the tools to the agent as an MCP server (`node/agent/crew`, with the official Go library), because Claude Code and Codex both speak MCP. It is a page on loopback with a token for each run, like the desk for permissions. The node checks nothing but the token and passes every call to the hub (`agent.crew`). The hub knows from the link which computer asks and from the node which session, and decides alone (`agents/crew*.go`).

| Who | Tools |
| --- | --- |
| Manager | `list_computers`, `list_workers`, `start_worker`, `message_worker`, `read_worker`, `wait_for_workers`, `stop_worker` |
| Worker of a project with a manager | `message_manager` |
| Everyone else, every session that may only read, and one in a folder that holds many repositories | none |

Every session that may do more than read also has the tools for [what is left for the owner](left-for-the-owner.md).

The hub tells the node the role at the start, and again when the owner changes it (`agent.crewRole`), so a session that becomes the manager gets its tools while it runs.

- **Only its own project.** A tool names a computer or a worker, never a folder or a project. The hub takes the folder from what the computer told about this project. When a computer has no session of the project yet, the hub looks for the same repository in the list of folders there. A worker of another project does not exist for the manager.
- **Only where the owner allowed agents.** A computer without that trust is not in the list. One without the repository, or without a program that can work, is in it with the reason.
- **Permissions never grow.** A worker gets the narrowest of the policy of the manager, the one that was asked for, and the one that the owner chose in the settings for that agent and computer, if there is one. The hub looks again before each message, so a manager cannot use a worker that may do more than it. A manager whose plan is not approved starts nobody. A worker asks the owner for its permissions like any other session. No tool answers a request.
- **A worker writes in a worktree of its own,** so two of them never share a folder. Without Git only one of them at a time may change files in the folder. A new branch is only on the computer of the worker until somebody pushes it.
- **A text of an agent is marked by the hub** (`crew_text.go`). It begins with a fixed sentence that says who wrote it, and has `> ` before each line, so no text can end the quote and go on as the owner. The events keep it that way, so an older app shows the marks, too. The app draws it under the name of its sender, and the search does not call it a message of the owner.
- **Messages between agents are passed on at once.** They never wait in the queue of the owner. When the computer is away, or the worker waits for an answer of the owner, the tool says so. A worker that rests goes on with the message, except when the owner stopped it: then only the owner lets it go on.
- **The manager hears of its workers.** When a worker ends its turn, stops, fails, waits in vain for the owner or writes to its manager, the hub keeps a line in `agent_crew_notes`. The news start a turn when the manager rests, and wait when it works, is away, or a message of the owner is on its way. Several are one message, and what `wait_for_workers` already returned is left out. A manager that the owner stopped is not woken.
- **Limits stop loops.** A project has at most 12 workers at work at the same time, and starts at most 30 in an hour. Its agents send each other at most 60 messages in an hour. A message of the owner to the manager starts the counts of the hour anew. At the limit the tool says so, and one push tells the owner about the messages.
- **Push messages.** A request of a worker always reaches the owner. The end of a worker does not when its manager hears it, and neither does a turn of the manager that only took such news while other workers go on. When the manager does not run, is away or waits at its usage limit, a worker is told like any other session.
- **Older versions:** an older node gets no tools, so a manager there has none until its computer is updated. A worker can run there, because a start and a message are the same as before. An older hub tells no role, and the node offers nothing.
