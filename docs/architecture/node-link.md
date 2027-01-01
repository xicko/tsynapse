# The link between hub and nodes

Each node has one WebSocket connection to the hub. `tsyn node` opens it, and then both sides send requests. The methods are in the package `nodelink`, next to the types of their feature, and their limits in `nodelink/limits.go`. The reasons are in [computers.md](../decisions/computers.md).

## What the link promises

- **A call** has one response. **A stream** is a call that also exchanges data until one side closes it, for example a terminal. Closing it on either side ends the work on the other side.
- **Slow methods do not block others.** Limits apply per method, and a request over the limit fails with `unavailable` instead of waiting. Each side always keeps reading.
- **No response is lost on an open link.** If a write fails, the link is closed. A slow connection gets the time that it needs.
- **A dead link is detected** by a request, also right after sleep. A node reconnects automatically with a randomized delay, so that not all nodes reconnect at the same moment.

## Capabilities

The part of a method name before the dot is its **capability**. A node offers the capabilities that its owner enabled and that work. `battery`, `files`, `notifications`, `power` and `wake` need no approval on the hub, the others [do](../security.md#nodes).

- **Capabilities change at runtime:** a tool that is installed later is detected within a minute, or within an hour if only the login shell knows its folder. This does not interrupt active work. `GET /nodes` lists each enabled capability that does not work, with the reason.
- **Opening a folder can block.** macOS can show a permission dialog, and nobody may be there to answer. The link never waits for such a check.
- **A new capability is disabled by default** on every existing node, so the owner always decides.

**One node per computer.** Two nodes would close each other's link forever. The installed node wins, and the one of the desktop app waits and says so. Nodes of two user accounts cannot see each other's lock. The hub detects that they keep replacing each other's link, and reports it as a problem.

**How tools are found:** a full path in the settings always wins, then the `PATH` of the node, well-known locations, and last the login shell of the user. The log names the folders once for each program that is in none of them, but never a program that somebody typed in a terminal. For `claude` and `codex` the newest installed version is used. On Windows, npm installs a `.cmd` file. The node starts the program behind it instead of `cmd.exe`, because the arguments contain quotes. Claude Code is only asked for its login status from version 2.1.317 on: older versions could log the user out when such a short command ended.

## Staying awake

A node keeps its computer awake while an agent works or waits for an answer, while a terminal or the screen of a phone is in use, and during file and backup transfers. The display may turn off, and closing the lid still puts the computer to sleep. On battery this ends at 20 percent. `TSYN_NODE_STAY_AWAKE=false` or the switch in the desktop app disables it.

## Updates of nodes

The hub announces its version, and the node updates to it. A downgrade is only possible to the previous binary, which the node keeps as `tsyn.previous`.

1. It downloads the signed manifest from `GET /programs`. It trusts the keys in `node.env`, or a newer list of keys that one of them signed, so that release keys can be rotated.
2. It waits until no work is active that the update would interrupt, and only then downloads the binary for its platform.
3. It starts the new binary as a child process. Only after that one was connected for a minute does it replace `tsyn`.

**So the installed binary has always worked before,** also after a power failure during the update. Windows cannot replace a running program, so the file is missing there for a moment, and the scheduled task checks for that first. The node of the desktop app, a node that was started manually and one with `--update false` never update themselves. The security of updates is described in [security.md](../security.md#updates-of-the-nodes).

## Updates of the apps

- **The apps ask first.** They look for a version each time they come to the front. "Later" closes the question for at least an hour, and postpones the automatic installation for a day. Without an answer Android and a Mac install it after 10 minutes, when nobody uses the app. On Windows and Linux, and if **Update by itself** is off, it is only installed after a press, because there a version that does not start cannot be rolled back.
- **Android** installs through a session of the package installer, or with root without a dialog.
- **The desktop app** uses the Tauri updater with the hub as its server. Its node has to be idle before an automatic installation. After a press the app asks first if this would interrupt work.
- **Rollback on a Mac:** the app starts a copy of itself, which monitors the new version. If that does not start, or exits before it has reached the hub, the copy restores the old app.

## A computer that left the tailnet

It stays in the list until somebody removes it, because old agent sessions refer to it. The database row stays even then: a device that ever ran a node [may not approve others](../security.md#trust-from-the-app).
