# Projects

How sessions are grouped into projects, and how an agent leads others.

## What a project is

A project is what the owner works on, on whatever computer. The list of agents has one card for each, and behind it one conversation: the manager.

- **The address of the Git remote tells it,** without login, port and protocol, so the same repository on two computers is one project. A token in an address never leaves the computer. A repository without a remote, and a folder without Git, count only on their own computer. A worktree belongs to its repository. A folder that holds many repositories is no project.
- **The owner wins.** A name, a move, a merge and the choice of a manager are kept, whatever a computer says later.
- **`role` of a session** is `manager`, `worker` or nothing. Only the hub decides it, never a text of an agent. A project never has two managers.

## The tools of a manager

The node offers them as an MCP server on loopback (`node/agent/crew`), because Claude Code and Codex both speak MCP. It checks nothing but a token and passes every call to the hub. The hub knows from its link which computer asks, and decides.

- **Only its own project,** and only where the owner allowed agents. A worker of another project does not exist for the manager.
- **Permissions never grow.** A worker gets the narrowest of the policy of its manager, the one that was asked for, and the one of the settings. A worker asks the owner for its permissions, not the manager.
- **A worker writes in a worktree of its own,** so two of them never share a folder.
- **A text of an agent is marked by the hub:** a fixed sentence says who wrote it, and every line is quoted, so no text can end the quote and go on as the owner. The hub sorts its news by worker for the app (`news` of an event) only when every line has its own form. Otherwise, and for a kind that the app does not know, the app shows the text whole.
- **The name of a worker follows its work.** The manager gives a new one with a message (`message_worker`), or the worker says in a few words what it does (`name_work`). `title_by` keeps who wrote the name, and one that a person wrote never changes until the person clears it. Names from before this was kept count as written by a person. A name that the worker wrote reaches the manager only in quotes.
- **The manager hears of its workers** when they end, fail, wait in vain or write to it. The owner gets every request of a worker, and its end only when the manager does not hear it.
- **A worker that the owner stopped** goes on only when the owner says so.
- **Limits stop loops:** for workers at once, starts in an hour, and messages in an hour. A message of the owner to the manager begins the hour anew.

Every session that may do more than read also has the tools for [what is left for the owner](left-for-the-owner.md).
