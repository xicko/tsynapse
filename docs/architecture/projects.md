# Projects

How sessions are grouped into projects, and how an agent manages other agents.

## What a project is

A project groups the sessions that work on the same thing, on any computer. The list of agents has one card for each project, with one main session: the manager.

- **The URL of the Git remote identifies it,** without login, port and protocol, so the same repository on two computers is one project. A token in the URL never leaves the computer. A repository without a remote, and a folder without Git, form a project only on their own computer. A worktree belongs to its repository. A folder without Git that contains a repository is not a project. (`TestOneRepositoryOnTwoComputersIsOneProject`, `TestOneRepositoryHasOneAddress`)
- **The owner can make a project by hand** (`agents/project_make.go`). Two ways lead there:
  - From a session, with "New project" under "Move to a project". The project has only its name, and the session belongs to it because the owner moved it there. It goes when its last session leaves, so Undo leaves nothing behind.
  - In a folder, with "New project" where an agent starts. The folder identifies the project from the first moment, and later its Git remote as well, so every session there lands in it. It is in the list as soon as it has a session. Until an agent worked there, `GET /agent-new-folders` names the folder (`agents/new_folders.go`), and the form that starts an agent offers it on every device. The computer is asked each hour whether the folder is still there. A folder that belongs to a project already is refused, and so is one with several repositories.
- **Changes by the owner win.** A name, a move, a merge and the choice of a manager are kept, whatever a computer reports later.
- **The `role` of a session** is `manager`, `worker` or empty. Only the hub sets it, never a text of an agent. A project never has two managers. If nobody chose one, the hub prefers a session that a person started over a scheduled one, and a running one over one that ended (`queries.sql`). After a hand-over the next agent is the manager. The hub never chooses a session by itself that was a worker (`was_worker`), unless a device that [may approve](../security-of-agents.md#what-a-computer-needs-the-phone-for) took it out of the project.

## On another computer

`POST /agent-clones` clones projects on a computer that does not have them (`agents/clones.go`, `node/agent/clone.go`). It starts from *Set up like another computer*.

- **The Git address is enough.** The hub stores it without login and protocol, so the node asks with `git ls-remote` over HTTPS first and then over SSH, and clones from the first one that answers, with the Git login of that computer.
- **Git never asks a question there.** Without a login the clone fails and says for which host. The owner logs in on that computer and presses the button again.
- **Two clones run at once on a computer,** and the others wait. The hub keeps the list in memory for a day. A restart of the hub ends what runs, and the page offers those projects again.
- **A clone that fails leaves nothing behind.** The node removes the folder that it made, and the folders above it that it made for it and that are still empty. It never removes one that was there.
- **A clone is work of the computer,** as an agent is. The computer stays awake for it, an update waits, and an installation names it before it ends it.

## The tools of a manager

The node provides them as an MCP server on loopback (`node/agent/crew`), because Claude Code and Codex both support MCP. It only checks that the caller is its own agent and not a browser, and forwards the call to the hub. The hub knows from [the node link](node-link.md) which computer is calling, and authorizes the call.

- **One agent alone is the normal case.** The main session of a project has these tools from its start, so that the owner can ask for workers at any time. Its instructions say to work alone until the owner asks for several agents, or while the project already has workers. This is an instruction to a model and not a barrier: a worker that starts without a wish is visible in the list, and can be stopped there.
- **Only its own project,** and only where the owner allowed agents. A worker of another project does not exist for the manager.
- **A computer cannot draw all the work to itself** (`agents/crew_failing.go`). A computer where a worker failed within its first minute is passed over for 10 minutes, as long as another one can take the worker. What a computer says about itself counts for at most 256 processors and 4 TB of memory, so impossible numbers draw no work.
- **Permissions never increase.** A worker gets the most restrictive of the policy of its manager, the requested one and the one in the settings. A worker asks the owner for permission, not the manager. (`TestAWorkerNeverMayMoreThanItsManager`)
- **Each writing worker has its own worktree,** so two of them never share a folder. A folder without Git has no worktrees, so only one worker at a time can write there, next to the manager.
- **The hub chooses the computer if the manager names none** (`agents/crew_place.go`). `list_computers` returns the load of each computer from `agent.load`: processor, free memory, agents at work and the queue for heavy work. The hub takes the computer where the worker gets the largest share of the free processors, divided by the agents at work and the queue. The limit of the owner counts, and a paused computer is not chosen. One with an older node that has no `agent.load` comes after the measured ones, and one with less than 4 GB of free memory after those. A worker that is not measured yet counts with 2 GB, and starts at the same time see each other, so that they are spread. A computer that measures and does not answer in time has no room for another worker while an agent is at work there. After 5 seconds the hub decides without the computers that have not answered. The answer contains the computer and the reason. A computer that the manager names is used, however busy it is.
- **The owner allows workers of a project once for each other computer** (`agents/worker_asks.go`). The hub creates the request itself, in `agent_approvals` like every other one, so an older app shows it and can answer it. The permission is a row of `agent_approval_rules` with the project and the computer. Without a named computer the hub prefers, among those with room, the manager's own and those that are allowed, then one where the owner is asked already. It asks only when there is none, and leaves out a computer after a no.
- **A start that needs the owner waits in the hub** (`agents/worker_starts.go`, `agent_worker_starts`), so it survives a restart. The manager is told so at once and goes on, and `list_workers` names what waits. Several starts share one request. After a yes they begin by themselves, if the computer is ready within 10 minutes. The manager gets the outcome as news. Stopping the manager drops its waiting starts. What is guaranteed is in [security-of-agents.md](../security-of-agents.md#what-an-agent-gets-automatically).
- **As many workers as the computers have room for** (`agents/crew_room.go`). A computer has room when no other agent is at work there, or when it has 4 GB of free memory and fewer than two agents for each processor, of which only the share counts that the owner allows. The manager itself does not count. A computer that does not measure has room for 12 agents. A start is refused when no computer has room, also with a named computer, unless no worker of the project is at work.
- **A message to a worker that rests on a computer without room waits in the hub** (`agents/crew_queue.go`), and the manager is told so. It arrives as soon as there is room, in the order of writing, or at once when somebody else lets the worker continue. If it cannot be delivered for 24 hours, the manager gets the reason. Stopping the worker drops it. "Stop all agents" stops such a worker too, because it would continue by itself.
- **The hub marks text from agents:** a fixed sentence says who wrote it, and every line is quoted, so that no text can end the quote and continue as the owner. The hub only splits its news by worker for the app (`news` of an event) if every line has the expected format. Otherwise, and for a kind that the app does not know, the app shows the complete text.
- **News have only the beginning and the end of a long report** (`shorten.Ends`). A last message of up to 1,500 characters stays whole. `read_worker` and the session of the worker show all of it. What a worker writes with `message_manager` is not shortened this way, because the hub does not keep it after the manager got it.
- **The name of a worker describes its current work.** The manager can change it with a message (`message_worker`), or the worker sets it itself (`name_work`). `title_by` stores who wrote the name. A name that a person wrote never changes until that person clears it. Names from before this field existed count as written by a person. The manager only sees a name written by a worker in quotes.
- **The manager is notified about its workers** when they finish, fail, wait without an answer or write to it. The owner gets every request of a worker, and a message about its end only if the manager is not notified. A manager that was replaced or stopped while it waits for its workers takes no news, so the next one gets them.
- **A worker that the owner stopped** only continues when the owner says so.
- **A worker on an offline computer** (`agents/crew_away.go`) is shown to the manager as one that cannot go on, with the time since then. When no other worker is busy, `wait_for_workers` returns at once and says so. The manager is not woken for it, because the worker continues by itself.
- **Limits prevent loops:** 40 workers at the same time, and 30 starts and 60 messages per hour. A message of the owner to the manager resets the hourly limits.

Every session that is not read-only can use the same server, for pages, pictures, files and [entries for the owner](#entries-for-the-owner), and for phones and devices if the owner allowed it.

## Entries for the owner

Agents often end with questions that can wait, things to try and things that only the owner can do. These are collected in one short list, per project and for all projects, instead of at the end of many long answers.

- **Only an agent creates an entry,** with the tool `leave_for_owner`. Nothing is extracted from its text. An agent can access its own entries, a manager also those of its workers.
- **An answer is sent as a message of the owner,** with the entry quoted above it. It uses the normal message queue, so it waits while the computer is offline. If the session cannot continue, the manager receives it.
- **Without an answer** the owner can check an entry off, open it again, or postpone it. The agent gets no message about this, but sees it for a day when it lists its entries.
- **The entry is closed in the same transaction that stores the message.** Of two simultaneous answers only one is sent. If the message is taken back, the entry is open again.
- **An answer contains the `revision` that the owner has read,** so it never applies to a changed entry.
- **There are no push messages.** The list only shows a counter.
- **An entry belongs to its session** and is deleted with it.
