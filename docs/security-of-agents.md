# Security of coding agents

What an agent may do, what it is shown, and what it can show. The rest is in [security.md](security.md), how sessions work in [agents.md](architecture/agents.md).

**An agent runs with the rights of the user who runs the node.** What limits it is the policy of its session, and commands that you allowed always run without a question. So allow commands with that in mind, and choose `ask` for an agent that reads what strangers wrote. "Always" applies there, too, when it was chosen in `ask` or `edit`.

A name of a test behind a promise means [the same as there](security.md#for-a-first-installation).

## For a first session

- **Choose `ask`,** and read each command before you allow it. "Always" can wait until you know what an agent usually runs.
- **Take a folder with a repository that you can restore,** on a computer without sensitive data.
- **An approved command runs as you.** It can read and change everything that your user can, also outside of the folder, and it can use the network.
- **Text from strangers can contain instructions** for the agent: issues, web pages, dependencies.

## Where an agent may run

- **Three things are needed:** `agent` in the capabilities of the computer, at least one folder in `TSYN_AGENT_ROOTS`, and [trust](security.md#nodes) from another device. When trust ends, the node stops its agents. A node that is offline does so when it connects again. (`TestAnAgentWithoutNewsStopsWhenTheHubStopsTrusting`, `TestAComputerThatIsNotTrustedRunsNothing`)
- **An agent starts only inside those folders,** after symlinks are resolved. This limits where it starts, not what an allowed command can reach. (`TestALinkOutOfTheAllowedFoldersIsRefused`)
- **Its environment has no secret of the node:** no `TSYN_` variable and no API key. The agent needs its own login. (`TestAnAgentSeesNoSecretOfTheNode`)
- **Settings, hooks and MCP servers of a project are not loaded,** because a repository could use them to give itself permissions. The owner's own settings apply: a tool that they allow does not ask in `ask` and `edit`, and MCP servers of Codex run in every policy. (`TestAProjectCannotRunItsOwnHelpers`)
- **An approved command can reach the hub as that computer.** It could answer its own request or start another session.

## Policies

| Policy | Claude Code | Codex |
| --- | --- | --- |
| `ask` | mode `default` | read-only sandbox, asks on request |
| `edit` | mode `acceptEdits` | may write in the folder, asks on request |
| `auto` | mode `auto`: its own check blocks risky actions or asks | may write in the folder, its own review decides about actions outside of it |
| `read_only` | mode `plan`, only tools that read files and the web. Anything that would ask is refused | read-only sandbox, never asks |

- **Nothing turns the checks off.** An unknown policy is refused. (`TestNoPolicySkipsPermissionChecks`)
- **`auto` is a check, not a guarantee.** A model of the agent's vendor decides, it can be wrong, and nobody else sees the action first. Use it for folders whose content you can restore. The node never approves anything on behalf of the owner, and no button overrides a blocked action. "Always" does not apply there. (`TestInAutoNothingIsAllowedAlways`)
- **The session shows the policy that is really in force,** also when the program has no `auto`. The other policies turn that mode off, so no setting of a project can turn it on. (`TestASessionSaysWhatRunsInsteadOfAuto`)
- **Every device that may call the hub can change a policy.** The app asks before one that allows more. A stricter one revokes every approval for the session. Each change is a line in the session and in the audit log. (`TestAStricterPolicyEndsAYesForTheSession`, `TestAnAgentThatMayDoMoreIsNoted`)

## Requests

- **No answer means denied.** That covers a timeout, a stopped session, a request that cannot be parsed and a node that exited. After a timeout the agent stops its turn, so it does not try another way. (`TestSilenceIsANo`, `TestAnAgentThatNobodyAnswersStops`, `TestStoppingDeniesWhatStillWaits`)
- **The expiry of a request is fixed when it is created.** An approval counts only while the node waits for it. (`TestARequestExpiresByItself`)
- **An approval for an offline computer is stored on the hub** and counts once, when that computer sends exactly the same request again before it expires. Then the hub checks again whether the login may still answer. A changed request is refused. A stopped session or the expiry discards the approval, and until then everyone who may answer can revoke it. Only a denial replaces an approval, so a page that is still open elsewhere cannot turn a denial into an approval. A denial is stored in the same way. (`TestAKeptYesCountsOnlyForItsQuestion`, `TestAKeptAnswerEndsWithTheRequest`, `TestAKeptAnswerOfALoginThatIsGoneDoesNotCount`, `TestANoReplacesAKeptYes`)
- **A request can be approved only on its own page,** in the app or in the panel of the desktop app, behind the app lock, after its last line was on the screen, and not in the first second. A bubble offers only **Deny**, a notification offers neither. With the app lock on, a bubble shows nothing until the owner has unlocked it.
- **The request shows every argument,** with hidden characters written out. A request that was truncated says so and can only be denied, in the app and in the hub. `nodelink/agent_questions.go` writes and reads that first line and `features/agents/approvals/request.ts` reads it too, so change both together. (`TestALongRequestSaysThatItIsCut`, `TestACutRequestTakesOnlyANo`, `TestTheSummaryShowsTheWholeRequest`)
- **An approval for the session** covers one shell command, character for character, in the same folder. It ends with the process of the session. What the command does can still change, because the agent may edit the script that it runs. (`TestOnlyTheSameCommandIsARepeat`, `TestAYesForTheSessionEndsWithItsProgram`)
- **"Always" covers one shell command,** character for character, in one folder of one repository, on the computers that the owner chose. So one approval can also cover later requests. It is only possible while the computer is online. An approval that is stored for an offline computer never becomes a rule. (`TestEverythingElseStillAsks`, `TestAlwaysIsNeverKeptForAComputerThatIsAway`)
  - **Only a device that may [trust a computer](security.md#trust-from-the-app) can choose it,** on the page of a request, and never for itself. It sends the id of the request, never a command. Every device can remove a rule under Settings for agents > Allowed commands, and the next command asks again. (`TestWhatCannotBeAllowedAlways`)
  - **The hub decides each time,** so a computer stores no rule. A rule applies to the login that created it, and to sessions whose policy allows no more than the one where it was created. It never applies in `read_only` or `auto`, before a plan is approved, or after that login lost its access. It expires 90 days after the approval, and when somebody revokes the trust in its computer or removes the computer. Trust that the settings of the hub give and revoke does not affect it. (`TestARuleEndsWithWhatItStoodOn`)
  - **Never offered:** a shell, `sudo`, an interpreter, a package runner and anything else that starts another program, commands that the hub knows to delete or upload something, a line that contains a secret or whose meaning can change, and everything that is not a simple Bash command. **No list of names is complete.** The protection is that the line stays the same, and that the owner read it. (`TestNeverForGood`)
  - **What the command does can still change.** The agent can write into the script that `pnpm test` runs, and a worktree can contain code from a stranger. So "Always" for such a command allows whatever is written there, with the permissions of the user. The app says so before the approval. **The repository is no protection:** the hub knows it by the address of its remote, and an agent can write that into another folder.
  - **Codex runs such a command outside of its sandbox,** as after any other approval. For both agents an approval means the permissions of the user.
  - **The line stays on the hub** with its request and its rule, and in the backups. Each use is a line in the session and in the audit log, with the id of the rule and without the command.
- **A question changes nothing,** and its answer never approves a command. When Codex asks for a secret, the node refuses, because the answer would be stored. (`TestASecretIsNeverAskedFor`)
- **Before a plan is approved nothing is changed,** and an approved plan does not approve the commands in it. One gap is left: a command that the owner's own settings of Claude Code allow runs also while it plans. (`TestNothingChangesBeforeThePlanIsApproved`)
- **A queued message is checked again before it is sent:** its login must still be allowed and the computer still trusted. The same applies to a scheduled prompt. The login is also checked again when a turn continues after a limit or a restart, at a hand-over, and when a manager starts a worker or writes to one. It is the login of the person who wrote to the session last. A worker, and a session that takes over, inherit it. (`TestAMessageOfALoginThatIsNoLongerAllowedIsNotDelivered`, `TestNothingGoesOnByItselfForALoginThatWasTakenAway`)
- **An app that may read notifications can also press their buttons.** So it can send its own text to a session while the phone is unlocked and the app lock is off. It cannot allow a request.

## What an agent writes

A web page that the agent read can make it write anything, so the app treats its text as untrusted.

- **Requests, questions, prompts and output of tools are plain text.** Only an answer and a plan are rendered as Markdown, with components of our own. HTML stays text.
- **Showing an answer never causes a request.** A picture in it is a link.
- **A link asks first,** with its host and full address, and only `http`, `https` and `mailto` are allowed. A link to `localhost` opens at once, but asks when its text names another address.
- **A link to a device** (`tsynapse://devices/…`) shows a card with the state from the hub. Nothing on it opens, wakes or runs until somebody presses it.
- **An answer cannot look like a request.** That has a card and a page of its own.
- **"Ran", "Changed" and the number of failures come from the app,** the command and the path from the agent.
- **Live text is never stored or logged,** and what an agent thinks is not stored either.

## What an agent gets automatically

- **Prompts of the hub** only continue a turn that a restart or a usage limit interrupted. The text is fixed, and everything else stays as it was. `agentsGoOn` turns this off. (`TestTheOwnerDecidesWhetherAgentsGoOn`)
- **A suggested message is text of a model,** and what the agent read may have shaped it. So it is one line without hidden characters, pressing it only fills the message field, and the owner sends it. This is off by default, because each suggestion counts toward the usage limit. (`TestOnlyACleanLineOfThisRunIsSuggested`, `TestAgentsSuggestNoMessageUntilTheOwnerTurnsItOn`)
- **A hand-over at a usage limit gives no new permissions.** It is off by default. The next agent gets the stricter policy, and no request is carried over. Its vendor receives the prompts and answers of the first agent. (`TestAHandOverNeverAllowsMore`)
- **A second opinion only reads,** with the policy `read_only`, and never asks for more. It gets the task, the plan or answer, and the diff of files that Git does not ignore. So the other vendor receives them, too, and the app names it before. The text of the first agent is marked as material, but it can still mislead the second one.
- **A question to the agent with the most usage left** goes to Anthropic on one day and to OpenAI on another. The app names the agent before anything is sent. It runs in an empty folder of its own, but with the policy `ask`, so it can read other files on the computer. (`TestAQuestionWorksInAnEmptyFolderOfItsOwn`)
- **A scheduled prompt allows no more than the owner could do now.** Login, trust and folder are checked again before each run. It never answers a request, never starts in a folder where another agent may write, and wakes only computers of the person who created it. A repeated one stops after 3 failures in a row at the latest. (`TestAPromptWaitsForAFreeFolder`, `TestAScheduleStopsAfterThreeFailuresInARow`)
- **A manager leads workers without new permissions.** It reaches only its own project. A worker gets the strictest of three policies: the manager's, the requested one and the one in the settings. Requests go to the owner. Text of an agent is quoted under a sentence of the hub and never counts as text of the owner. A model can still be misled by what it reads, so the real limit is the policy. See [projects.md](architecture/projects.md#the-tools-of-a-manager). (`TestAWorkerNeverMayMoreThanItsManager`, `TestNoTextOfAnAgentLeavesItsQuote`)
- **What an agent [leaves for the owner](architecture/left-for-the-owner.md)** is its text, never an instruction of the owner.
- **Skills of the owner** are text and scripts that Codex may follow, with the policy of the session as for any other command. The node reads them and writes only links into its own folder.
- **Instructions,** `CLAUDE.md` and `AGENTS.md`, are text that every later agent reads, so whoever may change them leads all of these agents. The hub takes a change only from a device with a login. An approved command of an agent can change them, too, as every file of the user, and it reaches the hub as its computer.

## What the node reads and writes

- **Taking a conversation back asks no model.** The node starts the agent for a moment without tools, hooks, MCP servers and settings, or only asks the app server of Codex, and sends no message. The hub names the conversation and the messages, and the node refuses anything that is not a plain ID. It needs the same login as a message. The files go back only after a look at them, as when a turn is undone. (`TestAConversationGoesBackToBeforeAMessage`, `TestTheFilesGoBackWithTheConversation`)
- **The Git repository is untrusted input.** Git runs with fixed arguments and a private Git folder, without hooks, filters, pagers or settings of the repository. This creates no commit, branch or stash in the repository, and undoing a turn does not either. Undoing writes files only in a worktree that no other session uses, never in the main folder of a repository, and Git refuses to overwrite a file that changed since it was read. Diffs go to the app that asks and are not stored on the hub. (`TestNothingOfTheRepositoryRuns`, `TestTheRepositoryStaysAsItWas`, `TestNothingIsWrittenWhenAFileChangedSinceTheLook`)
- **The private folder has copies** of files that were not committed, up to 100 MB, never those that Git ignores. It is deleted with the session. (`TestWhatTheOwnerIgnoresEverywhere`, `TestTheBeginningGoesWithTheSession`)
- **A worktree is the one thing that the node writes into a repository,** and only when the owner chose it: a branch `agent-…` and its entry. It is removed on request or with its session. When files are not committed or a commit is on no branch, it stays until a second confirmation, which names what would be lost. **Every file that Git ignores counts, too,** such as a local database, notes or a key, except what a tool can generate again. That is a list of known names, such as `node_modules`, `build`, `target` and `*.pyc` (`node/git/ignored.go`), a folder that its tool marks as a cache (`CACHEDIR.TAG`), and a Python environment. Your own files in such a folder are deleted without a warning. (`TestAWorktreeWithChangesNeedsAYes`, `TestAnIgnoredFileNeedsAYesToo`)
- **The list of worktrees** names their folders, branches and the first 20 files that Git ignores. It goes to the app that asks and is not stored on the hub.
- **Instructions are read and written** only in the folders for agents and in the folders of Claude Code and Codex of that user. Only the two names `CLAUDE.md` and `AGENTS.md` are possible, and a link is followed only to a Markdown file inside of the folders for agents, or in the home folder for the personal ones. (`TestInstructionsNeverLeadOutOfTheFolders`) A file is saved only while it is still the one that was read. (`TestInstructionsThatChangedMeanwhileStay`) The hub stores and logs no text of them, and the audit log has each change without the name of the file.
- **The caches of builds** of Go, Gradle and Cargo are outside the folders for agents. The node only measures them and never deletes one. Their folders and sizes go to the app that asks. (`TestACacheOfBuildsIsWeighedAndStays`)
- **A worktree can also be removed without a question,** including one that an agent created with Git, but only when it is [surely done](architecture/agents.md#what-changed). **One that you created by hand stays,** unless an agent worked in it. The hub can only ask: the node checks everything itself, right before it removes something, and only below the folders for agents. Git checks once more and refuses when a file was added in the meantime, without filters or hooks of the repository. It can be restored for 30 days, but without the files that tools generated in it, and without the reflog of that worktree. `removeDoneWorktrees` turns it off, and the audit log has each removal without the name of the folder. (`TestOnlyWhatIsSurelyDoneMayGo`, `TestAWorktreeThatAPersonMadeStaysUntilAnAgentWorksInIt`, `TestAFolderOutsideOfTheFoldersForAgentsStays`, `TestWhatCameAfterTheLookStays`)
- **To find out which session a worktree belongs to,** the node searches the conversations of Claude Code and Codex for its path. Only their ids leave the computer.
- **The search for unpushed work** reads only repositories in the folders for agents, with the same precautions. Paths and names of branches go to the app that asks. A folder outside is not read, but a branch that is checked out there and belongs to such a repository is named. (`TestLookingChangesNothingAndRunsNothingOfTheRepository`, `TestWorkOutsideOfTheFoldersForAgentsStaysPrivate`)
- **Pushing such work** sends commits to a remote. It happens only after a confirmation that names the address, the new branch and the files, and it never overwrites a branch. (`TestAPushAsksFirstAndSendsOnlyWhatWasSeen`, `TestAPushNeverReplacesABranch`)
  - **It uses the owner's Git login.** The login, the proxy and the program for SSH come from the settings of the owner, never from those of the repository, because an agent can write these. No hook and no filter runs, and only HTTP and SSH are allowed. (`TestAPushRunsNothingThatTheRepositoryNames`, `TestAPushUsesTheSSHOfTheOwner`)
  - **Some files stay on the computer** and are named: new ones that look like a secret by their name, those with a key in them, large ones, and those with a filter, because without it `git-crypt` would send plain text. Commits are pushed as they are, also with a secret in them. (`TestAPushTakesTheWorkToABranchOfItsOwn`)
- **`gh` reads the pull requests** of a branch and of a project, with its own login. The node reads no token. It asks only about the repository of a folder where agents may work, and only while a page shows the answer or one of its two switches is on. The hub stores only the number, title and branch of a pull request while a switch is on, and the text of a repair until the agent has it.
- **A comment and a merge go to GitHub under that login,** so they are off for each computer until a device that may trust computers allowed them once. Each one needs a press, a merge also a confirmation, and both are in the audit log without the text. A merge names the commit that was on the screen. The node refuses when there is a newer one or when a rule of the repository blocks the merge, even if the login is an admin. **What this does not prevent:** from then on every device that may call the hub can use it, and so can an approved command of an agent. (`TestNothingIsWrittenToGitHubBeforeItWasAllowed`, `TestNothingIsMergedAgainstARule`, `TestAMergeNamesTheCommitThatWasRead`)
- **Merge when ready merges later without another press.** Turning it on needs the same permission, a person with a login and a confirmation that says what is included. Before each merge the hub checks again, and names the commit that it checked. It never merges a draft and never bypasses a rule of the repository.
  - **It turns itself off and says why** when a fork pushes, when the target branch changes, when the permission or the login is revoked, when somebody turns it off on GitHub, when GitHub refuses three times to merge or to cancel the merge, when fewer checks than before begin within 30 minutes, and after 14 days without any activity. (`TestAMergeByItselfStopsAndSaysWhy`)
  - **Where GitHub merges automatically, its rules apply.** So a check that the repository does not require can fail, and GitHub merges before the hub has noticed and cancelled it. Turning the switch off cancels it on GitHub, too, and the app says when that did not work. When GitHub refuses that three times, the hub stops trying and tells the owner that GitHub may still merge. When you remove the project or the computer from tsynapse, it stays on at GitHub.
- **Automatic repair sends text from GitHub to an agent without a press.** Only a person with a login turns it on, for one pull request, and never for one from a fork.
  - **Only comments of people with write access count,** and GitHub says who that is. Their text is quoted, truncated, without the comments that GitHub hides, and marked as no permission of the owner. The same applies to the title, the description and the logs, which the agent reads itself. It is told to follow no other comment. That lowers the risk, but a model can still follow what it reads. So a person who can push code can also ask the agent for it here. (`TestOnlyNewWordsOfPeopleWhoMayWriteCount`)
  - **It gives the agent no permission.** A session that continues keeps its policy, and a new one gets the policy that you set for its computer. With **Ask me first** each push still asks you.
- **A merge command of the project** comes from the `package.json` in its folder, and an agent may have changed that. So the app shows it, types it into a terminal and leaves Enter to the owner.
- **The text of a pull request comes from strangers.** The app renders it like an answer of an agent, without loading a picture, and says when it left out a comment that GitHub hides.
- **The address of a remote** loses its login and token before it leaves the computer. (`TestOneRepositoryHasOneAddress`)
- **Limits of an account** are asked from the program. The node reads no file with a login. The name of the account, usually an email address, is in the database of the hub. (`TestTheNameOfAnAccountIsNotLogged`)
- **Tokens are counted** in the conversation files. Only numbers and times leave the computer.
- **Conversations are searched and read only for a person with a login,** and only when they began in a folder where agents may work. The node says how many it left out. The text goes through the hub to the app that asked. The hub stores and logs neither the text nor the search. (`TestOnlyConversationsFromFoldersForAgentsLeaveTheComputer`)
- **The hub detects the type of an attachment from its content.** Only PNG, JPEG, GIF and WebP are shown as pictures, everything else is a download. On the computer they are stored outside of the project, readable only for that user. Text in a picture can contain instructions, but the policy stays the same. (`TestTheTypeOfAnAttachmentComesFromItsBytes`, `TestOnlyPicturesAreShownInAPage`)
- **The local servers of the node for an agent** listen on loopback, need a random token of that run and refuse browsers. The one for requests can only ask. (`TestTheDeskAnswersOnlyItsAgent`, `TestTheTokenOfTheToolsIsInNoArgument`)
- **Never logged and never in a push message:** prompts, output, arguments, questions and answers. A push message names the session, the computer and the tool. The one in the morning has only numbers. **Two names say more:** a question without a folder is named after the first 80 characters of its prompt, and the reminder of what waits for you names up to three pages or files. (`TestPushMessagesNameTheSessionButNothingPrivate`)

## Phones for tests

An agent never gets a phone by default. The owner marks a phone for tests, and agents see only those.

- **The agent gets the whole phone,** as if it held it in its hand: notifications, apps with an account, and tsynapse on it, where the agent can press everything that the owner can. So do not use a phone with private accounts.
- **Only a device that may [trust a computer](security.md#trust-from-the-app) can mark one.** The marked phone itself can no longer trust anything. Every device can revoke the access. (`TestNoPhoneIsForAgentsUntilTheOwnerSaysSo`)
- **The approval for the phone covers all its tools.** `read_only` gets none. (`TestAPhoneIsOfferedToSessionsThatMayDoMoreThanRead`)
- **No shell, no root and no PIN.** The hub builds every command, and no text of the agent becomes part of one. The hub does not connect to a phone on a port that it only guessed. (`TestAnAgentGetsNoPhoneOnAPortThatWasOnlyTried`)
- **The one file is an APK that the agent built,** from its folders. Android checks the signature. It stays on the phone until somebody uninstalls it. (`TestOnlyABuildInsideTheFoldersOfAgentsIsSent`)
- **What the phone shows is data,** quoted under a sentence of the hub, and never an instruction of the owner. (`TestWhatThePhoneShowsIsQuoted`)
- **A simulated phone** is an unprivileged container without access to the internet or the tailnet. Only there can an agent pick files and answer permission dialogs. Another program on that computer can reach its ADB port.
- **Logged:** one line in the audit log for each use of a tool, without a text, a picture or a position. The session shows what the agent typed.

## The devices of the owner

- **An agent sees** the name, the system, online or offline, when it was last seen, and the battery level. It sees no address and no location, and no device that is set to `never` or belongs to a person who may not use this hub. With several people on one hub it also sees the devices of the others. (`TestTheListLeavesOutWhatAgentsMayNotSee`)
- **Waking a device and sending a file need an approval each time,** as long as the setting is `ask`. Only a device that may trust a computer can allow more. (`TestADeviceIsWokenOnlyAfterAYes`, `TestTheOwnerIsAskedBeforeADeviceIsUsed`)
- **Only files in the folder of the session can be sent,** and a symlink cannot lead out of it. The owner sees the path of the file. (`TestWhatIsNotSent`, `TestAFileIsSentOnlyAfterAYesForIt`)
- **A command on another computer needs an approval in every policy,** and the computer must be trusted with `terminal`. After "Allow for this session" exactly this command runs there again without one, until the agent exits. The request shows the computer, the folder and the whole command. Before an approval, the agent learns only that a command cannot run there, never whether the folder or the program is missing. The command runs with the permissions of the owner there, and its output goes to the agent. (`TestACommandRunsOnlyAfterAYesForIt`, `TestAYesForTheSessionCoversTheSameCommandOnly`, `TestNobodyLearnsWhichFoldersExistBeforeTheOwnerIsAsked`)
- **A rule that an agent suggests needs an approval in every policy,** each time, and nothing is stored without one. The request shows the whole rule as a sentence of the hub. A rule can only use a short list of actions, so an agent that was misled by a text cannot put a command or an address into one. When the rule starts an agent, the request shows the whole task, and that agent asks before it does something. An agent learns the names of jobs and tags when it names one that does not exist. (`TestARuleOfAnAgentIsTurnedOnOnlyAfterAYes`)
- **`read_only` gets none of these tools,** and a session whose plan is not approved can only look at the list. (`TestDevicesAreOfferedToSessionsThatMayDoMoreThanRead`, `TestAnUnapprovedPlanOnlySeesTheDevices`)
- **This does not isolate the network.** An approved command can call the hub as its computer.

## Pages of an agent

An HTML page of an agent may run scripts after the owner opened it. Treat it as a page from a stranger: it can contain anything that the agent read. It must not reach the hub, the app, another page or the internet. **The same sandbox applies to every HTML file** that the app shows (`lockedpage`).

| Header | What it prevents |
| --- | --- |
| `Content-Security-Policy` with `default-src 'none'` | Every request. Only what is embedded in the page works |
| `sandbox allow-scripts` | The page has an opaque origin: no cookies, no storage, no new windows, no downloads, no navigation outside of its frame |
| `frame-src` with the one address of the document | The frame cannot send text out in a URL |
| `Connection-Allowlist` | `prerender`, DNS lookups and WebRTC. Chrome supports it, Safari does not |
| `frame-ancestors` | Only the hub and the apps may show the view |

- **What stays open:** in WebKit (iPhone, Safari, the desktop app on macOS and Linux) a page can open a connection with `<link rel="preconnect">`. It transfers no content, but the host name can contain a few characters of text.
- **A node returns only** HTML and Markdown files of at most 4 MB from the folder of the session and the one of the skill `answer-me-with-html`, after symlinks are resolved. A file outside is refused with the same message whether it exists or not. (`TestOnlyAPageOfTheSessionOrOfTheSkillIsRead`)
- **One exception, with a signature:** a file outside that an answer named and that changed since the session began. The node cannot tell who changed it. It signs the session and the exact path with a key that never leaves the computer, and returns the file only for that signature. So the hub cannot ask for a file that no answer named, and a symlink in place of the file is not followed. (`TestASealOutlivesTheProgram`, `TestAPageOpensOnlyWhenAnAnswerNamesIt`)
- **A page with a star** can still be opened after the output of its session was deleted, only by the path that the hub stored from an answer.
- **A copy in Files** of what an agent sent comes only from inside the folder of its session, after symlinks are resolved, and only from a path that the hub stored when the agent sent it. A folder is refused, and so is a file that became a symlink in the meantime. The audit log has the session and the result, never a name. (`TestAFileOfAnAgentGoesToTheHubOnlyFromItsFolder`)
- **A path in a text never reaches another computer.** The node looks for the file as soon as an answer names it, and Windows would log in to the server in a path such as `\\server\share`. So such paths, and the network folders of macOS and Linux (`/net`, `/Network`, `/afs`), are skipped before anything opens them. Only a session or a home folder that is on a network share itself can show its files. (`TestATextLeadsToNoOtherComputer`)
- **A Markdown document runs nothing.** The app renders it like an answer, and its links ask first.
- **A page can hand over one text,** which the app shows. Only the owner puts it into the message field and sends it. Hidden characters are removed.
- **On a phone** the web view has no storage, files, location, camera or microphone, and links do not work.

`TestAHostilePageReachesNothing` in `hub/hostile_page_test.go` opens a page in Chrome that tries about 60 ways to escape. **A change of the headers needs the same check in WebKit by hand.**

## Pictures of an agent

- **Only PNG, JPEG, GIF and WebP** of at most 10 MB from the folder of the session. The hub detects the type from the content. A session with `read_only` shows none. (`TestOnlyAPictureOfTheSessionIsRead`)
- **A picture cannot pass as a message of tsynapse.** It has a frame with "Picture from the agent", and a request is never a picture.

## Web pages that an agent runs

A development server has no authentication and often serves more than its page. So the node never opens it to the tailnet. It starts a proxy for one device.

- **Only a press opens it,** and only for the device that asked. Tailscale identifies the other end of each connection. (`TestOnlyTheInvitedDeviceSeesTheRunningPage`)
- **An address with 128 random bits** becomes a cookie, so another program on that device has no access. The proxy refuses every request with another `Origin`, and every WebSocket without the right one. A `GET` without an `Origin` is allowed, for example for a picture in a page on another port of that computer. That page cannot read the response. (`TestAnotherPageOfTheSameComputerGetsNothingDone`)
- **The development server sees only cookies that it set itself,** not the logins of other services on that computer. (`TestTheProgramSeesOnlyItsOwnCookies`)
- **Only programs of this session.** The node checks again before each connection, and there is no proxy when another program could answer on that port. (`TestThePortOfAnotherProgramIsNeverShown`)
- **It closes** 30 minutes after the last request, 12 hours after it was opened last, and with the session. There are at most 5. (`TestADoorClosesByItself`, `TestADoorClosesAtLastAlsoWhenItIsUsed`, `TestThereAreOnlySoManyDoors`)
- **What this does not prevent:** the page runs in the browser and can do what every web page can, also reach the internet. It cannot control the hub. It can set cookies for the address of its computer.

## Notifications that an agent reads

Off by default. The owner turns it on, on a device that may trust a computer. The texts go to Anthropic or OpenAI.

- **Left out is the same as [for a summary](#notifications-that-an-agent-sums-up).** (`TestAnAgentReadsNothingThatIsSecret`)
- **An agent reads notifications of the devices of the login that owns its computer and of devices with a tag,** and of none that is set to `never`. On a computer with a tag it reads those with a tag, and all others only when they belong to one person. (`TestAnAgentReadsOnlyWhatItsOwnerMayShow`)
- **The text comes from strangers and can contain instructions.** It is quoted, which lowers the risk but does not remove it. So a session in `auto` does not get the tool. One that is changed to `auto` later still knows what it read. Read a command with extra care after the agent read messages. (`TestANotificationIsQuotedAsData`, `TestNotificationsAreOfferedOnlyWhileTheOwnerAllowsIt`)
- **This does not limit a shell.** An approved command can ask the hub for the list.

## Notifications that an agent sums up

Off by default. The owner turns it on, on a device that may trust a computer. The hub decides what is never sent, and when in doubt a text is left out:

- **one-time codes and passwords,** detected by words in 17 languages and by their format (`TestATextWithACodeIsNeverSentWhereverTheCodeStands`, `TestCodesAndPasswordsAreFound`),
- **banks and wallets,** known by the name, the publisher or the category in Google Play, also as a sender or as a text about a balance or a payment. The owner cannot allow these, and an app that turns out to be one is turned off (`TestNewsOfMoneyIsNeverSent`, `TestTheOwnerChoosesTheAppsButNeverABank`, `TestAnAppThatTurnsOutToBeABankIsTurnedOff`),
- **Android apps that Google Play does not list, or that the hub did not look up there yet,** until the owner allows one, and apps that the owner leaves out. (`TestANewAppIsHeldBackUntilItWasLookedUp`, `TestOnlyWhatMayBeSentReachesAnAgent`)

Long numbers and links are removed from every other text. **This detects words, not meaning:** a code without any such word is sent.

The agent has no tools, no hooks, no memory and no project, and runs in an empty folder. An `@` before a name is replaced, because Claude Code would read a file with that name. A text can still make it write something wrong, so the summary has no links, and says that an agent wrote it.
