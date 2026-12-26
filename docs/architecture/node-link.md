# The link between hub and computers

One WebSocket for each computer. `tsyn node` opens it, and then both sides ask each other. The methods are in `nodelink/methods.go`, their limits in `nodelink/limits.go`. The reasons are in [computers.md](../decisions/computers.md).

## What the link promises

- **A call** has one answer. **A stream** is a call that also exchanges data until one side ends it, for example a terminal. Closing either ends the work on the other side.
- **A busy part never holds up another.** Limits count for each method, and a request over the limit is refused with `unavailable` instead of held back. A side always goes on reading.
- **An answer is never lost on a link that stays open.** What cannot be written ends the link, and a slow line gets the time that it needs.
- **A dead link is found** by a request, also right after sleep. A node comes back by itself, with a pause that is partly left to chance, so not all of them arrive in the same moment.

## What a computer can do

The part of a method name before the dot is its **capability**. A node offers what its owner allowed there and what works. `battery`, `files`, `notifications`, `power` and `wake` are open to every node, the others need [trust](../security.md#nodes).

- **It comes and goes by itself:** a tool that is installed later is found within a minute, and nothing that runs ends because of it. What was allowed and does not work is named with its reason in `GET /nodes`.
- **A look at a folder may hang.** macOS can ask on the screen before it lets a program open one, and nobody may be there to answer. So no look holds up the link.
- **A new capability is a new question to the owner,** because it is off on every computer that is set up already.

**One node for each computer.** Two of them would close each other's link for ever. The installed node wins, and the one of the desktop app waits and says so. Two accounts on one computer do not see each other's locks. There the hub notices that links replace each other, and names it as a problem.

**Where tools are found:** a full path in the settings always wins, then the `PATH` of the node, known places, and last the login shell of the account. `claude` and `codex` are taken in the newest version of all that are found. On Windows npm installs a `.cmd` file. The node starts the program behind it and never `cmd.exe`, because the arguments contain quotes. Claude Code is asked for its login only from version 2.1.317 on: older ones could sign the user out when such a short command ended.

## Staying awake

A computer with a node stays awake while an agent works or waits for an answer, while an open terminal is in use, and while a file or a backup is on its way. The screen may go dark, and a closed lid still means sleep. On battery this ends at 20 percent. `TSYN_NODE_STAY_AWAKE=false` or the switch in the desktop app turns it off.

## Updates of computers

The hub names its release, and the node follows it, forward and back:

1. It takes the signed list from `GET /programs`, checks the signature with the key in `node.env`, and downloads the program for its system.
2. It waits until nothing runs that would end.
3. It starts the new program as its child. Only when that one was linked for a minute does it take the place of `tsyn`. The old one stays as `tsyn.previous`.

**So the program in the place of `tsyn` is always one that has worked,** also after a power cut in the middle. Windows cannot replace a program that runs, so there it is missing for a moment, and the scheduled task looks for that first. The node of the desktop app, one that was started by hand and one with `--update false` never replace themselves. What protects this is in [security.md](../security.md#updates-of-the-nodes).

## Updates of the apps

- **They ask first,** and "Later" is one day of quiet for that version. Without an answer the app installs after 10 minutes, when nobody uses it. With **Update by itself** off it installs only after a press.
- **Android** installs through a session of the system, or with root without a dialog.
- **The desktop app** uses the updater of Tauri with the hub as its server. Before it installs, its node has to rest.
- **The way back on a Mac:** the app starts a copy of itself, which watches the new one. When that does not start or does not reach the hub, the copy puts the old app back.

## A computer that left the tailnet

It stays in the list, because old agent sessions name it, until somebody removes it. The row stays in the database even then: a device that ever ran a node [may not allow others](../security.md#trust-from-the-app).
