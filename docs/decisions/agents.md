# Agents

What would let an agent do more than the owner said, send something away, lose work or use up a subscription when somebody changed it by mistake. How it all works is in [agents.md](../architecture/agents.md) of the architecture, and what is guaranteed in [security-of-agents.md](../security-of-agents.md).

## What an agent may do

| Decision | Why |
| --- | --- |
| The project settings of Claude Code and Codex are not loaded, and Codex gets every folder up to the root marked as untrusted | They can allow tools and run hooks, so a cloned repository could approve its own commands. Codex otherwise trusts a folder for good as soon as a session may write in it |
| Codex gets that mark in the config of each thread and also with `--config`, as long as it takes that option. A session does not start when neither holds, or when only the thread has it and the owner's own settings trust the project | Codex calls `--config` deprecated since 0.175.0. But it forgets the mark of a thread when it loads its MCP servers again, for example after a change of plugins, and then starts those of a project that the owner trusts. Tried with 0.140.0 to 0.180.0 |
| A `read_only` session of Claude Code has no shell | Plan mode still runs what the settings of the user allow |
| A request is allowed only on its own page or, when it is short, on its card in the conversation, not from a list, a notification or a bubble | Both use the same check that the whole request was read. A long one or a change of files needs the room of a page. A refusal runs nothing, so a bubble may refuse |
| An approval for the session is kept by the node and compared with the exact command. The rules that Claude Code suggests and `acceptForSession` of Codex are not used | A suggested rule can cover more than the command on the screen, and Codex does not say what it compares |
| "Always" allows one exact line in one folder. The hub reads it with `mvdan.cc/sh` and offers "Always" only for plain commands with fixed words | What a prefix leaves open is the way around it: more arguments, a pager, another program behind it. A search in the text misses quotes and joined commands |
| Such a rule counts only for the login that made it, never in `auto`, never in a session that allows more, and for 90 days also when it is used | In `auto` the program asks because an action looked wrong. In `edit`, `pnpm test` runs whatever the agent wrote a second ago |
| Rules for "always" live on the hub, and the node asks each time | A copy on a computer would still allow while it is away from the hub that took the rule off |
| The computer of the agent asks for the signature of a dangerous step, not the hub. A command that it cannot read is refused without a question | The hub could be told a lie. A person cannot judge such a command either |
| A stricter policy revokes every approval for the session | Whoever wants to be asked again does not remember what was allowed before |
| While an agent plans, the node refuses every request without a question, and the automatic checks of the programs are off | "Changes nothing before the plan is approved" has to hold also when somebody approves by habit |
| A template stores the permission that the page showed, and a planned prompt the policy of the moment when it was made | A later change of the settings would silently let them do more |
| A policy that the hub does not know counts as the narrowest | It can only come from a later version, after somebody rolled back |
| The first worker of a project on another computer needs a yes of the owner, which then counts for this project there until it is taken back | A manager can be misled by what it reads, and its task then runs where the owner did not expect it. A question for each worker would soon be pressed away unread |
| The hub keeps the start of a worker until the owner answered, and the manager goes on | A tool that waits for a person blocks the manager for hours, and a restart of the hub or of the node would lose the start |
| A session that may do everything gets its yes from the node, not from the mode of the vendor that skips all checks | That mode stays blocked, so that a mistake in a start can never turn it on |
| The node takes over the requests of Claude Code when the `PermissionRequest` hook did not run for 5 seconds. Such a request cannot be allowed for the session | Without that the agent would wait forever. The program does not say there in which folder the command runs |
| Attachments are allowed with one `Read` rule, not with `--add-dir` | `--add-dir` would let an agent with the policy `edit` change them |
| A session continues automatically only while the login that asked it last is allowed | The person who created it can have left the tailnet |

## Other devices and programs

| Decision | Why |
| --- | --- |
| A command on another computer rings each time, also with `allow` and in `auto` | A setting for a device cannot say which commands are harmless, and the program of the agent only looks at commands on its own computer |
| Such a command is a list of arguments and has no shell | The owner could not see where one argument ends |
| An agent gets the same answer for a missing folder and a missing program before the owner is asked | With two answers it could look through the folders of another computer, and nobody would notice |
| An agent sends and shows only files that lie in the folder of its session. An HTML or Markdown file elsewhere opens only when an answer named it | The node runs with the rights of the owner and reads what the agent may not. The folder for temporary files has files of every program |
| Agents read notifications by the rules of the summaries, without links and long numbers | The hub promises that a bank is never sent to an agent. A link to sign in is as good as a code, and a link of a stranger could lead an agent somewhere |
| What an agent writes to another one is quoted line by line under a fixed sentence, and stays so in the events | A model sees only text. An older app would show it as the words of the owner |
| Only the settings of the owner can name another place for the notes of Claude Code | A project can name any folder in its own settings, and the node would read it |
| Nothing is written into the settings of Claude Code and Codex for skills and MCP servers | It would change the sessions that the owner starts without tsynapse |
| A skill that holds other skills inside is left out | Codex (0.179.0) lists each `SKILL.md` down to 6 levels, also one that the owner turned off |
| The limits of an account come from the programs of the agents | Their addresses are not documented, and calling them would mean reading the token of the owner |

## Pages and pictures of an agent

| Decision | Why |
| --- | --- |
| A page runs in a sandboxed frame without any network, and the hub serves it. The apps never write its HTML into a frame themselves | The lock is made of headers, and a phone has no place for headers in a frame |
| HTML and SVG attachments are only downloads, and the type of a picture comes from its bytes | Both can carry scripts, which would run with the rights of the page of the hub |
| A web page that an agent runs opens through a proxy in the node, for the one device that asked, and in the browser | `tailscale serve` shows it to the whole tailnet. Through the hub, pages of a stranger would have the origin of the hub |
| The app offers a local address only when a program of the session listens there and the session names it. The node does not try it | It could belong to any program. A request could use up the one that a login in the terminal waits for |
| A program behind the proxy gets only cookies that it set in an answer. `G124` is off there | The browser sends the cookies of every service on that computer. It never sends one with `Secure` back over plain `http` |
| An exported session is always without what looks like a key | A document is made to be given on |

## The work of an agent

| Decision | Why |
| --- | --- |
| Events are written to disk, and the agent is held back when the file is full | A dropped event leaves a gap that nobody can see |
| An agent that nobody answered stops its turn. A late approval counts only when it asks the same again, and never longer than the request | It looked for ways around the missing answer and ended with half the work |
| Changes and snapshots are Git trees in a private Git folder of the node | A stash, a commit or a hidden ref would write into the repository of the owner, and `git status` there runs its filters and `fsmonitor` |
| A turn can be undone only in a worktree, and only when its beginning and its end were looked at in time | In the main folder nobody can tell the work of the owner from the turn. In a trial, two files of the owner went back and a third was deleted |
| The node decides alone whether a worktree is done, and checks it again right before it goes. The hub can only hold one back | A hub that is wrong, old or in other hands can then never remove work |
| A worktree is done only when the main branch of the remote has its commits and its sessions are in the archive | A branch on the remote can be deleted after its pull request was refused. A session that rests continues in the same folder |
| Every file that Git ignores keeps a worktree, except what a tool makes again | With a list of what to keep, a local database was deleted silently |
| A deleted session leaves a worktree with changes on the computer | The work of an agent is never thrown away without a confirmation that names it |
| Unfinished work is pushed in a commit that the node builds beside the repository, without what looks like a secret | A commit in the folder would move its branch and run its hooks in the middle of work |
| Continuing with a conversation from a terminal starts a copy of it | Two programs that write one file would mix what they say |
| The programs take their conversation back themselves (`rewind_conversation`, `thread/revert`), and a new session continues from an earlier answer with `--resume-session-at` | The form of their files is not documented, and a mistake there would lose the conversation. Neither are these ways: they were tried with Claude Code 2.1.357 and 2.1.358 and Codex 0.179.0 |
| An idle agent with work in the background is kept for up to 24 hours | An import that the agent had started was killed silently after 30 minutes |
| The queue continues only after a turn that ended as it should | The next instruction was written for a result that is not there |
| A session names the one that it took over from without a foreign key | A table that refers to itself has no order in which a backup can be restored, and the hub then makes none |
| The texts of sessions and conversations have no index | It would be a second copy of private text, and a search takes a few seconds at most |

## Pull requests

| Decision | Why |
| --- | --- |
| The hub merges only when every check passed, no fewer than before, no discussion is open, and nothing changed for a minute, or for five without a check. A push from a fork ends it | Without rules GitHub says yes at once, also with a red check. A fresh push has no checks for some seconds |
| A merge goes to the REST address with the commit that was looked at, not through `gh pr merge` | That one can merge past a rule for an admin, delete a branch, or ask in a terminal |
| The script `merge` of a project never starts automatically | It lies in a folder where agents write |
| "Repair by itself" leaves out comments of bots and stops after three repairs. The automatic merge ends with it | Two bots could keep each other busy. A comment may say "do not merge this" |
| A pull request is found with GraphQL, not with `gh pr view` or `gh pr list --head` | The first takes a branch name as a number when it looks like one, and the second finds the branches of strangers with the same name |

## Old versions, and what costs a subscription

| Decision | Why |
| --- | --- |
| What an older node must not misread has a method of its own, such as `agent.startPlanned`, `agent.startWorktree`, `agent.startAttached` and `agent.sendNext` | It ignores a field that it does not know, and would change files at once or work in the folder of the owner. It refuses an unknown method |
| The app does not repeat a start automatically | An older hub ignores the `Idempotency-Key` and would start the work twice |
| Handing over at a usage limit is off at first. A task changes hands at most 3 times in 24 hours over all its sessions, and the first agent then does not continue | It passes the work to another company. Two agents at their limits would pass a task to and fro all night |
| A goal stops after 8 turns without anything new, and after 100 in any case | It would run until the subscription is used up |
| A stopped loop stays in Claude Code. The node refuses its rounds with the `UserPromptSubmit` hook | Claude Code has no way to stop a timer from outside, and `--resume` brings it back |
| When a model is overloaded, the owner is asked whether the agent continues with another one. `--fallback-model` of Claude Code is not used | It would answer with another model without a question |
| Claude Code may keep trying without end, and the question comes after 8 tries. `CLAUDE_CODE_RETRY_WATCHDOG_MAX_WAIT_MS` is not set | It would also end the wait for a usage limit |
| One model is suggested: the next cheaper one, otherwise the next more expensive one. The order of cost for Claude is fixed in the node | Claude Code gives prices only to logins with an API key. Codex gives none, so the app says that its model may cost more |

## What an agent takes

| Decision | Why |
| --- | --- |
| Tokens are read from the conversation files, not from the stream | The stream of Claude Code has placeholders, and its total starts anew after a crash |
| `node/processes` reads what an agent takes itself, on macOS with `proc_pid_rusage` | `gopsutil` (4.26) does not tell the time of ended children there, so a build was measured far too low |
| Each agent and each command runs in a session of the system of its own (`setsid`) | On macOS the node could find a process only while its parent lived, and the limit did not hold for the rest |
