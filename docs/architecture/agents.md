# Coding agents

How sessions of Claude Code and Codex run on a computer, ask the owner and are limited. The reasons are in [agents.md](../decisions/agents.md) of the decisions, the permissions in [security.md](../security-of-agents.md).

## Sessions

A session is one conversation with an agent in one folder of one computer. The hub stores the session, its events and its requests. The node runs the CLI of the agent and translates its protocol.

- **A provider is one type** in `node/agent`: `claude` controls `claude --print` with JSON on standard input and output, `codex` controls `codex app-server`. To add an agent, implement `provider` and add it to `providers()`. Its message types, its home folder and the parsers of its files have separate lists.
- **A run** is one process of a session. A message to a session whose process has exited starts the next run with the agent's own resume ID. Both sides send the run number, so a late response from an old run is ignored.
- **The node numbers events** and writes them to a file before it sends them. The hub ignores duplicates and requests missing events. When the file is full, the agent waits.
- **Text that an agent is still writing** is streamed but not stored (`internal/livetext`). The stored event replaces it. (`TestTheEndOfABlockNamesTheStoredEvent`)
- **The provider reports its features** in `offers`. An older node reports nothing, and the app then hides these controls.
- **A new way to start an agent is a separate method,** such as `agent.startWorktree` or `agent.startForked`. An older node rejects it instead of ignoring the option.

### Messages

- **A message is delivered once.** It has an `Idempotency-Key`, and the event of the prompt contains it.
- **Messages can wait** for an offline computer, or optionally for the end of the turn. A message for an offline computer expires after a day, and the session and a push message say so. The queue for the end of the turn only continues after a turn that ended normally. Otherwise the owner has to decide, and nothing in it is dropped.
- **A start without a response stays open** until the computer is back and reports its runs. The hub never guesses whether the agent received the message.
- **A scheduled prompt** is a job (`jobs` handles the time, `agents` the start). It is sent once, can wait for its computer, a turn or a folder, and can wake the computer.
- **Pictures and files are transferred before the prompt.** The hub detects their type from the content, and the node downloads them before the agent gets the message.

### A goal

`/goal` gives a session a goal, and the agent then works turn after turn until it is reached. Claude Code has the command itself. For Codex the node translates it into `thread/goal/set`, `get` and `clear`, with the same words as in Claude Code: `/goal <text>`, `/goal` to show it and `/goal clear`. `/goal pause` and `/goal resume` exist only for Codex.

Codex begins the next turn by itself, some milliseconds after the last one. So the session stays "working" between two turns of a goal, and nobody gets a message after each of them. A stop that arrives between two turns stops the next one. After a stop the goal stays, and the next message continues it. A new goal starts with an ordinary turn, because only that carries a model or an approval policy that was chosen since.

- **A stricter policy ends the program** when it is chosen at rest while a goal is active. The next message starts it again with that policy. Otherwise a turn that Codex begins by itself would still run with the looser one.
- **[Going back](#going-back-to-an-earlier-message) to before the goal removes the goal,** for both agents. The programs themselves would keep it, so the node removes it. It pauses a goal of Codex first, because Codex would otherwise begin a turn in between.
- **`/goal`, `/goal pause` and `/goal clear` begin no turn.** So they are no message to go back to.
- **The goal stands at the top of the session** (`agents/goal.go`), with its state, what the agent said at its last check and a button that removes it. The hub stores it with the session. A goal that is reached or that ended leaves with the next turn, like a finished list of tasks.
- **Codex reports its goal, Claude Code does not.** Its output only says that a goal was set or removed, and never that it was reached. Claude Code writes each check into the file of the conversation. So the node reads the new lines of that file half a second after each check, message about a goal and end of a turn (`claude_goals.go`).
- **A goal without progress stops the agent** (`goal_pace.go`): after 8 turns in a row in which no step had a new command, new arguments or a new result, and after 100 turns in any case. Claude Code stops by itself after 9 checks without a tool, and Codex never does. The node interrupts the turn and leaves the goal in the program. So the next message continues it, and both numbers begin again. The owner gets one message, which says that the agent stopped before it reached its goal.
- **A goal that a usage limit stopped** continues with the message that the hub sends after the reset. Codex keeps it as `usageLimited`, so the node sets it active again when that turn begins.
- **While a session waits for a usage limit to reset, `/goal` and `/compact` do not end the wait,** because they do not touch the interrupted work. Every other message ends it, also `/goal pause` and `/goal clear`. If the program has exited, the hub tells the node about the wait at the next start (`waitsUntil`).
- **Removing sends `/goal clear` to the agent.** Claude Code reads it at the end of its turn, and Codex at once. In a program that is not running, Codex would begin a turn before it reads the message, so the node clears the goal before it opens the conversation.

### A loop

`/loop` and the timers of Claude Code live in its process. The node reports them after each turn, and the hub keeps them with the session (`loops`). When the process is gone, the hub begins the next round itself (`agents/loops.go`).

- **The node keeps the process** while the next round is less than an hour away.
- **A round waits for the reset of a usage limit,** also when another agent took the task over and is done before it.
- **One loop is stopped** with `DELETE /agent-sessions/{sessionId}/loops/{loopId}` (`agents/stopped_loops.go`). The hub keeps it as stopped, tells the node, and repeats that when the computer was away. A round that runs goes on to its end, and the one that it sets does not begin, also with other words.
- **A stopped loop stays stopped.** Claude Code would start a loop with a fixed time again when its conversation continues. So the node gets the list of stopped loops with each start and refuses their rounds, and the next message asks the agent to remove them.
- **With the policy "read only" the hub begins every round.** Such a session has no hooks, so the node could neither report nor refuse a round. Its timers are off, and they are back when the policy changes again.
- **A loop ends after 30 days, after three failed rounds in a row, and when the login that gave the task may not use the hub any more.** The hub looks at that also while the program runs and begins the rounds itself, and tells the node.
- **Stopping the session ends its loops,** also with "Stop all agents", which counts an idle session with a loop as one that goes on by itself.
- **For Codex the hub runs the loop,** because Codex has no such command. The node reads `/loop 10m <prompt>` and `/loop <prompt> every 10 minutes`, with 10 minutes when no time is given (`codex_loop.go`). Codex gets only the prompt, and the hub begins each round, at most a minute late. The same prompt again changes the time of its loop. Rounds during a turn wait for its end, and missed ones are not made up.
- **[Going back](#going-back-to-an-earlier-message) to before the message that set a loop removes the loop.** Claude Code forgets it with the conversation, and the hub compares when it first heard of it. A loop from before that message goes on.
- **A loop stays with its session** when somebody continues from one of its answers in a new session. Claude Code copies its timers into the new conversation, so the new session starts with them as stopped ones.

### A template

A template fills in the page for a new session: the text, the folders with their computer, agent, model, effort and branch, what the agent may do, and "Plan first". "Save as template" at the end of that page keeps what is filled in (`agents/templates.go`, `start/templates` in the app).

- **The hub keeps it,** so every device offers the same ones. There are at most 100.
- **The name identifies it.** Saving with the same name replaces it, and capital and small letters count as the same.
- **Choosing one starts nothing.** The page shows everything, and the start goes through the same checks as any other. A text that was typed before comes back with "Undo".
- **Its computer can be offline or removed.** The page names what it leaves out, and saving the template again keeps it.
- **Pictures, files, the allowance and the choice of the manager are not part of it.**

### An allowance

An allowance says how much a session may use before it stops: tokens, minutes of work, or both. It is set at the start or later (`agents/session_allowance.go`), and only the hub knows it. So it works the same for both agents and with every version of a node.

- **Tokens count without what was read again from the cache,** like the number that the app shows. The node tells them once a minute, so a session can use about a minute more than its allowance.
- **Time counts while the agent works.** Every 30 seconds the hub adds to each session that works. Waiting for the owner or for a usage limit does not count, and neither does a computer that is offline or paused.
- **When it is used up, the hub stops the session** like the owner would, with its background work and its loops. The session and a push message say why. Messages that wait for the end of the turn are kept.
- **Only a message of the owner continues it,** also one that the owner scheduled. The allowance then begins again. A manager, a loop, a queued message and the continuation after a restart are refused.
- **An agent that takes over at a usage limit gets what is left.** The workers of a manager do not count, each has an allowance of its own or none.

### The suggested message

Some seconds after an answer, Claude Code can suggest the next message of the owner in one line. The node enables this only if the switch **Suggest messages** in Settings > Agents is on and the installed version supports it. When the switch is turned off, the hub deletes the current suggestions and notifies running agents. Claude Code marks that request as internal, so a process that rejects it or keeps suggesting is stopped when it is idle, and the next message starts it again.

- **Often there is no suggestion:** [after an error, near a usage limit, in plan mode or when the conversation is no longer cached](https://code.claude.com/docs/en/interactive-mode.md#prompt-suggestions). Codex does not support this.
- **The hub stores it with the session** until the next turn begins. It is not an event of the timeline, causes no message and is not included in lists.
- **Workers of a manager and second opinions are excluded,** because the owner does not write the next message there.

### Requests

- **Permissions, questions and plans are requests of a different `kind`.** Timeout, push messages, reminders and withdrawal work the same for all of them.
- **If nobody answers, the agent stops its turn.** It does not continue as if the request had been denied.
- **An answer waits for an offline computer.** After a lost link the node sends each open request again with the same ID. The hub stores the answer with the request, which stays open, and returns it as the response. So the node needs no additional logic. If the request no longer exists by then, the answer is dropped and a message says so.
- **An approval for the session** is stored by the node and applies to exactly the same command in the same folder.
- **Always allow creates a rule in the hub** (`agents/approval_rules.go`): one command, one folder of one repository, one computer, and the login that created it. The node sends the command, the URL of the repository and the relative path, and the hub approves the request if all of it matches. So a rule applies to Claude Code and Codex, in every clone and worktree on that computer. In a repository without a remote it only applies to that repository and its worktrees. `internal/commandline` parses the command line and defines which commands never get such a rule.
- **Claude Code asks in two ways,** through a `PermissionRequest` hook and through its permission protocol on standard input and output. The node merges both, so a request causes one message. Only the protocol supports `AskUserQuestion` and `ExitPlanMode`.
- **Codex** sends `item/tool/requestUserInput`, and ends a turn in its `plan` mode with an item of type `plan`.
- **`auto` is the automatic mode of the agent itself,** and tsynapse has no own list of commands for it. The policy of a session is the requested mode. The mode that the agent actually uses is shown next to it.

### Continuing

- **After a restart during a turn** the hub resumes the session with a visible prompt, at most twice an hour, so that an agent that restarts its own node cannot loop.
- **What fills a conversation** is asked from the running agent when somebody opens *Space and limits*. Claude Code answers `get_context_usage` with its own estimate, which costs no tokens. Codex only reports how full the conversation is (`thread/tokenUsage`), so nothing more is shown for it.
- **At a usage limit** the session waits for the reset, or another agent takes over if the owner enabled that. Two agents never work on one task at the same time.
- **When the model is overloaded,** the owner gets a question: continue with a suggested model of the same provider, try again, or wait. Nothing changes without an answer, and a yes counts only for this session. Claude Code reports each try as `api_retry` with the status 529 and keeps trying, so the node tells the hub after 8 tries in a row. Codex ends the turn with `serverOverloaded`. The question goes away when the model answers again, or when the owner answers it, writes a message or stops the agent.
- **Claude Code deletes a conversation after 30 days** (`cleanupPeriodDays`). The session then continues in a new one with a summary.
- **Forking from an earlier answer** is only offered if the installed version supports it. Files are not reverted.
- **The owner gets a message about an agent without progress,** once per turn.
- **Retention:** output is deleted after 90 days, or after the time in the settings, also the beginning of a session that is still in use. A session is deleted a year after its last change, or after that time if it is longer. Pinned sessions are kept whole, and a session with a [starred item](shown-pages.md#artifacts) stays in the list. After 14 days an output of more than 4,096 characters keeps its first and last 1,024, and the app shows how many are missing. With "Never" in the settings, all output is kept whole.

### Going back to an earlier message

The owner can take the conversation back to just before one of their own messages, in the same session (`agents/rewind.go`, `agent.rewind`). The agent forgets this message and everything after it. The app puts the text into the message field.

- **The programs do it themselves:** `rewind_conversation` of Claude Code from 2.1.357 on, `thread/revert` of Codex from 0.179.0 on. With an older one the provider does not offer `rewind`. The node ends the idle process of the session, does it in a short separate one, and the next message starts the agent as usual.
- **Each message gets an ID that both programs keep** (`uuid`, `clientUserMessageId`), and the event of the prompt contains it. A message that reached the agent during a turn began no turn, so the conversation cannot go back to it.
- **Nothing is deleted.** The session stores the ranges of events that the agent forgot (`rewound`), and the app folds each one into a line (`rewind/forgotten.ts`). A search result inside opens it. They can be read and searched, but no summary, second opinion, preview or new session uses them. Used tokens still count.
- **Only an idle session without helpers and background tasks can go back.** Its open requests are closed, its notification is withdrawn, and it does not continue by itself after a usage limit. Workers that a manager started keep working.
- **Claude Code cannot go back behind a point where it shortened its conversation.** The node looks for that in the file of the conversation before it starts. Claude Code only removes the newest message, so the node goes back step by step. If it fails in between, the hub stores how far it came.
- **The files can go back too,** by the rules of [undoing the last turn](#what-changed), over all turns since that message. What others changed between those turns stays. If one of the turns has no snapshot at its beginning or its end, only the conversation goes back. The conversation goes back first, then the files. If only the first one works, the app says so.
- **The agent is told once,** with the next message, that it may have done something that it no longer knows.

### Saving a session as Markdown

The menu of a session opens a sheet, which reads the document with `GET /agent-sessions/{sessionId}/markdown` and gives it to the share sheet of the phone, or downloads it in a browser. `POST /agent-sessions/{sessionId}/export` writes the same document into *Files*.

- **It has** the prompts, the answers, plans and questions with what the owner said, and one line for each step. A command has the first 5 and the last 10 lines of its output below it. What other tools gave back is left out, because it is mostly the content of files. Pictures and files are only named.
- **What looks like a key is replaced by a mark,** in everything that was written and in the output (`secrecy.WithoutKeys`). The rules know the shape of keys of common services, private keys, addresses with a login and lines such as `PASSWORD=…`. **They cannot know every secret,** so the sheet says how many places were left out, and that private texts can still be in it, before the document leaves the device. (`TestADocumentLeavesOutWhatLooksLikeAKey`)
- What the agent forgot by [going back](#going-back-to-an-earlier-message) is left out, and the document says so.
- The same session without news is the same document, so *Files* keeps it once. It stays there when the session is deleted.

### What changed

The node snapshots the folder into a private Git directory when a turn begins and when it ends, and compares both. So changes by commands are included, and ignored files are not. The repository of the owner is not modified. **Changes from other commits are excluded,** for example when the agent merged the main branch, and one line shows how many files this affects. For this Git computes the state of the folder without the work of the session, and the comparison uses that state. This needs Git 2.38, an older version shows everything. **The node never commits here:** the button for it sends a fixed message to the agent. (`TestTheRepositoryStaysAsItWas`)

**The last turn can be undone,** with a button on the page of the changes.

- **Where:** only in a worktree, while the session is idle and nobody else writes there. In a worktree that somebody created manually, no other session may be open except a read-only one. The hub sends the folders of the open sessions, and the node checks them and that the folder is not the main worktree of a repository.
- **What is restored:** files that the turn changed, if nobody changed them afterwards. What somebody changes by hand while the agent works counts as the agent's, and the page says so.
- **What stays:** commits, files over 5 MB, nested repositories, files that were replaced by something else, and files that a foreign commit changed. The app lists them.
- **When nothing is restored:** when a snapshot is missing or was taken more than a second after the turn began or ended. Then nobody can tell the agent's changes from others. When a snapshot took more than half a second, the node leaves the next ones out for 20 times as long, so that the agent is not slowed down. The app gives the reason.
- **The confirmation only applies to the state that the preview showed.** An undo is a turn in the list, so it can be undone in the same way.
- **The agent is told once** that its files were restored, before the next message, unless that is a command such as `/compact`.

**A whole session can be undone too,** with the same rules, look and way back (`agent.takeAllBack`). It goes through all turns of the session, so what others changed between two turns stays. It is one turn in the list, and undoing that one brings everything back. The node keeps at most 50 turns. When it no longer has the first one, or when one turn has no snapshot at its beginning or its end, no file is restored, and the app gives the reason. The conversation stays, and the agent is told that all its work went back.

A session can have its own Git worktree in `.worktrees` of the agent folder. A worktree with changes is kept when its session is deleted. Ignored files count as changes, [except files that a tool can generate again](../security-of-agents.md#what-the-node-reads-and-writes). Git LFS files are pointers there until somebody runs `git lfs pull`. A worktree cannot be removed while another agent works or reads there.

**Agents also create worktrees themselves,** and those belong to no session. So a node lists every worktree of the repositories in the agent folders, with its size, its last change and its unpushed content. It does this on request and measures the sizes in the background. The hub adds the session that works in it and stores none of this. The page *Left by agents* of a computer shows them. When a disk is nearly full, *Needs attention* shows the three largest. The app requests them on demand, so no push message contains their names.

**Build folders in a worktree can be deleted on that page,** such as `node_modules`, `target` or `dist`, after a question that names them and the space that comes free. These are the ignored folders that a tool can generate again, by the same rule as for a worktree that is removed, from 1 MB on. The worktree and its files stay. `agent.clearBuilds` (`node/leftovers/builds.go`) checks everything again right before, and then deletes all of the named folders or none:

- Git ignores the whole folder, and neither its index nor the current commit has a file in it.
- No other repository, no other disk and no file of another user is in it.
- No program runs in the worktree, was started with a path in it, or has a file of it open. On macOS an open file is not noticed. No session of an agent is open there.
- Nothing in it changed in the last 10 minutes, because a build in a container is not seen as a program.

The folder is first moved into a new one beside it, which Git ignores and which is marked as a cache. So a build never finds half of a folder, and what a crash leaves is listed again. There the node weighs it once more, and when anything in it changed after the look, all of the folders go back to their places. The repository itself, a locked worktree and Windows are left out.

**The same page shows the caches of builds** of Go, Gradle and Cargo with their size. They belong to the whole computer, so tsynapse never deletes them. For Go, whose tool has a command for it, a button types that command into a terminal, and it only starts when somebody presses Enter there. The node looks at the usual places and at the variables of its own environment, such as `GOCACHE` (`node/leftovers/caches.go`). A place that was set with `go env -w` or only in a shell is not found. When a disk is nearly full, *Needs attention* also names each cache above 5 GB.

**Finished worktrees are deleted automatically,** until the owner disables that. The hub asks each node once a day. The node only returns a worktree if everything in it certainly exists elsewhere, nobody used it for a day, and an agent or tsynapse created it (`node/leftovers/done.go`). A worktree that a person created stays in the list and can be removed manually.

If something cannot be read, the worktree does not count as finished. **A worktree also stays as long as a session that is not archived worked in it,** also through a subagent, because an agent that was idle for a week continues in the same place. For this the node searches the files of Claude Code and Codex for the path, and returns only the IDs of the conversations. So a worktree is deleted when its work is finished and its session is archived or deleted.

`agent.clearLeftover` removes one worktree and its branch, after it checked everything again. The node first writes the folder, the branch and the commit to `removed-worktrees.json`. So `agent.bringBackLeftover` can recreate the same worktree for 30 days. The page *Left by agents* lists what was removed in that time. After a day without a change it is removed again. On Windows nothing is removed automatically, because an open file would leave an incomplete folder.

### What was never pushed

`agent.unfinished` finds work that only exists on one computer: uncommitted files, unpushed commits, also on a branch without a worktree, and repositories without a remote. The node only checks on request. It searches the agent folders, not the whole disk, and does not fetch, so "pushed" is based on the local remote-tracking branches. **What it could not read or count in time is listed,** and never counts as finished. The hub stores none of this.

`agent.push` pushes one row of the list to a new branch `unfinished/…` of its remote. The first call only returns what would be pushed where, with a hash of exactly this work. The push needs that hash, so later changes are shown again before they are pushed. **The node creates the commit in a private Git directory,** so the folder, its index and its branches do not change. The same work always creates the same commit and the same branch, so a retry is safe. The commit message tells the CI of the remote to skip builds. Large files, files that look like a secret and nested repositories [are skipped and listed](../security-of-agents.md). The files stay in their folder, so the node remembers the pushed state. The list shows that a row was pushed until one of its files changes.

### Merging when it is ready

On the page of a pull request the switch **Merge when ready** merges it later without another confirmation. It applies to that pull request and is off by default. The app shows what it waits for, and which device enabled it. One message reports the result, and the row in `agent_pull_merges` is deleted.

- **If a branch protection rule blocks the merge** and the repository allows auto-merge, `agent.mergePullRequestLater` enables that. GitHub then merges by its rules, also while the computer is off. `agent.mergePullRequestNever` disables it, also at the next poll after a check failed, a review requested changes or a review thread was opened.
- **Otherwise the hub polls and merges** through the computer of the project, so this kind of merge needs the computer to be online. It polls more often while checks run, and not at all while no switch is on.
- **Ready** (`waitsFor` in `agents/pull_merges.go`) means that no check, review, review thread or conflict blocks it, that nothing changed for one minute, or for five while no check has appeared, and that there are not fewer checks than before. Otherwise a push whose checks have not started yet would look finished.

The switch needs the permission **Comment and merge** for that computer, below the comments. It is not available for a project with its own merge command, because that command is only started manually, and for a repository with a merge queue. [What turns it off](../security-of-agents.md) is described with the other rules about GitHub.

### Repairing by itself

The switch **Repair by itself** on the same page sends an agent the problems of the pull request without another confirmation: failed checks, once none is running any more, and comments that were added after the switch was turned on. It is off by default and applies to that pull request. A pull request from a fork does not have it.

- **Which agent gets them:** the one that knows the work, first the agent of the last repair, then the last session on that branch. If none of them can continue, a new agent starts in a worktree from it.
- **Which comments count:** those of people with write access to the repository. Bots, approvals and resolved threads do not count.
- **When it stops:** after three repairs, when the agent failed, or when it ended its turn without a push while something is still requested. **It then also turns off "Merge when ready",** because the request was not resolved. One message says why.

The hub sends the problems like a scheduled message, with one ID per repair, so a restart of the hub sends nothing twice. It polls as often as for the merge, and only requests the comments from GitHub if something changed. **A merge waits** until the agent has finished and each comment was read. Auto-merge on GitHub is disabled while the agent works. While a comment is only unread, it stays enabled, and the hub polls the comments immediately.

### Helpers

A subagent has its own timeline, and the session has one event for it. Claude Code only sends the texts of subagents with `CLAUDE_CODE_FORWARD_SUBAGENT_TEXT`. In Codex each subagent is a thread. The stored output of subagents is limited, because they can do many times more than the agent itself.

### Questions without a project

"Ask anything" starts a session in an empty folder of the node, without a project. The agent that the owner chose comes first, then the others by the usage left of their accounts. The app shows the one that it will ask.

### The search in all sessions

`GET /agent-search` finds sessions by their title, folder, branch and computer, and by what was said in them, and gives back the sentence with the words. A press opens the session there. A project, an agent, a computer and a time narrow it down, also without words, and stay in the address of the page. **The time counts twice:** the session was there during that time, and the words were said in it. A title has no time of its own. The computers are only asked for [their conversations](#conversations-that-a-computer-keeps) when no project, agent or time is chosen, because they do not know these. The output of tools is not searched.

### Conversations that a computer keeps

Claude Code and Codex store every conversation in files, also those from an ordinary terminal. The search on the page Agents asks each computer that is online, and the node reads the files on demand (`node/agent/conversations`). It has no index, so a large history takes a few seconds, and nothing runs between searches.

- **The app shows them below the sessions,** grouped by computer, and opens one at the words that were found. Conversations of sessions stay on the page of the session.
- **The files are only read,** the newest first. After 9 seconds the node returns its results and says that there are more.
- **The hub sends the conversations of its own sessions,** so that the node excludes them and each one is found once.
- **A position is the byte offset of a line in its file.** The files are append-only, so it stays valid, and a part of a long conversation is read without the rest.
- **Continuing creates a copy.** A new session starts with `--fork-session` or `thread/fork`, so the original can stay open in its terminal and never changes. The folder and the agent come from the computer, not from the app.
- **Not found:** the texts of subagents, the output of tools, and conversations that Codex has compressed, which it does not do by default. Conversations outside of the agent folders are only counted.

### A second opinion

Another agent, or a new session of the same one, reviews a plan, an answer or everything that the session changed. A review of the changes is asked from their page, stands there and below the newest answer at that time, and one press sends it to the agent. It is read-only, and otherwise an ordinary session with `opinionOf`, so it can be read, stopped and continued, but it is not included in any list, project or counter. Its process exits after the answer, and it is deleted with the session that it reviews.

- **It only starts manually,** one at a time per session. It never waits for a limit, is not resumed after a restart and is not handed over.
- **The hub shows the cost before that:** the length of the text, the usage of the last ones, and the usage left. An account with less than 10 % left is not used.

### Ending an agent

The whole process tree is terminated.

- **Linux:** the OS session in which the agent was started, everything that its descendants started, and all processes that still have the marker of the agent in their environment.
- **macOS:** the same, but reading an environment is slow there, and that of a protected process is hidden. So the node records the processes while they start, and reads the marker only when a parent has exited or when it ends the agent.
- **Windows:** a job object contains the tree and terminates it as one.

A process is only missed if it creates its own OS session, its parent exits within a few milliseconds, and its environment is empty, or hidden on a Mac.

## When Claude Code or Codex change

Both update themselves. `node/agent/kinds.go` lists every message type that the node knows, also those that it ignores on purpose. Any other type is reported in **Needs attention**.

**To update the lists:** `codex app-server generate-ts --out <folder>` writes `ServerNotification`, `ServerRequest` and `ThreadItem`. For Claude Code they are `StdoutMessage` and the requests to the host in `sdk.d.ts` of `@anthropic-ai/claude-agent-sdk`, whose patch version matches the one of Claude Code.

**The trust of a project:** before each session `config/read` tells whether Codex sees the folder as untrusted. If its settings say nothing about it, the node opens a thread with a trust level that does not exist. Codex must refuse that, which proves that it reads the trust from the config of a thread (`codex_trust.go`).

**Skills:** Claude Code finds `~/.claude/skills` automatically, Codex uses another location. The node passes it one folder of symbolic links with `skills/extraRoots/set` and writes nothing into the folders of Codex.

**MCP servers:** the node asks Claude Code with the control request `mcp_status` until none is pending any more, and Codex with `config/read` for the names and `mcpServerStatus/list` for each server alone. One question for all of them would wait for the slowest. After 12 seconds a server counts as too slow.

The hub stores only the names that are off, for each computer and agent, and sends them with the start of a session. Claude Code gets them as `deniedMcpServers`. Codex gets `mcp_servers.<name>.enabled` in the config of the thread, only for names that `config/read` knows, because one that is gone keeps the thread from opening. The keys have dots because a nested object replaces the whole table. The server that tsynapse adds is in the same config, and cannot be turned off.

**The login to an MCP server** is begun by the agent itself, Claude Code with the control request `mcp_authenticate` and Codex with `mcpServer/oauth/login`. The browser of the phone arrives at a loopback address that only the computer can open, so the owner copies it into the app. The node checks it and gives it to Claude Code with `mcp_oauth_callback_url`, or opens it for Codex, which listens there. Both say whether the server gave them its keys. An MCP server of the account at the maker has no such login, so the app shows only the command.

**Accounts and their limits** are read from the CLI, which the node starts for a moment without a prompt. An unknown limit is never shown as 0 %.

The daily usage of a limit is the increase between two readings, which are kept for 35 days in intervals of 15 minutes. After a reset the whole new value counts. Usage right before the reset that was never read is missing.

## Tokens

The numbers come from the conversation files on the computer. The stream does not contain them: Claude Code writes a placeholder for the output there, omits its subagents, and resets its total after a crash.

Claude Code writes one request in one or more lines with the same ID, so it is counted once. Codex includes the cache in its input, Claude Code does not, so the node subtracts it. `node/agent/tokens` has the files and the fields.

The short number excludes cache reads, which are most of all tokens: with them the number would show how long a conversation is, not how much work was done. No price is shown, because with a subscription it would look like a bill.

The device sends its time zone, so that a day begins at its own midnight. The app loads the charts on demand.

## Resource usage and limits

A process belongs to an agent if it has the marker of the agent, if its parent does, or if it is in an OS session or process group that a process of the agent created. The kernel keeps the last two after the parent has exited. Work that an agent delegates to another service, such as Docker, is not counted.

Each computer has one limit for all its agents together. The default is 70 percent while somebody uses the computer, and no limit otherwise. At 0 agents are paused, not ended. The hub sends a changed limit immediately, and the node also requests it once a minute, so that a lost message cannot leave agents paused. Active projects share the limit equally.

**Pausing keeps the work, stopping ends it.** *Pause all agents* sets the limit of each computer to 0. *Stop all agents* (`POST /agents/stop`) ends every session that works, waits for an answer, has something in the background or would continue by itself, for example after a usage limit. Its waiting messages are dropped, and only a message of the owner starts it again. Sessions that finished their turn stay as they are. The hub stops managers first, and tells no manager about its workers, so that none starts again. A computer that does not confirm is named, and stops its agents when it connects. Not stopped are jobs in *Schedules*, automatic repairs of pull requests, and agents that somebody started in a terminal. The audit log gets one line.

| | Linux with systemd | macOS, Linux without it | Windows |
| --- | --- | --- | --- |
| How | `cpu.max` for one slice of all agents, and for one per project while several are active | stops and continues the processes in intervals of 100 ms | nested job objects with a hard cap |
| Exact | yes | approximately, the app says so | yes |

`tsyn try-limit` shows the effect of a limit on a computer, and `tsyn try-limit --limits 50 -- <command>` limits one command. `TSYN_NODE_LIMIT_AGENTS=false` disables the limit and the lower priority, and agents are not told about the queue. `tsyn heavy` itself still takes turns.

If the system rejects a limit, the app says so, and the node retries every 30 seconds while an agent is open.

## The queue for heavy work

Two full test suites in parallel make a computer hard to use, and neither finishes sooner. `tsyn heavy -- <command>` waits for its turn on this computer, then runs the command and returns its output and exit code. It works without the node and the hub.

- **One command runs at a time,** unless `TSYN_NODE_HEAVY_PLACES` in `node.env` allows more. Only change that on a computer that is dedicated to agents. Where its owner works, leave it at 1, because a second build would slow down the owner.
- **A second command only starts if there are enough free resources,** memory and CPU. If the limit for agents is half of the CPU or less, the CPU never looks busy, and only the memory decides.
- **The queue is first in, first out.** `--alone` is for a measurement or a complete check.
- **A command that never ends** blocks the others for at most 30 minutes.
- **Cancelling a command terminates all of its child processes,** and only then the next one starts. After `kill -9` of `tsyn heavy` itself the command keeps running, and its place stays occupied until it ends.
- **A command that is suspended** with Ctrl+Z releases its place, also while it waits. When it resumes, it runs next to the current one. This only applies to commands of people, because the limit for agents suspends their commands for moments.
- With the policy that asks, `tsyn heavy -- pnpm test` needs a separate permission. A rule that allowed everything after `tsyn heavy` would allow every command.
