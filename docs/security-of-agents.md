# Security of coding agents

What an agent may do, what it is shown, and what it can show. The rest is in [security.md](security.md), how sessions work in [agents.md](architecture/agents.md).

**An agent runs with the rights of the user who runs the node.** What holds it back is the policy of its session, and commands that you allowed always run without a question. So allow commands with that in mind, and choose `ask` for an agent that reads what strangers wrote. "Always" counts there, too, when it was said in `ask` or `edit`.

## For a first session

- **Choose `ask`,** and read each command before you allow it. "Always" can wait until you know what an agent usually runs.
- **Take a folder with a repository that you can restore,** on a computer without sensitive data.
- **An approved command runs as you.** It can read and change everything that your user can, also outside of the folder, and it can use the network.
- **Text from strangers can contain instructions** for the agent: issues, web pages, dependencies.

## Where an agent may run

- **Three things are needed:** `agent` in the capabilities of the computer, at least one folder in `TSYN_AGENT_ROOTS`, and [trust](security.md#nodes) from another device. When trust ends, the node stops its agents, or with its next link when it is away.
- **An agent starts only inside those folders,** after links are followed. This limits where it starts, not what an allowed command can reach.
- **Its environment has no secret of the node:** no `TSYN_` variable and no API key. The agent has to be logged in by itself.
- **Settings, hooks and MCP servers of a project are not loaded,** because a repository could use them to allow itself. The owner's own settings count: a tool that they allow does not ask in `ask` and `edit`, and MCP servers of Codex run in every policy.
- **A command that somebody allowed can reach the hub as that computer.** It could answer its own request or start another session.

## Policies

| Policy | Claude Code | Codex |
| --- | --- | --- |
| `ask` | mode `default` | read-only sandbox, asks on request |
| `edit` | mode `acceptEdits` | may write in the folder, asks on request |
| `auto` | mode `auto`: its own check stops risky actions or asks | may write in the folder, its own review decides about what leaves it |
| `read_only` | mode `plan`, only tools that read files and the web. What would ask is refused | read-only sandbox, never asks |

- **Nothing turns the checks off.** An unknown policy is refused.
- **`auto` is a check, not a promise.** A model of the agent's maker decides, it can be wrong, and nobody else sees the action first. Use it for folders whose content you can get back. The node gives no yes that the owner did not give, and no button lets a stopped action through. "Always" does not count there.
- **The session shows the policy that really holds,** also when the program has no `auto`. The other policies turn that mode off, so no setting of a project can turn it on.
- **Every device that may call the hub can change a policy.** The app asks before one that allows more. A stricter one ends every "yes for the session". Each change is a line in the session and in the audit log.

## Requests

- **No answer is a no.** That covers silence, a stopped session, a request that cannot be read and a node that ended. After silence the agent stops its turn, so it does not try another way.
- **The end of a request is fixed when it is asked.** A yes counts only while the node waits for it.
- **A yes for a computer that is away is kept on the hub** and counts once, when that computer asks exactly the same again before the end of the request. Then the hub looks again whether the login may still answer. A changed request is refused, a stopped session or the end drops the yes, and until then everyone who may answer can take it back. Only a no replaces a yes, so a page that is still open elsewhere cannot turn a no into a yes. A no is kept in the same way.
- **A yes is given only on the page of the request,** in the app or in the panel of the desktop app, behind the app lock, after its last line was on the screen, and not in the first second. A bubble offers only a no, a notification neither. With the app lock on, a bubble shows nothing until the owner is recognised.
- **The request shows every argument,** with hidden characters written out. One that was cut says so, and the app only offers to refuse it. `node/agent/render.go` writes that first line and `features/agents/approvals/request.ts` reads it, so change both together.
- **A yes for the session** covers one shell command, character for character, in the same folder. It ends with the program of the session. What the command does can still change, because the agent may edit the script that it runs.
- **"Always" covers one shell command,** character for character, in one folder of one repository, on the computers that the owner chose. So a yes can also count for later requests. It can only be said while the computer listens. A yes that is kept for a computer that is away never becomes a rule.
  - **Only a device that may [trust a computer](security.md#trust-from-the-app) can say it,** on the page of a request, and never for itself. It sends the id of the request, never a command. Every device can take a rule off under Settings for agents > Allowed commands, and the next command asks again.
  - **The hub decides each time,** so a computer keeps no rule. A rule counts for the login that made it, and for sessions that allow no more than the one where it was made. It never answers in `read_only` or `auto`, before a plan is approved, or after that login lost its access. It ends 90 days after the yes, and when somebody takes the trust in its computer back or removes the computer. Trust that the settings of the hub give and take does not end it.
  - **Never offered:** a shell, `sudo`, an interpreter, a package runner and whatever starts another program, what deletes or sends something out as far as the hub knows it, a line that holds a secret or whose meaning can change, and everything that is no plain command in Bash. **No list of names is complete.** The wall is that the line stays the same, and that the owner read it.
  - **What the command does can still change.** The agent can write into the script that `pnpm test` runs, and a worktree can hold the code of a stranger. So "Always" for such a command allows whatever is written there, with the rights of the user. The app says so before the yes. **The repository is no protection:** the hub knows it by the address of its remote, and an agent can write that into another folder.
  - **Codex runs such a command outside of its sandbox,** as after any other yes. For both agents a yes means the rights of the user.
  - **The line stays on the hub** with its request and its rule, and in the backups. Each use is a line in the session and in the audit log, with the id of the rule and without the command.
- **A question changes nothing,** and its answer is never a yes to a command. When Codex asks for a secret, the node answers that nobody gives it, because it would be stored.
- **Before a plan is approved nothing is changed,** and an approved plan is no yes to the commands in it. One gap is left: a command that the owner's own settings of Claude Code allow runs also while it plans.
- **A message that waits is checked again before it goes out:** its login must still be allowed and the computer still trusted. The same holds for a prompt for later. The login is also looked at again when a turn goes on after a limit or a restart, at a hand-over, and when a manager starts a worker or writes to one. It is the login of whoever asked the session last, and a worker or an heir takes it over.
- **An app that may read notifications can also press what is in them.** So it can send its own text to a session while the phone is unlocked and the app lock is off. It cannot allow a request.

## What an agent writes

A web page that the agent read can make it write anything, so the app treats its text as hostile.

- **Requests, questions, prompts and output of tools are plain text.** Only an answer and a plan are drawn as Markdown, with components of our own. HTML stays text.
- **Showing an answer never causes a request.** A picture in it is a link.
- **A link asks first,** with its host and whole address, and leads only to `http`, `https` or `mailto`. One to `localhost` opens at once, but asks when its text names another address.
- **A link to a device** (`tsynapse://devices/…`) shows a card with the state from the hub. Nothing on it opens, wakes or runs without a press.
- **An answer cannot look like a request.** That has a card and a page of its own.
- **"Ran", "Changed" and the number of failures come from the app,** the command and the path from the agent.
- **Live text is never stored or logged,** and what an agent thinks is not stored either.

## What an agent gets by itself

- **Prompts of the hub** only go on with a turn that a restart or a usage limit ended. The text is fixed, and everything else stays as it was. `agentsGoOn` turns it off.
- **A suggested message is text of a model,** and what the agent read may have shaped it. So it is one line without hidden characters, a press only writes it into the message field, and the owner sends it. It is off at first, because each one counts toward the usage limit.
- **A hand-over at a usage limit gives no new rights.** It is off at first. The next agent gets the narrower policy, and no request goes along. The company behind it gets the prompts and answers of the first one.
- **A second opinion only reads,** with the policy `read_only`, and asks nobody for more. It gets the task, the plan or answer, and what changed in files that Git does not ignore. So the other company gets them, too, and the app names it before. What the first agent wrote stands there as material, but it can still mislead the second one.
- **A question to "whoever has the most room"** goes to Anthropic on one day and to OpenAI on another. The app names the agent before anything is sent. It runs in an empty folder of its own, but with the rights of `ask`, so it can look around on the computer.
- **A prompt for later allows no more than the owner could do now.** Login, trust and folder are checked again before each one. It never answers a request, never starts in a folder where another agent may write, and wakes only a computer of the one who made it. A repeated one ends after 3 failures in a row at the latest.
- **A manager leads workers without new rights.** It reaches only its own project, a worker gets the narrowest policy of the manager, the wish and the settings, and requests go to the owner. Text of an agent is quoted under a sentence of the hub and is never taken for the owner. A model can still be misled by what it reads, so the limit that holds is the policy. See [projects.md](architecture/projects.md#the-tools-of-a-manager).
- **What an agent [leaves for the owner](architecture/left-for-the-owner.md)** is its text, never a wish of the owner.
- **Skills of the owner** are text and scripts that Codex may follow, with the policy of the session as for any other command. The node reads them and writes only links into its own folder.

## What the node reads and writes

- **The Git repository is untrusted input.** Git runs with fixed arguments and a private Git folder, without hooks, filters, pagers or settings of the repository. It gets no commit, branch or stash from this, and neither when a turn is taken back. That writes files only in a worktree where the session is alone, never in the main folder of a repository, and Git refuses to write over one that changed since the look. Changes go to the app that asks and are not stored on the hub.
- **The private folder has copies** of files that were not committed, up to 100 MB, never those that Git ignores. It goes with the session.
- **A worktree is the one thing that the node writes into a repository,** and only when the owner chose it: a branch `agent-…` and its entry. It is removed on wish or with its session. When files are not committed or a commit is on no branch, it stays until a second yes, which names what would be lost. **Every file that Git ignores counts, too,** such as a local database, notes or a key, except what a tool makes again. That is a list of known names, such as `node_modules`, `build`, `target` and `*.pyc` (`node/git/ignored.go`), a folder that its tool marks as a cache (`CACHEDIR.TAG`), and a Python environment. Something of your own in such a folder is deleted without a word.
- **The list of worktrees** names their folders, branches and the first 20 files that Git ignores. It goes to the app that asks and is not stored on the hub.
- **A worktree can also go without a question,** also one that an agent made with Git, but only when it is [surely done](architecture/agents.md#what-changed). **One that you made by hand stays,** unless an agent worked in it. The hub can only ask: the node checks everything itself, right before it removes something, and only below the folders for agents. Git looks once more by itself and refuses when a file came in meanwhile, without filters or hooks of the repository. It can be brought back for 30 days, but without what tools made in it, and without the reflog of that worktree. `removeDoneWorktrees` turns it off, and the audit log has each removal without the name of the folder.
- **To know whose worktree it is,** the node searches the conversations of Claude Code and Codex for its path. Only their ids leave the computer.
- **Looking for work that was never pushed** reads only repositories in the folders for agents, in the same careful way. Paths and names of branches go to the app that asks. A folder outside is not looked at, but a branch in it that belongs to such a repository is named.
- **Pushing such work** sends commits to a remote. It happens only after a yes to a question that names the address, the new branch and the files, and it never replaces a branch.
  - **It signs in as Git of the owner does.** The login, the proxy and the program for SSH come from the settings of the owner, never from those of the repository, because an agent can write these. No hook and no filter runs, and only HTTP and SSH are allowed.
  - **Some files stay on the computer** and are named: new ones that look like a secret by their name, those with a key in them, large ones, and those with a filter, because without it `git-crypt` would send clear text. Commits go as they are, also with a secret in them.
- **`gh` reads the pull requests** of a branch and of a project, with the login that it has. The node reads no token. It asks only for the repository of a folder where agents may work, and only while a page shows the answer or one of its two switches is on. The hub stores nothing of it but the number, title and branch of a pull request while a switch is on, and the text of a repair until the agent has it.
- **A comment and a merge go to GitHub under that login,** so they are off for each computer until a device that may trust computers allowed them once. Each one needs a press, a merge also a question, and both are in the audit log without the text. A merge names the commit that was on the screen, and the node refuses when there is a newer one or when a rule of the repository holds it back, even where the login is an admin. **What this does not lock:** every device that may call the hub can use it from then on, so also an agent whose command somebody allowed.
- **Merge when ready merges later without another press.** Turning it on needs the same permission, a person with a login and a question that says what goes along. Before each merge the hub looks again, and names the commit that it looked at. It never merges a draft, or past a rule of the repository.
  - **It ends and says why** when a fork pushes, when the pull request would go into another branch, when the permission or the login is taken away, when somebody turns it off on GitHub, when GitHub refuses three times to merge or to give the merge back, when fewer checks than before begin within 30 minutes, and after 14 days in which nothing happened.
  - **Where GitHub merges by itself, its rules count.** So a check that the repository does not require can fail and GitHub merges before the hub has looked and taken it back. Turning the switch off takes it back on GitHub too, and the app says when that did not work. When GitHub refuses that three times, the hub stops trying and tells the owner that GitHub may still merge. Only when you remove the project or the computer from tsynapse, it stays on there.
- **Repair by itself sends words from GitHub to an agent without a press.** Only a person with a login turns it on, for one pull request, and never for one from a fork.
  - **Only people who may write to the repository are heard,** and GitHub says who that is. Their words are quoted, cut at a length, without the notes that GitHub hides, and marked as no permission of the owner. So are the title, the text and the logs, which the agent reads itself. It is told to go by no other comment. That lowers the risk, but a model can still follow what it reads. So everything that such a person could push anyway, they can also ask for here.
  - **It allows the agent nothing.** A session that goes on keeps its policy, and a new one gets the policy that you set for its computer. With **Ask me first** each push still asks you.
- **A merge command of the project** comes from the `package.json` in its folder, and an agent may have changed that. So the app shows it, types it into a terminal and leaves Enter to the owner.
- **The text of a pull request comes from strangers.** The app draws it like an answer of an agent, without loading a picture, and says when it left out a note that GitHub hides.
- **The address of a remote** loses its login and token before it leaves the computer.
- **Limits of an account** are asked from the program. The node reads no file with a login. The name of the account, usually an email address, is in the database of the hub.
- **Tokens are counted** in the conversation files. Only numbers and times leave the computer.
- **Conversations are searched and read only for a person with a login,** and only when they began in a folder where agents may work. The node says how many it left out. The text goes through the hub to the app that asked. The hub does not store or log it, and neither what was searched.
- **The hub finds the type of an attachment in its content.** Only PNG, JPEG, GIF and WebP are pictures, everything else is a download. On the computer they lie outside of the project, for that user only. Text in a picture can try to give orders, and the policy stays the same.
- **What the node offers an agent on loopback** needs a random token of that run and refuses browsers. The one for requests can only ask.
- **Never logged and never in a push message:** prompts, output, arguments, questions and answers. A push names the session, the computer and the tool, the one of the morning only numbers. **Two names say more:** a question without a folder is called by the first 80 characters of its prompt, and the reminder of what waits for you names up to three pages or files.

## Phones for tests

An agent never gets a phone by itself. The owner marks one as for tests, and only such phones exist for agents.

- **The owner gives the whole phone,** as if the agent held it: notifications, apps with an account, and tsynapse on it, where the agent can press what the owner can. So a phone with private accounts is no phone for tests.
- **Only a device that may [trust a computer](security.md#trust-from-the-app) can mark one.** The marked phone itself can no longer trust anything. Every device can take the phone back.
- **The yes for the phone counts for all its tools.** `read_only` gets none.
- **No shell, no root and no PIN.** The hub makes every command, and nothing that the agent writes becomes part of one. A phone is not opened on a port that the hub only found by trying it.
- **The one file is an APK that the agent built,** from its folders. Android checks the signature. It stays on the phone until somebody uninstalls it.
- **What the phone shows is data,** quoted under a sentence of the hub, and never a wish of the owner.
- **A simulated phone** is a container without rights and without a way to the internet or the tailnet. Only there can an agent pick files and answer questions for permission. Another program on that computer can reach its ADB port.
- **Kept:** one line in the audit log for each tool, without a text, a picture or a position. The session shows what the agent typed.

## The devices of the owner

- **An agent sees** name, system, on or off, when it was last seen, and the battery. It sees no address and no place, and no device with `never` or of a person who may not use this hub. With several people on one hub it also sees the devices of the others.
- **Waking a device and sending a file need a yes each time,** as long as the setting is `ask`. Only a device that may trust a computer can allow more.
- **Only files in the folder of the session can be sent,** opened in a way that cannot leave it. The owner sees where the file lies.
- **A command on another computer needs a yes in every policy,** and the computer must be trusted with `terminal`. After "Allow for this session" exactly this command runs again there without one, until the agent ends. The question has the computer, the folder and the whole command. Before it, the agent hears only that a command cannot run there, never whether the folder or the program is missing. The command runs with the rights of the owner there, and what it prints goes to the agent.
- **A rule of an agent needs a yes in every policy,** each time, and nothing is kept without one. The question has the whole rule as a sentence of the hub. A rule can only do what is on its short list, so an agent that a text led astray cannot put a command or an address into one. When it suggests to start an agent, the question has the whole task, and that agent asks before it does something. An agent hears the names of jobs and tags when it names one that does not exist.
- **`read_only` gets none of these tools,** and a session whose plan is not approved can only look at the list.
- **This is no wall around the network.** An allowed command can call the hub as its computer.

## Pages of an agent

An HTML page of an agent may run scripts after the owner opened it. Treat it as a page from a stranger: it can hold what the agent read. It must not reach the hub, the app, another page or the internet. **The same lock holds for every HTML file** that the app shows (`lockedpage`).

| Header | What it stops |
| --- | --- |
| `Content-Security-Policy` with `default-src 'none'` | Every request. Only what is inside of the page works |
| `sandbox allow-scripts` | The page has an origin that is nobody's: no cookies, no storage, no window, no download, no way out of its frame |
| `frame-src` with the one address of the document | The frame cannot carry text out in an address |
| `Connection-Allowlist` | `prerender`, name lookups and WebRTC. Chrome knows it, Safari does not |
| `frame-ancestors` | Only the hub and the apps may show the view |

- **What stays open:** in WebKit (iPhone, Safari, the desktop app on macOS and Linux) a page can open a bare connection with `<link rel="preconnect">`. No content goes through it, but the name of the host can carry a few characters.
- **A computer gives only** HTML and Markdown files of at most 4 MB from the folder of the session and the one of the skill `answer-me-with-html`, after links are followed. A file outside is refused with the same words whether it exists or not.
- **One exception, with a seal:** a file outside that an answer named and that changed since the session began. The computer cannot tell who changed it. It signs the session and the exact path with a key that never leaves it, and gives the file only for that seal. So the hub cannot ask for anything that no answer named, and a link in the place of the file is not followed.
- **What has a star** can be asked for after the output of its session went, only by the address that the hub noted from an answer.
- **A copy in Files** of what an agent sent comes only from inside the folder of its session, after links are followed, and only from a path that the hub noted when the agent sent it. A folder is refused, and so is a file that became a link in the meantime. The audit log has the session and the result, never a name.
- **A name in a text leads to no other computer.** The file is looked up as soon as an answer names it, and Windows would log in at the server of a name such as `\\server\share`. So such names, and the network folders of macOS and Linux (`/net`, `/Network`, `/afs`), are left out before anything touches them. Only a session or a home folder that lies there itself can show its files.
- **A Markdown document runs nothing.** The app draws it like an answer, whose links ask first.
- **A page can hand over one text,** which the app shows. Only the owner puts it into the message field and sends it. Hidden characters are removed.
- **On a phone** the web view has no storage, files, location, camera or microphone, and a link leads nowhere.

`hub/hostile_page_test.go` opens a page in Chrome that tries about 60 ways out. **A change of the headers needs the same check in WebKit by hand.**

## Pictures of an agent

- **Only PNG, JPEG, GIF and WebP** of at most 10 MB from the folder of the session. The hub finds the type in the bytes. A session that may only read shows none.
- **A picture is no message of tsynapse.** It has a frame with "Picture from the agent", and a request is never a picture.

## Web pages that an agent runs

A server for development asks nobody who calls and often gives out more than its page. So the node never opens it to the tailnet, only a door for one device.

- **Only a press opens it,** and only for the device that asked. Tailscale names who is at the other end of each connection.
- **An address with 128 random bits** becomes a cookie, so another program on that device does not come in. The door refuses every request that names another origin, and every socket without its own. A `GET` that names none goes through, for example for a picture in a page on another port of that computer. That page does not see the answer.
- **The program sees only cookies that it set itself,** not the logins of other services on that computer.
- **Only what this session runs.** The node looks again before each connection, and there is no door when another program could answer on that port.
- **It closes** 30 minutes after the last request, 12 hours after it was opened last, and with the session. There are at most 5.
- **What it does not lock:** it is a web page in the browser and can do there what every page can, also reach the internet. It cannot drive the hub. It can set cookies for the address of its computer.

## Notifications that an agent reads

Off until the owner turns it on, on a device that may trust a computer. The texts go to Anthropic or OpenAI.

- **Left out is the same as [for a summary](#notifications-that-an-agent-sums-up).**
- **An agent reads the devices of the login that owns its computer and those with a tag,** and none with `never`. On a computer with a tag it reads those with a tag, and all others only when they belong to one person.
- **The text comes from strangers and can hold orders.** It is quoted, which lowers the risk and does not take it away. So a session in `auto` does not get the tool. One that is changed to `auto` later still knows what it read. Look twice at a command after the agent read messages.
- **This is no wall against a shell.** An allowed command can ask the hub for the list.

## Notifications that an agent sums up

Off until the owner turns it on, on a device that may trust a computer. The hub decides what is never sent, and when in doubt a text is left out:

- **one-time codes and passwords,** by words in 17 languages and by their form,
- **banks and wallets,** known by the name, the publisher or the category in Google Play, also as a sender or as a text about a balance or a payment. The owner cannot allow these, and an app that turns out to be one is turned off,
- **Android apps that Google Play does not list, or that the hub did not look up there yet,** until the owner allows one, and apps that the owner leaves out.

Long numbers and links are taken out of every other text. **This finds words, not meaning:** a code without any such word is sent.

The agent has no tools, no hooks, no memory and no project, and runs in an empty folder. An `@` before a name is replaced, because Claude Code would read that file. A text can still make it write something wrong, so the summary has no links, and says that an agent wrote it.
