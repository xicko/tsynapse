# Projects

How sessions are grouped into projects, and how an agent manages other agents.

## What a project is

A project groups the sessions that work on the same thing, on any computer. The list of agents has one card for each project, with one main session: the manager.

- **The URL of the Git remote identifies it,** without login, port and protocol, so the same repository on two computers is one project. A token in the URL never leaves the computer. A repository without a remote, and a folder without Git, form a project only on their own computer. A worktree belongs to its repository. A folder without Git that contains a repository is not a project.
- **Changes by the owner win.** A name, a move, a merge and the choice of a manager are kept, whatever a computer reports later.
- **The `role` of a session** is `manager`, `worker` or empty. Only the hub sets it, never a text of an agent. A project never has two managers. If nobody chose one, the hub prefers a session that a person started over a scheduled one, and a running one over one that ended (`queries.sql`). After a hand-over the next agent is the manager.

## The tools of a manager

The node provides them as an MCP server on loopback (`node/agent/crew`), because Claude Code and Codex both support MCP. It only checks that the caller is its own agent and not a browser, and forwards the call to the hub. The hub knows from the node link which computer is calling, and authorizes the call.

- **Only its own project,** and only where the owner allowed agents. A worker of another project does not exist for the manager.
- **Permissions never increase.** A worker gets the most restrictive of the policy of its manager, the requested one and the one in the settings. A worker asks the owner for permission, not the manager.
- **Each writing worker has its own worktree,** so two of them never share a folder. A folder without Git has no worktrees, so only one worker at a time can write there, next to the manager.
- **The hub chooses the computer if the manager names none** (`agents/crew_place.go`). `list_computers` returns the load of each computer from `agent.load`: processor, free memory, agents at work and the queue for heavy work. The hub takes the computer where the worker gets the largest share of the free processors, divided by the agents at work and the queue. The limit of the owner counts, and a paused computer is not chosen. A computer with less than 4 GB of free memory comes after those with more, and one with an older node that has no `agent.load` comes last. A worker that is not measured yet counts with 2 GB, and starts at the same time see each other, so that they are spread. After 5 seconds the hub decides without the computers that have not answered. The answer contains the computer and the reason. A computer that the manager names is used, however busy it is.
- **The hub marks text from agents:** a fixed sentence says who wrote it, and every line is quoted, so that no text can end the quote and continue as the owner. The hub only splits its news by worker for the app (`news` of an event) if every line has the expected format. Otherwise, and for a kind that the app does not know, the app shows the complete text.
- **The name of a worker describes its current work.** The manager can change it with a message (`message_worker`), or the worker sets it itself (`name_work`). `title_by` stores who wrote the name. A name that a person wrote never changes until that person clears it. Names from before this field existed count as written by a person. The manager only sees a name written by a worker in quotes.
- **The manager is notified about its workers** when they finish, fail, wait without an answer or write to it. The owner gets every request of a worker, and a message about its end only if the manager is not notified.
- **A worker that the owner stopped** only continues when the owner says so.
- **Limits prevent loops:** for parallel workers, and for starts and messages per hour. A message of the owner to the manager resets the hourly limits.

Every session that is not read-only can use the same server, for pages, pictures, files and [items that are left for the owner](left-for-the-owner.md), and for phones and devices if the owner allowed it.
