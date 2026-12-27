# The link between hub and nodes

One WebSocket for each computer. `tsyn node` opens it, and then both sides ask each other. The methods are in the package `nodelink`, each beside the types of its feature, and their limits in `nodelink/limits.go`. The reasons are in [computers.md](../decisions/computers.md).

## What the link promises

- **A call** has one response. **A stream** is a call that also exchanges data until one side closes it, for example a terminal. Closing it on either side ends the work on the other side.
- **Slow methods do not block others.** Limits apply per method, and a request over the limit fails with `unavailable` instead of waiting. Each side always keeps reading.
- **No response is lost on an open link.** If a write fails, the link is closed. A slow connection gets the time that it needs.
- **A dead link is detected** by a request, also right after sleep. A node reconnects automatically with a randomized delay, so that not all nodes reconnect at the same moment.

## Capabilities

The part of a method name before the dot is its **capability**. A node offers the capabilities that its owner enabled and that work. `battery`, `files`, `notifications`, `power` and `wake` are available on every node, the others need [approval](../security.md#nodes).

- **It comes and goes by itself:** a tool that is installed later is found within a minute, or within an hour when only the login shell knows its folder. Nothing that runs ends because of it. What was allowed and does not work is named with its reason in `GET /nodes`.
- **A look at a folder may hang.** macOS can ask on the screen before it lets a program open one, and nobody may be there to answer. So no look holds up the link.
- **A new capability is a new question to the owner,** because it is off on every computer that is set up already.

**One node per computer.** Two nodes would close each other's link forever. The installed node wins, and the one of the desktop app waits and says so. Nodes of two user accounts cannot see each other's lock. The hub detects that they keep replacing each other's link, and reports it as a problem.

**How tools are found:** a full path in the settings always wins, then the `PATH` of the node, well-known locations, and last the login shell of the user. For `claude` and `codex` the newest installed version is used. On Windows, npm installs a `.cmd` file. The node starts the program behind it instead of `cmd.exe`, because the arguments contain quotes. Claude Code is only asked for its login status from version 2.1.317 on: older versions could log the user out when such a short command ended.

## Staying awake

A computer with a node stays awake while an agent works or waits for an answer, while a terminal or the screen of a phone is in use, and while a file or a backup is on its way. The screen may go dark, and a closed lid still means sleep. On battery this ends at 20 percent. `TSYN_NODE_STAY_AWAKE=false` or the switch in the desktop app turns it off.

## Updates of nodes

The hub names its release, and the node follows it: forward, and back to the one version that it still has as `tsyn.previous`.

1. It takes the signed list from `GET /programs`. It believes the keys in `node.env`, or a newer list of keys that one of those signed, so the key of the releases can change.
2. It waits until nothing runs that would end, and only then downloads the program for its system.
3. It starts the new program as its child. Only when that one was linked for a minute does it take the place of `tsyn`.

**So the installed binary has always worked before,** also after a power failure during the update. Windows cannot replace a running program, so the file is missing there for a moment, and the scheduled task checks for that first. The node of the desktop app, a node that was started manually and one with `--update false` never update themselves. The security of updates is described in [security.md](../security.md#updates-of-the-nodes).

## Updates of the apps

- **They ask first,** and "Later" is one day of quiet for that version. Without an answer Android and a Mac install it after 10 minutes, when nobody uses the app. On Windows and Linux, and with **Update by itself** off, it is installed only after a press, because there nothing could take back a version that does not start.
- **Android** installs through a session of the system, or with root without a dialog.
- **The desktop app** uses the updater of Tauri with the hub as its server. Before it installs by itself, its node has to rest. After a press it asks first when something would end.
- **The way back on a Mac:** the app starts a copy of itself, which watches the new one. When that does not start, or ends before it has reached the hub, the copy puts the old app back.

## A computer that left the tailnet

It stays in the list until somebody removes it, because old agent sessions refer to it. The database row stays even then: a device that ever ran a node [may not approve others](../security.md#trust-from-the-app).
