# The link between hub and computers

One WebSocket for each computer. `tsyn node` opens it, and both sides may then ask each other for something.

## Frames and limits

One WebSocket carries every call in both directions, as JSON frames with an id.

- A **call** is a request and one response.
- A **stream** is a call that also exchanges data frames until either side ends it. Terminals use this.
- Closing a call cancels the handler's context on the other side.
- A reader that falls too far behind loses the stream: 256 frames, or 1 MiB for a terminal and 64 KiB for any other call. A slow reader never blocks the link.
- Each side serves a limited number of requests at once. The limit counts per method, so a full method never holds up another. It is 256 for `terminal.open`, `terminal.join` and `agent.approval`, which stay open for long, and 32 for the rest. A request beyond it gets the error `unavailable`, and the caller may try again.
- Bytes count too: the requests that run and the answers that wait to be written. A method that holds 8 MiB of them takes no more requests until some are gone. For `agent.approval`, `agent.start` and `agent.send` it is 32 MiB.
- A side always goes on reading, also while its own frames wait, so two busy sides cannot block each other. A side that keeps sending requests without reading the answers loses the link.
- A frame waits for its turn as long as the link moves. It is written in pieces of 32 KiB, and each piece has 10 seconds, so a large frame may take as long as it needs on a slow line. If a piece cannot be written, the link ends, so an answer is never lost on a link that stays open.
- When not a single byte arrived for 20 seconds, a side tests the link with the request `link.test`. No side serves that method, so the answer is the error `unknown_method`. The link ends when nothing arrives within 10 seconds after the request was written.
- After sleep the link is tested within 5 seconds, and the answer has 5 seconds. A side knows that it slept when the clock on the wall moved at least 10 seconds further than its own timers.
- A node without a link tries again after 1, 2, 4 and up to 60 seconds, with up to a fifth more by chance, so not all nodes come back in the same moment. It tries within 5 seconds when the computer woke up, when Tailscale connects, or when it gets other addresses, and then starts with short pauses again. `tsyn news` does the same.
- A terminal that somebody looks at must not lose output, so both sides of `terminal.open` and `terminal.join` send at most 64 frames before the other side acknowledges some. A frame of output carries at most 8 KiB, and a node that breaks either limit loses the terminal.

The methods and their types are in `nodelink/methods.go`, and their limits in `nodelink/limits.go`. A node announces what it can do in `node.hello`, and with `node.offer` when that changes. The part of a method name before the dot is its capability, and the hub only calls and answers methods of capabilities it uses that node for. `battery`, `files`, `notifications`, `power` and `wake` are open to every node, the others need [trust](../security.md#nodes). `backup` is the only one that a node offers without being told to, and the hub shows it as `offersCopies` instead of as withheld, so that it is a question and not a warning.

## What a computer can do

It comes and goes by itself:

- The node looks at everything its owner allowed: when it starts, then after 2, 4 and up to 60 seconds. A disk that is mounted late or a tool that is installed later is found within a minute. The first look is the one that sets things up. Later ones only look for a program or a folder, and what works is not set up again.
- What worked goes off after two failed looks, and agents never while one runs. An update that replaces a program for a moment changes nothing.
- A look that takes more than 5 seconds does not hold up the link. macOS can ask on the screen before it lets a program open a folder, and nobody may be there to answer.
- `unavailable` in both messages names what the owner allowed and does not work, with the reason. `GET /nodes` returns it as `unavailableCapabilities`, and the apps show it.
- When somebody [allows or takes back](../security.md#trust-from-the-app) something in the app, the hub changes the open link and tells the node with `node.trust`. The node starts only that part again, so agents that were refused before begin to work. A node that does not know the method links again when it is about agents.
- A new offer changes the open link, so nothing that runs ends. The hub judges [trust](../security.md#nodes) again for each one. A hub that does not know `node.offer` hears about the change with the next link.
- With `node.disks` a node says how much room its disks have: after each hello, every 5 minutes while one of them is low or fills up, and once an hour otherwise. The hub makes a [problem](operation.md#room-on-the-disks) of it.
- With `node.vitals` the hub asks how busy, full and warm the computer is, see [devices.md](devices.md#the-state-of-a-computer). Like the disks, this is no capability: every node answers.

## One node for each computer

The hub keeps one link for each device, so two nodes would close each other's link for ever, and the second one would end the agents of the first.

- `node/seat` holds two locks of the system in the settings folder. They are free again when the program ends, also after a crash.
- The installed node wins. It holds `service.lock` for as long as it runs. The node of the desktop app looks every 2 seconds, gives way when it sees that lock, and takes over after the lock was free for 8 seconds, so a restart of the service changes nothing. If it has to give way again within 10 minutes, it waits twice as long the next time.
- The one that waits says who works and for which hub, in its log and in the settings of the desktop app. It does nothing else, except on Windows: there it [sends the notifications](notifications.md#notifications-of-a-computer) of the computer when the owner turned that on, and ends this before it takes over.
- Nodes of two accounts on one computer do not see each other's locks, and older programs take none. The hub counts when a link takes the place of one that was heard in the last 10 seconds. From the third time within 10 minutes on, `GET /nodes` returns a `problem` for that computer.

## Where tools are found

`node/tools` looks for `adb`, `claude`, `codex`, `tmux` and the command of a terminal:

1. A full path in `TSYN_ADB_PATH`, `TSYN_CLAUDE_PATH` or `TSYN_CODEX_PATH` always wins. For an installed node it goes into the settings file, which a new install keeps.
2. The `PATH` of the node. The install command keeps the one of its shell in `TSYN_NODE_PATH`.
3. Known places: `ANDROID_HOME`, `ANDROID_SDK_ROOT`, the SDK folder of Android Studio, `~/.local/bin`, `~/bin`, Homebrew, Bun, Volta, mise, asdf, WinGet and Snap.
4. On macOS and Linux the `PATH` that the login shell of the account sets. The shell gets no input and 5 seconds. It is asked at most once an hour, and after a minute when a tool that it had named is gone, as after an update of Node.js.

Agents get all these folders at the end of their `PATH`. `claude` and `codex` are also searched where npm, pnpm, nvm, fnm, Scoop and Claude's own installer put them, and the newest version of all that are found is used. On Windows npm installs a `.cmd` file. The node reads which program is behind it and starts that one, never `cmd.exe`, because the arguments contain quotes.

The folders for agents are opened anew for each list and start, so a disk that is missing turns off only itself. `GET /agent-providers` names it in `missing`, and in `problem` why an agent will probably not work: a wrong path, or no login. For the login the node runs `claude auth status` and `codex login status` at most every 10 minutes. Claude Code is asked from version 2.1.317 on, because older ones could sign the user out when such a short command ended.

## Folders and models

`GET /agent-folders?nodeId=` lists the Git repositories below the folders for agents, together with the folders of earlier sessions, the last used or changed first. The node looks 4 levels deep, for at most 2 seconds and through at most 20,000 entries, and keeps the answer for a minute. It follows no links, skips hidden folders and `node_modules`, and on a Mac the folders in the home folder that would open a question of macOS. `complete` is false when it could not look at everything. A node that is too old for this still gets the used folders. `GET /agent-providers` names in `models` what Codex lists itself, the short names of Claude Code, and the models of earlier sessions. Every other folder and model can still be typed.

`GET /terminal-folders?nodeId=&prefix=` completes a typed path for a terminal. A terminal may start anywhere, so this looks everywhere the account of the node may look, and only for a person who may open terminals. The sheet for a new terminal also offers the last 5 folders in which this device opened one there, and the list of `GET /agent-folders` when agents may use the computer. One press on such a folder opens the terminal.

## Staying awake

`node/awake` asks every 15 seconds whether an agent works, waits for an answer or still runs something in the background, whether an open terminal had input or output in the last 10 minutes, or whether the content of a file or a copy of a backup is coming in. A transfer that waits for its sender does not count.

- It holds the system awake from the first yes until a minute after the last one: with `caffeinate -i` on macOS, a power request on Windows and `systemd-inhibit --what=idle` on Linux. All three end with the node, also after a crash. The screen may go dark, and a closed lid still means sleep.
- On battery it does so only above 20 percent, and not at all when the battery cannot be read.
- `TSYN_NODE_STAY_AWAKE=false`, `tsyn install --stay-awake false` or the switch in the desktop app turn it off.

## Updates of computers

The hub names its release in the answer to `node.hello`, and with `node.release` when the switch of the computer changes. `node/update` does the rest, and tells the hub with `node.update` how it goes:

1. It asks `GET /programs` for the signed list, checks the signature with the key in `node.env`, and picks the program for this system by the same rule as `install.sh`. `release.ProgramFor` has that rule, and a test runs `install.sh` against it for every system.
2. It downloads to `tsyn.part-…`, goes on where a broken connection stopped, checks the SHA-256 and names the file `tsyn.next`. It needs the size of the file and 64 MiB free.
3. It waits until nothing runs. `Node.Rest` asks every capability what it holds: an open terminal that [ends with the node](terminals.md#a-shell-that-outlives-its-node), an agent with an open session, a file or a copy on its way.
4. It closes its link and starts `tsyn.next node --settings … --trial` as its child. The service manager notices nothing. When the child was linked for a minute, the parent makes `tsyn` to `tsyn.previous` and `tsyn.next` to `tsyn`. The child goes on until nothing runs, then both end, and the service manager starts the new program. Agents and new terminals get the path `tsyn` from the child, because `tsyn.next` is gone by then.
5. If the child ends, hangs or does not link, the parent stops it after three starts or 5 minutes and goes on as before. Time in which the parent itself cannot reach the hub does not count. It tries again after an hour, three times for each release.

The program in the place of `tsyn` is therefore always one that has worked. A power cut in the middle starts the old one, and `update.json` beside `node.env` remembers the attempts. Windows cannot replace a program that runs, so there `tsyn.exe` is missing for a moment between two renames. The scheduled task looks for that first and brings `tsyn.previous.exe` back. When the hub goes back, the node takes `tsyn.previous` the same way, without a download. The node of the desktop app, one that was started by hand and one with `--update false` never replace themselves. What protects all this is in [security.md](../security.md#updates-of-the-nodes).

## Updates of the apps

`GET /programs` names them in `apps`, and `GET /programs/{name}` serves their files with ranges.

- **They ask first.** "Do you want to update?" is a sheet while the app is open and a notification while it is not. The sheet of both apps is `releases/update-sheet.tsx`, and `update-question.tsx` opens it once for a version: never over another sheet, in a terminal or while somebody types. **Later**, also by closing the sheet, is one day of quiet for that version. Without an answer the app installs after 10 minutes, when nobody uses it. With **Update by itself** off it asks once a day and installs only after a press.
- **Android:** `update/` in the Kotlin module. `Updates` is run by `UpdateWorker`, compares the `versionCode` in the list with its own, and lets `AppDownload` fetch the file into the cache with the retries of the transfers. `Rest` says when nobody needs the app. `AppInstaller` hands the file to a session of Android, which answers to `InstallAnswer`: done, refused, or a question for the owner that becomes a notification. `RestartReceiver` cleans up after the install and starts the services again. A failure is remembered with the SHA-256 for a day. The buttons of the notification reach `UpdateActions`. After a press Android gets the scenario `INSTALL_SCENARIO_FAST`, which leaves the compiling of the app for later. The time from handing over to the restart is kept, and the app names it at the next update.
- **Desktop:** `update/` in the Rust part. `GET /desktop-updates/{os}/{arch}/{bundle}` answers in the form that the updater of Tauri reads, or with 204. `follower.rs` decides when to look, to fetch and to install, `plugin.rs` asks the updater, and `place.rs` decides which address is safe. The page tells the app the other addresses that [the hub named](../architecture.md#apps). When the address of the settings has no answer after 2.5 seconds, the updater asks them too, and the file comes from the one that answered first. Before it installs, the app writes `{"rest":true}` to the input of its node, which closes its door like for an update of its own, or names what it holds. The question comes before that, so an open question never closes the door. On macOS the notification has the buttons **Update now** and **Later**, on Linux a click opens the window with the sheet.
- **The way back on a Mac:** the app copies itself to `update/previous` in its settings folder, lets the updater swap the bundle, starts the copy with `--hand-over` and ends. The copy opens the new app and watches a file that the new app holds locked while it runs. If the app does not start within 90 seconds, or ends before it reached the hub, the copy puts the old bundle back and opens it. When the new app reaches the hub it deletes the copy.

## A computer that left the tailnet

It stays in `GET /nodes` with `leftTailnet`, because old agent sessions name it. The apps offer it nowhere, and the list of computers has a button to remove it, also for one that was not seen for a week. `DELETE /nodes/{nodeId}` takes back what was allowed in the app and hides the row until the node links again. The row itself stays, because a device that ever ran a node [may not allow others](../security.md#trust-from-the-app). The first owner of a trusted name is kept too.
