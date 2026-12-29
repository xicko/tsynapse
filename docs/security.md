# Security

The hub can run commands on phones and computers. Treat every route as remote code execution until shown otherwise.

## In short

tsynapse has no accounts, passwords or tokens. Tailscale says who calls, and the hub answers only the logins that you allowed. **So your tailnet and the login behind it are the door.**

| Who                                             | Can do                                                                                                                               |
| ----------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------ |
| A device with an allowed login                  | Everything in the app: read the chat, files and notifications, turn computers off, and use the shell and agents of trusted computers |
| Any other device in the tailnet                 | Nothing, unless its tag is in `TSYN_ALLOWED_TAGS`                                                                                    |
| Everybody outside of the tailnet                | Nothing. The hub listens only on its Tailscale addresses                                                                             |
| The hub, on a computer with `tsyn`              | What the computer offers. ADB, a shell and agents also need a yes on another device                                                  |
| A coding agent                                  | What the user of that computer can do, within the policy of the session. No answer is a no                                           |
| Google, Apple, and the servers of Bark and ntfy | Read the push messages that pass through them                                                                                        |
| Whoever has a backup                            | Read everything in it. Backups are not encrypted                                                                                     |

What this does not protect from:

- **somebody who takes over your login at Tailscale,** or holds one of your devices unlocked. The app lock guards the app and not the hub,
- **what an allowed command or agent does.** The folders for agents limit where one starts, not what a command can reach,
- **any other program on your devices.** Tailscale names the device and not the account, so every account, service and container that reaches the tailnet through it is you,
- **somebody with root** on the computer of the hub or on a computer with `tsyn`.

Worth doing: a second factor for the login of your tailnet, the app lock on phones, and encrypted disks. With several people on one hub, [each of them](#trust-from-the-app) can run commands on your devices.

### For a first installation

- **Allow only your own login.**
- **Begin with a computer that holds nothing sensitive.**
- **Turn on only what you need.** The [table of the capabilities](#nodes) says what each of them may do.
- **Leave notifications, terminals and agents off** until you know what they reach. Notifications can hold codes and private messages, and a terminal is a shell.
- **A command that you allow an agent runs as your own account.** It can read and delete everything that you can.

The rest lists the promises, for whoever changes the code or wants to know them exactly. Those about coding agents are in [security-of-agents.md](security-of-agents.md).

A name such as `TestGuards` behind a promise is a test in `server` that fails when the main part of it no longer holds. Without a name, something else holds the promise, such as a test of an app, or nothing but care.

## Who may call

- **The hub listens on its Tailscale addresses only,** or on loopback in development. Never on `0.0.0.0`. (`TestTheHubListensOnItsOwnTailnetAddress`)
- **Tailscale `WhoIs` names the caller** of every request and socket, by the address of the connection. Forwarding headers are ignored. (`TestTailscaleResolve`)
- **The login must be in `TSYN_ALLOWED_LOGINS`,** and a tagged machine in `TSYN_ALLOWED_TAGS`. (`TestPolicyAllows`)
- **A tagged machine turns nothing off that protects you.** The settings, the alerts, also those of one device or one kind of problem or security event, and the times of the backups need a login. So does [starting or loosening an agent](security-of-agents.md#where-an-agent-may-run). A tagged machine still reads. (`TestOnlyAPersonChangesTheSettings`, `TestOnlyAPersonTurnsBackupsOff`, `TestOnlyAPersonMutesAProblem`, `TestOnlyAPersonSilencesASecurityEvent`, `TestOnlyAPersonChangesTheAlertsOfADevice`)
- **What a device says about itself** (battery, notifications, push tokens, its files) counts only from that device, by the word of Tailscale and never of the request. (`TestMirrorAcceptsOnlyTheDeviceItself`, `TestOnlyTheDeviceItselfSetsAndDeletesItsToken`, `TestOnlyTheDeviceItselfReportsItsBattery`)
- **A device of somebody else is left alone.** The hub tries no port there and looks for no address.
- **A slow caller holds nothing up.** A request has 15 seconds for its body, also when it is refused. Only uploads set their own pace. A download ends when nothing of it was taken for 30 seconds. (`TestABodyThatNeverArrivesIsCutOff`, `TestAnUploadSetsItsOwnPace`, `TestAnUnreadDownloadEnds`)
- **A link can only suggest a hub.** `tsynapse://connect` carries an address, and the app changes nothing before a press.
- **The id of a hub is only a claim,** because every device in the tailnet can read it. What was written and turned on goes along by itself only to an address that the hub named, its numbers and its name in the tailnet. At any other address the app asks once and shows it.

### Browsers

- **A request with another `Origin` is refused,** also for sockets, so a page in a browser of the tailnet cannot drive the hub. The names and addresses of the hub count as its own, `TSYN_ALLOWED_ORIGINS` adds others. (`TestGuards`)
- **The `Host` header must be one of the hub,** which stops DNS rebinding. (`TestGuards`)
- **A browser keeps no answer of the hub on its disk,** so a deleted message is not left in its cache. Pictures and attachments stay for up to a week. An opened file may stay too, and the browser asks the hub before it shows it again. (`TestABrowserKeepsOnlyWhatItIsToldToKeep`)
- **The Android app has no such cache for answers.** It keeps pictures of files, and what [is listed below](#what-is-stored).
- **The app changes only to an address that the hub named itself,** in the range of Tailscale, after the hub there answered with the same id, and never from https to http.

## Nodes

| Capability                                                    | Offered at first                          | Needs trust from another device       |
| ------------------------------------------------------------- | ----------------------------------------- | ------------------------------------- |
| battery, network cards, wake packets, numbers about the state | yes                                       | no                                    |
| `power`                                                       | in a new installation, never by an update | no. Its owner decides at the computer |
| `files`, `notifications`                                      | no                                        | no                                    |
| `adb`                                                         | in a new installation                     | yes                                   |
| `terminal`, `agent`, `folders`                                | no                                        | yes                                   |
| `backup`                                                      | offered by every node                     | yes                                   |

- **Without trust a node gets no work,** and the hub refuses what it sends about it. (`TestTheHubDoesNotListenToWhatItDoesNotUse`, `TestAFreshSetupTrustsNobody`)
- **Prefer the id of a device in `TSYN_TRUSTED_NODES`.** A computer picks its own name, and a name is free again after its device is gone. The hub ties a listed name to the first device that links under it, so list one only when its computer is on the tailnet. (`TestAReusedNameIsNotTrusted`)
- **A computer can lie only about itself.** What it said about itself, and what somebody typed, is never replaced by what another one says.
- **A node trusted with `adb` can receive a PIN,** because the hub believes it about which phones it reaches.
- **The state of a computer is private.** It has numbers only, no name of a program or a file, and only the owner reads it, because it shows when somebody works there. So does `inUseSince`. The names of the largest programs need a computer that allows terminals. They are asked for while the owner looks, without their arguments, and the hub neither keeps nor logs them. But everybody on the hub hears when a computer is too hot or gone. (`TestOnlyTheOwnerSeesWhenAComputerIsBusy`, `TestTheLargestProgramsAreToldOnlyToTheOwner`)
- **Another hub starts with nothing.** In the desktop app everything that the hub before could do at this computer is off, also sleep, waking others and the control of phones, and the app says what. After `tsyn install` only the battery is still told, and the rest has to be named with `--capabilities`. (`TestAnotherHubStartsWithNothingAllowed`)
- **Ending a program needs what a terminal needs,** and only the owner of the computer can do it. The node ends only programs of its own account. It refuses itself, every program that it runs under, Tailscale, SSH, what draws the desktop and what runs a Linux inside of Windows. The audit log has the computer and whether it was by force, never the name. (`TestOnlyTheOwnerEndsAProgramAndTheAuditHasNoName`, `TestWhatThisProgramNeedsCannotBeEnded`)
- **What did not come back after a restart** is noted only on that computer. The hub hears a number. Its owner sees the names and can start one, when the computer allows terminals. The node starts only what it noted itself, never a command line. The audit log has no name. (`TestTheHubHearsHowMuchIsMissingAndNoNames`, `TestOnlyTheOwnerSeesAndStartsWhatIsMissing`)
- **The computer of the hub always stays on.** The hub refuses to sleep, shut down, restart or lock it, because nothing could wake it again. (`TestTheComputerOfTheHubAlwaysStaysOn`)
- **A node checks the hub too.** It sends its first byte only through Tailscale to a device of the tailnet, or to a hub on the same computer. `TSYN_HUB_DEVICE` ties it to one device. It follows no redirects and uses no proxy. (`TestTheHubMustBeOnTheTailnet`, `TestAnotherHubDeviceGetsNoAnswerBeforeTheLinkEnds`, `TestTheHubCannotSendTheNodeElsewhere`)
- **A hub that moved proves its key.** To pose as the hub, somebody needs a backup or its disk, and its address in the tailnet, or the name of a removed device when a node uses the name. After a backup got into wrong hands, `UPDATE hub_identity SET signing_seed = NULL` in the database makes a new key. (`TestNobodyElseTakesThePlaceOfTheHub`)

### Trust from the app

Two sides have to agree: the computer offers the capability in its own settings, and another device allows it.

- **Never the computer itself, and never a tagged machine.** Without a setting it takes a phone or tablet that never ran a node and is not [for tests by agents](security-of-agents.md#phones-for-tests), and only while one login at most is allowed. With several people, one could send the PIN of another one's phone to a computer of their own. (`TestWhoMayAllow`, `TestAPhoneForTestsMayNotAllow`, `TestAPhoneThatRunsANodeMayNotAllow`)
- **`TSYN_TRUST_FROM` changes this:** `phones` also with several logins, `any` for every other device with a login, a list of ids, or `none`. With `none`, what was allowed in the app no longer counts. (`TestWhoMayAllow`)
- **Anybody with a login may take trust back.** That ends the terminals and agents of the computer at once, or with its next link when it is away. (`TestTerminalsEndWithTheRightToUseThem`, `TestAPhoneAllowsAComputerWithoutANewLink`)
- **It counts for the id, and only for what the computer offers now.** Nothing is allowed in advance. (`TestOnlyWhatIsOfferedCanBeAllowed`)
- **It is never silent.** All other devices get an urgent message, and the audit log has it, also when it was refused. (`TestAPhoneAllowsAComputerWithoutANewLink`, `TestWhoMayAllow`)
- **A computer asks once** and never again, also not after a no. (`TestAComputerAsksOnceForWhatItMayNotDoYet`)

What it does not stop: the hub cannot check the lock of a phone, so whoever holds it unlocked, or runs commands on it over ADB, can allow what a computer offers. And a device tells Tailscale its own system, so a computer that somebody controls completely can claim to be a phone and allow another computer, never itself. Whoever does not accept this uses a list of ids, or `none` and `hub.sh trust`.

### The key of the owner

For an action that must never come from an agent, the Android app keeps a key. The computer that carries the action out checks the signature by itself, without believing the hub.

- **The private part never leaves the hardware of the phone.** Without such hardware, or before Android 12, there is no key.
- **Each signature needs a fingerprint or face of the strongest class.** The PIN of the phone does not count. When a fingerprint is added, the key stops working. (`each use needs a fingerprint, no PIN is enough, and a new fingerprint ends the key`)
- **It counts for one thing:** this action, for this session or whatever it is about, with the words that the phone shows, on this computer, within two minutes, once. What Android shows above the finger is taken from the signed text itself. (`Android shows the words that are signed`, `TestASignatureCountsOnceAndOnlyForWhatWasAsked`, `TestOnlyTheNewestQuestionCountsAndNotForLong`)
- **The algorithms are the usual ones:** ECDSA on P-256 with SHA-256, from Android and from the standard library of Go. (`TestThePhoneSignsWhatTheComputerChecks`)
- **A computer believes only a key that an administrator allowed there,** with `sudo tsyn owner-key --allow`, and only for the action that it was allowed for. The command shows a short code of the key, and the app shows the same one, so a key that somebody slipped in is noticed. (`TestOnlyTheSameCodeAllowsAKey`, `TestAKeyIsAllowedForOneActionAndNotForOthers`)
- **The node refuses the file when its own user could have written it,** or a folder above it, when one of them is a link, and when the node itself runs as an administrator. The file is `/Library/Application Support/tsynapse/owner-keys.json` on macOS and `/etc/tsynapse/owner-keys.json` on Linux. On Windows no key can be allowed. (`TestOnlyWhatAnAdministratorWroteAllowsAKey`, `TestTheNodeCannotChangeTheKeys`)
- **The command looks at the file as the node does,** before it keeps an older key. When somebody else could have written there, it stops, changes nothing and says how to forget what is there. Making root the owner of the file is not enough, because the key of somebody else would count then. It shows the codes of all keys that will count, and the user that it takes for the one of the node. (`TestAKeyThatAnAgentPutThereIsNotKept`, `TestEveryKeyThatWillCountIsShown`)
- **It refuses where an agent can become root without a password:** when `sudo` asks the user of the node for none, also for a single command, when that user is in the group `docker`, `incus-admin`, `lxd` or `disk`, and in WSL. `--accept-risk` goes past it. It does not find an empty password, a `sudo` that keeps a password for every terminal (`timestamp_type=global`), or another program like `sudo`. When `sudo` does not answer in time, it refuses too. (`TestNoKeyIsAllowedWhereAnAgentCanBecomeRoot`, `TestASudoThatDoesNotAnswerIsNoYes`, `TestSudoWithoutAPasswordIsNoticed`)
- **`sudo tsyn owner-key --forget`** forgets every key of the computer. (`TestForgettingTakesEveryKeyAway`)

What it does not stop:

- **An agent on a computer where `sudo` asks for no password.** It can allow a key of its own. Do not allow any key there.
- **A program that was changed before.** An agent with a yes to the right command can replace the node, `tsyn` or what your shell calls `sudo`, as with every command that you start with `sudo`.
- **Somebody who confirms without reading.**
- **Another program on a rooted phone.** It can change what the app shows before the finger is asked for.

### The computer that watches over the hub

After the owner turned it on, one computer may [tell the phones that the hub is away](architecture/operation.md#when-the-hub-itself-is-away). It gets access to Google and the push addresses of the Android phones.

- **Only this one computer gets it,** through the tailnet, and keeps it in memory, never in a file, a log or a backup. The access can only send messages. The key of Firebase stays on the hub. (`TestNobodyGetsAccessUntilTheOwnerTurnsItOn`)
- **It lasts an hour at most,** and the hub hands over a new one every 25 minutes. Turning it off or choosing another computer ends it at once, or at the end of the hour when the computer is away. (`TestTurningItOffOrChoosingAnotherTakesTheAccessBackAtOnce`, `TestTheAccessIsForgottenAfterItsHourAlsoWhenTheWatcherSlept`)
- **Whoever steals it can send messages to your phones for up to an hour,** from anywhere, also after you turned it off. They can read nothing, and the app shows no word of theirs: it only looks for the hub. What is left is noise: phones that wake again and again, and so many messages that Google throws away what waits. The app then reads that from the hub.
- **To end a stolen one before,** disable the service account in the Google Cloud console and enable it again after an hour. A deleted key does [not end it](https://docs.cloud.google.com/iam/docs/keys-create-delete). Until then no phone gets a push message.
- **That computer cannot say more.** The hub takes from it only how long it was away, and writes the message itself. (`TestOnlyTheComputerThatWatchesReportsThatTheHubWasAway`)

### Copies of the backups

A computer that keeps copies has everything that is on the hub.

- **It is allowed like a terminal.** Development mode does not include it. (`TestDevelopmentModeAsksBeforeItGivesCopiesAway`)
- **Taking it back stops the next request.** What is already there stays, and only its owner can delete it. (`TestAComputerKeepsCopiesOnlyWhenItIsAllowed`)
- **The hub never sends a path,** so it cannot make a node write outside of its folder. (`TestAnIdFromTheHubIsNoPath`)
- **The copies are not encrypted.** Other accounts cannot read them, but whoever starts the computer from another system can, unless its disk is encrypted.
- **Somebody who controls the hub** can fill the copies with useless ones, and the good ones are gone after 14 of them.

## Commands

- **Commands are lists of arguments.** Nothing is joined into a line for a shell, and nothing from outside can become an option. (`TestRunNeverStartsAShellOnTheNode`, `TestANameIsNeverACommand`)
- **A PIN, a password or typed text** goes through standard input. It is never logged, stored, published or repeated in an error, and never sent to a port that the hub only found by trying it. (`TestUnlockTypesThePINWithoutShowingIt`, `TestSecretsAreNotSentToAPortThatWasOnlyTried`)

### Saved commands

A command that somebody saved runs with one press or at its time (`jobs`, kind `command`).

- **It needs what a terminal needs:** a login, and a computer that is trusted with `terminal` now. The login of whoever allowed it is checked again before each run. (`TestACommandOfALoginThatIsNoLongerAllowedDoesNotRun`, `TestACommandBelongsToAPersonAndToAKnownComputer`)
- **It is a text of the owner for `sh` or PowerShell.** The hub puts nothing into it, and hidden characters are refused.
- **What the projects of a computer name is only offered.** `terminal.projects` reads four kinds of files in repositories below the home folder and runs nothing of them. A choice fills the form, to be read before it is saved. Later the line runs whatever the project holds then. (`TestAProjectNamesItsCommands`)
- **A device that may not [trust a computer](#trust-from-the-app) cannot make one that runs.** What it saves or changes waits for a yes from one that may, and that yes counts only for the command as it was read. Only a pause and a deletion need none. So an agent, which reaches the hub as its computer, cannot give itself a button. It can press one that is allowed. (`TestACommandFromAComputerRestsUntilAPhoneAllowsExactlyThisOne`, `TestEveryChangeFromAComputerNeedsANewYesExceptAPause`)
- **"Ask first" guards against a slip,** not against an agent. The hub refuses a press without that yes, also from an NFC tag. (`TestACommandThatAsksFirstNeedsTheYesOfThePress`)
- **It wakes its computer first** when that was chosen, once for each run, only a computer of the one who allowed it, and only while waking is on in the settings. (`TestACommandWakesItsComputerFirst`, `TestNothingIsWokenThatShouldNotBe`)
- **It can wait for its computer,** up to 7 days when that was chosen, and then runs once. Trust and login are checked again at that moment. One that asks first asks again, a changed one waits no more, and [nothing repeats it](architecture/saved-commands.md#when-its-computer-is-offline). (`TestACommandWaitsForItsComputerAndRunsOnce`, `TestACommandThatAsksFirstAsksAgainBeforeItRunsLate`, `TestAChangeTakesAWaitingCommandOff`)
- **It ends** by itself, with a stop by a person, with the connection of its computer, when `terminal` is taken back, or after 6 hours. Then everything ends that it started.
- **The command and the end of what it printed are stored** on the hub, for the last 10 runs and at most 64 KiB each, and so they are in the backups. Neither is logged or in a push message. The last line, at most 500 characters, stays with each of the last 200 runs. The audit log names the job, and who allowed, changed or pressed it. (`TestOnlyTheOutputOfTheNewestRunsIsKept`)

### Terminals

- **A terminal belongs to the login that opened it.** Another login gets 404, a tagged machine 403. Every return checks the login and the trust of the computer again. (`TestATerminalBelongsToItsLogin`)
- **It goes on without a screen, so it is a shell that waits.** Unwatched it ends after an hour at its prompt, and after 24 hours while a program runs. When `terminal` is taken back it ends at once, or with the next link or at these limits when the computer is away. One that [runs in tmux](architecture/terminals.md#a-shell-that-outlives-its-node) goes on without its node, and ends after 24 hours if none comes back. (`TestHowLongATerminalStaysAlone`, `TestAServerEndsAfterTheLastNode`)
- **A shell never sees the settings of the node** (`TSYN_…`). (`TestAShellInTmuxHasTheSameEnvironment`, `TestLoginShellStartsInTheHomeDirectory`)
- **What was typed or shown is never logged or stored.** It is in the memory of the node and the hub, at most 256 KiB each, and in the tmux of the node.
- **Closing one ends everything in its session,** also what was started with `nohup`. A program with a session of its own, such as the owner's tmux, goes on. (`TestClosingEndsEveryProcess`, `TestAProcessThatLeftTheSessionDoesNotHoldTheTerminalOpen`)
- **The tmux of the owner is not changed,** and what its panes show is never read. Sessions are chosen by id, never by name. (`TestOnlyIdsReachTmux`)
- **Folders, names of files, the search for files, the programs of a computer and asking it for a file** need the same login and trust as a terminal. No log has one of them. The last list of programs stays on the hub, for a new computer, and each allowed login can read it there. (`TestOnlyAPersonSeesThePrograms`)
- **Folders and files for agents** need trust in `agent` and no login, so an allowed tagged machine gets them too.
- **A list of programs that is set up on another computer has only names,** checked by the hub and the node, because a Brewfile is a program. Nothing is installed: the command waits in a terminal without Enter. (`TestOnlyNamesReachAComputer`, `TestNothingIsWrittenForAListThatIsNotRight`)
- **The app does not trust what a terminal prints.** A link opens after a question with its real host. No escape sequence reaches the clipboard or types anything, and output cannot fill the memory of the app.
- **Pasted text loses its control characters,** and several lines are shown before they go in. A pasted picture gets its name from the node. (`TestAPastedPictureIsKeptForADayAndNamed`)

### Phones over ADB

- **Only listed subcommands run,** checked by the hub and the node, because others would reach the node itself. (`TestCommandsThatTouchTheNodeAreRefused`, `TestRunRefusesRequestsThatReachTheNode`)
- **The node reaches a phone through an ADB server of its own,** on a socket that only its account can open. It never starts the usual one on port 5037, through which every program on the computer could use the phone. Its own sees no cables, because a USB device chooses its serial and could take the address of a phone. Cables have a separate one. (`TestTheSocketLiesWhereNoOtherAccountGets`, `TestNothingGoesToTheUsualServer`)
- **A phone on a cable is used only after it proved over Tailscale which device it is.** Before that only the question goes over the cable. The proof ends with the plug, with the ADB server or after an hour. It shows that the phone of the owner helped: an app on it could answer for another phone on the cable. (`TestACableCountsOnlyForThePhoneThatTailscaleNames`, `TestAWordCountsOnceAndNotAfterItsTime`, `TestANodeThatLinksAgainHasToProveItsCables`)
- **A usual server of another account is not used** for a phone on a cable, because that account would read along. (`TestTheServerOfAnotherAccountIsLeftAlone`)
- **While a usual server runs, every account on that computer can make it connect to the phone,** because it has the key that the phone allowed. Android Studio and `adb` in a terminal start one, and `adb kill-server` ends it.
- **The usual server that an older `tsyn` started** is ended after the update, as soon as nobody uses it. With a phone always on the cable it stays until a restart of the computer or `adb kill-server`. One of another account is left alone. (`TestTheServerOfTheOldNodeEndsWhenNobodyUsesIt`)
- **On Windows the servers of the node are open to the whole computer,** because `adb` can listen only on a port there. While one runs, every account can use the phone. Another account could also take the port first, pose as the server and read a PIN.
- **An `adb` before 29.0.1** cannot leave cables out, so the node uses no phone through it. A computer with an older `tsyn` still uses the usual server. (`TestAnAdbThatCannotLeaveOutCablesGetsNoPhone`)
- **A live view or the screen of a phone** has the rules of a terminal, with trust in `adb`. Neither opens on a port that the hub only found by trying it. Pictures, touches and keys are never stored or logged. The audit log names the kind of command, never what was in it. (`TestAScreenIsNotShownOverAPortThatWasOnlyTried`, `TestAPhoneIsShownLiveAsLongAsADBMayBeUsed`)
- **The phone does not show that somebody looks at its screen.** The app says so before the first view.
- **The clipboard of the phone does not leave it.** It is used to type some letters and gets its text back, but a picture in it is lost.
- **Unlocking checks that the lock screen is in front** before each step, so the PIN does not end up in an app. (`TestUnlockStopsOnceTheLockScreenIsNotInFront`)
- **The code for pairing** is treated like a PIN and works once. The app keeps it nowhere. From Android 12 on, the phone has to be unlocked before the notification takes it. (`TestAPhoneIsPairedWithACodeThatIsInNoArgument`, `TestARefusedPairingNeverRepeatsWhatWasTyped`)
- **A paired computer has a shell on the phone,** over the network and by cable, for every program of that account, as long as it connects once in 7 days. **Taking trust in `adb` back does not take the pairing back:** the owner removes it on the phone.
- **Wireless debugging stays on after the pairing,** until the owner turns it off.
- **The app remembers the last 50 commands,** on that device only and without those that look like a secret.

## Installing

A new computer runs a script that it got from the hub over plain HTTP. What makes that safe:

- **Tailscale encrypts the way and proves the address.** The command names the Tailscale address of the hub and first asks Tailscale whether it belongs to that device. It uses no proxy. (`TestTheCommandRunsNothingOfAnotherDevice`)
- **The script has the SHA-256 of every program.** This finds a broken download. Whoever controls the hub at that time chooses the program. (`TestAProgramThatChangedOnTheHubIsNotRun`)
- **It does nothing before its last line has arrived,** refuses root, and runs the node as the user who installed it. (`TestAScriptThatWasCutOffDoesNothing`, `TestOnlyTheRightAccountInstalls`)
- **`node.env` and the log can only be read by that user.** `tsyn node` refuses a settings file that others can read. On Windows the installation sets the rights, and nothing looks later. (`TestAFileThatOthersCanReadIsRefused`, `TestAWrittenFileIsPrivateAlsoWhenItReplacesAnother`)
- **An installation asks the running node on loopback what it does,** with a token that only that user can read. No browser gets an answer.

### The command from GitHub

- **`install.sh` accepts only files that are signed** with a key that is in the script, for exactly its own version. Nothing runs before it was checked.
- **The script itself comes over HTTPS from GitHub, and nothing else proves it.** Whoever can change it there can run programs on every computer that installs from then on. Installed computers refuse a release with other keys.
- **Only a hub of the own tailnet counts,** a device of the same login or one with a tag.
- **It refuses root.** Each step that needs it is shown whole and runs after a yes at the terminal.
- **It updates a hub only forward** and only one that was signed with a key that it knows.

`pnpm release --publish` refuses while the repository is not public, for a commit that is not on `main` at GitHub, and without signatures.

## What goes into a release

The keys make sure that nobody changes a release later. What the build itself takes from outside comes before that.

- **npm, Go and Rust packages have a fixed version and a checksum** in the lock files. A release installs exactly these before it begins. No npm package may run a script when it is installed, none is younger than a day, and `pnpm check:packages` refuses one with less proof of its origin than an earlier version. That is how a stolen account at npm usually shows. It runs with every change of the lock file, before it reaches `main`.
- **The Android app** takes its libraries only from Google, Maven Central and React Native, not from JitPack, where anybody can publish. Gradle itself has a checksum, its libraries have none. What Maven Central has once does not change.
- **The tools of the AppImage have a fixed version and a checksum** in `deploy/release/appimage.mjs`, also the small program with which every AppImage begins. The build gets no other tool.
- **The key of the desktop app comes in last,** when everything is compiled. What takes part before that does not find it in its environment.
- **The checks on GitHub may only read.** They have no key and build no release, and each action from outside is named by its commit. Never give a public repository a runner of your own, because a pull request of a stranger runs programs on it.
- **The computer that builds is the limit.** Its keys lie there without a password, and each package that takes part in a build runs as the same user. Whoever controls one of them can change the release or look for the keys.

## Updates of the nodes

A node installs a new version of itself. **The hub must not get the power to run code of its choice that way.**

- **Every release is signed** with an Ed25519 key that stays on the computer that builds it. The hub has only the public half. The node checks the signature before the download and the content after it. (`TestAComputerTakesNothingItCannotTrust`, `TestOnlyTheKnownKeyOpensARelease`)
- **A node learns its first keys once,** when it is installed. A new key counts only in a list that a known key signed. Every release carries all lists, and a key that a list left out does not come back. (`TestAKnownKeyNamesTheNextOnes`, `TestADroppedKeyStaysDropped`)
- **A node only goes forward,** by the time of the build in the signature. The one way back is the program that it ran before and kept itself. (`TestAComputerGoesBackWithItsHub`, `TestAChangedOldProgramDoesNotComeBack`)
- **An update never turns a capability on.**
- **What a hub in wrong hands can still do:** keep updates away, cause that one step back, and give its own program to a computer that is installed anew.

What to do about keys:

- **A spare key** comes from `pnpm release:keys --spare` and belongs in another place.
- **A lost key** costs nothing with a spare one. Without it, move the old file away, build a release and install each computer again.
- **A stolen key** needs the hub, too, to do harm. A list without it ends its use on each computer that gets the next release. If the thief had the hub too, install each computer again.
- **A `tsyn` from before the lists** knows only the first key, see [versions.md](versions.md).

## Updates of the apps

- **The Android app** takes a file only with a higher version, the right SHA-256, its own package and its own certificate. Android checks the certificate again and refuses an older version. No press and no message can name an address or a file.
- **A test build follows nobody,** because its key is public. A release refuses to contain one.
- **The desktop app** checks the signature with the key that was built into it. The signature holds the version, so an old app cannot come under a new number.
- **Plain http is used only in the tailnet** or on the same computer.
- **What a hub in wrong hands can still do:** keep updates away, and offer another app to a phone that has none yet. So install the first one while you trust the hub.
- **A lost key** costs one installation by hand on each device.

## The hub in Docker

- **No capabilities, a read-only file system and the user 10001.** Its Tailscale socket lets it ask and not change, as long as nobody makes 10001 a Tailscale operator.
- **It shares the network of the host,** so Docker does not limit what it can reach. A published port would hide the address of the caller, and Docker opens such ports past the firewall. SELinux labels are off for this container, because they forbid the socket.
- **Postgres has no network,** and nothing has a default password. Each release names one image of it by its checksum, so an update of the hub brings its repairs along.
- **Whoever may use Docker on that computer** can read everything.

## Requests the hub makes

For health checks and the address of a Bark server, which a person types:

- **The address is checked when it is dialled,** after its name is resolved and again for each redirect. Loopback, link-local, multicast, cloud metadata and the service addresses of Tailscale are refused, also inside an IPv6 address. (`TestRefusedAddresses`, `TestTheServiceRefusesTheAddressItWouldDial`)
- **Text from the other side is never stored or pushed.** A check says the status or a phrase of the hub. (`TestCheckNeverRepeatsWhatTheOtherSideSent`)
- **Only http and https,** at most three redirects, for Bark none, no proxy, 10 seconds and 20 checks at once. (`TestCheckFollowsAtMostThreeRedirects`, `TestCheckNeverUsesAProxy`)

## Root on Android

On a rooted phone the Android app works with root after the owner said yes once, in the app and in Magisk: to set itself up, to update without a dialog, to stay reachable, and to read what Android hides from apps, such as one-time codes. Whoever takes over this app on such a phone has root there, and the app says so before it asks.

- **The commands are fixed in the app.** Text from the hub, a push message, a web page or an agent never becomes part of one. A value from outside, such as a port, is checked first and quoted.
- **The hub can only name an action from a list.** At present there is none.
- **Root changes only what belongs to this app,** and the port of ADB with its firewall rules. The one other app is Tailscale: while **Stay connected** is on, root takes it out of the battery saving, and ends and starts it when it hangs, but not after **Disconnect** or beside another VPN. A Tailscale that is a module of Magisk is started with the script of that module, and never while the module is turned off. Root changes no other module, no partition and not SELinux.
- **What the owner takes away stays away,** and a no is not asked again. But after more than 7 days without a look the app cannot know who took it away, and repairs it.
- **An update is checked twice:** by the app, and by root for exactly the bytes that Android gets. Root is never told to allow an older version.
- **One switch turns it off again,** closes the port and takes the module away. The permissions that it gave stay.
- **The app lists the last 30 things** that it did with root. The list stays on the phone.

### Wireless ADB on a rooted phone

ADB gives full control of a phone. With root the app can open it for the hub through a fixed port. The Wireless debugging of Android takes a new port each time, is off without Wi-Fi and after most restarts, and cannot be limited to the tailnet before it opens.

- **Only a press opens it,** and it stays open until a press closes it. The hub has no call for it.
- **The limit comes first.** The firewall of the phone lets only the tailnet in, over a VPN interface, and drops IPv6. When a rule cannot be set, the port stays closed. The app tries the port from the phone itself, which must fail, and looks again every 15 minutes.
- **The limit is in `PREROUTING` of the `mangle` table,** because a restart of Android clears `INPUT` while ADB goes on listening.
- **Only ADB may answer on the port,** because the hub types PINs through it. The firewall drops every other answer.
- **ADB still asks for its key.** A phone whose ADB asks nobody (`ro.adb.secure` is off) is refused. Old keys go with **Revoke USB debugging authorizations**.
- **After a restart a Magisk module opens it,** the same script with a known SHA-256. It removes itself when the app is gone.
- **A port that something else opened** is shown with a warning when it is not limited. The app can limit it, but never moves it.

What the limit does not do:

- **ADB announces itself on every network of the phone** with its serial number and model, through mDNS.
- **A second VPN** also has a VPN interface. Whoever runs it reaches the port and then needs an allowed key.
- **Tailscale without an interface of its own** cannot be told from other apps. The app then opens nothing.
- **A guest of the hotspot of the phone** cannot reach the same port number on other computers.
- **After a restart without the module** the hub still knows the port, and another app could answer there.

## The desktop app

- **The window shows only the app.** Every other link opens in the browser, and no other origin can call a command. The one exception is a locked [page of an agent](security-of-agents.md#pages-of-an-agent).
- **The page can call a fixed list of commands** (`capabilities/main.json`), with no file, no shell and no program of its choice. The window of a session can call the same, the panel fewer. The page may connect to any host, because the hub is chosen at run time.
- **What the owner sends from the Explorer or the Finder, or chooses in the dialog of the system,** the page may read, and nothing beside it, until it is sent, left out or the page closes. It gets a number and a name for each file, never its place. A link inside a folder is not followed. To send one straight to a phone it names the number and the phone, and the app gives the place to `tsyn deliver`, if the file is still the one that was chosen.
- **The page can have a file of the hub downloaded,** named by its ID. It never chooses the folder: the app gives the folder for downloads of the system to `tsyn deliver`, and the [rules for a received file](#files) hold for its name and its hash. Like a received file it is not marked as downloaded. (`TestTheFilesOfAGroupKeepTheirFolders`, `TestADownloadSaysWhyItEnded`)
- **A dropped or pasted file** the page may write into a copy, only to send it. The app chooses its place and name in its own folder, takes no more than the size that was said before, and keeps 5 GB of the disk free. The copy goes when the file is there or stopped, when the page closes, and at the next start of the app.
- **A shell, agents, the notifications of the computer and pasting from the panel** need a yes in a dialog of the system, which no script can answer. Return, Escape and Space say no. The yes holds for one hub.
- **Folders** are only added through the picker of the system.
- **The panel pastes one text for each time it is opened,** and only while it has the keyboard. Such a text can be a command. It loses the line breaks at its end, but in a terminal on Windows the lines before the last one run at once, and the panel shows only the beginning of a long one.
- **Variables of the environment cannot turn a capability on.** A capability that is switched off ends at once.
- **A link from another device never opens by itself.** The message shows its address with foreign letters written out.
- **Read is not answered.** A request of an agent leaves the other devices only when it is answered, ends or is withdrawn.
- **`tsyn tell`** never sends a last line that looks like a secret. That is a guess. `--quiet` leaves the line out.
- **`tsyn watch-agents on`** and its switch in the app change the settings of Claude Code and Codex. The switch works from every device with a login, needs a computer that is trusted with terminals, and asks nothing there. The hub hears the name of the session, of its folder and of its window, never a prompt, a command or an answer.
- **macOS lets the page load http,** because a hub on a tailnet has no certificate. Without Tailscale the page shows what answers at that address. Only the node checks that.

## Files

A computer accepts files only with `files`, which is off at first.

- **It listens only while a file is expected,** on a Tailscale address of its own. (`TestTheListenerIsOpenOnlyWhileAFileIsExpected`)
- **A sender passes three checks:** Tailscale names the device that the hub introduced, the request has the key of that one file, and the `Host` header fits. The computer proves itself with a second key before any content is sent. (`TestOnlyTheIntroducedSenderIsServed`)
- **A computer that sends a file to an Android phone listens, too,** only while it sends, also without `files`. The same three checks hold, for that one phone and that one file. The hub makes the two keys, gives them only to these two devices and deletes them when the offer ends. (`TestOnlyThePhoneGetsTheFile`)
- **An Android phone that sends a file to another one would listen the same way,** only while that transfer runs. It is switched off, and no phone opens a port for it. It cannot ask Tailscale who calls, so the hub names the address of the one phone. Every other address is refused before a word is read, and this one after 5 minutes without news of the offer from the hub. Before each request and every second it checks that the file is still the chosen one.
- **A name is a label.** Paths, hidden characters and reserved names are removed, nothing is replaced, and nothing leaves the folder, also not through a link or a path in a zip. (`TestANameIsSafeOnEverySystem`, `TestAFolderStaysBelowTheOneItIsIn`)
- **A file gets its name after its hash fits** and is never executable. It is not marked as downloaded, so macOS and Windows do not warn before it is opened. (`TestADamagedFileIsNotKept`)
- **The hub never sees the content of a file that went straight.** A phone that does not come for its file within 10 seconds gets it through the hub, which then has a copy. Every device that may call the hub can read the list of what was sent. (`TestTheHubTakesWhatThePhoneDoesNotFetch`)
- **On an Android phone** a file arrives without a question, unless the owner turns that off. It lands where other apps with that permission can read it and where a backup of photos takes it, and is never opened by itself.
- **Screenshots go by themselves only after a switch,** only new ones, only from the folder that the owner picked, and never over the disk of the hub.
- **What other apps share** needs a press in tsynapse, after unlocking. Only `content://` addresses of other apps are taken, so nobody can make it send a file of its own. A device in the top row of the share sheet is that press, and has a random token instead of its id. Names of up to 8 devices are visible there while the app is locked.
- **A file is downloaded as `application/octet-stream` with `nosniff`.** To look at one, its type comes from its content, out of a fixed list, and the answer runs nothing. HTML has a locked page. A PDF comes without that policy, because Chrome does not show one with it. (`TestDownloadHeaders`, `TestTheTypeComesFromTheContent`)
- **A PDF on a phone is read in a web view of its own,** because a PDF can be made to break its reader. The page has no address of the hub and gets only parts of this one file. Scripts inside a PDF do not run. A link has no address in the page: the app opens it, after a question that shows the address.
- **That page locks itself,** because the web view of Expo cannot keep it from files of the app or from other pages. A content security policy lets it load only its own scripts and styles, and the Navigation API refuses every other page, both before it reads the PDF. An iPhone before iOS 26.2 lacks the second lock. Neither holds against a PDF that breaks out of the web engine itself.

### Synced folders

- **The node decides which folder is allowed.** It lies in the home folder, and is no hidden folder, no folder of settings, of programs, of a cloud service, with a Git repository or of a hub. Links are followed before the check. (`TestOnlyHarmlessFoldersOfTheHomeFolder`)
- **Folders such as `.ssh` and `.config`, known files of browsers and the PowerShell folders** inside a chosen folder neither leave nor arrive. The node writes this into the `.stignore` of the folder at each start, above the lines of the owner. Another computer cannot send a `.stignore`. (`TestOurLinesComeFirstAndLeaveTheOthersAlone`, `TestAFolderWithoutTheLinesRestsAndSaysWhy`)
- **Both are lists of known names and not a wall.** A key or a password elsewhere in the folder, such as `.env` or `id_ed25519`, goes along. Whoever may choose a synced folder, which is every allowed login, can read and change every other file in it, also a script that the owner starts later.
- **Only a person sees and changes them,** never a device with a tag. Files of two computers come together only after a yes. (`TestOnlyAPersonSeesAndChangesFolders`, `TestFilesOfSeveralComputersComeTogetherOnlyAfterAYes`)
- **The hub learns the names and places of folders,** how many files there are, and how many files and how much data are missing, never a file or its name. (`TestTheStateIsWhatTheEngineSaysAndNamesNoFile`)
- **Syncthing comes from one fixed address,** with its SHA-256 in our code, checked at each start. Discovery, relays, NAT, reports and its own updates are off. It accepts only computers that the node named, and its page is on loopback with a new key at each start. On macOS 12 it is an old version without fixes to come, and opens no port. (`TestOnlyTheKnownProgramIsKept`, `TestAFolderIsSetUpWithoutTellingAnybodyElse`, `TestAPeerOutsideOfTheTailnetIsNeverCalled`)
- **A bad file travels, too, and so does a deletion.** It is not a backup.

## NFC tags

- **The code on a sticker is no key.** Only a device that may call the hub can use it. The hub keeps its hash. (`TestTheCodeIsAnsweredOnceAndNeverStored`)
- **A tap does only what a person can do in the app,** and nothing that could lose work, except through a saved command: that runs the line that the owner allowed, unless it asks first. It counts now or never. A prompt to an agent asks for the app lock first, also when a rule would send it. (`TestOnlyAPromptAsksForTheAppLock`)
- **A sticker stays writable.** Somebody who can touch it can break it, but cannot make the hub do anything new.

## Rules

- **A rule does only what a person can do in the app,** from a fixed list, and nothing that could lose work, except through a saved command that does not ask first. No text from outside goes into what it does.
- **It acts with the rights of who made it,** checked again at each run. One about home works only for the owner of the phone. (`TestARuleBelongsToOnePerson`)
- **A message can start a rule, so a stranger can.** The rule does only what its owner chose, at most as often as it may, and stores nothing of the text. (`TestARuleHasALimitForAnHour`, `TestAnAgentIsToldWhatHappenedButNoText`)
- **Only that person sees and changes it,** never a device with a tag. Its messages and the runs that it starts name it to every device of the hub. The audit log has an entry for each run, with the id of the rule. (`TestARuleBelongsToOnePerson`)

## What is stored

| What                                                                                                                                                              | Where                                            | How long                                                                                                   | Who can read it                                                                   |
| ----------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------ | ---------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------- |
| The room of the chat for all devices, files, prompts and output of agents, mirrored notifications                                                                 | the hub and its backups                          | see [operation.md](architecture/operation.md#what-is-kept-and-for-how-long)                                | every allowed login                                                               |
| Audit log: action, target, outcome and login. The app shows it under Settings > Security                                                                          | the hub                                          | 180 days                                                                                                   | every allowed login                                                               |
| [Security events](architecture/operation.md#security-events): kind, devices, times, and the address of an unknown login                                           | the hub                                          | 180 days                                                                                                   | every allowed login                                                               |
| [Place](architecture/devices.md#places) of a device: a random id and its private address, the last one and the one that it had at each place with a name          | the hub                                          | 90 days after the device was last online                                                                   | the owner of a device at that place                                               |
| Whether a phone is at home, and since when, without a history                                                                                                     | the hub                                          | until the next change                                                                                      | the owner of the phone                                                            |
| Rules and their last runs, also when a phone last came home                                                                                                       | the hub and its backups                          | until the rule is deleted                                                                                  | who made the rule                                                                 |
| Messages between two devices                                                                                                                                      | the hub and its backups                          | see [operation.md](architecture/operation.md#what-is-kept-and-for-how-long)                                | these two devices. Every program on them can, also an agent                       |
| Texts of alerts, problems, broadcasts and `tsyn tell`, the address of a page that was sent to a computer, and the first 200 characters of a message to one device | the hub                                          | until they are over, at most 7 days                                                                        | every device that may call the hub, and for a message to one device only that one |
| Copied texts, after the owner turned it on                                                                                                                        | memory of the hub                                | a day, at most 10 minutes for a secret                                                                     | the same login, never a tagged machine                                            |
| Copied pictures, after the owner turned them on, too                                                                                                              | memory of the hub                                | an hour, only the last 5                                                                                   | the same login, never a tagged machine                                            |
| An answer to a notification on a phone                                                                                                                            | memory of the hub                                | until the phone fetched it, at most 20 seconds                                                             | only that phone                                                                   |
| Access to Google for sending messages, and the push addresses of the Android phones, after the owner [turned it on](#the-computer-that-watches-over-the-hub)      | memory of the computer that watches over the hub | at most an hour, then a new one                                                                            | whoever controls that computer                                                    |
| Pinned texts, not encrypted                                                                                                                                       | the hub and its backups                          | until the pin is removed                                                                                   | the same login                                                                    |
| Text of the messages that the phone shows, also one with a one-time code                                                                                          | the app on the phone                             | until each is opened, swiped away or over, at most 7 days and 200                                          | only the app                                                                      |
| Unsent notifications                                                                                                                                              | the phone or the computer                        | 14 days                                                                                                    | only the app or the user of the computer                                          |
| First page of the usual lists, and the last 20 opened pull requests and lists of them, without their files                                                        | the app on the phone                             | 7 days                                                                                                     | only the app                                                                      |
| Drafts, and changes that wait for the hub                                                                                                                         | the app                                          | 30 days, also for a message in the chat that waits. 24 hours for one to an agent, 7 days for other changes | only the app                                                                      |
| Recording of a spoken message                                                                                                                                     | the app on the phone                             | until its text is in the field, at most 30 days                                                            | only the app                                                                      |

- **Of failed logins** a computer sends the address, a number and two times, and of those from the internet no address. No name leaves the journal. (`TestOnlyManyFailuresOfOneAddressNearbyNameIt`, `TestThousandsOfAddressesFromTheInternetAreOneNumber`)
- **Of logins on a Mac** a computer sends the service, the address and the time, never the name of the account or a line of the log. (`TestWhoeverSharesTheScreenIsSeen`, `TestATerminalFromAnotherComputerIsSeen`)
- **Of SSH keys** a computer sends the fingerprints of its own ones and that of the key of a login, never a key, a file name or a comment. The database and its backups have them until the computer no longer has the key, or was away for 180 days. The API gives them to nobody. (`TestOnlyKeysWithTheirPrivateHalfAreOwn`)
- **The audit log and the logs never have** a text, a prompt, an output, a command with its arguments, the name of a file or folder, a key, a token, a PIN or a search. An error from a push never has the text of the message, and a push token is never given back, also not in an error. (`TestNotificationTextIsNeverLogged`, `TestSecretsAndMessagesNeverReachTheLog`, `TestTheTextOfAnAnswerIsWrittenNowhere`)
- **A chat between two devices is kept apart, but it is no secret.** The hub gives its text only to these two, but it lies readable in the database and in every backup. Other devices can see who writes to whom and when. (`TestAMessageForOneDeviceIsSeenByTheTwoAlone`)
- **A device with a tag has no owner.** Every allowed login reads about it what only an owner reads otherwise.
- **Public addresses** say roughly where somebody is. Those of your devices are compared in memory and never stored or logged. The address of a login is stored: 7 days for each login, and 180 days with the [event](architecture/operation.md#security-events) when it belongs to none of your devices.
- **A backup holds everything in the database and every file,** and is not encrypted. An encrypted disk or `age` is the way to carry one elsewhere. What was deleted stays in older backups until the last of them is gone. `hub.env` and `credentials/` are in no backup.
- **A copied text that looks like a secret** is held back on a computer. From a phone or a browser it reaches the hub, which refuses it and keeps nothing. This is a guess from its shape: a password made of ordinary words is shared like text. What a password manager marks is not read. Each text names where it came from, because a device that somebody took over can put one into the clipboard. (`TestSecretsStayUntilSomebodySendsThem`, `TestWhatLooksLikeASecretIsNotRead`)
- **Nothing looks into a copied picture.** A password in a screenshot goes along, so pictures have their own switch, and screenshots without a press a second one. Both are off at first. (`TestPicturesHaveTheirOwnSwitch`)
- **Any app on the phone can open the window behind the menu of a marked text,** with a text of its own, such as a command that would then be in the clipboard of every computer. So the window names the app, shows the beginning of the text and waits for a press. No press counts in the first 0.7 seconds, without the focus, or while the window of another app covers any part of it. An app that the owner chose not to ask about again can send any text unseen.
- **An Android phone takes what is copied elsewhere by itself,** also while it is locked, unless its switch is off. The app in front and the keyboard can read it then, and some keyboards keep a history. A sensitive text never arrives this way.
- **Notifications of a phone are answered from elsewhere only after its owner turned that on, on the phone.** From then on every allowed login can write into the chats that it shows, in the name of its owner. The phone looks at its switch again before it sends. A device with a tag cannot answer. (`TestOnlyThePhoneItselfTakesAndSettles`)
- **On Linux the node sees every notification** that a program sends to the desktop, also hidden ones. On Windows unsent ones are encrypted for the user.
- **A phone that the hub no longer lets in** forgets the messages that it showed, and empties the log of its database. One that was taken out of the tailnet cannot ask, so there they stay until the 7 days are over. A single deleted one can stay in that log for about an hour.
- **Before the first unlock of a phone** no text of a message lies where it can be read without the PIN, only two numbers: until when something waits, which also tells about when the last message came, and in which start of the phone the line about it rang. Whoever holds the locked phone sees that something waits, and nothing else.
- **Widgets and tiles show names and states** of devices and saved commands, a tile also on a locked phone. Nothing can be approved there.
- **A press on a saved command** in the widget or on its tile runs it only when the phone is unlocked, the app has no lock and the command does not ask first. Otherwise the app opens at its page. The widget keeps the name of a command and how it ended, never the command itself.
- **Photos for an agent lose their place** and other EXIF data before they leave the phone. A photo that is sent from Files goes as it is.
- **The app lock** asks again after the time that the owner chose. The list of recent apps shows no picture of the app. Transfers, terminals and the connection go on behind it.
- **Nobody can flood the others.** Notifications of one app, one computer or one device have limits, and cannot push out a request of an agent or an alarm. Every allowed device can let an Android phone ring at alarm volume for up to 2 minutes. The channel `ring` in Android turns that off. (`TestAComputerCannotFloodTheOtherDevices`, `TestAlarmsAlwaysHaveRoomAndGoFirst`)

## What leaves the tailnet

- **Push messages** pass through Google, through ntfy, or through a Bark server and Apple, and all of them can read the text. A message of the chat has at most 200 characters there. ntfy and Bark also get the name of the hub. Use an ntfy topic that only you can read. (`TestPushShowsAtMost200Characters`)
- **An Android phone believes only its hub.** Each message has a seal, made with a key that only this phone and the hub know. Somebody with the key of Firebase can wake the phone, but shows no text there. Two things need no seal and have fixed words: before the first unlock the app says only that something waits, and another computer can make it look [whether the hub is away](#the-computer-that-watches-over-the-hub). The key of the seal is in the database of the hub and its backups. An iPhone and ntfy have no seal. (`TestEachMessageForAnAppWithAKeyIsSealed`)
- **The address of Bark is a secret.** Whoever has it can send messages to that iPhone. Only the iPhone can store or remove it, and nothing gives it back. (`TestOnlyTheIPhoneItselfConnectsBark`)
- **What an agent reads** goes to Anthropic or OpenAI, with [notifications](security-of-agents.md#notifications-that-an-agent-reads) only after the owner turned that on.
- **The sound of a spoken message never leaves the phone.** The app uses only the recognizer that Android offers as "on device", from Android 13 on, and records only while its page is in front. It cannot check what the maker of a phone does there.
- **The Android services send nothing outside of the tailnet** once they know that the hub is on it. The libraries that load pictures, videos and sounds in the open app do not know this rule. Such an address holds a random id.

## Reporting

See [SECURITY.md](../SECURITY.md).
