# Security of coding agents

What an agent may do, what it is shown, and what it can show. The rest is in [security.md](security.md), how sessions work in [agents.md](architecture/agents.md).

**An agent runs with the rights of the user who runs the node.** What limits it is the policy of its session, and commands that you allowed always run without a question. So allow commands with that in mind. For an agent that reads what strangers wrote, choose the [policy](#policies) **Ask me first**. Commands that you chose to allow always run without a question there, too.

The words hub, node, tailnet and tagged machine are explained in [security.md](security.md). A name in brackets is an [automated test](security.md#for-a-first-installation).

## For a first session

- **Choose Ask me first,** and read each command before you allow it. Use **Always allow** only when you know what an agent usually runs.
- **Take a folder with a repository that you can restore,** on a computer without sensitive data.
- **An approved command runs as you.** It can read and change everything that your user can, also outside of the folder, and it can use the network.
- **Text from strangers can contain instructions** for the agent: issues, web pages, dependencies.

## Where an agent may run

- **Three things are needed:** `agent` in the capabilities of the computer, at least one folder in `TSYN_AGENT_ROOTS`, and [trust](security.md#nodes) from another device. When trust ends, the node stops its agents. A node that is offline does so when it connects again. (`TestAnAgentWithoutNewsStopsWhenTheHubStopsTrusting`, `TestAComputerThatIsNotTrustedRunsNothing`)
- **An agent starts only inside those folders,** after symlinks are resolved. This limits where it starts, not what an allowed command can reach. (`TestALinkOutOfTheAllowedFoldersIsRefused`)
- **Its environment has no secret of the node:** no `TSYN_` variable and no API key. The agent needs its own login. (`TestAnAgentSeesNoSecretOfTheNode`)
- **Settings, hooks and MCP servers of a project are not loaded,** because a repository could use them to give itself permissions. The owner's own settings apply: a tool that they allow does not ask in `ask` and `edit`, and their MCP servers of Codex run in every policy. The node asks Codex before each session whether it took this, and does not start it otherwise. (`TestAProjectCannotRunItsOwnHelpers`, `TestCodexDoesNotStartWithoutTheDistrust`)
- **An approved command can reach the hub as that computer.** There it can read what the hub shows to every device, start another session within the policies that the owner set, and write to every session. For more it [needs the phone](#what-a-computer-needs-the-phone-for). A tagged machine can neither start nor write.
- **A computer that may run agents says itself how busy it is and which repositories it has.** So a program there can make the hub choose this computer for [workers of a project](architecture/projects.md), and read their tasks. It gets no more permissions by that, and the manager sees which computer was chosen. The hub starts nothing there before you [allowed workers of this project](#what-an-agent-gets-automatically) on it. Take back the trust in a computer that you no longer rely on. (`TestAComputerCannotSayThatItHasMoreThanAll`)
- **A tagged machine in `TSYN_ALLOWED_TAGS` starts no agent and loosens none.** It reads, stops an agent and denies a request. A start, a message, a policy, an approval and every other change of agents need a login. (`TestAMachineStartsAndLoosensNoAgent`, `TestAMachineMayOnlySayNo`, `TestEveryOtherChangeOfAnAgentNeedsAPerson`)

## Policies

| Policy | In the app | Claude Code | Codex |
| --- | --- | --- | --- |
| `ask` | Ask me first | mode `default` | read-only sandbox, asks on request |
| `edit` | Change files on its own | mode `acceptEdits` | may write in the folder, asks on request |
| `auto` | Auto, with a safety check | mode `auto`: its own check blocks risky actions or asks | may write in the folder, its own review decides about actions outside of it |
| `read_only` | Only read | mode `plan`, only tools that read files and the web. Anything that would ask is refused | read-only sandbox, never asks |

- **No policy turns the checks off.** An unknown policy is refused. The only way around the questions is [one session that may do everything](#one-session-that-may-do-everything). (`TestNoPolicySkipsPermissionChecks`)
- **`auto` is a check, not a guarantee.** A model of the agent's vendor decides, it can be wrong, and nobody else sees the action first. Use it for folders whose content you can restore. In `auto` the node never approves anything on behalf of the owner, and no button overrides a blocked action. "Always" does not apply there. (`TestInAutoNothingIsAllowedAlways`)
- **The session shows the policy that is really in force,** also when the program has no `auto`. No setting of a project can turn that mode on in another policy. (`TestASessionSaysWhatRunsInsteadOfAuto`)
- **Every device with an allowed login can change a policy.** The app asks before one that allows more, and a computer needs the phone for it. A stricter one revokes every approval for the session. Each change is a line in the session and in the audit log. (`TestAStricterPolicyEndsAYesForTheSession`, `TestAnAgentThatMayDoMoreIsNoted`)

### One session that may do everything

The owner can let one running session work without a single question. The node then answers each permission request of the agent with yes by itself. **An agent like that can delete, send and change whatever your user can,** also because of a text that it read somewhere. Use it only on a computer that you can set up again.

- **It is off until an administrator allows it on that computer,** with the [key of the owner](security.md#the-key-of-the-owner). Without that the node refuses, whatever the hub says. On Windows it cannot be allowed. (`TestOnlyAnAllowedKeyIsAskedToSign`)
- **Each time needs a fingerprint on the phone with that key.** The phone shows and signs which agent, which folder, which computer and what it means. The signature counts once, for this session and this run, and the name of a folder cannot change its meaning. The hub also refuses every device that may not [trust a computer](security.md#trust-from-the-app), the computer of the session itself, and everybody but the login that gave the agent its task. (`TestASignatureCountsOnceAndOnlyForWhatItSays`, `TestASignatureCountsOnlyForTheProgramThatAsked`, `TestTheStatementSaysWhatItMeans`, `TestOnlyWhoMayTrustAComputerLetsAnAgentSkipChecks`)
- **It is no policy, so nothing carries it on.** It cannot be a default, and no rule, schedule or manager can set it. A session that continues from an answer of this one (a fork) does not get it, and neither does the agent that takes over at a usage limit (a hand-over). It ends with the program of the agent, which also closes after 30 minutes without work, at a usage limit and with another policy. (`TestTheChecksComeBackByThemselves`, `TestANewProgramOfTheSessionAsksAgain`, `TestAnotherProgramOfTheSessionHasItsChecks`)
- **Every device can end it at once,** also in the middle of a turn, without a fingerprint. (`TestTheChecksComeBackInTheMiddleOfATurn`, `TestEveryDeviceTurnsTheChecksOnAgain`)
- **Only the phone of the person who allowed it can write to such a session,** because a message is then as good as a command. That holds for schedules, too, and for the answer to an [entry that the agent left for the owner](architecture/projects.md#entries-for-the-owner). Every device can still read it, stop it and let it ask again. (`TestOnlyItsOwnerWritesToAnAgentWithoutChecks`)
- **It is always visible.** All other devices get an urgent message when it begins. The session shows it for as long as it lasts, and each yes of the node is a line that says that the computer gave it, not the owner. Beginning and end are lines in the session, and what a device asked for is in the audit log. A node can report the end of it, never the beginning. When it is not certain whether the node still does it, the session shows that it does. (`TestWithoutChecksTheComputerSaysYesByItself`, `TestTheOwnerLetsAnAgentWorkWithoutChecks`, `TestAComputerOnlyTellsThatTheChecksAreBack`, `TestWhatIsNotSureIsShown`)
- **Some things still reach the owner:** questions, plans, and what an agent asks of tsynapse itself, such as running a command on another computer. `read_only` and a session whose plan is not approved do not get it at all. (`TestAQuestionStillReachesTheOwner`, `TestReadingOnlyAndAnOpenPlanKeepTheChecks`)
- **It is stricter than `auto` with others:** the agent cannot read notifications, and no manager can write to it. (`TestWhatAnAgentWithoutChecksMayNot`)
- **In `auto` the agent works in its asking mode while it lasts,** because the check of the vendor would still block without asking. Afterwards it returns to `auto`. Codex changes that only from its next turn on. (`TestAutoIsBackAfterTheChecks`)
- **The rules of the agent itself stay:** what the settings of Claude Code deny, and its hooks.
- **Codex keeps its sandbox and leaves it for each command that asks.** With `ask` that is everything that writes a file or needs the network. With `edit` and `auto` it is what writes outside of the folder or into `.git`, or needs the network. Such a command has all permissions of the user. The rest stays in the sandbox.

What stays open:

- **A computer where an agent can become root without a password,** and a program that was replaced before. See [what the key does not stop](security.md#the-key-of-the-owner).
- **An agent that starts an agent.** An approved command can run `claude` or `codex` itself with every check off. tsynapse does not see that program.
- **What waited before it began.** A message that another device had put behind the turn, and a loop of the agent itself, still run.
- **A computer that is offline hears of the end only when it connects again.** To end it before, stop the agent on that computer.

### Dangerous steps with a fingerprint

The owner can turn on, for each computer with Linux or macOS, that every dangerous step of an agent there needs a fingerprint on the phone. **It guards against mistakes. It does not stop an agent that wants to get around it.**

- **It is off until an administrator turns it on there,** with `sudo tsyn owner-key --allow <key> --for steps` and the [key of the owner](security.md#the-key-of-the-owner). `sudo tsyn owner-key --forget --for steps` ends it. The app shows both commands on the page of the computer, under Settings. The hub can do neither. When the file with the keys cannot be read, it counts as on. (`TestWithoutTheProtectionNothingChanges`, `TestAnActionIsOnUntilItsLastKeyIsForgotten`, `TestAKeyForStepsSaysWhatItGuardsAndEndsAlone`)
- **Dangerous is** what becomes root, deletes outside of the folder and the temporary folders, drops work or data, rewrites a remote branch, writes to a disk, or turns the computer off. A parser for shell reads the command, not the agent and not the hub.
- **The node checks the signature before the command runs,** over the whole command and the folder. The phone shows the command first. It counts once and only for this request. A yes of the hub without it runs nothing. No session, no rule and no stored approval covers such a step. (`TestADangerousStepRunsOnlyWithASignature`, `TestASignatureCountsForOneStep`, `TestADangerousStepNeedsTheSignatureOfTheOwner`)
- **It holds in every policy, also in `auto` and in a [session that may do everything](#one-session-that-may-do-everything).** The words that the owner signs for such a session name this exception. A session that was allowed without them asks again as soon as the protection is on. (`TestWithoutChecksADangerousStepStillAsks`, `TestAnOldYesToEverythingEndsWithTheProtection`)
- **A command that cannot be read is refused,** such as one whose program is in a variable, and so is every command in PowerShell, and a dangerous one of more than 1,000 characters, because nobody can check that on a phone. The agent is told to write a simpler one. (`TestACommandThatCannotBeReadIsRefusedWithAdvice`)
- **Claude Code asks the node before each command,** through its hook `PreToolUse`. When the node does not answer, the command does not run.
- **Codex works in `edit` there instead of `auto`,** and the session says why. It ignores hooks that nobody reviewed in Codex itself, and `auto` asks only its own review. (`TestCodexWorksInEditOnAProtectedComputer`)
- **The request names why the step is dangerous.** A device without the key can only refuse it or send it to the phone. (`a dangerous step says why and is allowed with a fingerprint`, `a device without a key sends the step to the phone`)
- **Every device can refuse such a step.** Only the yes needs the fingerprint. (`TestASignatureThatTheComputerRefusesAllowsNothing`)

What it does not catch:

- **A program that does it.** `make clean`, a test or a Python file is not looked into, only a shell script that the command names.
- **What Codex runs inside of its sandbox.** It asks only for what leaves the sandbox.
- **A session of Claude Code that ran before.** It asks in `auto` only from its next start on. Stop it to end it at once.
- **A command that a skill of Claude Code runs while it is loaded,** and what an agent starts through an MCP server.
- **A command on another computer.** That computer does not ask for a signature, only the owner is asked, as for each one.

## Requests

- **No answer means denied:** after a timeout, a stopped session, a request that cannot be parsed and a node that exited. After a timeout the agent stops its turn, so it does not try another way. (`TestSilenceIsANo`, `TestAnAgentThatNobodyAnswersStops`, `TestStoppingDeniesWhatStillWaits`)
- **The expiry of a request is fixed when it is created.** An approval counts only while the node waits for it. (`TestARequestExpiresByItself`)
- **An approval for an offline computer is stored on the hub** and counts once, when that computer sends exactly the same request again before it expires. Then the hub checks again whether the login may still answer. A changed request is refused. A stopped session or the expiry discards the approval, and until then everyone who may answer can revoke it. Only a denial replaces an approval, so a page that is still open elsewhere cannot turn a denial into an approval. A denial is stored in the same way. (`TestAKeptYesCountsOnlyForItsQuestion`, `TestAKeptAnswerEndsWithTheRequest`, `TestAKeptAnswerOfALoginThatIsGoneDoesNotCount`, `TestANoReplacesAKeptYes`)
- **By default only a phone or tablet approves,** also "for this session" and for an offline computer, and also on the computer where the agent runs. Otherwise a program there could approve its own request over the hub. [`TSYN_TRUST_FROM`](security.md#trust-from-the-app) can name other devices, or allow `any`. A phone [for tests](#phones-for-tests) and a tagged machine never approve, and a phone that runs a node only when that setting allows it. With `none` and with several logins, any phone or tablet with an allowed login approves. When a device may not approve, the request goes to the phone again. (`TestOnlyAPhoneApprovesARequest`, `TestWhoMayApprove`, `TestAPhoneThatRunsANodeMayNotApprove`)
  - **Every device with a login** can deny, answer a question of an agent, and approve a plan after which the agent still asks before each change. (`TestAComputerSaysNoAndAnswersQuestions`)
  - **Until a phone has used the hub, computers approve.** After that only phones do, until the last phone leaves the tailnet. A lost phone whose [access was taken away](security.md#a-lost-phone) still counts, so that nobody can make the computers approve by shutting out your only phone. In that case open tsynapse on another phone, or remove the lost one in Tailscale. The Security page of the app says who approves. (`TestALostPhoneLetsNoComputerApprove`)
  - **With several logins, computers stop approving for everyone** as soon as one person has used a phone. Otherwise the computer of a person without a phone could approve what an agent of somebody else asks for. Where `TSYN_TRUST_FROM` names devices, no other one ever approves by itself. (`TestWhoMayApprove`)
  - **The owner can let computers approve** on the same page. Only a device that may trust a computer can turn that on, and every device can turn it off. A [restore of the hub](security.md#what-is-stored) turns it off. (`TestOnlyATrustedDeviceLetsComputersApprove`)
- **A request can be approved only where all of it can be read:** on its own page, or on its card at the end of the conversation, in the app or in the panel of the desktop app. Both are behind the app lock, allow only after the last line was on the screen, and not in the first second. The card shows two lines, says why a step is dangerous, and allows only when that is the whole command or its end was read. For a long request, one that changes files, one that was truncated and one for workers on another computer it offers only **Deny**, and opens the page. (`takes no press in the first second, also not one that began in it`, `is shortened, and allowed only after its end was on the screen`, `works only after the end of the request was on the screen`) A list of requests only leads to the page. A chat bubble of Android offers only **Deny**, a notification offers neither. With the app lock on, a bubble shows nothing until the owner has unlocked it.
- **The request shows every argument,** with hidden characters written out. A request that was truncated says so and can only be denied, in the app and in the hub. (`TestALongRequestSaysThatItIsCut`, `TestACutRequestTakesOnlyANo`, `TestTheSummaryShowsTheWholeRequest`)
- **An approval for the session** covers one shell command, character for character, in the same folder. It ends with the process of the session. What the command does can still change, because the agent may edit the script that it runs. (`TestOnlyTheSameCommandIsARepeat`, `TestAYesForTheSessionEndsWithItsProgram`)
- **Always allow covers one shell command,** character for character, in one folder of one repository, on the computers that the owner chose, also for later requests. It is only possible while the computer is online. An approval that is stored for an offline computer never becomes a rule. (`TestEverythingElseStillAsks`, `TestAlwaysIsNeverKeptForAComputerThatIsAway`)
  - **Only a device that may [trust a computer](security.md#trust-from-the-app) can choose it,** on the page or the card of a request, only for a task of its own login, and never for itself. It sends the ID of the request, never a command. Every device can remove a rule under Settings > Agents > Always allowed, and the next command asks again. After a [restore of the hub](security.md#what-is-stored) every rule is off until its person turns it on there. (`TestWhatCannotBeAllowedAlways`, `TestARuleThatARestoreTurnedOffAsksUntilItsPersonTurnsItOn`)
  - **The hub decides each time,** so a computer stores no rule. A rule applies to the login that created it, and to sessions whose policy allows no more than the one where it was created. It never applies in `read_only` or `auto`, before a plan is approved, or after that login lost its access. It expires 90 days after the approval, and when somebody revokes the trust in its computer or removes the computer. Trust that the settings of the hub give and revoke does not affect it. (`TestARuleEndsWithWhatItStoodOn`)
  - **Never offered:** a shell, `sudo`, an interpreter, a package runner and anything else that starts another program, commands that the hub knows to delete or upload something, a line that contains a secret or whose meaning can change, and everything that is not a simple Bash command. **No list of names is complete.** The protection is that the line stays the same, and that the owner read it. (`TestNeverForGood`)
  - **What the command does can still change.** The agent can write into the script that `pnpm test` runs, and a worktree can contain code from a stranger. So **Always allow** for such a command allows whatever is written there, with the permissions of the user. The app says so before the approval. **The repository is no protection:** the hub knows it by the address of its remote, and an agent can write that into another folder.
  - **Codex runs an approved command outside of its sandbox.** For both agents an approval means the permissions of the user.
  - **The line stays on the hub** with its request and its rule, and in the backups. Each use is a line in the session and in the audit log, with the id of the rule and without the command.
- **A question changes nothing,** and its answer never approves a command. When Codex asks for a secret, the node refuses, because the answer would be stored. (`TestASecretIsNeverAskedFor`)
- **Before a plan is approved nothing is changed,** and an approved plan does not approve the commands in it. One gap is left: a command that the owner's own settings of Claude Code allow runs also while it plans. (`TestNothingChangesBeforeThePlanIsApproved`)
- **A queued message and a scheduled prompt are checked again before they are sent:** the login must still be allowed and the computer still trusted. The login is also checked when a turn continues after a limit or a restart, at a hand-over, and when a manager starts a worker or writes to one. It is the login of the person who wrote to the session last. A worker, and a session that takes over, inherit it. (`TestAMessageOfALoginThatIsNoLongerAllowedIsNotDelivered`, `TestNothingGoesOnByItselfForALoginThatWasTakenAway`)
- **An app that may read notifications can also press their buttons.** So it can send its own text to a session while the phone is unlocked and the app lock is off. It cannot allow a request.

## What a computer needs the phone for

A program on a computer has the login of its owner at the hub. So the hub lets it do no more there than it can do without the hub. For the following it asks a phone or tablet that [approves requests](#requests):

- **A shell on another computer,** a command or a live view on a phone, and a terminal there that another device opened. (`TestATerminalOnAnotherComputerNeedsThePhone`, `TestAnOpenTerminalOfAnotherComputerNeedsThePhone`, `TestCommandsOnAPhoneNeedThePhone`, `TestACommandOnAPhoneNeedsThePhone`)
- **An agent on another computer,** also one on a schedule, in a rule, or for the repair of a pull request. On its own computer it needs the phone for a looser policy than the usual one, and for a manager. (`TestAnAgentOnAnotherComputerNeedsThePhone`, `TestAScheduledAgentNeedsThePhone`, `TestARuleThatStartsAnAgentNeedsThePhone`, `TestARepairByItselfNeedsThePhone`)
- **A looser policy** of a session or of new agents. (`TestALooserPolicyNeedsThePhone`, `TestALooserPolicyForNewAgentsNeedsThePhone`)
- **A new folder for a project on another computer,** and making a session the manager of a project. A worker that a computer takes out of its project does not become a manager by itself, wherever it goes. (`TestAComputerNeedsThePhoneForAFolderElsewhereAndForAManager`, `TestAWorkerThatAComputerGivesBackDoesNotLead`)
- **Cloning projects on a computer.** The phone shows each address and each folder, and one approval counts for the whole list. (`TestProjectsAreClonedOnAnotherComputer`)
- **`CLAUDE.md` and `AGENTS.md` on another computer.** (`TestInstructionsOnAnotherComputerNeedThePhone`)
- **Changing files on another computer or on a server** in the file explorer, and opening files there that can hold a key or a login. This is the one approval that counts for an hour, because nobody approves each copy. It counts for one computer that asks and one that has the files. (`TestFilesOfAnotherComputerNeedThePhone`, `TestFilesOnAServerNeedThePhone`)
- **A server among the places of a computer,** when it is added or changed, or when another computer lets it connect. (`TestOneYesCoversTheStepsToAServer`)

How the phone is asked:

- **It shows the whole request,** such as the task of the agent, its folder and the conversation that it goes on with, and which computer asks. It can allow it after its end was on the screen. (`TestAPhoneAllowsExactlyWhatWasAskedForOnce`, `TestThePhoneReadsWhichConversationGoesOn`)
- **An approval counts once,** for exactly the same request of the same computer, within 2 minutes. A request ends after 10 minutes, and a denial holds until then. (`TestARequestAndItsApprovalEnd`, `TestANoEndsTheRequest`)
- **An approval that lasts says so on the phone** and stands on the Security page, where every device of the owner can end it. A job that runs by then goes on until somebody stops it. (`TestAnApprovalThatLastsCountsUntilItEnds`)
- **An approval counts only while its phone may use the hub.** When its access is taken away, or it is removed from the tailnet, what it allowed counts no more, also an approval for an hour. (`TestNoApprovalOfALostPhoneCounts`)
- **No approval comes from a phone that tsynapse controls** from another device, until a minute after that ends. A program could press **Allow** there. (`TestAPhoneUnderRemoteControlAllowsNothing`)
- **A computer cannot fill the phone.** After six requests without an approval it waits. (`TestAComputerCannotFillThePhone`)

Open to every device with a login: denying, stopping, deleting, reading, a message to a session, a stricter policy, and running a command or an agent that a phone approved before. A test holds a list of every route that changes something, and a new one fails until somebody decides. (`TestEveryChangeIsWeighedForThePhone`)

The limits: Tailscale names the device, not the program. A program can use a terminal that the owner opened from the same computer. And a computer whose key a phone allowed for ADB can press **Allow** there without the hub.

## What an agent writes

A web page that the agent read can make it write anything, so the app treats its text as untrusted.

- **Requests, questions, prompts and output of tools are plain text.** Only an answer and a plan are rendered as Markdown, with the components of the app. HTML stays text.
- **An exported session has no known keys.** `secrecy.WithoutKeys` replaces what looks like one in everything that was written, in commands and in their output, also in the document for *Files*. (`TestADocumentLeavesOutWhatLooksLikeAKey`) It finds only what the rules know, so the app says before the export that other private texts can be in it.
- **Showing an answer never causes a request.** A picture in it is a link.
- **A link asks first,** with its host and full address, and only `http`, `https` and `mailto` are allowed. A link to `localhost` opens at once, but asks when its text names another address.
- **A link to a device** (`tsynapse://devices/…`) shows a card with the state from the hub. Nothing on it opens, wakes or runs until somebody presses it.
- **An answer cannot look like a request.** That has a card outside of the conversation, above the message field, and a page of its own.
- **"Ran", "Changed" and the number of failures come from the app,** the command and the path from the agent.
- **Live text is never stored or logged,** and what an agent thinks is not stored either.

## What an agent gets automatically

- **When a restart or a usage limit interrupted a turn,** the hub continues it with a prompt of its own. The text is fixed, and everything else stays as it was. The switch **Agents continue** in Settings > Agents turns this off. (`TestTheOwnerDecidesWhetherAgentsGoOn`)
- **When a model is overloaded,** the agent continues with another one only after an answer in the app, and agents have no tool for that answer. Then the hub sends a fixed prompt too, and the policy stays as it was. (`TestAnEndedTurnContinuesWithTheOtherModel`)
- **A suggested message is text of a model,** and what the agent read may have shaped it. So it is one line without hidden characters, pressing it only fills the message field, and the owner sends it. This is off by default, because each suggestion counts toward the usage limit. (`TestOnlyACleanLineOfThisRunIsSuggested`, `TestAgentsSuggestNoMessageUntilTheOwnerTurnsItOn`)
- **A hand-over at a usage limit gives no new permissions.** It is off by default. The next agent gets the stricter policy, and no request is carried over. Its vendor receives the prompts and answers of the first agent. (`TestAHandOverNeverAllowsMore`)
- **A second opinion only reads,** with the policy `read_only`, and never asks for more. The other vendor receives the task, the plan or answer, and the diff of files that Git does not ignore, and the app names it before. The text of the first agent is marked as material, but it can still mislead the second one.
- **A question under "Ask anything"** goes to the agent that you chose, or else to the one with the most usage left, so to Anthropic or to OpenAI. The app names it before anything is sent. It runs in an empty folder of its own with the policy `ask`, so it can read other files on the computer. (`TestAQuestionWorksInAnEmptyFolderOfItsOwn`)
- **A scheduled prompt allows no more than the owner could do now.** Login, trust and folder are checked again before each run. It never answers a request, never starts in a folder where another agent may write, and wakes only computers of the person who created it. A repeated one stops after 3 failures in a row at the latest. (`TestAPromptWaitsForAFreeFolder`, `TestAScheduleStopsAfterThreeFailuresInARow`)
- **A manager leads workers without new permissions.** It reaches only its own project. A worker gets the strictest of three policies: the manager's, the requested one and the one in the settings. Requests go to the owner. Text of an agent is quoted under a sentence of the hub and never counts as text of the owner. A model can still be misled by what it reads, so the real limit is the policy. See [projects.md](architecture/projects.md#the-tools-of-a-manager). (`TestAWorkerNeverMayMoreThanItsManager`, `TestNoTextOfAnAgentLeavesItsQuote`)
- **A manager starts a worker on another computer only after the owner allowed it.** The first start of a project on a computer sends a request with the agent, the computer, the project and the beginning of the task. The hub decides this, whatever the manager writes. A start on the manager's own computer is not asked. (`TestTheOwnerIsAskedOnceBeforeWorkersStartOnAnotherComputer`, `TestAStartOnTheSameComputerAsksNobody`)
  - **Allow lasts.** It covers every later worker of this project on this computer, whatever its task and whichever manager starts it. The request says so. It does not end by itself.
  - **Only a device that may [trust a computer](security.md#trust-from-the-app) can allow it.** Every device can say no, and every device can take the permission back under Settings > Agents > Always allowed. Workers that run by then go on. (`TestADeviceThatMayApproveButNotTrustAllowsNoWorkers`, `TestAComputerAllowsNoWorkersOnItself`, `TestAPermissionForWorkersCanBeTakenBack`)
  - **No holds, and so does no answer.** The hub does not ask again for this project and computer until the owner writes to the manager. (`TestANoToWorkersHoldsUntilTheOwnerWrites`, `TestNoAnswerAboutWorkersIsANo`)
  - **It ends** when somebody revokes the trust in the computer or deletes the project. After a restore of the hub it is off until its person turns it on. (`TestWorkersNeedAComputerThatMayStillRunAgents`, `TestAComputerAllowsNoWorkers`)
- **What an agent [leaves for the owner](architecture/projects.md#entries-for-the-owner)** is its text, never an instruction of the owner.
- **Skills of the owner** are text and scripts that Codex may follow, with the policy of the session as for any other command. The node reads them and writes only links into its own folder.
- **The list of MCP servers** starts those of the owner's own settings, as each session does, and ends them again with everything that they started. It happens when somebody opens the page, never by itself. The settings of a server can hold keys, so the node passes on single fields: names, tools, a host without its path, and one of nine reasons for a failure, never the text of the program. What a tool says about itself, such as that it only reads, is the word of its server. (`TestTheMCPServersOfAComputer`, `TestAnMCPServerThatNeverAnswersIsNotLeftBehind`)
- **An MCP server that the owner turned off** is not started for a new session, and its settings on the computer stay as they are. A session of Codex does not begin when the node cannot find out how to leave it out. A session that runs already keeps it, and a short helper run of Codex, such as a rewind, can still start it.
- **You can log in to an MCP server in the browser of another device.** The secret that finishes the login (PKCE) stays on the computer, so the code that passes through the app and the hub is worth nothing alone.
  - The node accepts only the address of this login, with the same host, path and `state`, and opens nothing else. It refuses a page without `https` or PKCE, and one that does not return to the computer itself.
  - One login waits on a computer at a time, for at most 10 minutes. The keys stay where the agent stores them, and neither addresses nor codes are logged. (`TestALoginToAnMCPServerIsFinishedFromAnotherDevice`, `TestALoginToAnMCPServerThatCannotBeFinished`)
- **Instructions,** `CLAUDE.md` and `AGENTS.md`, are text that every later agent reads, so whoever may change them influences all of these agents. The hub takes a change only from a device with a login. An approved command of an agent can change them, too, as every file of the user.

## What the node reads and writes

- **Taking a conversation back asks no model.** The node starts the agent for a moment without tools, hooks, MCP servers and settings, or only asks the app server of Codex, and sends no message. The hub names the conversation and the messages, and the node refuses anything that is not a plain ID. It needs the same login as a message. The files go back only after a look at them, as when a turn is undone. (`TestAConversationGoesBackToBeforeAMessage`, `TestTheFilesGoBackWithTheConversation`)
- **The Git repository is untrusted input.** Git runs with fixed arguments and a private Git folder, without hooks, filters, pagers or settings of the repository, and creates no commit, branch or stash there. Diffs go to the app that asks and are not stored on the hub. (`TestNothingOfTheRepositoryRuns`, `TestTheRepositoryStaysAsItWas`)
- **Undoing a turn writes files only in a worktree that no other session uses,** never in the main folder of a repository, and never over a file that changed since. [When nothing is undone](architecture/agents.md#what-changed). (`TestNothingIsWrittenWhenAFileChangedSinceTheLook`, `TestFilesOfTheOwnerStayWhereATurnWasNotLookedAt`)
- **The private folder has copies** of files that were not committed, up to 100 MB, never those that Git ignores. It is deleted with the session. (`TestWhatTheOwnerIgnoresEverywhere`, `TestTheBeginningGoesWithTheSession`)
- **A worktree is the one thing that the node writes into a repository,** and only when the owner chose it: a branch `agent-…` and its entry. It is removed on request or with its session. When files are not committed or a commit is on no branch, it stays until a second confirmation, which names what would be lost.
- **Every file that Git ignores counts as not committed,** such as a local database, notes or a key, except what a tool can generate again: known names such as `node_modules`, `build`, `target` and `*.pyc` (`node/git/ignored.go`), a folder marked as a cache (`CACHEDIR.TAG`), and a Python environment. Your own files in such a folder are deleted without a warning. (`TestAWorktreeWithChangesNeedsAYes`, `TestAnIgnoredFileNeedsAYesToo`)
- **A new folder for a project** is made only at a full path below a folder where agents may start, after links are resolved. It is never made in a repository or in a hidden folder, and never over something that is there. The folder above it has to exist. The node makes it with `os.Root`, so a link that changes in between cannot lead outside, and `git init` uses the Git settings of the owner, as in a terminal. (`TestANewFolderIsMadeOnlyWhereItMayBe`)
- **The list of worktrees** names their folders, branches and the first 20 files that Git ignores. It goes to the app that asks and is not stored on the hub.
- **Instructions are read and written** only in the folders for agents and in the folders of Claude Code and Codex of that user. Only the two names `CLAUDE.md` and `AGENTS.md` are possible, and a link is followed only to a Markdown file inside of the folders for agents, or in the home folder for the personal ones. (`TestInstructionsNeverLeadOutOfTheFolders`) A file is saved only while it is still the one that was read. (`TestInstructionsThatChangedMeanwhileStay`) The hub stores and logs no text of them, and the audit log has each change without the name of the file.
- **The notes of Claude Code** about a project are read and deleted only for a device with a login, and only for a folder where agents may work. The node never writes a new one. It opens Markdown files of that one folder and follows no link out of it. (`TestOnlyNotesAreReadAndDeleted`) A note is deleted only while it is still the one that was read, together with its line in the index. (`TestADeletedNoteLeavesTheIndexToo`) The hub stores and logs neither the text nor the name.
- **The caches of builds** of Go, Gradle and Cargo are outside the folders for agents. The node only measures them and never deletes one. Their folders and sizes go to the app that asks. (`TestACacheOfBuildsIsWeighedAndStays`)
- **Build folders in a worktree are deleted only on request,** for a device with a login, on a computer that is trusted with `agent`, and the audit log has each time without the name of the folder. The request names the folders, and the node takes only those that it [found itself](architecture/agents.md#what-changed), never one with a file that Git knows. It opens the worktree with `os.Root`, so a link cannot lead outside. (`TestABuildThatHoldsMoreIsNotOffered`, `TestOnlyFoldersThatAreABuildCanBeNamed`, `TestABuildThatAProgramUsesStays`, `TestBuildsOfTheRepositoryItselfAndOutsideStay`, `TestBuildsAreDeletedOnlyForAPersonAndNoted`)
- **A worktree can also be removed without a question,** including one that an agent created with Git, but only when it is [surely done](architecture/agents.md#what-changed). **One that you created by hand stays,** unless an agent worked in it. The hub can only ask: the node checks everything itself right before, only below the folders for agents, and Git refuses when a file was added in the meantime, without filters or hooks of the repository. It can be restored for 30 days, but without generated files and without its reflog. On Windows nothing is removed automatically. The switch **Tidy worktrees** in Settings > Agents turns it off, and the audit log has each removal without the name of the folder. (`TestOnlyWhatIsSurelyDoneMayGo`, `TestAWorktreeThatAPersonMadeStaysUntilAnAgentWorksInIt`, `TestAFolderOutsideOfTheFoldersForAgentsStays`, `TestWhatCameAfterTheLookStays`)
- **To find out which session a worktree belongs to,** the node searches the conversations of Claude Code and Codex for its path. Only their IDs leave the computer.
- **The search for unpushed work** reads only repositories in the folders for agents, with the same precautions. Paths and names of branches go to the app that asks. A folder outside is not read, but a branch that is checked out there and belongs to such a repository is named. (`TestLookingChangesNothingAndRunsNothingOfTheRepository`, `TestWorkOutsideOfTheFoldersForAgentsStaysPrivate`)
- **Pushing such work** sends commits to a remote. It happens only after a confirmation that names the address, the new branch and the files, and it never overwrites a branch. (`TestAPushAsksFirstAndSendsOnlyWhatWasSeen`, `TestAPushNeverReplacesABranch`)
  - **It uses the owner's Git login.** The login, the proxy and the program for SSH come from the settings of the owner, never from those of the repository, because an agent can write these. No hook and no filter runs, and only HTTP and SSH are allowed. (`TestAPushRunsNothingThatTheRepositoryNames`, `TestAPushUsesTheSSHOfTheOwner`)
  - **Some files stay on the computer** and are named: new ones that look like a secret by their name, those with a key in them, large ones, and those with a filter, because without it `git-crypt` would send plain text. Commits are pushed as they are, also with a secret in them. (`TestAPushTakesTheWorkToABranchOfItsOwn`)
- **`gh` reads the pull requests** with its own login, and the node reads no token. It asks only about the repository of a folder where agents may work, and only while a page shows the answer or one of its two switches is on. The hub stores only the number, title and branch of a pull request while a switch is on, and the text of a repair until the agent has it.
- **A comment and a merge go to GitHub under that login,** so they are off for each computer until a device that may trust computers allowed them once. Each one needs a press, a merge also a confirmation, and both are in the audit log without the text. A merge names the commit that was on the screen. The node refuses when there is a newer one or when a rule of the repository blocks the merge, even if the login is an admin. **What this does not prevent:** from then on every device that may call the hub can use it, and so can an approved command of an agent. (`TestNothingIsWrittenToGitHubBeforeItWasAllowed`, `TestNothingIsMergedAgainstARule`, `TestAMergeNamesTheCommitThatWasRead`)
- **Merge when ready merges later without another press.** Turning it on needs the same permission, a person with a login and a confirmation that says what is included. Before each merge the hub checks again, and names the commit that it checked. It never merges a draft and never bypasses a rule of the repository.
  - **It turns itself off and says why** when a fork pushes, when the target branch changes, when the permission or the login is revoked, when somebody turns it off on GitHub, when GitHub refuses three times to merge or to cancel the merge, when fewer checks than before begin within 30 minutes, and after 14 days without any activity. (`TestAMergeByItselfStopsAndSaysWhy`)
  - **Where GitHub merges automatically, its rules apply.** So a check that the repository does not require can fail, and GitHub merges before the hub has noticed and cancelled it. Turning the switch off cancels it on GitHub, too, and the app says when that did not work. When GitHub refuses that three times, the hub stops trying and tells the owner that GitHub may still merge. When you remove the project or the computer from tsynapse, it stays on at GitHub.
- **Automatic repair sends text from GitHub to an agent without a press.** Only a person with a login turns it on, for one pull request, and never for one from a fork.
  - **Only comments of people with write access count,** and GitHub says who that is. Their text is quoted, truncated, without the comments that GitHub hides, and marked as no permission of the owner. The same applies to the title, the description and the logs, which the agent reads itself. It is told to follow no other comment. That lowers the risk, but a model can still follow what it reads. So a person who can push code can also ask the agent for it here. (`TestOnlyNewWordsOfPeopleWhoMayWriteCount`)
  - **It gives the agent no permission.** A session that continues keeps its policy. A new one gets the policy that you chose, or else the one that you set for its computer, and **Ask me first** instead of **Only read**, because a repair has to write. With **Ask me first** each push still asks you.
- **A merge command of the project** comes from its `package.json`, which an agent may have changed. So the app shows it, types it into a terminal and leaves Enter to the owner.
- **The text of a pull request comes from strangers.** The app renders it like an answer of an agent, without loading a picture, and says when it left out a comment that GitHub hides.
- **The address of a remote** loses its login and token before it leaves the computer. (`TestOneRepositoryHasOneAddress`)
- **Limits of an account** are asked from the program. The node reads no file with a login. The name of the account, usually an email address, is in the database of the hub. (`TestTheNameOfAnAccountIsNotLogged`)
- **Tokens are counted** in the conversation files. Only numbers and times leave the computer.
- **Conversations are searched and read only for a person with a login,** and only when they began in a folder where agents may work. The node says how many it left out. The text goes through the hub to the app that asked. The hub stores and logs neither the text nor the search. (`TestOnlyConversationsFromFoldersForAgentsLeaveTheComputer`)
- **The hub detects the type of an attachment from its content.** Only PNG, JPEG, GIF and WebP are shown as pictures, everything else is a download. On the computer they are stored outside of the project, readable only for that user. Text in a picture can contain instructions, but the policy stays the same. (`TestTheTypeOfAnAttachmentComesFromItsBytes`, `TestOnlyPicturesAreShownInAPage`)
- **The local servers of the node for an agent** listen on loopback, need a random token of that run and refuse browsers. The one for requests can only ask. (`TestTheDeskAnswersOnlyItsAgent`, `TestTheTokenOfTheToolsIsInNoArgument`)
- **Never logged and never in a push message:** prompts, output, arguments, questions and answers. A push message names the session, the computer and the tool. The one in the morning has only numbers. **Two names say more:** a question without a folder is named after the first 80 characters of its prompt, and the reminder of what waits for you names up to three pages or files. (`TestPushMessagesNameTheSessionButNothingPrivate`)

## Phones for tests

An agent never gets a real phone by default. The owner marks a phone for tests, and agents see only those. A [simulated phone](architecture/phone-control.md) needs no permission.

- **The agent gets the whole phone:** notifications, apps with an account, and tsynapse on it, where it can press everything that the owner can. So do not use a phone with private accounts.
- **Only a device that may [trust a computer](security.md#trust-from-the-app) can mark one.** The marked phone itself can no longer trust anything. Every device can revoke the access. (`TestNoPhoneIsForAgentsUntilTheOwnerSaysSo`)
- **The approval for the phone covers all its tools.** `read_only` gets none. (`TestAPhoneIsOfferedToSessionsThatMayDoMoreThanRead`)
- **No shell, no root and no PIN.** The hub builds every command. Text that the agent types reaches the phone as input, never as a part of a command. The hub does not connect to a phone on a port that it only guessed. (`TestAnAgentGetsNoPhoneOnAPortThatWasOnlyTried`)
- **The one file is an APK that the agent built,** from its folders. Android checks the signature. It stays on the phone until somebody uninstalls it. (`TestOnlyABuildInsideTheFoldersOfAgentsIsSent`)
- **What the phone shows is data,** quoted under a sentence of the hub, and never an instruction of the owner. (`TestWhatThePhoneShowsIsQuoted`)
- **A simulated phone** is an unprivileged container without access to the internet or the tailnet. Only there can an agent pick files and answer permission dialogs. Another program on that computer can reach its ADB port.
- **Logged:** one line in the audit log for each use of a tool, without a text, a picture or a position. The session shows what the agent typed.

## The devices of the owner

- **You choose for each device what agents may do with it:** ask you first (`ask`, the default), use it without asking (`allow`), or nothing (`never`).
- **An agent sees** the name, the system, online or offline, when it was last seen, and the battery level. It sees no address and no location, and no device that is set to `never` or belongs to a person who may not use this hub. With several people on one hub it also sees the devices of the others. (`TestTheListLeavesOutWhatAgentsMayNotSee`)
- **Waking a device and sending a file need an approval each time,** as long as the setting is `ask`. Only a device that may trust a computer can allow more. (`TestADeviceIsWokenOnlyAfterAYes`, `TestTheOwnerIsAskedBeforeADeviceIsUsed`)
- **Only files in the folder of the session can be sent,** and a symlink cannot lead out of it. The owner sees the path of the file. (`TestWhatIsNotSent`, `TestAFileIsSentOnlyAfterAYesForIt`)
- **A command on another computer needs an approval in every policy,** and the computer must be trusted with `terminal`. After "Allow for this session" exactly this command runs there again without one, until the agent exits. The request shows the computer, the folder and the whole command. Before an approval, the agent learns only that a command cannot run there, never whether the folder or the program is missing. The command runs with the permissions of the owner there, and its output goes to the agent. (`TestACommandRunsOnlyAfterAYesForIt`, `TestAYesForTheSessionCoversTheSameCommandOnly`, `TestNobodyLearnsWhichFoldersExistBeforeTheOwnerIsAsked`)
- **A rule that an agent suggests needs an approval in every policy,** each time, and nothing is stored without one. The request shows the whole rule as a sentence of the hub. A rule can only use a short list of actions, so an agent that was misled by a text cannot put a command or an address into one. When the rule starts an agent, the request shows the whole task, and that agent asks before it does something. An agent learns the names of jobs and tags when it names one that does not exist. (`TestARuleOfAnAgentIsTurnedOnOnlyAfterAYes`)
- **`read_only` gets none of these tools,** and a session whose plan is not approved can only look at the list. (`TestDevicesAreOfferedToSessionsThatMayDoMoreThanRead`, `TestAnUnapprovedPlanOnlySeesTheDevices`)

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
- **As a page, a node returns only** HTML and Markdown files of at most 4 MB from the folder of the session, after symlinks are resolved. They can also be in the folder of `answer-me-with-html`, an optional skill that writes such pages. A file outside is refused with the same message whether it exists or not. (`TestOnlyAPageOfTheSessionOrOfTheSkillIsRead`)
- **One exception, with a signature:** a file outside that an answer named and that changed since the session began. The node cannot tell who changed it. It signs the session and the exact path with a key that never leaves the computer, and returns the file only for that signature. So the hub cannot ask for a file that no answer named, and a symlink in place of the file is not followed. (`TestASealOutlivesTheProgram`, `TestAPageOpensOnlyWhenAnAnswerNamesIt`)
- **A page with a star** can still be opened after the output of its session was deleted, only by the path that the hub stored from an answer.
- **A copy in Files** of what an agent sent comes only from inside the folder of its session, after symlinks are resolved, and only from a path that the hub stored when the agent sent it. A folder is refused, and so is a file that became a symlink in the meantime. The audit log has the session and the result, never a name. (`TestAFileOfAnAgentGoesToTheHubOnlyFromItsFolder`)
- **A path in a text never reaches another computer.** The node looks for the file as soon as an answer names it, and Windows would log in to the server in a path such as `\\server\share`. So such paths, and the network folders of macOS and Linux (`/net`, `/Network`, `/afs`), are skipped before anything opens them. Only a session or a home folder that is on a network share itself can show its files. (`TestATextLeadsToNoOtherComputer`)
- **A Markdown document runs nothing.** The app renders it like an answer, and its links ask first.
- **A page can hand over one text,** which the app shows. Only the owner puts it into the message field and sends it. Hidden characters are removed.
- **On a phone** the web view has no storage, files, location, camera or microphone, and links do not work.

`TestAHostilePageReachesNothing` in `hub/hostile_page_test.go` opens a page in Chrome that tries more than 60 ways to escape. It does not run in WebKit, so try a change of the headers there by hand.

## Pictures of an agent

- **Only PNG, JPEG, GIF and WebP** of at most 10 MB from the folder of the session. The hub detects the type from the content. A session with `read_only` shows none. (`TestOnlyAPictureOfTheSessionIsRead`)
- **A picture cannot pass as a message of tsynapse.** It has a frame with "Picture from the agent", and a request is never a picture.

## Web pages that an agent runs

A development server has no authentication and often serves more than its page. So the node never opens it to the tailnet. It starts a proxy for one device.

- **Only a press opens it,** and only for the device that asked. Tailscale identifies the other end of each connection. (`TestOnlyTheInvitedDeviceSeesTheRunningPage`)
- **An address with 128 random bits** becomes a cookie, so another program on that device has no access. The proxy refuses every request with another `Origin`, and every WebSocket without the right one. A `GET` without an `Origin` is allowed, such as for a picture in a page on another port, but that page cannot read the response. (`TestAnotherPageOfTheSameComputerGetsNothingDone`)
- **The development server sees only cookies that it set itself,** not the logins of other services on that computer. (`TestTheProgramSeesOnlyItsOwnCookies`)
- **Only programs of this session.** The node checks again before each connection, and there is no proxy when another program could answer on that port. (`TestThePortOfAnotherProgramIsNeverShown`)
- **It closes** 30 minutes after the last request, 12 hours after it was opened last, with the session, and when the phone that opened it loses its access. A computer that the hub does not reach at that moment closes it by itself later. There are at most 5. (`TestADoorClosesByItself`, `TestADoorClosesAtLastAlsoWhenItIsUsed`, `TestThereAreOnlySoManyDoors`, `TestEveryComputerClosesThePagesOfALostPhone`, `TestTheDoorsOfOneDeviceClose`)
- **What this does not prevent:** the page runs in the browser and can do what every web page can, also reach the internet. It cannot control the hub. It can set cookies for the address of its computer.

## Notifications that an agent reads

Off by default. The owner turns it on, on a device that may trust a computer. The texts go to Anthropic or OpenAI.

- **Left out is the same as [for a summary](#notifications-that-an-agent-sums-up).** (`TestAnAgentReadsNothingThatIsSecret`)
- **An agent reads the notifications of devices with the same login as its computer, and of tagged devices,** but of none that is set to `never`. On a tagged computer it reads those of tagged devices, and those of people only if all of them belong to one person. (`TestAnAgentReadsOnlyWhatItsOwnerMayShow`)
- **The text comes from strangers and can contain instructions.** It is quoted, which lowers the risk but does not remove it. So a session in `auto`, or one that may do everything, does not get the tool. But one that is changed to `auto` later still knows what it read. Read a command with extra care after the agent read messages. (`TestANotificationIsQuotedAsData`, `TestNotificationsAreOfferedOnlyWhileTheOwnerAllowsIt`)
- **This does not limit a shell.** An approved command can ask the hub for the list.

## Notifications that an agent sums up

Off by default. The owner turns it on, on a device that may trust a computer. The hub decides what is never sent, and when in doubt a text is left out:

- **one-time codes and passwords,** detected by words in 17 languages and by their format (`TestATextWithACodeIsNeverSentWhereverTheCodeStands`, `TestCodesAndPasswordsAreFound`),
- **banks and wallets,** known by the name, the publisher or the category in Google Play, also as a sender or as a text about a balance or a payment. The owner cannot allow these, and an app that turns out to be one is turned off (`TestNewsOfMoneyIsNeverSent`, `TestTheOwnerChoosesTheAppsButNeverABank`, `TestAnAppThatTurnsOutToBeABankIsTurnedOff`),
- **Android apps that Google Play does not list, or that the hub did not look up there yet,** until the owner allows one, and apps that the owner leaves out. (`TestANewAppIsHeldBackUntilItWasLookedUp`, `TestOnlyWhatMayBeSentReachesAnAgent`)

Long numbers and links are removed from every other text. **This detects words, not meaning:** a code without any such word is sent.

The agent has no tools, no hooks, no memory and no project, and runs in an empty folder. An `@` before a name is replaced, because Claude Code would read a file with that name. A text can still make it write something wrong, so the summary has no links, and says that an agent wrote it.
