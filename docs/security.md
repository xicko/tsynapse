# Security

The hub can run commands on phones and computers. This page says who can do what, how it is prevented, and what is not protected.

The **hub** is your own server, and the **owner** is the person who runs it. A **tailnet** is a private Tailscale network. A **node** is the program `tsyn` on a computer, and a **capability** is something that it offers, such as a shell. A **tagged machine** joined Tailscale with a tag instead of the login of a person. [words.md](words.md) has more.

## In short

tsynapse has no accounts, passwords or tokens. Tailscale says who calls, and the hub answers only the logins that you allowed. **So whoever can log in to your tailnet as you can use the hub.**

| Who | Can do |
| --- | --- |
| A device with an allowed login | Everything in the app: read the chat, files and notifications, turn computers off, and use the shell and agents of trusted computers. A computer needs a yes from your phone for some of it (`TestPolicyAllows`) |
| Any other device in the tailnet | Nothing, unless its tag is in `TSYN_ALLOWED_TAGS` (`TestPolicyAllows`, `TestGuards`) |
| Everybody outside of the tailnet | Nothing. The hub listens only on its Tailscale addresses (`TestTheHubListensOnItsOwnTailnetAddress`) |
| The hub, on a computer with `tsyn` | What the computer offers. ADB, a shell, agents, synced folders and copies of the backups also need a yes on another device (`TestANodeIsTrustedPerCapability`) |
| An AI agent | What the user of that computer can do, within the policy of the session. No answer is a no (`TestThePolicyDecidesWhoIsAsked`, `TestARequestExpiresByItself`) |
| Google, Apple, and the servers of Bark and ntfy | Read the push messages that pass through them |
| Whoever has a backup | Read everything in it. Backups are not encrypted |

What this does not protect from:

- **somebody who takes over your login at Tailscale,** or holds one of your devices unlocked. The app lock guards the app and not the hub. See [a lost phone](#a-lost-phone),
- **what an allowed command or agent does.** The folders for agents limit where one starts, not what a command can reach,
- **any other program on your devices.** Tailscale names the device and not the account. So the hub takes every account, service and container on it for you,
- **somebody with root** on the computer of the hub or on a computer with `tsyn`.

We recommend a second factor for the login of your tailnet, the app lock on phones, encrypted disks, and only the capabilities that you use. With several people on one hub, [each of them](#trust-from-the-app) can run commands on your devices.

### For a first installation

- **Allow only your own login.**
- **Begin with a computer that holds nothing sensitive.**
- **Turn on only what you need.** The [table of the capabilities](#nodes) says what each of them may do.
- **Leave notifications, terminals and agents off** until you know what they reach. Notifications can hold codes and private messages, and a terminal is a shell.
- **A command that you allow an agent runs as your own account.** It can read and delete everything that you can.

The rest of this page has the details. Those about AI agents are in [security-of-agents.md](security-of-agents.md).

A name in brackets is an automated test that fails when the main part of the sentence no longer holds: `Test…` in `server`, the others in the apps and in the scripts beside them. A list item or a row of a table without a name is advice or a limit, and `scripts/rules-without-test.json` says which.

## Who may call

- **The hub listens only on its Tailscale addresses,** unless `TSYN_LISTEN` names another one. It refuses `0.0.0.0`. (`TestTheHubListensOnItsOwnTailnetAddress`)
- **The hub asks Tailscale who calls** (`WhoIs`), for every request and socket, by the address of the connection. Forwarding headers are ignored. Only `/livez` and `/readyz` answer without this check, and they say nothing but whether the hub runs. (`TestTailscaleResolve`)
- **The login must be in `TSYN_ALLOWED_LOGINS`,** and a tagged machine in `TSYN_ALLOWED_TAGS`. (`TestPolicyAllows`)
- **A tagged machine turns nothing off that protects you.** Changing the settings, the alerts or the times of the backups needs a login. So does [starting an agent or giving it more rights](security-of-agents.md#where-an-agent-may-run). A tagged machine can still read the chat, the files, the notifications and the sessions of agents, but no terminal, clipboard, rule, synced folder, file explorer, list of programs or output of a saved command. (`TestOnlyAPersonChangesTheSettings`, `TestOnlyAPersonTurnsBackupsOff`, `TestOnlyAPersonMutesAProblem`, `TestOnlyAPersonSilencesASecurityEvent`, `TestOnlyAPersonChangesTheAlertsOfADevice`)
- **What a device says about itself** (battery, notifications, push tokens, its files) counts only when Tailscale says that the request comes from that device. (`TestMirrorAcceptsOnlyTheDeviceItself`, `TestOnlyTheDeviceItselfSetsAndDeletesItsToken`, `TestOnlyTheDeviceItselfReportsItsBattery`)
- **A device of somebody else is left alone.** The hub does not scan its ports or look for its address. (`TestNobodyLooksForTheCardOfAnotherPerson`, `TestTheUsualPortOfAnotherPersonIsNotTried`)
- **A slow caller does not block the hub.** A request has 15 seconds for its body, also when it is refused. Uploads have no such limit. A download ends when nothing was read for 30 seconds. (`TestABodyThatNeverArrivesIsCutOff`, `TestAnUploadSetsItsOwnPace`, `TestAnUnreadDownloadEnds`)
- **A link can only suggest a hub.** `tsynapse://connect` carries an address, and the app changes nothing before a press. (`a scanned code connects only after a press`, `a code never replaces the hub in use without a question`)
- **The ID of a hub proves nothing,** because every device that may use the hub can read it. The app moves to a new address, with unsent texts and everything that you turned on, only when the hub named that address before: its IP addresses and its name in the tailnet. For any other address the app shows it and asks once. (`%s, which the hub named itself, needs no question`, `an address that only another hub named asks too`)

### Browsers

- **A request with another `Origin` is refused,** also for sockets, so a page in a browser of the tailnet cannot drive the hub. The names and addresses of the hub count as its own, `TSYN_ALLOWED_ORIGINS` adds others. (`TestGuards`)
- **The `Host` header must be one of the hub,** which stops DNS rebinding. (`TestGuards`)
- **A browser keeps no answer of the hub on its disk,** so a deleted message is not left in its cache. Pictures and attachments stay for up to a week. An opened file may stay too, and the browser asks the hub before it shows it again. (`TestABrowserKeepsOnlyWhatItIsToldToKeep`)
- **The Android app has no such cache for answers.** It keeps pictures of files, and what [is listed below](#what-is-stored). (`an answer of the hub is not left on the disk`)
- **The app changes its address by itself only within Tailscale,** after the hub at the new one answered with the same ID, and never from https to http. (`%s is never exchanged`, `another hub at the other address is never used`)

## Nodes

| Capability | Offered at first | Needs trust from another device |
| --- | --- | --- |
| battery, network cards, wake packets, numbers about the state, room on the disks, logins with address and key fingerprint, who sees the screen | yes | no (`TestANodeReadsNothingPrivateUnlessItIsToldTo`) |
| `power` | in a new installation, never by an update | no. Its owner decides at the computer (`TestInstallingAgainUpdatesTheProgramAndKeepsTheSettings`) |
| `files`, `notifications` | no | no (`TestANodeReadsNothingPrivateUnlessItIsToldTo`) |
| `adb` | in a new installation | yes (`TestANodeIsTrustedPerCapability`) |
| `camera` | no, and never by an update. On macOS and Windows the switch in the desktop app adds it, as long as the app runs | yes (`TestAFreshSetupTrustsNobody`, `TestTheCameraIsOfferedAsLongAsTheAppGivesIt`) |
| `terminal`, `agent`, `folders`, `explorer` | no | yes (`a_new_computer_gives_nobody_a_shell_or_its_notifications`, `TestAFreshSetupTrustsNobody`) |
| `backup` | offered by every node | yes (`TestAComputerKeepsCopiesOnlyWhenItIsAllowed`) |

- **Without trust the hub does not use a capability,** and refuses what the node sends about it. (`TestTheHubDoesNotListenToWhatItDoesNotUse`, `TestAFreshSetupTrustsNobody`)
- **Prefer the ID of a device to its name in `TSYN_TRUSTED_NODES`.** The command that adds a computer prints it. A computer chooses its own name, and a name is free again after its device is gone. The hub ties a listed name to the first device that connects with it, so list a name only when its computer is already in the tailnet. (`TestAReusedNameIsNotTrusted`)
- **A computer can lie only about itself.** What it said about itself, and what somebody typed, is never replaced by what another one says. (`TestANeighbourIsNotBelievedAboutACardOfAnotherComputer`, `TestATypedAddressWinsOverFoundOnes`)
- **A node that is trusted with `adb` can receive the PIN of a phone,** because the hub believes what it says about the phones that it reaches.
- **The state of a computer is private.** It has numbers only and no name of a program or a file. Only the owner of the computer reads it, because it shows when somebody works there. The same holds for whether somebody uses it now. The names of its largest programs need a computer that allows terminals. They are asked for while the owner looks, without what a program was started with, and the hub keeps and logs none of them. But everybody on the hub gets a message when a computer is too hot or offline, as with any other problem. (`TestOnlyTheOwnerSeesWhenAComputerIsBusy`, `TestTheLargestProgramsAreToldOnlyToTheOwner`)
- **Another hub starts with no control.** When the hub of the desktop app changes, everything that the one before could do at this computer is off, also sleep, waking others and the control of phones, and the app says what. Its owner turns it on again in the settings of the app. `tsyn install` for another hub does the same. That hub is still told what every computer tells: battery, state, disks, logins and who sees the screen. The computer also still offers to keep copies of the backups. What else the hub may use has to be named with `--capabilities`. (`TestAnotherHubStartsWithNothingAllowed`)
- **Ending a program needs what a terminal needs,** and only the owner of the computer can do it. The node ends only programs of its own account. It refuses itself, every program that it runs under, Tailscale, SSH, what draws the desktop and what runs a Linux inside of Windows, because a computer would be cut off or its account signed out. The audit log has the computer and whether it was by force, never the name of the program. (`TestOnlyTheOwnerEndsAProgramAndTheAuditHasNoName`, `TestWhatThisProgramNeedsCannotBeEnded`)
- **What did not come back after a restart** is noted only on that computer. The hub hears a number. The names and the button to start one need a computer that allows terminals and its owner. The node starts only what it noted itself, never a command line. The audit log has no name. (`TestTheHubHearsHowMuchIsMissingAndNoNames`, `TestOnlyTheOwnerSeesAndStartsWhatIsMissing`)
- **The folder that grew when a disk is nearly full** stays on that computer, because it can carry the name of a customer or a project. The hub hears only that there is one, and no message names it. The folder needs a computer that allows terminals and its owner, and the hub neither keeps nor logs it. (`TestOnlyTheOwnerSeesWhichFolderGrew`)
- **Every device that may call the hub may turn a computer off and wake it,** whoever owns the computer, and so may a tagged machine in `TSYN_ALLOWED_TAGS`. This is the intended limit. A computer that does not offer `power` is never turned off, and the audit log has each change. (`TestWhoChangedThePowerIsRecorded`)
- **The computer of the hub always stays on.** The hub refuses to sleep, shut down, restart or lock it, because nothing could wake it again. (`TestTheComputerOfTheHubAlwaysStaysOn`)
- **A node checks the hub too.** It sends its first byte only through Tailscale to a device of the tailnet, or to a hub on the same computer. `TSYN_HUB_DEVICE` ties it to one device. It follows no redirects and uses no proxy. (`TestTheHubMustBeOnTheTailnet`, `TestAnotherHubDeviceGetsNoAnswerBeforeTheLinkEnds`, `TestTheHubCannotSendTheNodeElsewhere`)
- **A hub that moved proves its key.** Each hub has a key, and a node connects to another computer only when that one has the same key. So somebody who wants to pose as your hub needs a backup or the disk of the hub, and also its address in the tailnet. If a node uses the name of the hub instead of its address, the name of a removed device is enough. If somebody has stolen a backup, `UPDATE hub_identity SET signing_seed = NULL` in the database makes a new key. (`TestNobodyElseTakesThePlaceOfTheHub`)

### Trust from the app

Two sides have to agree: the computer offers the capability in its own settings or, for the camera, with the switch in its desktop app, and another device allows it.

- **Never the computer itself, and never a tagged machine.** By default only a phone or tablet can allow it, one that never ran a node and is not [for tests by agents](security-of-agents.md#phones-for-tests), and only while a single login is allowed on the hub. With several people, one of them could otherwise send the PIN of somebody else's phone to their own computer. A phone that is controlled through tsynapse cannot allow anything until a minute after that ends. (`TestWhoMayAllow`, `TestAPhoneForTestsMayNotAllow`, `TestAPhoneThatRunsANodeMayNotAllow`)
- **The same devices allow everything else that lasts:** a saved command that a computer made or changed, "always" for a command of an agent, workers of a project on another computer, comments and merges on GitHub, agents that read notifications or use a device, phones for tests, and the computer that watches the hub. Until a phone uses the hub, a computer may answer a single question of an agent, but none of these. On a device that may not, the app says which one can and shows no button. (`TestAComputerThatMayApproveHearsThatItMayNotAllowWhatLasts`)
- **`TSYN_TRUST_FROM` changes this:** `phones` also with several logins, `any` for every other device with a login, `none` for nobody, or a list of IDs. With `none`, what was allowed in the app no longer counts. (`TestWhoMayAllow`)
- **Anybody with a login may take trust back.** That ends the terminals and agents of the computer at once, or when it connects again if it is offline. What `TSYN_TRUSTED_NODES` allows has to be changed on the hub. (`TestTerminalsEndWithTheRightToUseThem`, `TestAPhoneAllowsAComputerWithoutANewLink`)
- **It counts for the ID of the computer, and only for what it offers now.** Nothing is allowed in advance. (`TestOnlyWhatIsOfferedCanBeAllowed`)
- **It is never silent.** All other devices then get an urgent message, and the audit log has it, also when it was refused. Locking the app needs the owner, too, but the other devices are not told. (`TestAPhoneAllowsAComputerWithoutANewLink`, `TestWhoMayAllow`)
- **A computer asks once for each capability,** and not again after a no. It never asks for copies of the backups. With several logins it asks only when `TSYN_TRUST_FROM` is set. (`TestAComputerAsksOnceForWhatItMayNotDoYet`)

What it does not stop:

- **Somebody with your unlocked phone,** or who runs commands on it over ADB without tsynapse. The hub cannot see whether a phone is locked.
- **A computer that claims to be a phone.** A device tells Tailscale its own system. So a computer that somebody controls completely can allow another computer, but never itself.

To prevent both, set `TSYN_TRUST_FROM` to a list of IDs, or to `none` and use `hub.sh trust`.

### A lost phone

On any other device, open the page of the phone under **Devices**.

- **Ringing** works also when the phone is silent, but only while it is on and has internet. (`rings as an alarm, again and again, until somebody presses stop`)
- **Locking tsynapse there** turns the app lock on, also when it was off. The app, its bubbles and its widgets hide what they show at once, and only the fingerprint, face or PIN of the phone opens them. A phone that is off does it when it is back within 28 days. The page says whether the phone did it. The phone needs Android and a tsynapse that knows this, otherwise the page says that no answer came. (`TestALostPhoneLocksItsAppAndSaysSo`, `TestWhoMayLockTheAppOfAPhone`, `a nudge locks the app, shows nothing, and the hub hears it once`, `an open bubble hides its session when another device locks the app`)
- **Taking its access away** works at once, also while the phone is off. The hub refuses its requests, closes what it has open, also a node on it and [a running page of an agent](security-of-agents.md#web-pages-that-an-agent-runs), and sends it no more texts. Messages that it still shows are removed. A yes from it that still waits for an offline computer does not count. (`TestALostPhoneLosesItsAccessAndGetsItBack`, `TestTheOpenSocketsOfALostPhoneEnd`, `TestAPhoneWithoutAccessIsRefusedEverywhere`, `TestALostPhoneGetsNoTextsAndStillRings`, `TestAKeptYesOfALostPhoneDoesNotCount`)
- **Only the owner of the phone can take its access away,** from another device, never from a tagged machine or [a phone for tests](security-of-agents.md#phones-for-tests). All other devices then get an urgent message, and the audit log has it, also when it was refused. Locking the app needs the owner, too, but the other devices are not told. (`TestWhoMayTakeTheAccessOfAPhone`)
- **One device can always give it back.** No device can take its own access away, two phones cannot do it to each other at the same moment, and a computer never loses its access. (`TestTwoPhonesNeverTakeTheAccessOfEachOther`)

What it does not do:

- **The phone itself stays usable,** with the files that it received. Find Hub of Google and Find My of Apple can lock and erase it.
- **The lock is only as good as the screen lock of the phone.** Whoever knows its PIN opens the app and can turn the app lock off. A phone without a screen lock cannot lock the app, and the page says so. Messages still arrive on the phone and show their texts, until its access is taken away. A phone without access still locks the app but cannot say so.
- **It stays in your tailnet.** It still reaches your other devices without the hub, so remove it in the Tailscale console, too. Whoever can log in to Tailscale on it again gets a new device there, and that one has access. So end its session at the service behind your login. When it was your only phone, computers may approve again as soon as it is removed there, so open tsynapse on another phone or tablet first. (`TestWhoMayApprove`, `TestALostPhoneLetsNoComputerApprove`)
- **What was allowed on it before stays,** such as rules, saved commands and a trusted computer. The audit log shows what it did. A [key of the owner](#the-key-of-the-owner) on it still needs the finger, and `sudo tsyn owner-key --forget` ends it.
- **A phone that was off** can briefly show messages that Google already holds for it, until it learns that they were taken back.
- **ntfy is not tied to a phone.** Whoever knows the topic still gets its messages, so change the topic.
- **Whoever holds a phone unlocked** can take the access of your other phones away first. A computer gives it back.

### The key of the owner

For an action that must never come from an agent, "a device of the owner" is not enough. The Android app keeps a key for it, and the computer that carries the action out checks the signature by itself, without believing the hub.

- **The private part never leaves the hardware of the phone.** Without such hardware, or before Android 12, there is no key. (`a key that does not lie in the hardware of the phone is not kept`)
- **Each signature needs a fingerprint or face of the strongest class.** The PIN of the phone does not count. When a fingerprint is added, the key stops working. (`each use needs a fingerprint, no PIN is enough, and a new fingerprint ends the key`)
- **A signature counts for one thing only:** this action, with the words that the phone shows, on this computer, once and within two minutes. The words that Android shows beside the fingerprint are taken from the signed text itself. (`Android shows the words that are signed`, `TestASignatureCountsOnceAndOnlyForWhatWasAsked`, `TestOnlyTheNewestQuestionCountsAndNotForLong`)
- **The algorithms are the usual ones:** ECDSA on P-256 with SHA-256, from Android and from the standard library of Go. (`TestThePhoneSignsWhatTheComputerChecks`)
- **A computer believes only a key that an administrator allowed there,** with `sudo tsyn owner-key --allow`, and only for the action that it was allowed for. The command shows a short code of the key, and the app shows the same one, so a key that somebody slipped in is noticed. (`TestOnlyTheSameCodeAllowsAKey`, `TestAKeyIsAllowedForOneActionAndNotForOthers`)
- **The node refuses the file when its own user could have written it,** or a folder above it, when one of them is a link, and when the node itself runs as an administrator. The file is `/Library/Application Support/tsynapse/owner-keys.json` on macOS and `/etc/tsynapse/owner-keys.json` on Linux. On Windows no key can be allowed. (`TestOnlyWhatAnAdministratorWroteAllowsAKey`, `TestTheNodeCannotChangeTheKeys`)
- **Before it keeps an older key, the command checks the file as the node does.** If another user could have written it, the command stops, changes nothing and prints how to forget the old keys. Making root the owner of the file is not enough, because a key of somebody else in it would then count. The command shows the codes of all keys that will count for this action, and which user it takes for that of the node. Keys for another action stay, and are not shown. (`TestAKeyThatAnAgentPutThereIsNotKept`, `TestEveryKeyThatWillCountIsShown`)
- **It refuses where an agent can become root without a password:** when `sudo` asks the user of the node for none, also for a single command, when that user is in the group `docker`, `incus-admin`, `lxd` or `disk`, which can write every file of the computer, and in WSL, where `wsl.exe -u root` starts a shell as root. `--accept-risk` goes past it. It does not find an empty password, a `sudo` that keeps a password for every terminal (`timestamp_type=global`), or another program like `sudo`. When `sudo` does not answer in time, it refuses too. (`TestNoKeyIsAllowedWhereAnAgentCanBecomeRoot`, `TestASudoThatDoesNotAnswerIsNoYes`, `TestSudoWithoutAPasswordIsNoticed`)
- **It is used for two things:** [one session without checks](security-of-agents.md#one-session-that-may-do-everything), and with `--for steps` each [dangerous step](security-of-agents.md#dangerous-steps-with-a-fingerprint). A key that is allowed for one does not count for the other. (`TestAKeyForStepsSaysWhatItGuardsAndEndsAlone`, `TestAKeyIsAllowedForOneActionAndNotForOthers`)
- **`sudo tsyn owner-key --forget`** forgets every key of the computer, with `--for` only for that purpose. (`TestForgettingTakesEveryKeyAway`, `TestAnActionIsOnUntilItsLastKeyIsForgotten`)

What it does not stop:

- **An agent that can become root without a password,** in one of the ways above. It can allow a key of its own, so do not allow any key on such a computer.
- **A program that was changed before.** The node and `tsyn` belong to your user, and an agent whose command you allowed can replace them, or what your shell calls `sudo`. This is the same as with every other command that you start with `sudo`.
- **Somebody who confirms without reading.**
- **Another program on a rooted phone.** It can change what the app shows before the finger is asked for.

### The computer that watches over the hub

After the owner turned it on, one computer may [tell the phones that the hub is away](architecture/operation.md#when-the-hub-itself-is-away). It gets access to Google and the push addresses of the Android phones.

- **Only this one computer gets it,** through the tailnet, and keeps it in memory, never in a file, a log or a backup. The access can only send messages. The key of Firebase stays on the hub. (`TestNobodyGetsAccessUntilTheOwnerTurnsItOn`)
- **It lasts an hour at most.** The hub hands over a new one every 25 minutes. Turning it off or choosing another computer ends that at once, and the computer forgets what it has. When it is away then, it forgets it at the end of the hour. (`TestTurningItOffOrChoosingAnotherTakesTheAccessBackAtOnce`, `TestTheAccessIsForgottenAfterItsHourAlsoWhenTheWatcherSlept`)
- **Whoever steals it can send messages to your phones for up to an hour,** from anywhere, also after you turned it off. The app shows none of their text. It only checks the hub, and shows its own fixed sentence if the hub is really away. So a thief can only disturb: wake a phone again and again, or send so many messages that Google drops waiting ones, which the app then reads from the hub. The access cannot read anything, neither messages nor data of the hub. (`a message without a seal can only make the phone look at the hub`, `says in its own words that the hub is away`)
- **To end a stolen one before,** disable the service account in the Google Cloud console and enable it again after an hour. A deleted key does [not end it](https://docs.cloud.google.com/iam/docs/keys-create-delete). Until then no phone gets a push message.
- **That computer cannot say more.** The hub takes from it only how long it was away, and writes the message itself. (`TestOnlyTheComputerThatWatchesReportsThatTheHubWasAway`)

### Copies of the backups

A computer that keeps copies has everything that is on the hub.

- **It is allowed like a terminal,** also on a hub for development (`TSYN_ENV=development`), which trusts computers with everything else. (`TestDevelopmentModeAsksBeforeItGivesCopiesAway`)
- **Taking it back stops the next request.** What is already there stays, and only its owner can delete it. (`TestAComputerKeepsCopiesOnlyWhenItIsAllowed`)
- **The hub never sends a path,** so it cannot make a node write outside of its folder. (`TestAnIdFromTheHubIsNoPath`)
- **The copies are not encrypted either.** Other accounts cannot read them, but whoever starts the computer from another system can, unless its disk is encrypted. (`TestOtherAccountsReadNoBackupAndNoCopyOfOne`)
- **Somebody who controls the hub** can fill the copies with useless ones, and the good ones are gone after 14 of them.

## Commands

- **Commands are lists of arguments.** Nothing is joined into a line for a shell, and nothing from outside can become an option. (`TestRunNeverStartsAShellOnTheNode`, `TestANameIsNeverACommand`)
- **A PIN, a password or typed text** goes through standard input. It is never logged, stored, published or repeated in an error, and never sent to a port that the hub only found by trying it. (`TestUnlockTypesThePINWithoutShowingIt`, `TestSecretsAreNotSentToAPortThatWasOnlyTried`)

### Saved commands

A command that somebody saved runs with one press or at its time.

- **It needs what a terminal needs:** a login, and a computer that is trusted with `terminal` now. The login of whoever allowed it is checked again before each run. (`TestACommandOfALoginThatIsNoLongerAllowedDoesNotRun`, `TestACommandBelongsToAPersonAndToAKnownComputer`)
- **It is a text of the owner for `sh` or PowerShell.** The hub puts nothing into it, and hidden characters are refused. (`TestACommandBelongsToAPersonAndToAKnownComputer`)
- **Commands of your projects are only suggested.** The node reads `package.json`, `Makefile`, `justfile` and the Compose file of repositories below the home folder and runs nothing of them. A choice fills the form, so that you can read it before you save it. Later the command runs whatever the project contains then. (`TestAProjectNamesItsCommands`)
- **A device that may not [trust a computer](#trust-from-the-app) cannot make one that runs.** What it saves or changes waits for a yes from one that may, and that yes counts only for the command as it was read. Only a pause and a deletion need none. So an agent, which reaches the hub as its computer, cannot give itself a button. It can press one that is allowed. (`TestACommandFromAComputerRestsUntilAPhoneAllowsExactlyThisOne`, `TestEveryChangeFromAComputerNeedsANewYesExceptAPause`)
- **Ask before it runs** guards against a mistake, not against an agent. The hub refuses a press without that yes, also from an NFC tag. A schedule runs it without asking. (`TestACommandThatAsksFirstNeedsTheYesOfThePress`)
- **It wakes its computer first** when that was chosen, once for each run, only a computer of the one who allowed it, and only while waking is on in the settings. (`TestACommandWakesItsComputerFirst`, `TestNothingIsWokenThatShouldNotBe`)
- **It can wait for its computer,** up to 7 days when that was chosen for the command or for one press, and then runs once. The trust of the computer and the login of whoever allowed it are checked again at that moment. One with **Ask before it runs** asks again, a changed one no longer waits, and [nothing repeats it](architecture/saved-commands.md#when-its-computer-is-offline). (`TestACommandWaitsForItsComputerAndRunsOnce`, `TestACommandThatAsksFirstAsksAgainBeforeItRunsLate`, `TestAChangeTakesAWaitingCommandOff`)
- **It ends** by itself, with a stop by a person, with the connection of its computer, when `terminal` is taken back, or after 6 hours. Then everything ends that it started. (`TestACommandEndsWithItsTimeAndWithTheRequest`, `TestALostLinkEndsEveryProcess`, `TestACommandOfALoginThatIsNoLongerAllowedDoesNotRun`)
- **The command and the end of what it printed are stored** on the hub, for the last 10 runs and at most 64 KiB each, and so they are in the backups. Neither is logged or in a push message. The last line, at most 500 characters, stays with each of the last 200 runs. The audit log names the job, and who allowed, changed or pressed it. (`TestOnlyTheOutputOfTheNewestRunsIsKept`)

### Terminals

- **A terminal belongs to the login that opened it.** Another login gets 404, a tagged machine 403. Every return checks the login and the trust of the computer again. (`TestATerminalBelongsToItsLogin`)
- **From a computer, a terminal on another one needs the phone.** See [what a computer needs the phone for](security-of-agents.md#what-a-computer-needs-the-phone-for). (`TestATerminalOnAnotherComputerNeedsThePhone`, `TestAnOpenTerminalOfAnotherComputerNeedsThePhone`)
- **It stays open when nobody looks at it.** Then it ends after an hour at its prompt, and after 24 hours while a program runs. When `terminal` is taken back it ends at once. If the computer is offline, it ends when it connects again or at these limits. One that [runs in tmux](architecture/terminals.md#a-shell-that-outlives-its-node) goes on without its node, and ends after 24 hours if none comes back. (`TestHowLongATerminalStaysAlone`, `TestAServerEndsAfterTheLastNode`)
- **A shell never sees the settings of the node** (`TSYN_…`). (`TestAShellInTmuxHasTheSameEnvironment`, `TestLoginShellStartsInTheHomeDirectory`)
- **What was typed or shown is never logged or stored.** It is in the memory of the node and the hub, about 512 KiB each at most, and in the tmux of the node. (`TestWhatIsTypedAndShownIsNotInTheLogOfTheNode`, `TestWhatIsTypedAndShownIsNotInTheLogOfTheHub`, `TestHistoryKeepsTheReplayAndEverythingUnread`)
- **Closing one ends everything in its session,** also what was started with `nohup`. A program with a session of its own, such as the owner's tmux, goes on. (`TestClosingEndsEveryProcess`, `TestAProcessThatLeftTheSessionDoesNotHoldTheTerminalOpen`)
- **The tmux of the owner is not changed,** and what its panes show is never read. Sessions are chosen by id, never by name. (`TestOnlyIdsReachTmux`)
- **Folders, names of files, the search for files, the programs of a computer and asking it for a file** need the same login and trust as a terminal. No log has one of them. The last list of programs stays on the hub, for a new computer, and each allowed login can read it there. (`TestOnlyAPersonSeesThePrograms`)
- **Folders and files for agents** need trust in `agent` and no login, so an allowed tagged machine gets them too. (`TestATaggedMachineSeesTheFoldersAndFilesForAgents`)
- **A list of programs that is set up on another computer has only names,** checked by the hub and the node, because a Brewfile is a program. Nothing is installed: the command waits in a terminal without Enter. (`TestOnlyNamesReachAComputer`, `TestNothingIsWrittenForAListThatIsNotRight`)
- **The app does not trust what a terminal prints.** A link opens after a question with its real host. No escape sequence reaches the clipboard or types anything, and output cannot fill the memory of the app. (`of another kind than the web does nothing`, `stays closed when that is refused`, `cannot write to the clipboard`, `cannot have its title typed into the shell`)
- **Pasted text loses its control characters,** and several lines are shown before they go in. A pasted picture gets its name from the node. (`TestAPastedPictureIsKeptForADayAndNamed`)

### The shell on the phone itself

The Android app opens a shell on its own phone. It runs as the app, so it reaches what the app reaches, including the app's own settings and stored messages, and no other app.

- **Only a press in the app opens it or types into it.** Its service is not exported, and there is no request, link, tag, rule or tool for agents that leads to it. A link to the page Terminals only shows the page. (`no other app reaches it`)
- **The screen lock of the app covers it** like every page. (`a locked app shows nothing until the owner is recognised`)
- **What was typed or shown is never logged or stored.** It is in the memory of the app, at most 512 KiB for each shell, and leaves the phone only when a command in it sends it. (`what is typed and shown is not in the log of the phone`, `drops the oldest at the start of a line and remembers the modes`)
- **It is visible.** While one is open, a notification says so and can close all of them. (`lives while a shell is open and closes them from the notification`)

### Phones over ADB

- **Only listed subcommands run,** checked by the hub and the node, because others would reach the node itself. (`TestCommandsThatTouchTheNodeAreRefused`, `TestRunRefusesRequestsThatReachTheNode`)
- **The node reaches a phone through an ADB server of its own,** on a socket that only its account can open. It never starts the standard one on port 5037, through which every program on the computer could use the phone. Its own server ignores cables, because a USB device chooses its serial number and could pose as another phone. Cables have a separate server. (`TestTheSocketLiesWhereNoOtherAccountGets`, `TestNothingGoesToTheUsualServer`)
- **A phone on a cable is used only after it proved over Tailscale which device it is.** Until then the node sends it only this question. The proof ends when the cable is unplugged, when the ADB server ends, or after an hour. An app on the phone of the owner could still answer for another phone on the cable. (`TestACableCountsOnlyForThePhoneThatTailscaleNames`, `TestAWordCountsOnceAndNotAfterItsTime`, `TestANodeThatLinksAgainHasToProveItsCables`)
- **A standard ADB server of another account is not used** for a phone on a cable, because that account could read everything. (`TestTheServerOfAnotherAccountIsLeftAlone`)
- **While a standard ADB server runs, every account on that computer can make it connect to the phone,** because it has the key that the phone allowed. Android Studio and `adb` in a terminal start one, and `adb kill-server` ends it.
- **On Windows the servers of the node are open to the whole computer,** because `adb` can listen only on a port there. While one runs, every account can use the phone. Another account could also take the port first, pose as the server and read a PIN.
- **An `adb` before 29.0.1,** except 28.0.2 of Debian, cannot leave cables out, so the node sends no phone anything through it. (`TestAnAdbThatCannotLeaveOutCablesGetsNoPhone`)
- **For a [mock location](architecture/phone-control.md#mock-locations)** the hub sends one fixed command, `appops set` for its own app, and only after the phone itself said that this is missing. The command is in the audit log. **The permission stays on the phone** when the mock location ends, and every approval says so. The owner takes it back in the developer options, under the app for mock locations. (`TestTheHubAllowsMockLocationsForItsOwnAppOnly`, `TestOnlyThePhoneSaysWhatItDoes`, `TestTheHubAllowsItOnceOverADB`)
- **A live view or the screen of a phone** has the rules of a terminal, with trust in `adb`. Left alone, it ends after an hour. Neither opens on a port that the hub only found by trying it. Pictures, touches and keys are never stored or logged. The audit log names the kind of command, never what was in it. (`TestAScreenIsNotShownOverAPortThatWasOnlyTried`, `TestAPhoneIsShownLiveAsLongAsADBMayBeUsed`)
- **The phone does not show that somebody looks at its screen.** The app says so before the first view. (`an address or the last part never starts a view by itself`)
- **The clipboard of the phone does not leave it.** It is used to type some letters and gets its text back, but a picture in it is lost. (`TestAPasteGivesTheClipboardBack`, `TestTheClipboardComesBackDuringTheView`)
- **Unlocking checks that the lock screen is in front** before each step, so the PIN does not end up in an app. (`TestUnlockStopsOnceTheLockScreenIsNotInFront`)
- **The code for pairing** is treated like a PIN and works once. On the phone itself Android asks for the unlocked screen before the notification takes it, but only from Android 12 on. The app keeps it nowhere. (`TestAPhoneIsPairedWithACodeThatIsInNoArgument`, `TestARefusedPairingNeverRepeatsWhatWasTyped`)
- **A paired computer has a shell on the phone,** over the network and by cable. Every program of that account can use it with plain `adb`. Android keeps the computer as long as it connects once in 7 days. **Taking back the trust in `adb` does not end the pairing.** Remove it on the phone.
- **Wireless debugging stays on after the pairing,** until the owner turns it off.
- **The app remembers the last 50 commands,** on that device only and without those that look like a secret. (`are kept on this device, but none with a typed secret`, `does not grow without end`)

### The camera of a computer

- **Only the login that owns the computer may look.** Every other login and a tagged machine get 403, also when they are allowed on the hub. A computer whose owner the hub does not know shows its camera to nobody. (`TestOnlyTheOwnerOfAComputerSeesItsCamera`)
- **The person at the computer sees it first.** A message names the login and the device that looks, and only then the camera is opened. When the message cannot be shown, no picture leaves the computer. That holds when nobody is logged in, when another account is in front, when the system does not say who is, and when the message disappears later. A view that ends before the message is there opens no camera. (`TestTheMessageIsThereAsLongAsTheCameraIsOn`, `TestNoPictureWithoutTheMessage`, `TestAMessageThatGoesAwayEndsTheView`, `TestWhoSitsAtTheScreen`, `TestAViewThatEndsWhileTheMessageComesOpensNoCamera`)
- **On Linux it is certain only that the desktop accepted the message.** Some desktops accept one and do not show it, for example with "do not disturb" on, and tell no program about it. With a locked screen it waits on the lock screen or among the messages, as the desktop decides.
- **The message stays while somebody looks,** and its button ends all views at once. On Linux, closing the message ends them, too, because not every desktop shows buttons. (`TestTheComputerEndsEachView`, `TestTheDesktopSaysWhoLooks`)
- **The camera runs only while somebody looks.** It closes 2 seconds after the last viewer. A view ends 20 seconds after the last sign of its device, when its page is closed for 10 seconds, after an hour, and when the computer or the device loses its trust. (`TestTheCameraClosesWhenNobodyLooks`, `TestAViewNobodyWatchesEnds`, `TestADeviceWithoutAccessSeesNothingMore`)
- **The desktop app and the node prove themselves to each other** before either one names a camera or sends a picture, with a key that only the account can read and that neither sends. So another account cannot take the place of one of them. [cameras.md](architecture/cameras.md#between-the-desktop-app-and-the-node) has the messages. (`TestAProgramThatDoesNotProveItselfGivesNoCameras`, `TestTheAppFindsWhereItsCamerasGo`)
- **On macOS and Windows the app decides by itself, too.** It opens a camera only under its own visible message, whatever the node asks. It closes every camera when the message disappears, when its button is pressed and when the connection to the node ends. The camera also opens while the screen is locked, because the owner looks from away. The message is then behind the lock, and the light of the camera is the only sign at the computer. (`a_camera_stays_off_while_nobody_would_see_who_looks`, `a_camera_closes_when_the_message_disappears`, `a_camera_closes_when_the_node_is_gone`)
- **No page inside the app gets the camera or the microphone,** also after macOS allowed it to the app. (`no_page_gets_the_camera_or_the_microphone`)
- **A view belongs to the device that opened it,** so another program with the same login cannot look along. Each device of the login can end it. (`TestAViewBelongsToTheDeviceThatOpenedIt`)
- **The light of the camera is not touched.** tsynapse sets its size and format, and no other control.
- **Pictures are never stored or logged,** neither on the computer nor on the hub. (`TestTheComputerKeepsNoPicture`, `TestThePicturesAreInNoLogOfTheHub`)
- **The audit log has who looked at which computer,** when it began, what was refused, and which device ended it. That is the computer itself when somebody stopped it there. (`TestOnlyTheOwnerOfAComputerSeesItsCamera`, `TestAViewBelongsToTheDeviceThatOpenedIt`)
- **Agents have no tool for it,** and a computer [needs the phone each time](security-of-agents.md#what-a-computer-needs-the-phone-for), also where computers may approve. Without a phone it cannot look. (`TestNoToolOfAnAgentReachesACamera`, `TestAComputerNeedsThePhoneForEachLook`, `TestWhatOnlyAPhoneAllows`)
- **A program of the same account is not stopped.** An agent or any other program there can open the camera by itself, without tsynapse and without this message. It can also read the key of the node, and then make the node offer a camera that still needs your yes, give the node false pictures or show the app false names of who looks. Cover the lens if that matters to you.

## Installing

A new computer runs a script that it got from the hub over plain HTTP. What makes that safe:

- **Tailscale encrypts the way and proves the address.** The command names the Tailscale address of the hub and first asks Tailscale whether it belongs to that device. It uses no proxy. (`TestTheCommandRunsNothingOfAnotherDevice`)
- **The script has the SHA-256 of every program.** This finds a broken download. Whoever controls the hub at that time chooses the program. (`TestAProgramThatChangedOnTheHubIsNotRun`)
- **It does nothing before its last line has arrived,** refuses root, and runs the node as the user who installed it. On Windows it needs a PowerShell that was opened as administrator, and the node itself runs without those rights. (`TestAScriptThatWasCutOffDoesNothing`, `TestOnlyTheRightAccountInstalls`)
- **`node.env` and the log can only be read by that user.** `tsyn node` refuses a settings file that others can read. On Windows the installation sets the rights, and nothing looks later. (`TestAFileThatOthersCanReadIsRefused`, `TestAWrittenFileIsPrivateAlsoWhenItReplacesAnother`)
- **An installation asks the running node on loopback what it does,** with a token that only that user can read. No browser gets an answer. (`TestOnlyWhoReadsTheTokenHearsWhatTheNodeDoes`)

### The command from GitHub

- **`install.sh` accepts only files from GitHub that are signed** with a key that is in the script, for exactly its own version. Nothing from there runs before it was checked. To add a computer, it then runs the script of your hub, as above. (`nothing runs when a file, the list or its maker is another one`, `a script that arrived only in part does nothing`)
- **The script itself comes over HTTPS from GitHub, and nothing else proves it.** Whoever can change it there can run programs on every computer that installs from then on. Installed computers refuse a release with other keys.
- **Only a hub of the own tailnet counts,** a device of the same login or one with a tag. (`TestFindsTheHubsAmongTheOwnersDevices`)
- **It refuses root.** Each step that needs it is shown whole and runs after a yes at the terminal. (`the source of the script and root install nothing`, `a step that needs root is named and not run without a yes`)
- **It updates a hub only forward** and only one that was signed with a key that it knows. (`the hub of this computer is updated only to a newer release of the same maker`)

## What goes into a release

The keys make sure that nobody changes a release later. What the build itself takes from outside comes before that.

- **npm, Go and Rust packages have a fixed version and a checksum** in the lock files. A release installs exactly these before it begins. No npm package may run a script when it is installed, none is younger than a day, and `pnpm check:packages` refuses one with less proof of its origin than an earlier version, which is how a stolen account at npm usually shows. That check is a part of `pnpm verify`, not of the checks on GitHub. `pnpm-workspace.yaml` names its exceptions. (`no npm package runs a script when it is installed, and none is younger than a day`, `a package with less proof of its origin than before is refused`, `nothing that is compiled sees the key, and it takes only the locked packages`)
- **The Android app** takes its libraries only from Google, Maven Central and React Native, and one build plugin from the Gradle Plugin Portal. It takes none from JitPack, where anybody can publish. Gradle itself has a checksum, its libraries have none. A version on Maven Central never changes. (`no library comes from JitPack, where anybody can publish`, `Gradle gets its checksum once, also after a second run`)
- **The tools of the AppImage have a fixed version and a checksum** in `deploy/release/appimage.mjs`, also the small program with which every AppImage begins. The build gets no other tool. (`each tool has one fixed version and its checksum for both processors`, `a changed download ends the release and is not kept`)
- **The key of the desktop app comes in last,** when everything is compiled. What runs before that does not find it in its environment. (`nothing that is compiled sees the key, and it takes only the locked packages`)
- **The checks on GitHub may only read.** They have no key and build no release, and each action from outside is named by its commit. Never give a public repository a runner of your own, because a pull request of a stranger runs programs on it. (`a workflow may only read, and holds nothing worth stealing`, `an action from outside is named by its commit, because a tag can be moved`)
- **The computer that builds is the limit.** Its keys lie there without a password, and each package that takes part in a build runs as the same user. Whoever controls one of them can change the release or look for the keys.

## Updates of the nodes

A node installs a new version of itself. **The hub must not get the power to run code of its choice that way.**

- **Every release is signed** with an Ed25519 key that stays on the computer that builds it. The hub has only the public half. The node checks the signature before the download and the content after it. (`TestAComputerTakesNothingItCannotTrust`, `TestOnlyTheKnownKeyOpensARelease`)
- **A node learns its first keys once,** when it is installed. A new key counts only when it is in a list of keys that was signed with a key which the node already knows. Every release contains all these lists, and a key that was removed from the list does not come back. (`TestAKnownKeyNamesTheNextOnes`, `TestADroppedKeyStaysDropped`)
- **A node only goes forward,** by the time of the build in the signature. The one way back is the program that it ran before and kept itself. (`TestAComputerGoesBackWithItsHub`, `TestAChangedOldProgramDoesNotComeBack`)
- **An update never turns a capability on.** (`TestInstallingAgainUpdatesTheProgramAndKeepsTheSettings`)
- **What a hub in wrong hands can still do:** keep updates away, cause that one step back, and give its own program to a computer that is installed anew.

What to do about keys:

- **A spare key** comes from `pnpm release:keys --spare` and belongs in another place.
- **A lost key** costs nothing with a spare one. Without it, move the old file away, build a release and install each computer again.
- **A stolen key** needs the hub, too, to do harm. A list without it ends its use on each computer that gets the next release. If the thief had the hub too, install each computer again.

## Updates of the apps

- **The Android app** takes a file only with a higher version, the right SHA-256, its own package and its own certificate. Android checks the certificate again and refuses an older version. No press and no message can name an address or a file. (`what the hub sends is not trusted before it is checked`, `an app with another key does not follow`, `the same version and an older one are not installed`)
- **A test build follows nobody,** because its key is public. A release refuses to contain one. (`a debuggable app is a test build`, `an app with the debug key never gets into a release`)
- **The desktop app** checks the signature with the key that was built into it. The signature holds the version, so an old app cannot come under a new number. (`a_file_with_a_wrong_signature_is_refused`, `the updater accepts only a signature that names the version`)
- **Plain http is used only in the tailnet** or on the same computer. (`plain_http_is_only_for_the_tailnet_and_this_computer`)
- **A hub in wrong hands can still offer another app** to a phone that has none yet. So install the first one while you trust the hub.
- **A lost key** costs one installation by hand on each device.

## The hub in Docker

- **No capabilities, a read-only file system and the user 10001.** Its Tailscale socket lets it ask and not change, as long as nobody makes 10001 a Tailscale operator. (`the hub has no rights on its computer`)
- **It shares the network of the host,** so Docker does not limit what it can reach. A published port would hide the address of the caller, and Docker opens such ports past the firewall. SELinux labels are off for this container, because they forbid the socket.
- **Postgres has no network,** and nothing has a default password. Each release names one image of it by its checksum, so an update of the hub brings its repairs along. (`nothing of the hub is reachable but the port it opens itself`, `no password has a default`, `Postgres is one fixed image, so each release brings its repairs along`)
- **Whoever may use Docker on that computer** can read everything.

## Requests the hub makes

By itself the hub asks two services of others: Google, Bark or ntfy for [push messages](#what-leaves-the-tailnet), and Google Play for the name and icon of each Android app that sent a notification.

For health checks and the address of a Bark server, which a person types:

- **The address is checked when it is dialled,** after its name is resolved and again for each redirect. Loopback, link-local, multicast, cloud metadata and the service addresses of Tailscale are refused, also inside an IPv6 address. (`TestRefusedAddresses`, `TestTheServiceRefusesTheAddressItWouldDial`)
- **Text from the other side is never stored or pushed.** A check says the status or a phrase of the hub. (`TestCheckNeverRepeatsWhatTheOtherSideSent`)
- **Only http and https,** at most three redirects, for Bark none, no proxy, 10 seconds and 20 checks at once. (`TestCheckFollowsAtMostThreeRedirects`, `TestCheckNeverUsesAProxy`)

## Root on Android

On a rooted phone the Android app works with root after the owner said yes once, in the app and in Magisk, the app that manages root: to set itself up, to update without a dialog, to stay reachable, and to read what Android hides from apps, such as one-time codes and, after a switch of its own, [each copied text](#copied-texts-on-a-rooted-phone). Whoever takes over this app on such a phone has root there, and the app says so before it asks.

- **The commands are fixed in the app,** except in a [shell with root](#a-shell-with-root) that the owner opens and types into. Text from the hub, a push message, a web page or an agent never becomes part of one. A value from outside, such as a port, is checked first and quoted. (`takes no value that is not what it should be`, `a command cannot take the words of the next one`)
- **The hub cannot choose a command for root.** The app takes only its own updates from the hub, and checks them as below. (`root checks the file once more and does not install a changed one`)
- **By itself the app changes with root only what belongs to it,** and the port of ADB with its firewall rules. It changes no other module, no partition and not SELinux. (`speaks only of this app`, `turning root off closes only what this app opened`)
- **It selects itself as the app for mock locations** when somebody starts one for this phone and the phone does not allow it yet, with one fixed command that names only this app. This right stays, also after the end. When the owner took it away, the next start gives it back. (`speaks only of this app`)
- **Tailscale is the only other app that it touches.** It exempts Tailscale from battery saving, and restarts it when it hangs, as long as **Stay connected** is on. After **Disconnect** and beside another VPN it leaves it alone. A Tailscale that is a module of Magisk is started again with the script of that module, and never while the module is turned off. (`never works against the owner, without the internet or without root`, `never takes the place of another VPN by itself`, `leaves a module alone that is turned off, goes away or is not the only one`)
- **A permission that the owner takes away stays away,** and after a no the app does not ask again. But after an update of the app or of Android, or when the app did not check for more than 7 days, it cannot know who took the permission away, and gives it back. (`what the owner takes away by hand stays away until the owner asks for it here`, `what is missing after a long time without a look is put back`)
- **An update is checked twice:** by the app, and by root for exactly the bytes that Android gets. Root is never told to allow an older version. (`root checks the file once more and does not install a changed one`)
- **One switch turns it off again,** closes the port and takes the module away. The permissions that it gave stay. (`turning it off ends the work and closes the shell`, `turning root off closes only what this app opened`)
- **The app lists the last 30 things** that it did with root. The list stays on the phone. (`remembers what was done, but not forever`)

### A shell with root

- **Only a press in the app opens one, and the app asks before each one.** It says what root can do. A yes is not kept, and the switch **Use root** neither opens one nor allows it. (`asks before each one`, `opens nothing after a no`)
- **The root app of the phone decides as well.** When it refuses, the shell ends at once. (`opens none with root on a phone that has no root`)
- **Each request is in the list of what the app did with root,** also a refused one. What was typed is in no list and no log. (`each request for root is noted before it is asked`)
- **While one is open, the notification says so.** **Close all** there ends it. (`says how many of them have root`)
- **`su` typed into the shell without root works too** where the root app allows it. The app does not see that, so it is neither asked for nor listed.
- Everything else is as with [the shell without root](#the-shell-on-the-phone-itself): no other app, no link, no agent and no hub can open one or type into it. (`no other app reaches it`, `opens nothing after a no`)

### Copied texts on a rooted phone

With **Send from this phone** every text that somebody copies on the phone goes to the hub, and from there to the other devices.

- **Only a press turns it on,** for one phone and one hub. When root was taken back it stays off until the next press. (`it is off until somebody turns it on`, `it ends when the root is taken back, and does not come back by itself`)
- **The app itself never gets the right to read the clipboard.** Each copy is read by one fixed command. It changes from root to the shell of Android before it does anything, because only that one may read in the background. (`a copied text goes to the hub, and several at once are read one time`)
- **What a program marked as sensitive is not read,** only its marker. A secret without a marker is read. The hub refuses it when it [looks like one](#what-is-stored), and keeps nothing. (`a marked text and one that arrived stay on the phone`)
- **No other app gets the listener.** Android gives it only to a caller with a permission of the system, and the app checks that it is the shell. A call that does not come from Android is ignored. (`only the shell of Android gets the listener`, `only Android can say that something was copied`)
- **A locked phone reads nothing.** Android does not answer then.
- **The list of what was done with root** names when it began, not each copy.

### Wireless ADB on a rooted phone

ADB gives full control of a phone. The app can open it for the hub through a fixed port. It does not use Wireless debugging of Android, which takes a new port each time, is off without Wi-Fi and after most restarts, and cannot be limited to the tailnet before it opens. Without root that is the only way.

- **Only a press opens it,** and it stays open until a press closes it. The hub has no call for it. (`one press opens the port now and after every restart`, `respects that the owner closed it here or turned off debugging`)
- **The limit comes first.** The firewall of the phone lets only the tailnet in, over a VPN interface, and drops IPv6. When a rule cannot be set, the port stays closed. The app tries the port from the phone itself, which must fail, and looks again every 15 minutes. (`is limited from its first moment`, `lets the tailnet in and nobody else`, `closes a port that an app can reach although it should be limited`)
- **The limit is in `PREROUTING` of the `mangle` table,** because a restart of Android clears `INPUT` while ADB goes on listening. (`stays limited when Android starts its network service again`)
- **Only ADB and programs with root may answer on the port,** because the hub types PINs through it. The firewall drops the answers of all other apps. (`lets nobody but ADB answer on the port`, `an app cannot stand in for ADB when USB debugging goes off`)
- **ADB still asks for its key.** A phone whose ADB asks nobody (`ro.adb.secure` is off) is refused. Old keys go with **Revoke USB debugging authorizations**. (`refuses a phone whose ADB asks nobody`)
- **After a restart a Magisk module opens it,** the same script with a known SHA-256. It removes itself when the app is gone. (`the module in this build is the one whose SHA-256 the app knows`, `opens nothing and goes away once the app or its data is gone`)
- **A port that something else opened** is shown with a warning when it is not limited. The app can limit it, but never moves it and never changes another module. (`no module is put beside one that opens ADB already, nor on a phone without Magisk`)

What the limit does not do:

- **ADB announces itself on every network of the phone** with its serial number and model, through mDNS.
- **A second VPN** also has a VPN interface. Whoever runs it reaches the port and then needs an allowed key.
- **Tailscale without an interface of its own** cannot be told from other apps. The app then opens nothing.
- **A guest of the hotspot of the phone** cannot reach the same port number on other computers.
- **After a restart without the module** the hub still knows the port, and another app could answer there.

## The mock location of an Android phone

A mock location deceives every app on the phone that does not look for the mark of a mock or does not get it, also a map or an app that tells others where the phone is.

- **The phone always shows that it is on,** who started it and when it ends, with **Stop** beside it. Stop works without the hub. When notifications of the app are turned off, only the list of active apps of Android shows it, and **Stop** there ends it as well. (`the notification says who started it, and Stop works without the hub`, `stopped in the list of active apps of Android, it does not go on`)
- **It always ends,** after 24 hours at the latest, also without the hub, after a restart of the phone and with another hub. Only when the app is uninstalled or stopped by force while one runs, it stays until the phone restarts or the app is opened again. (`it ends at its end, also when Android had stopped the app`, `it goes on after Android stopped the app, but not after a restart of the phone`, `another hub ends it`)
- **The app needs a right of Android for it,** which the owner gives in the settings of the phone, or root as [above](#root-on-android). Without it nothing happens. (`it says why it cannot begin`)
- **The app never reads where the phone is.** It has no permission for the location, and only sets one. (`the app can never ask Android where the phone is`)
- **No place is in the log of the phone.** (`no place is in the log of the phone`)

## The desktop app

- **The window shows only the app.** Every other link opens in the browser, and no other origin can call a command. The one exception is a locked [page of an agent](security-of-agents.md#pages-of-an-agent). (`only_the_app_itself_opens_in_the_window`, `only_a_locked_page_of_the_own_hub_is_shown_beside_the_app`, `only the windows of the app and its panel may call them`)
- **The page can call a fixed list of commands** (`capabilities/main.json`), with no file, no shell and no program of its choice. The window of a session can call the same, the panel fewer, and a few of its own. The page may connect to any host, because the hub is chosen at run time. (`the pages may call the commands that they use, and no others`, `the panel can turn on nothing that reaches into the computer`)
- **What the owner sends from the Explorer or the Finder, or chooses in the dialog of the system,** the page may read, and nothing beside it, until it is sent, left out or the page closes. It gets a number and a name for each file, never its place. A link inside a folder is not followed. To send one straight to a phone it names the number and the phone, and the app gives the place to `tsyn deliver`, if the file is still the one that was chosen. (`the_page_reads_pieces_only_of_what_it_was_shown`, `a_link_inside_a_folder_leads_nowhere`, `a_file_is_handed_over_only_as_it_was_shown`)
- **The page can have a file of the hub downloaded,** named by its ID. It never chooses the folder: the app gives the folder for downloads of the system to `tsyn deliver`, and the [rules for a received file](#files) hold for its name and its hash. Like a received file it is not marked as downloaded. (`TestTheFilesOfAGroupKeepTheirFolders`, `TestADownloadSaysWhyItEnded`)
- **A dropped or pasted file** the page may write into a copy, only to send it. The app chooses its place and name in its own folder, takes no more than the size that was said before, and keeps 5 GB of the disk free. The copy goes when the file is there or stopped, when the page closes, and at the next start of the app. (`copies_never_fill_the_disk`, `a_page_that_is_gone_leaves_no_copy`, `a_name_of_any_length_makes_a_short_tag`, `a_copy_is_handed_over_only_when_it_is_whole`)
- **Whatever gives the hub more rights on this computer needs a yes in a dialog of the system,** which no script can answer: waking others, ADB, power, a shell, agents, synced folders, the file explorer, notifications, the camera, and pasting from the panel, the small window beside the tray icon. For receiving files, the yes is the choice of the folder in the picker of the system. Return, Escape and Space say no. The yes holds for one hub. (`a_key_that_was_meant_for_something_else_never_agrees`, `a_right_is_only_for_the_hub_that_was_agreed_to`)
- **Folders** are only added through the picker of the system. (`the page cannot name a folder that is added, only the picker of the system can`)
- **The panel pastes one text each time it is opened,** and only while it has the keyboard. Such a text can be a command. The line breaks at its end are removed, but in a terminal on Windows all lines before the last one run at once. The panel shows only the beginning of a long text. (`a_command_does_not_run_by_the_line_break_at_its_end`, `nothing_is_pasted_into_another_window`, `it_pastes_once_the_keys_are_up_and_the_window_is_back`)
- **Variables of the environment cannot turn a capability on.** A capability that is switched off ends at once. (`the_environment_of_the_app_cannot_turn_a_shell_on`)
- **A link from another device never opens by itself.** The message shows its address with foreign letters written out. (`only_a_page_that_was_sent_opens_in_the_browser`, `only_the_address_of_a_web_page_reaches_the_browser`)
- **Read is not answered.** A request of an agent leaves the other devices only when it is answered, ends or is withdrawn. (`TestReadingNeverTakesBackARequest`)
- **`tsyn tell`** never sends a last line that looks like a secret. That is a guess. `--quiet` leaves the line out. (`TestASecretInTheCommandIsNotTold`)
- **`tsyn watch-agents on`** and its switch in the app change the settings of Claude Code and Codex. The switch works from every device with a login, needs a computer that is trusted with terminals, and asks nothing there. The hub hears the name of the session, of its folder and of its window, never a prompt, a command or an answer. (`TestTheAppTurnsTheWatchOnAndOff`, `TestTheNameComesFromTheTerminalAndHoldsNoSecret`)
- **macOS lets the page load http,** because a hub on a tailnet has no certificate. Without Tailscale the page shows what answers at that address. Only the node checks that.

## Files

A computer accepts files only with `files`, which is off at first.

- **It listens only while a file is expected,** on a Tailscale address of its own. (`TestTheListenerIsOpenOnlyWhileAFileIsExpected`)
- **A sender passes three checks:** Tailscale names the device that the hub introduced, the request has the key of that one file, and the `Host` header fits. Everybody else is refused. The computer proves itself with a second key before any content is sent. (`TestOnlyTheIntroducedSenderIsServed`)
- **A computer that sends a file to an Android phone listens, too,** only while it sends, also without `files`. The same three checks hold, for that one phone and that one file, and it hands out nothing else. The hub makes the two keys, gives them only to these two devices and deletes them when the offer ends. (`TestOnlyThePhoneGetsTheFile`)
- **An Android phone never listens for a file that it receives.** When it sends one to another Android phone, it listens like such a computer: only while it sends, only on its Tailscale address, for that one phone, that one key and that one file, and only if the `Host` header fits. It hangs up on every other address before it reads a word. (`everybody else gets nothing`, `hangs up on another device before it says a word`)
- **A name is a label.** Paths, hidden characters and reserved names are removed, nothing is replaced, and nothing leaves the folder, also not through a link or a path in a zip. (`TestANameIsSafeOnEverySystem`, `TestAFolderStaysBelowTheOneItIsIn`)
- **A file gets its name after its hash fits** and is never executable. It is not marked as downloaded, so macOS and Windows do not warn before it is opened. (`TestADamagedFileIsNotKept`)
- **The hub never sees the content of a file that was sent directly.** A phone that does not come for its file within 10 seconds gets it through the hub, which then has a copy. Every device that may call the hub can read the list of what was sent. (`TestTheHubTakesWhatThePhoneDoesNotFetch`)
- **On an Android phone** a file arrives without a question, unless the owner turns that off. It lands where other apps with that permission can read it and where a backup of photos takes it, and is never opened by itself. (`takes nothing while that is off, and what is taken by hand still counts`)
- **The app looks at all files of an Android phone only after the owner allowed it** in the settings of Android. No other device can ask for them. The app reads names, sizes and times when a folder is open, and keeps no list on the disk. (`asks for the right before it shows a folder`, `has no place before Android 11`)
- **Screenshots go by themselves only after a switch,** only new ones, only from the folder that the owner picked, and never over the disk of the hub. (`only what is new goes to the shelf of the computer, and never to the hub`, `takes no other folder`)
- **Photos of the camera are copied only after a switch,** which is off at first, and after Android asked. Then the app reads the list of all photos and videos, and opens only those of the camera. They go straight to one computer of the owner, never over the disk of the hub, and nothing on the phone is changed or deleted. (`new photos and videos of the camera arrive as they are, in the chosen folder and with their date`)
- **The folder for photos stays inside the one for received files,** whatever the phone asks for. (`TestThePhotosOfACameraGoIntoTheChosenFolder`)
- **What other apps share** needs a press in tsynapse, after unlocking. Only `content://` addresses of other apps are taken, so nobody can make it send a file of its own. A device in the top row of the share sheet is that press, and has a random token instead of its id. Names of up to 8 devices are visible there while the app is locked. (`never opens the files of this app or a path for another app`, `offers every target under a name that nobody can guess`)
- **A file is downloaded as `application/octet-stream` with `nosniff`.** To look at one, its type comes from its content, out of a fixed list, and the answer runs nothing. HTML has a locked page. A PDF comes without that policy, because Chrome does not show one with it. (`TestDownloadHeaders`, `TestTheTypeComesFromTheContent`)
- **A PDF on a phone is read in a web view of its own,** because a PDF can be made to break its reader. The page has no address of the hub and gets only parts of this one file. Scripts inside a PDF do not run. A link has no address in the page: the app opens it, after a question that shows the address. (`the reader gets only the parts of the PDF that it asks for`, `a link of the PDF opens only after a question that names its address`)
- **That page locks itself,** because the web view of Expo cannot keep it from files of the app or from other pages. A content security policy lets it load only its own scripts and styles, and the Navigation API refuses every other page, both before it reads the PDF. An iPhone before iOS 26.2 lacks the second lock. Neither holds against a PDF that breaks out of the web engine itself. (`the page of a PDF locks itself before it reads the PDF`)
- **A small picture costs little, whoever made the large one.** Before a picture is drawn, on the hub or on a computer, its size is read. It has at most 65,535 pixels on a side and 160 MB in memory, and a JPEG has at most 100 scans. A larger one is shown without a small picture. (`TestAPictureThatCostsTooMuchIsNotDrawn`)

### The file explorer

- **It is as strong as a shell of that account,** so it has the rules of one: off at first, a computer that is trusted with `explorer`, and a caller with a login. Agents get no tool for it. (`TestOnlyAPersonLooksAtFiles`)
- **A computer needs the phone to change files on another one,** because a new `~/.bashrc` equals a shell there. One approval counts for an hour, and the Security page can end it. See [what a computer needs the phone for](security-of-agents.md#what-a-computer-needs-the-phone-for). (`TestFilesOfAnotherComputerNeedThePhone`, `TestAnApprovalThatLastsCountsUntilItEnds`)
- **Looking at files of another computer is open to every login,** except for what can hold a key or a login: everything hidden, `AppData`, `Library`, and names such as `id_ed25519`, `*.pem` or `*.kdbx`. The node decides that by the real path, after all links. This is a list of known names and not a wall: a password in `notes.txt` can be read. (`TestAKeyOfAnotherComputerNeedsThePhone`, `TestTheComputerSaysWhatCanHoldAKey`, `TestKeysAndLoginsArePrivate`)
- **The folder where tsynapse keeps its keys and passwords stays closed,** on every computer, and so does every other folder with a `hub.env`, a `node.env` or the passwords of servers, such as that of Windows as seen from WSL, the folder of the desktop app and `~/.tsynapse-release`. A shell can read them, but a page should not make it one tap. The node looks at the real folder after all links and compares it with its own by the number that the disk gives it, so a link, another way to write the path or another place that holds it does not help. It cannot tell a second name of a single file (a hard link), which only a program on that computer can make, nor a mount that shows only a folder inside of a closed one, which needs root. (`TestTheFolderOfTsynapseStaysClosed`, `TestTheFoldersOfAnotherTsynapseStayClosed`)
- **That folder stays where it is.** Neither it nor a folder above it gets another name, and nothing gets a name such as `node.env`, which would close the folder around it. A rename looks for the folders that this computer uses itself. Those of another hub or node further below go along and stay closed in their new place. (`TestNothingMovesTheFolderOfTsynapse`)
- **A job looks for closed folders below, too.** Deleting `~/.config` leaves the folder of tsynapse and names it among the problems. It never follows a link, never leaves the disk where it began or enters a folder that is mounted there, and never deletes the home folder or one above it. (`TestDeletingLeavesWhatIsClosed`, `TestDeletingLeavesAFolderThatIsMountedThere`, `TestDeletingNeverFollowsALink`, `TestAFolderThatBecomesALinkMeanwhileIsNotEntered`, `TestTheHomeFolderIsNeverDeleted`)
- **A copy or a move takes nothing closed along.** What is closed below stays where it is and is among the problems, nothing goes into a closed folder, and nothing gets a name that would close one. A link is copied as a link. (`TestAMoveTakesEverythingButWhatIsClosed`, `TestAMoveToAnotherDiskTakesTheFilesAlong`)
- **Nothing is replaced without an answer,** and no half file has the name of a whole one. (`TestATakenNameIsAsked`, `TestFoldersOfTheSameNameAreJoined`, `TestAStoppedCopyLeavesNoHalfFile`, `TestACopyGoesOnAfterARestartAndLeavesNoHalfFile`) A move to another disk takes a source away only after its copy is on the disk, and only while both are as they were. (`TestAMoveThatDiedBeforeItTookTheSourceTakesItLater`, `TestAMoveLeavesASourceThatWasSavedMeanwhile`, `TestAMoveToAnotherDiskLeavesAFolderThatIsMountedThere`) Access rules go along, and when a disk cannot keep them, the job says so. (`TestAMoveToAnotherDiskKeepsMarksAndRulesOrSaysSo`, `TestAMoveToAnotherDiskOfAMacKeepsWhatTheFinderKeeps`) An answer counts for the file that was shown, and a job never replaces what it brought itself. (`TestAnAnswerCountsOnlyForTheFileThatWasShown`, `TestTwoChosenFilesOfOneNameBothArrive`)
- **It touches only the file that was chosen,** not another one that got its name meanwhile, where the disk tells when a file was made. (`TestOnlyTheChosenFileIsDeletedAndNotAnotherWithItsName`, `TestAFolderThatBecomesALinkBeforeTheTrashTakesItsFileLosesNothing`, `TestAnUndoBringsBackOnlyTheFileThatWasThrownAway`)
- **"Everything in this folder" deletes only what was seen.** (`TestAWholeFolderIsOnlyDeletedAsItWasSeen`)
- **What a job is about stays on the computer,** in that closed folder, for a day. The hub stores nothing of it, and its event has only the number of the job. (`TestTheHubHearsWhichJobChangedAndNoName`, `TestAJobThatChangedIsToldWithoutAName`)
- **A link is followed only to open it,** and a path never leads out of its place. (`TestAPathNeverLeavesItsPlace`, `TestAPathOfTheExplorerStaysInItsPlace`, `TestTheDetailsOfALinkAreItsOwn`)
- **The password of a server stays on the computer that connects,** in a file that only its account can read, inside the closed folder. It passes through the memory of the hub once. No answer, no refusal, no log, no event and no backup of the hub has it. Removing the server removes it. (`TestAPasswordOfAServerGoesOnlyToItsComputer`, `TestARefusalDoesNotRepeatASecret`, `TestServersAreRememberedInTheClosedFolder`)
- **It goes only to the server that it was given for.** Not before the owner trusted the key of that server, and not to another key, host, port, login or kind, for which it has to be typed again. (`TestNoPasswordGoesToAServerThatNobodyTrusts`, `TestAServerWithAnotherKeyIsLeftAlone`, `TestAPasswordGoesToNoOtherAddress`)
- **SMB has no key that can be compared.** The password itself is never sent, only a proof of it (NTLMv2). Whoever answers in the place of the server gets that proof and can guess at it, so a short password is weak there. With a password every message is signed, and a session as a guest is refused. (`TestAGuestBehindAPasswordIsNoLogin`)
- **WebDAV without HTTPS and FTP without TLS are only for a network that one trusts.** The password and the files can be read on the way. A new server begins encrypted, and tsynapse never goes back from there by itself. A certificate that the computer does not trust is shown before the password goes out, and from then on only that one is taken, whatever name or date it has. The password follows no redirect to another address, and an FTP server cannot send the computer to one for the files. (`TestNoPasswordGoesToACertificateThatNobodyTrusts`, `TestNoPasswordGoesToAnFTPServerThatNobodyTrusts`, `TestAWebDAVServerSendsNobodyToAnotherAddress`)
- **A server is no way around a closed folder.** The same names stay closed there, after all links, because a server can be another computer with tsynapse, or this one. On a Windows server a name with a backslash, a colon or a dot at its end is refused, and a short name such as `TSYNAP~1` is not found, because each is another way to write a closed folder. A WebDAV or FTP server does not say what it runs on, so there no such way leads into a closed folder either. A letter that a Mac takes for another one, or does not see, makes no other name. (`TestAServerThatNamesNoSystemLooksLikeAllOthers`, `TestTheFolderOfTsynapseStaysClosedOnAServer`, `TestAnotherWayToWriteANameOnWindowsLeadsNowhere`) A server that shows a closed folder under another name, or that follows links itself without saying so, cannot be seen through.
- **A new name on a server does not move the folder of tsynapse,** when the server is this computer or one with the same paths. A folder with a `hub.env` or a `node.env` in it keeps its name everywhere. (`TestAServerThatIsThisComputerKeepsTheFolderOfTsynapse`, `TestAServerGetsFoldersAndNames`)
- **Deleting on a server leaves the folder of tsynapse,** wherever it lies below, and all folders above it. (`TestFilesOfAServerAreMeasuredAndDeleted`, `TestDeletingOnThisComputerAsAServerKeepsTheFolderOfTsynapse`, `TestDeletingOnAServerFollowsNoLink`)
- **A copy to or from a server takes nothing closed along,** goes into no closed folder and follows no link. A server that is this computer is noticed: nothing is copied into itself, and no move onto itself loses the file. (`TestWhatCannotTravelStaysAndIsNamed`, `TestAServerThatIsThisComputerLosesNothing`)
- **Whoever sends a file chooses a folder only like a change of files:** with the capability of the explorer on that computer, a login, and a phone that allows it. It counts for the uploads of that device alone, and a closed folder is refused before and after. (`TestFilesOfAnotherComputerNeedThePhone`, `TestOnlyAFolderThatTakesFilesIsPromised`, `TestFilesGoOnIntoTheFolderThatTheSenderChose`)
- **A copy to another computer needs what a change there needs:** the capability of the explorer on both computers, a login, and a phone that allows it for the computer that gets the files. A move, or files of a server, need it for the one that sends, too. Another answer than "Skip" about a taken name asks the phone again when its hour is over. (`TestACopyBetweenTwoComputersIsAdmittedFirst`, `TestFilesBetweenTwoComputersNeedThePhone`)
- **The computer that sends gets one folder of the other one,** and no more. The other computer checks each path itself: nothing outside of that folder, nothing closed, no way through a link, and no name of tsynapse. A permit counts for one sender, whose name comes from its connection to the hub and never from its words. It ends with the job. (`TestAGuestStaysInItsFolder`, `TestAComputerVisitsAnotherOnlyUnderItsOwnName`, `TestACopyThatDoesNotBeginLeavesNoPermit`)
- **The port for it is open only during the copy and up to two minutes after it,** on the Tailscale address. Both sides prove with keys of this one meeting that the hub introduced them. (`TestTheDoorTakesOnlyWhoWasIntroduced`) Through the hub, a piece goes to that one computer, once, and is not stored. (`TestAPieceGoesThroughTheHubToOneComputer`)
- **A stopped copy leaves no half file on the other computer,** also when that one was away, and a move loses nothing on the way. (`TestAStoppedCopyLeavesNoHalfFileOnAnotherComputer`, `TestAMoveToAnotherComputerTakesOnlyWhatArrived`, `TestACopyToAnotherComputerGoesOnAfterARestart`)
- **A zip takes nothing closed along,** wherever it lies below, and follows no link. (`TestAZipTakesNothingClosedAlong`, `TestFilesOfAServerArePackedOnTheComputer`)
- **An archive of a stranger leads nowhere.** Names that lead out of it, begin at the root or have a drive letter are left out, and no link in it is followed, neither for a look nor for a copy. Nothing in it is started. (`TestNoNameLeadsOutOfAnArchive`, `TestALinkIsNoWayToAnywhere`, `TestFilesOfAnArchiveTravelToAnotherComputer`)
- **A small archive cannot fill the memory or the disk.** The number of entries, the length of the list, the depth and the growth of a file have limits, and a file that becomes longer than the list says ends there. (`TestTheListOfAnArchiveHasALimit`, `TestASmallArchiveCannotBecomeALargeOne`, `TestALockedZipSaysSo`, `TestADamagedArchiveSaysSo`)
- **What is unpacked goes only into its own new folder.** The names of tsynapse are left out, too, and nothing that was there is replaced. It does not begin without room for all. (`TestNothingLeavesTheFolderOfAZip`, `TestAZipThatIsTooLargeDoesNotBegin`)
- **A connection that ends costs no file.** A move takes a source away only after the whole file is at the other end, and an old file that is replaced comes back when the new one does not arrive. (`TestAConnectionThatEndsInAFileCostsNothing`, `TestAnOldFileComesBackWhenReplacingItIsCut`, `TestAnOldFileComesBackAfterARestart`, `TestAReplacedFileOnAServerTakesNoOtherAway`, `TestACopyToAServerThatStopsLeavesNoHalfFile`)
- **A small picture costs little, whoever made the large one.** Before a picture is drawn, on a computer or on the hub, its size is read. It has at most 65,535 pixels on a side and 160 MB in memory, and a JPEG has at most 100 scans. A larger one is shown without a small picture. (`TestAPictureThatCostsTooMuchIsNotDrawn`)
- **The computer connects to any address that the owner types,** also in its own network. Whoever may use its files can do that, as with a shell.
- **On a Mac** a folder that macOS guards is never touched without full disk access, because macOS would ask in a window that nobody sees. (`TestThePlacesOfAComputer`)
- **A file is sent only to the hub, and once for each ticket.** (`TestATicketIsGoodForOneDeviceAndOneFile`)
- **No log and no event has the name of a file.** The audit log has one line for each change, with the computer and what was done. It says when a computer did not answer, so the change may have been made. (`TestAChangeIsInTheAuditLogWithoutANameOfAFile`, `TestTheAuditLogTellsWhoRefusedAndWhoOnlyDidNotAnswer`)

### Synced folders

- **The node decides which folder is allowed.** It lies in the home folder, and is no hidden folder, no folder of settings, of programs, of a cloud service, with a Git repository or of a hub. Links are followed before the check. It looks at the first 100,000 entries, once, when the folder is added. (`TestOnlyHarmlessFoldersOfTheHomeFolder`)
- **Folders such as `.ssh` and `.config`, known files of browsers and the PowerShell folders** inside a chosen folder neither leave nor arrive. The node writes this into the `.stignore` of the folder at each start, above the lines of the owner. Another computer cannot send a `.stignore`. (`TestOurLinesComeFirstAndLeaveTheOthersAlone`, `TestAFolderWithoutTheLinesRestsAndSaysWhy`)
- **Both are lists of known names and not a wall.** A key or a password elsewhere in the folder, such as `.env` or `id_ed25519`, goes along. Each computer of a synced folder can read and change every other file in it, also a script that the owner starts later. So [a phone allows](security-of-agents.md#what-a-computer-needs-the-phone-for) each folder and each computer that is added to one. (`TestASyncedFolderNeedsThePhone`, `TestAYesForOneFolderCountsForNoOther`)
- **Only a person sees and changes them,** never a device with a tag. Files of two computers come together only after a yes. (`TestOnlyAPersonSeesAndChangesFolders`, `TestFilesOfSeveralComputersComeTogetherOnlyAfterAYes`)
- **The hub learns the names and places of folders,** how many files there are, and how many files and how much data are missing, never a file or its name. (`TestTheStateIsWhatTheEngineSaysAndNamesNoFile`)
- **Syncthing comes from one fixed address,** with its SHA-256 in the code of tsynapse, checked at each start. Discovery, relays, NAT, reports and its own updates are off. It accepts only computers that the node named, and its page is on loopback with a new key at each start. On macOS 12 it is an old version without fixes to come, and opens no port. (`TestOnlyTheKnownProgramIsKept`, `TestAFolderIsSetUpWithoutTellingAnybodyElse`, `TestAPeerOutsideOfTheTailnetIsNeverCalled`)
- **A bad file travels, too, and so does a deletion.** It is not a backup.

## NFC tags

- **The code on a sticker is no key.** Only a device that may call the hub can use it. The hub keeps its hash. (`TestTheCodeIsAnsweredOnceAndNeverStored`)
- **A tap does only what a person can do in the app,** and nothing that could lose work, except through a saved command: that runs the line that the owner allowed, unless it asks first. It counts now or never. A prompt to an agent asks for the app lock first, also when a rule would send it. (`TestOnlyAPromptAsksForTheAppLock`)
- **A sticker stays writable.** Somebody who can touch it can break it, but cannot make the hub do anything new. (`a sticker holds the code and the app and nothing else`, `TestAnUnknownCodeDoesNothing`)

## Rules

- **A rule does only what a person can do in the app,** from a fixed list, and nothing that could lose work, except through a saved command that does not ask first. No text from outside goes into what it does. (`TestWrongActionsAreNotDone`, `TestAnAgentIsToldWhatHappenedButNoText`)
- **It acts with the rights of who made it,** checked again at each run. One about home works only for the owner of the phone. (`TestARuleBelongsToOnePerson`)
- **A message can start a rule, so a stranger can.** The rule does only what its owner chose, at most as often as it may, and stores nothing of the text. (`TestARuleHasALimitForAnHour`, `TestAnAgentIsToldWhatHappenedButNoText`)
- **Only that person sees and changes it,** never a device with a tag. Its messages and the runs that it starts name it to every device of the hub. The audit log has an entry for each run, with the id of the rule. (`TestARuleBelongsToOnePerson`)

## What is stored

| What | Where | How long | Who can read it |
| --- | --- | --- | --- |
| The chat that all devices share, files, prompts and output of agents, notifications that are shown on other devices | the hub and its backups | see [operation.md](architecture/operation.md#what-is-kept-and-for-how-long) | every allowed login (`TestOldOutputGoesAndTheSummaryStaysForAYear`) |
| State of a computer: processor, memory, temperature and network, one entry a minute | the hub and its backups | 7 days | the owner of the computer (`TestOnlyTheOwnerSeesWhenAComputerIsBusy`, `TestOldMinutesLeaveByAgeAndByNumber`) |
| Installed programs of a computer | the hub and its backups | the last list, until a year after the last response of the computer | every login that is allowed, never a tagged machine (`TestOnlyAPersonSeesThePrograms`, `TestTheListOfASilentComputerStaysForAYear`) |
| Audit log: action, target, outcome and login. The app shows it under Settings > Security | the hub | see [operation.md](architecture/operation.md#what-is-kept-and-for-how-long) | every allowed login (`TestEntriesAreKeptFor180Days`) |
| [Security events](architecture/operation.md#security-events): kind, devices, times, and the address of an unknown login | the hub | 180 days | every allowed login (`TestOldEventsGo`) |
| [Place](architecture/devices.md#places) of a device: a random id and its private address, the last one and the one that it had at each place with a name | the hub | 90 days after the device was last online | the owner of a device at that place (`TestOnlyTheOwnerReadsWhereADeviceIs`, `TestARemovedDeviceLeavesNoPlaceBehind`) |
| Whether a phone is at home, and since when, without a history | the hub | until the next change | the owner of the phone (`TestOnlyTheOwnerKnowsWhoIsAtHome`) |
| Rules and their last runs, also when a phone last came home | the hub and its backups | until the rule is deleted | who made the rule (`TestARuleBelongsToOnePerson`) |
| Messages between two devices | the hub and its backups | see [operation.md](architecture/operation.md#what-is-kept-and-for-how-long) | these two devices. Every program on them can, also an agent (`TestAMessageForOneDeviceIsSeenByTheTwoAlone`) |
| Texts of alerts, problems, broadcasts and `tsyn tell`, the address of a page that was sent to a computer, and the first 200 characters of a message to one device | the hub | until they are over, at most 7 days | every device that may call the hub, and for a message to one device only that one (`TestAMessageForOneDeviceIsSeenByTheTwoAlone`, `TestWhatIsOverIsNoLongerUnread`) |
| Route of a [mock location](architecture/phone-control.md#mock-locations) | the hub and its backups, and the phone | until it ends, at most a day | every allowed login (`TestAMockLocationEndsAndItsRouteIsForgotten`) |
| Places in the approval of a mock location for an agent, and in the answer to it | the hub and its backups | as long as the output of the session, also after the mock location ended | every allowed login (`TestOldOutputGoesAndTheSummaryStaysForAYear`) |
| First and last point in the request of a computer for a mock location | the hub and its backups | 7 days | every allowed login (`TestARequestIsForgottenAfterAWeek`) |
| Parts of the map that somebody looked at | the hub, in no backup | 30 days after the last look, and up to a day longer. At most 100 MB | whoever can read its folder (`TestTheKeptMapStaysSmall`, `TestOldPartsOfTheMapGoWithoutALook`) |
| Copied texts, after the owner turned it on | memory of the hub | a day, at most 10 minutes for a secret | the same login, never a tagged machine (`TestATextGoesAwayAfterADay`, `TestSecretsStayUntilSomebodySendsThem`) |
| Copied pictures, after the owner turned them on, too | memory of the hub | an hour, only the last 5 | the same login, never a tagged machine (`TestOnlyTheLastPicturesAreKeptAndNotForLong`) |
| An answer to a notification on a phone | memory of the hub | until the phone fetched it, at most 20 seconds | only that phone (`TestAnAnswerAfterAMinuteIsTooLate`, `TestTheTextOfAnAnswerIsWrittenNowhere`) |
| Access to Google for sending messages, and the push addresses of the Android phones, after the owner [turned it on](#the-computer-that-watches-over-the-hub) | memory of the computer that watches over the hub | at most an hour, then a new one | whoever controls that computer (`TestTheAccessIsForgottenAfterItsHourAlsoWhenTheWatcherSlept`) |
| Pinned texts, not encrypted | the hub and its backups | until the pin is removed | the same login (`TestPinsBelongToOnePerson`) |
| Text of the messages that the phone shows, also one with a one-time code | the app on the phone | until each is opened, swiped away or over, at most 7 days and 200 | only the app (`a text leaves after 7 days or with its end, also when nothing new comes`) |
| Unsent notifications | the phone or the computer | 14 days | only the app or the user of the computer (`drops and counts what waited too long`) |
| First page of the usual lists, and the last 20 opened pull requests and lists of them, without their files | the app on the phone | 7 days | only the app (`the last 20 opened pull requests are kept, without files and without a failed look`, `another hub, a week and a forgotten list start empty`) |
| Drafts, and changes that wait for the hub | the app | 30 days, also for a message in the chat that waits. 24 hours for one to an agent, 7 days for other changes | only the app (`every draft of the last 30 days is kept`, `a change that waited for a week does not go out any more, and nothing of it stays`, `TestAMessageIsNotDeliveredAfterADay`) |
| Recording of a spoken message | the app on the phone | until its text is in the field, at most 30 days | only the app (`what was said becomes a draft, stays unsent and leaves no sound behind`) |

- **Of failed logins** a computer sends the address, a number and two times, and of those from the internet no address. No name leaves the journal. (`TestOnlyManyFailuresOfOneAddressNearbyNameIt`, `TestThousandsOfAddressesFromTheInternetAreOneNumber`)
- **Of logins on a Mac** a computer sends the service, the address and the time, never the name of the account or a line of the log. (`TestTheLogNamesTheAddressOfAViewer`, `TestATerminalFromAnotherComputerIsSeen`)
- **Of a screen that somebody watches** a computer sends the way, the address or the addresses of the phone, and the time. The serial number of a phone, the name of the account and the arguments of scrcpy stay there. (`TestTheAdbOfScrcpyNamesItsPhone`, `TestAMacNamesWhoeverSeesItsScreen`)
- **Of SSH keys** a computer sends the fingerprints of its own ones and that of the key of a login, never a key, a file name or a comment. The database and its backups have them until the computer no longer has the key, or was away for 180 days. The API gives them to nobody. (`TestOnlyKeysWithTheirPrivateHalfAreOwn`)
- **The audit log and the logs never have** a text, a prompt, an output, a command with its arguments, the name of a file or folder, a key, a token, a PIN or a search. An error from a push never has the text of the message, and a push token is never given back, also not in an error. (`TestNotificationTextIsNeverLogged`, `TestSecretsAndMessagesNeverReachTheLog`, `TestTheTextOfAnAnswerIsWrittenNowhere`)
- **A chat between two devices is kept apart, but it is no secret.** The hub gives its text only to these two, but it lies readable in the database and in every backup. Other devices can see who writes to whom and when. (`TestAMessageForOneDeviceIsSeenByTheTwoAlone`)
- **A device with a tag has no owner.** Every allowed login reads about it what only an owner reads otherwise. (`TestOnlyTheOwnerReadsWhereADeviceIs`)
- **Public addresses** say roughly where somebody is. Those of your devices are compared in memory and never stored or logged. The address of a login is stored: 7 days for each login, and 180 days with the [event](architecture/operation.md#security-events) when it belongs to none of your devices. (`TestOnlyTheOwnerReadsWhereADeviceIs`, `TestTheHubDoesNotKeepWhereDevicesOfOtherPeopleAre`, `TestTheOldestLoginsOfAComputerAreForgotten`)
- **A backup holds everything in the database and every file,** and is not encrypted. To carry one elsewhere, use an encrypted disk or a program such as `age`. What was deleted stays in older backups until the last of them is gone. `hub.env` and `credentials/` are in no backup. (`TestTheContentOfADeletedFileStaysAsLongAsABackupNamesIt`, `TestWhatABackupDoesNotHoldIsNamedWithoutItsValue`)
- **A restore brings back what was allowed on the day of the backup,** also what was taken back since then: the trust in computers, and the phones for tests. `hub.sh restore` lists these, and the app does until somebody says that they checked them. Rules and schedules come back as they were, too, also those that start an agent and that you deleted since then. Nothing lists these, so look at them yourself. **A lost phone stays without access.** Only a new server does not know about a phone that you locked out after the backup, so take its access away there once more. Every saved command waits for a new yes, commands that agents could always run and workers on other computers are off until the person who allowed them turns them on, an approval that was stored for an offline computer is gone, and computers may not approve until a phone lets them again. A move to a new server and `hub.sh back --restore` are restores, too. (`TestARestoreGivesNoLostPhoneItsAccessBack`, `TestANewServerSaysThatItKnowsNoLostPhone`, `TestARestoreAsksAgainBeforeSavedCommandsRun`, `TestARestoreIsTalkedAboutUntilSomebodyLooked`, `TestAProblemEndsByHandOnlyWhenAPersonSaysSo`)
- **A copied text that looks like a secret** is held back on a computer. From a phone or a browser it reaches the hub, which refuses it and keeps nothing. This is a guess from its shape: a password made of ordinary words is shared like text. What a password manager marks is not read (`what_a_password_manager_marks_stays_here`). Each text names where it came from, because a device that somebody took over can put one into the clipboard. (`TestSecretsStayUntilSomebodySendsThem`)
- **Nothing looks into a copied picture.** A password in a screenshot goes along, so pictures have their own switch, and screenshots without a press a second one. Both are off at first. (`TestPicturesHaveTheirOwnSwitch`)
- **Any app on the phone can open the window behind the menu of a marked text,** with a text of its own, such as a command that would then be in the clipboard of every computer. So the window names the app, shows the beginning of the text and waits for a press. No press counts in the first 0.7 seconds, without the focus, or while the window of another app covers any part of it. An app that the owner chose not to ask about again can send any text unseen. (`a text of another app is shown and waits for a press, and only the first time`, `a press that comes too early does not count, also for the question after it`, `a press while another app covers any part of the question does not count, and the phone says why`)
- **An Android phone takes what is copied elsewhere by itself,** also while it is locked, unless its switch is off. The app in front and the keyboard can read it then, and some keyboards keep a history. A sensitive text never arrives this way. (`a text from another device is put into the clipboard once`, `leaves alone what is old, sensitive or from this phone`, `asks nothing while this phone does not take part`)
- **Notifications of a phone are answered from elsewhere only after its owner turned that on, on the phone.** From then on every allowed login can write into the chats that it shows, in the name of its owner. The phone looks at its switch again before it sends. A device with a tag cannot answer. (`TestOnlyThePhoneItselfTakesAndSettles`)
- **On Linux the node sees every notification** that a program sends to the desktop, also hidden ones. On Windows unsent ones are encrypted for the user. (`TestSealedTextComesBack`, `TestTheFileIsForTheOwnerOnly`)
- **A phone that the hub no longer lets in** forgets the messages that it showed. One that was taken out of the tailnet cannot ask, so there they stay until the 7 days are over. When all are forgotten, the log of the database is emptied, too. The text of a single deleted one can stay in that log until the app empties it, about every hour. (`a phone that may not use the hub any more forgets everything`, `no file has a text any more once all are forgotten`)
- **Before the first unlock after a restart** the phone has no text of a message that can be read without the PIN. It stores only two numbers there: until when something waits, and during which start of the phone it already rang. Whoever holds the locked phone sees that something waits, and nothing else. (`what waits from before the restart is one silent line without a word of it`)
- **Widgets and tiles show names and states** of devices, agents and saved commands, a tile also on a locked phone. The widget for agents shows the titles of the sessions and that an agent waits, not what it asks. The one for requests shows which tool an agent asks for. Nothing can be approved there. (`shows a waiting request without its command until it expires`, `a press on a command runs it, and the widget keeps nothing of what it does`)
- **A press on a saved command** in the widget or on its tile runs it only when the phone is unlocked, the app has no lock and the command does not ask first. Otherwise the app opens at its page. The widget keeps the name of a command and how it ended, never the command itself. (`with a lock on the app a press opens the page`, `a command that asks first opens its page`)
- **Photos for an agent lose their place** and other EXIF data before they leave the phone. A photo that is sent from Files goes as it is. (`a photo that cannot be written anew does not go, because it may know its place`)
- **The app lock** asks again after the time that the owner chose. The list of recent apps shows no picture of the app. Transfers, terminals and the connection go on behind it. (`a short time asks nothing, a longer one does, and the work goes on behind it`, `an older Android hides the content only while the app is away`)
- **Nobody can flood the others.** Notifications of one app, one computer or one device have limits, and cannot push out a request of an agent or an alarm. Every allowed device can let an Android phone ring at alarm volume for up to 2 minutes. The channel `ring` in Android turns that off. (`TestAComputerCannotFloodTheOtherDevices`, `TestAlarmsAlwaysHaveRoomAndGoFirst`)

## What leaves the tailnet

- **Push messages** pass through Google, through ntfy, or through a Bark server and Apple, and all of them can read the text. A message of the chat has at most 200 characters there. ntfy and Bark also get the name of the hub. Use an ntfy topic that only you can read. (`TestPushShowsAtMost200Characters`)
- **An Android phone believes only its hub.** Each message has a seal, made with a key that only this phone and the hub know. Somebody with the key of Firebase can wake the phone, but shows no text there. Two things need no seal, and both have fixed words. Before the first unlock the app cannot read its key, and says only that something waits. And another computer can make it look [whether the hub is away](#the-computer-that-watches-over-the-hub). The key of the seal is in the database of the hub, so it is in its backups. An iPhone and ntfy have no seal. (`TestEachMessageForAnAppWithAKeyIsSealed`)
- **The address of Bark is a secret.** Whoever has it can send messages to that iPhone. Only the iPhone can store or remove it, and nothing gives it back. (`TestOnlyTheIPhoneItselfConnectsBark`)
- **What an agent reads** goes to Anthropic or OpenAI, with [notifications](security-of-agents.md#notifications-that-an-agent-reads) only after the owner turned that on. (`TestOnlyATrustedDeviceLetsAgentsReadNotifications`, `TestNothingIsSentUntilTheOwnerTurnsItOn`)
- **The sound of a spoken message never leaves the phone.** The app uses only the recognizer that Android offers as "on device", from Android 13 on, and records only while its page is in front. It cannot check what the maker of a phone does there. (`only the recognizer on the phone hears it, in English`, `only the recognizer on the phone listens, in English, and it keeps no sound`)
- **An answer that is read aloud stays on the device.** The app uses only voices that Android marks as installed and as working without a network, and in a browser or the desktop app only those that are marked as local. Without such a voice for the language it reads nothing. It cannot check what the maker of a voice does there. (`never takes a voice that needs a server or is not installed, also when it is the usual one`)
- **Google Play learns which apps send you notifications.** The hub looks up the package name of each Android app there, about once a week, for its name, icon, category and publisher. It sends no text of a notification. (`TestIconLookupsAreRemembered`, `TestSearchingAStoreNameFindsOnlyAndroidApps`)
- **The servers of the map see the address of the hub,** never that of a phone or a browser, and no name. OpenFreeMap sees which part of the map somebody looks at, Nominatim the words of a search, and FOSSGIS the points of a route that follows roads. The hub asks them only when somebody opens the map, searches or wants roads, or when an agent does, after the approval of the owner or on a phone that it holds for tests. It fetches only fixed paths, follows no redirect, and [both searches can be turned off](settings.md). (`TestOnlyPartsOfTheMapAreFetched`, `TestTheMapComesOnlyFromTheHub`, `TestAServerCanBeTurnedOff`)
- **No place reaches a log.** The logs and the audit log have no coordinates, no words of a search and no address of a tile. (`TestNoPlaceIsWrittenIntoTheLog`, `TestTheLogNeverSaysWhichPartOfTheMapWasShown`)
- **The Android services send nothing outside of the tailnet** once they know that the hub is on it. The libraries that load pictures, videos and sounds in the open app do not know this rule. The address of such a picture has a random ID. The icon of an app in the list of notifications comes from Google. (`sends nothing to a tailnet address while the tunnel is down`, `a stranger that answers for the name of a tailnet hub gets nothing`)

## Reporting

See [SECURITY.md](../SECURITY.md).
