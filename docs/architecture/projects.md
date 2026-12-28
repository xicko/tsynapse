# Projects

How sessions are grouped into projects, and how an agent manages other agents.

## What a project is

A project groups the sessions that work on the same thing, on any computer. The list of agents has one card for each project, with one main session: the manager.

- **The address of the Git remote tells it,** without login, port and protocol, so the same repository on two computers is one project. A token in an address never leaves the computer. A repository without a remote, and a folder without Git, count only on their own computer. A worktree belongs to its repository. A folder without Git that holds a repository below it is no project.
- **The owner wins.** A name, a move, a merge and the choice of a manager are kept, whatever a computer says later.
- **`role` of a session** is `manager`, `worker` or nothing. Only the hub decides it, never a text of an agent. A project never has two managers. When nobody chose one, the hub takes a session that a person began before one from a schedule, and one that still runs before one that ended (`queries.sql`). After a hand-over the next agent leads.

## The tools of a manager

The node offers them as an MCP server on loopback (`node/agent/crew`), because Claude Code and Codex both speak MCP. It checks only that its own agent calls and no browser, and passes the call to the hub. The hub knows from its link which computer asks, and decides.

- **Only its own project,** and only where the owner allowed agents. A worker of another project does not exist for the manager.
- **Permissions never increase.** A worker gets the most restrictive of the policy of its manager, the requested one and the one in the settings. A worker asks the owner for permission, not the manager.
- **Each writing worker in a Git repository has its own worktree,** so two of them never share a folder.
- **The hub marks text from agents:** a fixed sentence says who wrote it, and every line is quoted, so that no text can end the quote and continue as the owner. The hub only splits its news by worker for the app (`news` of an event) if every line has the expected format. Otherwise, and for a kind that the app does not know, the app shows the complete text.
- **The name of a worker describes its current work.** The manager can change it with a message (`message_worker`), or the worker sets it itself (`name_work`). `title_by` stores who wrote the name. A name that a person wrote never changes until that person clears it. Names from before this field existed count as written by a person. The manager only sees a name written by a worker in quotes.
- **The manager is notified about its workers** when they finish, fail, wait without an answer or write to it. The owner gets every request of a worker, and a message about its end only if the manager is not notified.
- **A worker that the owner stopped** only continues when the owner says so.
- **Limits prevent loops:** for parallel workers, and for starts and messages per hour. A message of the owner to the manager resets the hourly limits.

Every session that may do more than read reaches the same server, for pages, pictures, files and [what is left for the owner](left-for-the-owner.md), and for phones and devices where the owner allowed it.
