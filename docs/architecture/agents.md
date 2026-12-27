# Coding agents

How sessions of Claude Code and Codex run on a computer, ask the owner and are kept within limits. The reasons are in [agents.md](../decisions/agents.md) of the decisions, what an agent may do in [security.md](../security-of-agents.md).

## Sessions

A session is one conversation with an agent in one folder of one computer. The hub keeps the session, its events and its requests. The node runs the agent's own program and translates.

- **A provider is one file** in `node/agent`: `claude.go` drives `claude --print` with JSON on standard input and output, `codex.go` drives `codex app-server`. To add an agent, implement `provider` and add it to `providers()`.
- **A run** is one process of a session. A message to a session whose process has ended starts the next run with the agent's own resume id. Both sides send the number of the run, so a late answer from an old one changes nothing.
- **Events are numbered on the node** and written to a file before they are sent. The hub ignores repeats and asks again after a gap. When the file is full, the agent waits.
- **What an agent is still writing** is shown live and not kept (`internal/livetext`). The stored event takes its place.
- **What a computer can do** is said by its provider in `offers`. An older node says nothing, and the app then shows nothing to press.
- **A new way of starting has a method of its own,** such as `agent.startWorktree` or `agent.startForked`. An older node refuses it instead of starting without it.

### Messages

- **A message counts once.** It has an `Idempotency-Key`, and the event of the prompt names it.
- **It waits** for a computer that is away, or on wish for the end of the turn. The queue goes on only after a turn that ended as it should. Otherwise somebody has to look first, and nothing is dropped.
- **A start without an answer stays open** until the computer is back and names its runs. Nobody guesses whether the agent has the message.
- **A prompt for later** is a job (`jobs` knows when, `agents` knows how). It goes out once, can wait for its computer, a turn or a folder, and can wake the computer.
- **A turn can begin without a message,** when work in the background ends. Claude Code says `init` at the start of each turn, Codex `turn/started`, and the node goes by that. When such a turn ends within 2 minutes after a "Finished", the next one waits until they are over, and comes only when nobody read the answer and the agent still rests.
- **Pictures and files go ahead of the prompt.** The hub finds their type in the content, and the node fetches them before the agent hears anything.

### The suggested message

Some seconds after an answer Claude Code can say in one line what the owner may want to write next. The node asks for it with `--prompt-suggestions`, only when the switch in Settings > Agents is on and `claude --help` names the option. A start waits up to 10 seconds for that answer. When it comes later, the last one of that program counts. Without any the agent starts without suggestions, and the log of the node says so. Turned off, the hub forgets what was suggested and tells running agents, also one whose node comes back later. The node then sends `set_prompt_suggestions_paused`, which Claude Code calls internal. A program that refuses it or goes on suggesting ends when it rests, and the next message starts it again. Turned on, an agent that began without the option takes it with its next start.

- **Often none comes:** [after an error, near a usage limit, in a plan or when the conversation is no longer in the cache](https://code.claude.com/docs/en/interactive-mode.md#prompt-suggestions). Codex has nothing like it.
- **The hub keeps it on the session** until the next turn begins. It is no event of the timeline, rings nowhere and is missing in lists.
- **Workers of a manager and second opinions are not asked,** because the owner does not write the next message there.

### Requests

- **A permission, a question and a plan are requests of different `kind`.** They wait as long as the owner chose, are pushed, reminded of and taken back in the same way.
- **When nobody answers, the agent stops its turn.** It does not go on after a no that nobody said.
- **An answer waits for a computer that is away.** The node asks each open request again after a lost link, with the same id. The hub keeps the answer beside the request, which stays open, and gives it as the reply to that. So a node needs nothing new for it. When the request is gone by then, the answer is dropped and a notification says so.
- **A yes for the session** is kept by the node and holds for exactly the same command in the same folder.
- **"Always" is a rule of the hub** (`agents/approval_rules.go`): one command, one folder of one repository, one computer, and the login that made it. The node tells the command, the address of the repository and the folder in it, and the hub answers by itself when all of it is the same. So a rule counts for Claude Code and Codex, in every clone and worktree on that computer. `internal/commandline` reads the line and says which commands never get one.
- **Claude Code asks in two ways,** through a `PermissionRequest` hook and through its permission host on standard input and output. The node joins both, so a request rings once. Only the host offers `AskUserQuestion` and `ExitPlanMode`.
- **Codex** sends `item/tool/requestUserInput`, and ends a turn of its mode `plan` with an item of type `plan`.
- **`auto` is the automatic mode of the program,** and tsynapse keeps no list of commands for it. The policy of a session is the wish. What the program really does stands next to it.

### Going on

- **After a restart in the middle of a turn** the hub resumes the session with a visible prompt, at most twice an hour, so an agent that ends its own node cannot loop.
- **At a usage limit** the session waits for the reset, or another agent takes over when the owner turned that on. Two agents never work on one task at the same time.
- **Claude Code deletes a conversation after 30 days** (`cleanupPeriodDays`). The session then goes on in a new one with a recap.
- **From an earlier answer** a new session needs Codex 0.179.0 or Claude Code 2.1.358. Files are not taken back.
- **An agent that stands still is told,** once in a turn.
- **Old output goes** after 90 days, or the time in the settings, and the session after a year. Pinned ones stay.

### What changed

The node writes the state of the folder into a private Git folder when a turn begins and when it ends, and compares. So files that a command made are there too, and files that Git ignores are not. The repository of the owner is not touched. **What only came from elsewhere is left out,** for example when the agent took over the main branch, and one line says how many files that are. For this Git works out what the folder would hold without the work of the session, and that is the state to compare with. This needs Git 2.38, an older one shows everything. **The node never commits here:** the button for it sends the agent a fixed message.

**The last turn can be taken back,** but only in a worktree, while the session rests and nobody else writes there. In a worktree that somebody made by hand no other session may be open at all, apart from one that only reads: the hub names the folders of the open sessions, and the node checks them and that it is no main folder of a repository. Only files that the turn changed are put back, and only when nobody changed them afterwards. What stays is named: files over 5 MB, repositories inside, and files that something else has replaced. Commits stay in every case. The answer to a look names the state that it saw, and the yes counts for exactly that state. Taking back is a turn in the list, so the same way brings the changes again. The agent hears once that its files went back, in front of the next message, unless that is a command such as `/compact`. The button is on the page of the changes, with the last turn and with everything.

What came from elsewhere stays, too: each file that a commit made elsewhere changed during the turn, for example when the agent took over the main branch.

A session can have a Git worktree of its own in `.worktrees` of the folder for agents. A worktree with changes stays when its session is deleted, but [most files that Git ignores](../security-of-agents.md#what-the-node-reads-and-writes) do not count as changes. Files of Git LFS are pointers there until somebody runs `git lfs pull`. It is not removed on a press while another agent works or reads there.

**Agents also make worktrees by themselves,** and those belong to no session. So a computer lists every worktree of the repositories in the folders for agents, with its size, its last change and what is only there. It looks when somebody asks and measures the sizes in the background. The hub adds the session that works in it and stores none of it. The page *Left by agents* of a computer shows them. When a disk fills up, *Needs attention* names the three largest. The app asks for them then, so no message to a phone holds their names.

**What is surely done goes by itself,** until the owner turns that off. The hub asks each computer once a day with `agent.doneLeftovers`, and again after an hour when heavy work runs there or it was away. The node names a worktree only when all of this is true:

- Everything in it is committed, and the main branch of its remote has every commit.
- It holds no file that Git ignores, except what a tool makes again.
- Git is not in the middle of something there, such as a rebase, and hides no changed file.
- It is not locked, and not the main branch.
- Nothing in it changed for 24 hours, no program runs in it, and no agent works in it.
- An agent worked in it, or tsynapse made it. One that a person made stays in the list, for a removal by hand.

What cannot be read counts as not done. The answer also names the conversations of Claude Code and Codex that worked in the folder, because an agent that rests for a week goes on in the same place. The node looks for the path in their files and tells only their ids. **The hub then holds back each worktree of a session that is not in the archive:** one that works in it, or that had one of these conversations, also through a helper. So a worktree goes when its work is done and its session is in the archive or deleted.

`agent.clearLeftover` removes one worktree and its branch, after it checked everything again. The node writes the folder, the branch and the commit down first, in `removed-worktrees.json`. So `agent.bringBackLeftover` can make the same worktree again for 30 days. The page *Left by agents* lists what went in that time. After a day without a change it goes again. On Windows nothing is removed by itself, because a file that is in use there would leave half a folder.

### What was never pushed

`agent.unfinished` finds work that exists only on one computer: files that are not committed, commits that no remote has, also on a branch in no folder, and repositories without a remote. The node looks only when somebody asks. It searches the folders for agents, not the disk, and asks no remote, so "pushed" means what the computer last knew. **What it could not read or count in time is named,** and never counts as finished. The hub stores nothing of it.

`agent.push` sends one row of it to a new branch `unfinished/…` of its remote. The first answer only says what would go where, with a seal of exactly this work. The push needs that seal, so what changed since is shown again. **The node builds the commit in a private Git folder,** so the folder, its index and its branches stay as they are. The same work always makes the same commit and the same branch, so a second try does no harm. The commit asks the remote to run no builds. The files stay in their folder, so the node remembers a mark of the state that it pushed. The list says that a row was pushed until one of its files changes.

### Merging when it is ready

On the page of a pull request the switch **Merge when ready** merges it later, without another press. It belongs to that pull request and is off at first. Below it stand what it waits for, and which device turned it on. One message tells the end, and the row in `agent_pull_merges` goes with it.

- **Where a rule of the repository holds the merge back** and the repository allows the automatic merge, `agent.mergePullRequestLater` turns that on. GitHub then merges by its rules, also while the computer is off. `agent.mergePullRequestNever` takes it back, also at the next look after a check failed, a review wanted changes or a discussion was opened.
- **Everywhere else the hub looks and merges,** through the computer of the project. It looks each minute while checks run or that computer is away, otherwise every five minutes, and not at all while no switch is on. One look costs one of the 5,000 points that GitHub gives a login each hour. So a merge waits for the computer.
- **Ready means:** it is no draft and has no conflicts, each check passed, no review is asked for or wants changes, no discussion is open, and nothing changed for a minute, or for five when GitHub shows no check at all. A push with fewer checks than there were before is not merged, and after 30 minutes the switch ends.

The switch needs **Comment and merge** for that computer, below the comments. A project with a merge command of its own has no use of it, because that command starts only by hand, and neither has a repository with a merge queue. [What ends it](../security-of-agents.md) stands with the rest about GitHub.

### Repairing by itself

The switch **Repair by itself** on the same page sends an agent what the pull request needs, without another press: checks that failed, once none runs any more, and comments that came after the switch was turned on. It is off at first and belongs to that pull request.

- **Who hears of it:** the agent of the last repair, then the last session in the folder where the branch or its newest commit is checked out. When none of them can go on, a new agent starts in a worktree from that branch, with the agent and model that this device used last. An agent that is in the middle of a turn is left alone until it ends.
- **Which comments count:** those of people who may write to the repository, which `agent.pullRequestWishes` asks GitHub for each writer. A line comment counts from the moment its review was sent. Bots, approvals and settled discussions do not count. What does not fit into one message comes with the next repair, and a review is never sent in parts.
- **When it ends:** after three repairs, when the agent failed, or when it ended its turn without a push while the checks still fail or a comment asked for something. **It then ends "Merge when ready" too,** because nobody took care of what was asked. One message says why. It ends silently with the pull request.

The hub sends it like a planned message, with one id for each repair, so a restart of the hub sends nothing twice. It looks as often as for the merge, and asks GitHub for the comments only when something changed. **A merge waits** until the agent is done and each comment was read. The automatic merge on GitHub is taken back for that time.

### Helpers

A helper that an agent starts has a timeline of its own, and the session keeps one event for it. Claude Code sends the texts of helpers only with `CLAUDE_CODE_FORWARD_SUBAGENT_TEXT`. In Codex each helper is a thread. What is kept of helpers is limited, because they can do many times more than the agent itself.

### Questions to nobody in particular

"Ask anything" starts a session in an empty folder of the node, without a project. The hub sorts who can answer by the room in the limits of the accounts, and the app names the one it asks.

### Conversations that a computer keeps

Claude Code and Codex keep every conversation in files, also those from an ordinary terminal. The search on the page Agents asks each computer that is on, and the node reads the files at that moment (`node/agent/conversations`). It keeps no index: 1.3 GB take a few seconds, and between searches nothing runs.

- **The app shows them below the sessions,** one part for each computer, and the page of one opens at the words that were found. Conversations of sessions stay on the page of the session.
- **The files are only read,** the newest first. After 9 seconds the node answers with what it has and says that there is more.
- **The hub names the conversations of its own sessions,** so the node leaves those out and each one is found once.
- **A position is the place of a line in its file.** The files only grow, so it stays right, and a part of a long conversation is read without the rest.
- **Going on is a copy.** A new session begins with `--fork-session` or `thread/fork`, so the conversation can stay open in its terminal and never changes. The folder and the agent come from the computer, not from the app.
- **Not found:** what helpers said, the output of tools, and conversations that Codex has compressed, which it does not do by default.

### A second opinion

Another agent, or a new session of the same one, reads a plan or an answer and says what it thinks. It is an ordinary session with `opinionOf`, so it can be read, stopped and asked further, but no list, project or count has it. Its program ends after the answer, and it goes when the session that it is about is deleted.

- **Only a press starts one,** one at a time for a session. It never waits for a limit, goes on after a restart or is handed over.
- **Before that the hub says what it takes:** the length of the text, what the last ones took, and what is left of the limit. An account with less than 10 % left is not asked.

### Ending an agent

The whole process tree ends: the session of the system that the agent was started in, what else its descendants began, and what still carries the mark of the agent in its environment. On macOS each environment is a question of its own, and that of a protected program stays hidden. So there the node reads the marks only when it ends an agent, and writes down the processes while they start. A process is missed only if it begins a session of the system itself and its parent ends within a few milliseconds, and on Linux only if it empties its environment, too.

## When Claude Code or Codex change

Both update themselves. `node/agent/kinds.go` lists every kind of message that the node knows, also those that it leaves out on purpose. Any other one becomes a problem in **Needs attention**.

**To renew the lists:** `codex app-server generate-ts --out <folder>` writes `ServerNotification`, `ServerRequest` and `ThreadItem`. For Claude Code they are `StdoutMessage` and the requests to the host in `sdk.d.ts` of `@anthropic-ai/claude-agent-sdk`, whose last number is the one of Claude Code.

**Skills:** Claude Code finds `~/.claude/skills` by itself, Codex looks elsewhere. The node gives it one folder of links through `skills/extraRoots/set` and writes nothing into the folders of Codex.

**Accounts and their limits** come from the programs, which the node starts for a moment without a prompt. A limit that was not told is never shown as 0 %.

What was used of a limit on a day is the growth between two readings, kept for 35 days in steps of a quarter of an hour. After a limit began anew its whole new value counts, and what was used just before that and never read is missing.

## Tokens

The numbers come from the conversation files on the computer. The stream does not have them: Claude Code writes a placeholder for the output there, leaves out its helpers, and begins its total anew after a crash.

| | Claude Code | Codex |
| --- | --- | --- |
| Files | `projects/*/<conversation>.jsonl` and the folder beside it | `rollout-…` in `sessions` and `archived_sessions` |
| One request | one or more lines with the same message id, counted once | one `token_usage_record`, since Codex 0.160 |
| Input | without what the cache gave or took | with both, so the node takes them off |

The short number leaves out what was read from the cache, about 96 % of all tokens: with it the number would tell how long a conversation is, not how much was done. No price is shown, because with a subscription it would look like a bill.

`GET /agent-token-days` and `GET /agent-limit-days` sum both for up to 31 days. The device names its time zone, so a day begins at its own midnight. The app draws them when somebody opens them: the limits in the card of an account, the tokens of all agents with the four largest projects below the cards, and those of one project on its page.

## What agents take, and their limit

A process belongs to an agent when it carries the mark of the agent, when its parent does, or when it is in a session or a group of the system that a process of the agent began. The kernel keeps the last two also after the parent has ended. What an agent asks another service to do, such as Docker, is not counted.

Each computer has one limit for all its agents together. Without a choice it is 70 percent while somebody uses the computer, and none otherwise. At 0 agents are paused: nothing is ended. The hub tells a computer its limit at once, and the computer also asks once a minute, so no pause stays because one word was lost. Projects share the limit evenly while they work.

| | Linux with systemd | macOS, Linux without it | Windows |
| --- | --- | --- | --- |
| How | `cpu.max` for one scope for each session | stops and continues the processes in turns of 100 ms | nested jobs with a hard cap |
| Exact | yes | about, the app says so | yes |

`tsyn try-limit` shows what a limit does on a computer, and `tsyn try-limit --limits 50 -- <command>` holds one command. `TSYN_NODE_LIMIT_AGENTS=false` turns the limit, the lower priority and the queue off.

When the system refuses a limit, the app says so, and the node asks again every 30 seconds while an agent is open.

## The queue for heavy work

Two full test suites at once make a computer hard to use, and neither is done sooner. `tsyn heavy -- <command>` waits for its turn on this computer, then runs the command and gives back its output and exit code. It works without the node and the hub.

- **One runs at a time,** unless `TSYN_NODE_HEAVY_PLACES` in `node.env` allows more. That setting belongs only on a computer that is there for agents. Where its owner works, 1 stays the rule, because a second build takes from the person.
- **A second one begins only where there is room,** in memory and processors, which is measured over some seconds. When the limit for agents is half of the processors or less, they never look full, and only the memory decides.
- **Nobody overtakes.** `--alone` is for a measurement or a check of everything.
- **A command that never ends** holds the others for 30 minutes at most. The sleep of the computer does not count.
- **A command that is ended takes everything with it that it started,** by force after 10 seconds, and only then the place is free. After `kill -9` of `tsyn heavy` itself the command goes on, and its place stays taken until it ends.
- **A command that somebody paused** with Ctrl+Z gives its place away, also while it waits. When it goes on, it runs beside the next one. This holds only for commands of people, because the limit for agents pauses theirs for moments.
- With the policy that asks, `tsyn heavy -- pnpm test` is asked for once more. A rule that allowed everything behind `tsyn heavy` would allow every command.
