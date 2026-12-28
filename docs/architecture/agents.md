# Coding agents

How sessions of Claude Code and Codex run on a computer, ask the owner and are limited. The reasons are in [agents.md](../decisions/agents.md) of the decisions, the permissions in [security.md](../security-of-agents.md).

## Sessions

A session is one conversation with an agent in one folder of one computer. The hub stores the session, its events and its requests. The node runs the CLI of the agent and translates its protocol.

- **One file drives each provider,** in `node/agent`: `claude.go` drives `claude --print` with JSON on standard input and output, `codex.go` drives `codex app-server`. To add an agent, implement `provider` and add it to `providers()`. Then search for the names of the two others: tokens, limits, hand-over, skills and hooks have code of their own for each.
- **A run** is one process of a session. A message to a session whose process has ended starts the next run with the agent's own resume id. Both sides send the number of the run, so a late answer from an old one changes nothing.
- **Events are numbered on the node** and written to a file before they are sent. The hub ignores repeats and asks again after a gap. When the file is full, the agent waits.
- **What an agent is still writing** is shown live and not kept (`internal/livetext`). The stored event takes its place.
- **What a computer can do** is said by its provider in `offers`. An older node says nothing, and the app then shows nothing to press.
- **A new way of starting has a method of its own,** such as `agent.startWorktree` or `agent.startForked`. An older node refuses it instead of starting without it.

### Messages

- **A message counts once.** It has an `Idempotency-Key`, and the event of the prompt names it.
- **It waits** for a computer that is away, for a day at most. Then the session and a notification say that it was given up. On wish it waits for the end of the turn. That queue goes on only after a turn that ended as it should. Otherwise it stays until somebody looked.
- **A start without an answer stays open** until the computer is back and names its runs. Nobody guesses whether the agent has the message.
- **A prompt for later** is a job (`jobs` knows when, `agents` knows how). It goes out once, can wait for its computer, a turn or a folder, and can wake the computer.
- **Pictures and files go ahead of the prompt.** The hub finds their type in the content, and the node fetches them before the agent hears anything.

### The suggested message

Some seconds after an answer Claude Code can say in one line what the owner may want to write next. The node asks for it only when the switch in Settings > Agents is on and the program knows the option. Turned off, the hub forgets what was suggested and tells running agents. Claude Code calls that request internal, so a program that does not follow it ends when it rests, and the next message starts it again.

- **Often there is no suggestion:** [after an error, near a usage limit, in plan mode or when the conversation is no longer cached](https://code.claude.com/docs/en/interactive-mode.md#prompt-suggestions). Codex does not support this.
- **The hub stores it with the session** until the next turn begins. It is not an event of the timeline, causes no message and is not included in lists.
- **Workers of a manager and second opinions are excluded,** because the owner does not write the next message there.

### Requests

- **A permission, a question and a plan are requests of different `kind`.** They wait as long as the owner chose, are pushed, reminded of and taken back in the same way.
- **When nobody answers, the agent stops its turn.** It does not go on after a no that nobody said.
- **An answer waits for a computer that is away.** The node asks each open request again after a lost link, with the same id. The hub keeps the answer beside the request, which stays open, and gives it as the reply to that. So a node needs nothing new for it. When the request is gone by then, the answer is dropped and a notification says so.
- **A yes for the session** is kept by the node and holds for exactly the same command in the same folder.
- **"Always" is a rule of the hub** (`agents/approval_rules.go`): one command, one folder of one repository, one computer, and the login that made it. The node tells the command, the address of the repository and the folder in it, and the hub answers by itself when all of it is the same. So a rule counts for Claude Code and Codex, in every clone and worktree on that computer. A repository without an address has it for itself and its worktrees. `internal/commandline` reads the line and says which commands never get one.
- **Claude Code asks in two ways,** through a `PermissionRequest` hook and through its permission host on standard input and output. The node joins both, so a request rings once. Only the host offers `AskUserQuestion` and `ExitPlanMode`.
- **Codex** sends `item/tool/requestUserInput`, and ends a turn of its mode `plan` with an item of type `plan`.
- **`auto` is the automatic mode of the program,** and tsynapse keeps no list of commands for it. The policy of a session is the wish. What the program really does stands next to it.

### Continuing

- **After a restart in the middle of a turn** the hub resumes the session with a visible prompt, at most twice an hour, so an agent that ends its own node cannot loop.
- **At a usage limit** the session waits for the reset, or another agent takes over when the owner turned that on. Two agents never work on one task at the same time.
- **Claude Code deletes a conversation after 30 days** (`cleanupPeriodDays`). The session then goes on in a new one with a recap.
- **From an earlier answer** a new session begins with a copy of the conversation up to there. With an older Claude Code or Codex the app does not offer it. Files are not taken back.
- **An agent that stands still is told,** once in a turn.
- **Old output goes** after 90 days, or the time in the settings, also the beginning of a session that is still in use. A session goes when it did not change for a year. Pinned ones stay whole.

### What changed

The node snapshots the folder into a private Git directory when a turn begins and when it ends, and compares both. So changes by commands are included, and ignored files are not. The repository of the owner is not modified. **Changes from other commits are excluded,** for example when the agent merged the main branch, and one line shows how many files this affects. For this Git computes the state of the folder without the work of the session, and the comparison uses that state. This needs Git 2.38, an older version shows everything. **The node never commits here:** the button for it sends a fixed message to the agent.

**The last turn can be taken back,** but only in a worktree, while the session rests and nobody else writes there. In a worktree that somebody made by hand no other session may be open at all, apart from one that only reads: the hub names the folders of the open sessions, and the node checks them and that it is no main folder of a repository. Only files that the turn changed are put back, and only when nobody changed them afterwards. What stays is named: files over 5 MB, repositories inside, files that something else has replaced, and what a commit from elsewhere brought. Commits stay in every case. The answer to a look names the state that it saw, and the yes counts for exactly that state. Taking back is a turn in the list, so the same way brings the changes again. The agent hears once that its files went back, in front of the next message, unless that is a command such as `/compact`. The button is on the page of the changes, with the last turn and with everything.

A session can have a Git worktree of its own in `.worktrees` of the folder for agents. A worktree with changes stays when its session is deleted. Files that Git ignores count too, [except what a tool makes again](../security-of-agents.md#what-the-node-reads-and-writes). Files of Git LFS are pointers there until somebody runs `git lfs pull`. It is not removed on a press while another agent works or reads there.

**Agents also create worktrees themselves,** and those belong to no session. So a node lists every worktree of the repositories in the agent folders, with its size, its last change and its unpushed content. It does this on request and measures the sizes in the background. The hub adds the session that works in it and stores none of this. The page *Left by agents* of a computer shows them. When a disk is nearly full, *Needs attention* shows the three largest. The app requests them on demand, so no push message contains their names.

**What is surely done goes by itself,** until the owner turns that off. The hub asks each computer once a day. The node names a worktree only when everything in it surely exists elsewhere, nobody used it for a day, and an agent or tsynapse made it (`node/leftovers/done.go`). One that a person made stays in the list, for a removal by hand.

If something cannot be read, the worktree does not count as finished. The response also contains the conversations of Claude Code and Codex that worked in the folder, because an agent that was idle for a week continues in the same place. The node searches their files for the path and only returns their IDs. **The hub then excludes each worktree of a session that is not archived:** one that works in it, or that had one of these conversations, also through a subagent. So a worktree is deleted when its work is finished and its session is archived or deleted.

`agent.clearLeftover` removes one worktree and its branch, after it checked everything again. The node first writes the folder, the branch and the commit to `removed-worktrees.json`. So `agent.bringBackLeftover` can recreate the same worktree for 30 days. The page *Left by agents* lists what was removed in that time. After a day without a change it is removed again. On Windows nothing is removed automatically, because an open file would leave an incomplete folder.

### What was never pushed

`agent.unfinished` finds work that only exists on one computer: uncommitted files, unpushed commits, also on a branch without a worktree, and repositories without a remote. The node only checks on request. It searches the agent folders, not the whole disk, and does not fetch, so "pushed" is based on the local remote-tracking branches. **What it could not read or count in time is listed,** and never counts as finished. The hub stores none of this.

`agent.push` sends one row of it to a new branch `unfinished/…` of its remote. The first answer only says what would go where, with a seal of exactly this work. The push needs that seal, so what changed since is shown again. **The node builds the commit in a private Git folder,** so the folder, its index and its branches stay as they are. The same work always makes the same commit and the same branch, so a second try does no harm. The commit asks the remote to run no builds. Large files, files that look like a secret and repositories inside [stay behind and are named](../security-of-agents.md). The files stay in their folder, so the node remembers a mark of the state that it pushed. The list says that a row was pushed until one of its files changes.

### Merging when it is ready

On the page of a pull request the switch **Merge when ready** merges it later without another confirmation. It applies to that pull request and is off by default. The app shows what it waits for, and which device enabled it. One message reports the result, and the row in `agent_pull_merges` is deleted.

- **Where a rule of the repository holds the merge back** and the repository allows the automatic merge, `agent.mergePullRequestLater` turns that on. GitHub then merges by its rules, also while the computer is off. `agent.mergePullRequestNever` takes it back, also at the next look after a check failed, a review wanted changes or a discussion was opened.
- **Everywhere else the hub looks and merges,** through the computer of the project, so a merge waits for that computer. It looks more often while checks run, and not at all while no switch is on.
- **Ready** (`waitsFor` in `agents/pull_merges.go`) means that no check, review, discussion or conflict holds it back, that nothing changed for some minutes, and that no fewer checks ran than before. Otherwise a push whose checks have not begun yet would look finished.

The switch needs the permission **Comment and merge** for that computer, below the comments. It is not available for a project with its own merge command, because that command is only started manually, and for a repository with a merge queue. [What turns it off](../security-of-agents.md) is described with the other rules about GitHub.

### Repairing by itself

The switch **Repair by itself** on the same page sends an agent what the pull request needs, without another press: checks that failed, once none runs any more, and comments that came after the switch was turned on. It is off at first and belongs to that pull request. A pull request from a fork does not have it.

- **Who hears of it:** the agent that knows the work, first the one of the last repair, then the last session on that branch. When none can go on, a new agent starts in a worktree from it.
- **Which comments count:** those of people who may write to the repository. Bots, approvals and settled discussions do not count.
- **When it ends:** after three repairs, when the agent failed, or when it ended its turn without a push while something is still asked for. **It then ends "Merge when ready" too,** because nobody took care of what was asked. One message says why.

The hub sends it like a planned message, with one id for each repair, so a restart of the hub sends nothing twice. It looks as often as for the merge, and asks GitHub for the comments only when something changed. **A merge waits** until the agent is done and each comment was read. The automatic merge on GitHub is taken back while the agent works. It stays while a comment is only unread, and the hub then reads at once.

### Helpers

A subagent has its own timeline, and the session has one event for it. Claude Code only sends the texts of subagents with `CLAUDE_CODE_FORWARD_SUBAGENT_TEXT`. In Codex each subagent is a thread. The stored output of subagents is limited, because they can do many times more than the agent itself.

### Questions without a project

"Ask anything" starts a session in an empty folder of the node, without a project. The hub sorts the available agents by the usage left of their accounts, and the app shows the one that it will ask.

### Conversations that a computer keeps

Claude Code and Codex store every conversation in files, also those from an ordinary terminal. The search on the page Agents asks each computer that is online, and the node reads the files on demand (`node/agent/conversations`). It has no index: 1.3 GB take a few seconds, and nothing runs between searches.

- **The app shows them below the sessions,** one part for each computer, and the page of one opens at the words that were found. Conversations of sessions stay on the page of the session.
- **The files are only read,** the newest first. After 9 seconds the node answers with what it has and says that there is more.
- **The hub names the conversations of its own sessions,** so the node leaves those out and each one is found once.
- **A position is the place of a line in its file.** The files only grow, so it stays right, and a part of a long conversation is read without the rest.
- **Going on is a copy.** A new session begins with `--fork-session` or `thread/fork`, so the conversation can stay open in its terminal and never changes. The folder and the agent come from the computer, not from the app.
- **Not found:** what helpers said, the output of tools, and conversations that Codex has compressed, which it does not do by default. Those from a folder that is not open to agents are only counted.

### A second opinion

Another agent, or a new session of the same one, reads a plan or an answer and says what it thinks. It may only read. It is an ordinary session with `opinionOf`, so it can be stopped and asked further, but no list, project or count has it. Its program ends after the answer, and it goes when the session that it is about is deleted.

- **It only starts manually,** one at a time per session. It never waits for a limit, is not resumed after a restart and is not handed over.
- **The hub shows the cost before that:** the length of the text, the usage of the last ones, and the usage left. An account with less than 10 % left is not used.

### Ending an agent

The whole process tree ends: the session of the system that the agent was started in, what else its descendants began, and what still carries the mark of the agent in its environment. On Windows a job object holds the tree and ends it as one. On macOS each environment is a question of its own, and that of a protected program stays hidden. So there the node writes down the processes while they start, and reads the mark of one only when its parent has ended, or when it ends the agent. A process is missed only if it begins a session of the system itself, its parent ends within a few milliseconds, and its environment is empty, or hidden on a Mac.

## When Claude Code or Codex change

Both update themselves. `node/agent/kinds.go` lists every message type that the node knows, also those that it ignores on purpose. Any other type is reported in **Needs attention**.

**To update the lists:** `codex app-server generate-ts --out <folder>` writes `ServerNotification`, `ServerRequest` and `ThreadItem`. For Claude Code they are `StdoutMessage` and the requests to the host in `sdk.d.ts` of `@anthropic-ai/claude-agent-sdk`, whose patch version matches the one of Claude Code.

**Skills:** Claude Code finds `~/.claude/skills` automatically, Codex uses another location. The node passes it one folder of symbolic links with `skills/extraRoots/set` and writes nothing into the folders of Codex.

**Accounts and their limits** are read from the CLI, which the node starts for a moment without a prompt. An unknown limit is never shown as 0 %.

The daily usage of a limit is the increase between two readings, which are kept for 35 days in intervals of 15 minutes. After a reset the whole new value counts. Usage right before the reset that was never read is missing.

## Tokens

The numbers come from the conversation files on the computer. The stream does not contain them: Claude Code writes a placeholder for the output there, omits its subagents, and resets its total after a crash.

Claude Code writes one request in one or more lines with the same id, so it is counted once. Codex counts the cache in its input, Claude Code does not, so the node takes it off. `node/agent/tokens` has the files and the fields.

The short number excludes cache reads, about 96 % of all tokens: with them the number would show how long a conversation is, not how much work was done. No price is shown, because with a subscription it would look like a bill.

The device names its time zone, so a day begins at its own midnight. The app asks for the days when somebody opens them.

## Resource usage and limits

A process belongs to an agent if it has the marker of the agent, if its parent does, or if it is in an OS session or process group that a process of the agent created. The kernel keeps the last two after the parent has exited. Work that an agent delegates to another service, such as Docker, is not counted.

Each computer has one limit for all its agents together. The default is 70 percent while somebody uses the computer, and no limit otherwise. At 0 agents are paused, not ended. The hub sends a changed limit immediately, and the node also requests it once a minute, so that a lost message cannot leave agents paused. Active projects share the limit equally.

| | Linux with systemd | macOS, Linux without it | Windows |
| --- | --- | --- | --- |
| How | `cpu.max` for the slice of all agents, with a slice for each project and a scope for each session below it | stops and continues the processes in turns of 100 ms | nested jobs with a hard cap |
| Exact | yes | about, the app says so | yes |

`tsyn try-limit` shows what a limit does on a computer, and `tsyn try-limit --limits 50 -- <command>` holds one command. `TSYN_NODE_LIMIT_AGENTS=false` turns the limit and the lower priority off, and agents hear nothing of the queue. `tsyn heavy` itself still takes turns.

If the system rejects a limit, the app says so, and the node retries every 30 seconds while an agent is open.

## The queue for heavy work

Two full test suites in parallel make a computer hard to use, and neither finishes sooner. `tsyn heavy -- <command>` waits for its turn on this computer, then runs the command and returns its output and exit code. It works without the node and the hub.

- **One runs at a time,** unless `TSYN_NODE_HEAVY_PLACES` in `node.env` allows more. That setting belongs only on a computer that is there for agents. Where its owner works, 1 stays the rule, because a second build takes from the person.
- **A second one begins only where there is room,** in memory and processors. When the limit for agents is half of the processors or less, they never look full, and only the memory decides.
- **Nobody overtakes.** `--alone` is for a measurement or a check of everything.
- **A command that never ends** holds the others for 30 minutes at most.
- **A command that is ended takes everything with it that it started,** and only then the place is free. After `kill -9` of `tsyn heavy` itself the command goes on, and its place stays taken until it ends.
- **A command that somebody paused** with Ctrl+Z gives its place away, also while it waits. When it goes on, it runs beside the next one. This holds only for commands of people, because the limit for agents pauses theirs for moments.
- With the policy that asks, `tsyn heavy -- pnpm test` is asked for once more. A rule that allowed everything behind `tsyn heavy` would allow every command.
