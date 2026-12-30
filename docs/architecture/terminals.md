# Terminals

How a shell of a computer reaches the apps, and how it survives lost connections and restarts. The reasons are in [terminals.md](../decisions/terminals.md) of the decisions.

## A terminal lives on its computer

The node owns the shell and its latest 256 KiB of output. A lost link, a restart of the hub, a closed app or a sleeping phone ends nothing. The hub stores ID, computer, owner and folder, but no output.

A terminal ends when

- somebody closes it, or its shell exits,
- its node stops, unless it [runs in tmux](#a-shell-that-outlives-its-node),
- terminals are disabled on the computer or [revoked in the app](../security.md#trust-from-the-app),
- its computer was offline for 24 hours,
- nobody looked at it for an hour while it was at its prompt, or for 24 hours while a program runs. This is wall-clock time, so sleep counts, too.

A node ends its terminals only after a response of the hub, never because the hub does not respond.

**Backpressure:** a slow reader only slows down the program while somebody looks at the terminal. Otherwise the program runs on, and the latest output is kept. **Input is dropped while the computer is offline,** because a command that runs hours later would be a surprise.

## The stream

`GET /terminals/{id}/stream` is a WebSocket, which is not part of the OpenAPI document. Binary frames are raw bytes in both directions, text frames are JSON:

| Frame | From | Meaning |
| --- | --- | --- |
| `{"columns":80,"rows":24}` | client | the size |
| `{"acknowledged":4096}` | client | the number of bytes that were rendered. With `?window=<bytes>` the hub never sends more than that ahead, because a browser cannot pause a WebSocket. It starts with 64 KiB and sends less ahead again when rendering them takes more than a second. So a client reports at the latest after each 32 KiB, also during a replay |
| `{"replay":{"bytes":4096,"complete":true,"modes":""}}` | hub | the following bytes were sent before, so terminal queries in them must not be answered again. If the replay is not complete, the client resets its terminal and writes `modes` first |
| `{"input":1048576}` | hub | the number of additional bytes that the client may send |
| `{"node":"away"}`, `{"node":"linked"}` | hub | the node disconnected or is back. The socket stays open |
| `{"exitCode":0}` | hub | the shell exited, after the rest of its output |

`replay`, `node` and `input` are only sent to a client that set `window`, from 32768 to 1048576 bytes. In `replay`, `skipped` is the number of bytes that nobody saw.

One socket at a time shows a terminal, and a newer one takes over. A client that reconnects automatically adds `takeover=false` and its `viewer`, so that it does not take over from another one.

| Close code | Meaning | What the client does |
| --- | --- | --- |
| 1000 | the shell exited | nothing |
| 1008 | a text frame was invalid | fixes the frame |
| 4001 | the terminal is open on another socket | waits until the user takes it back |
| 4004 | the terminal no longer exists | opens a new one |
| any other | the connection failed | reconnects |

**A prepared command:** `POST /terminals` with `typed` types one line into the new shell without running it. Control characters are rejected, so only the person at the screen can start it.

**A pasted picture** is sent to the computer as a file, and its path is typed, because programs such as Claude Code read pictures that way. After an `ssh` to another computer, or in a container, the path does not exist. A browser only gives a page access to the picture on `https` and `localhost`.

## A shell that outlives its node

If `tmux` 3.3 or newer is installed, a new shell runs in a `tmux` session that belongs to tsynapse. It survives a restart, an update and a crash of the node. Without `tmux`, as on Windows, it ends with the node, and so does one that was started with `withoutTmux`.

- **It uses its own `tmux` server,** with a socket in the settings folder and without a configuration file. The owner's `tmux` is not affected.
- **`tmux` is invisible.** The node uses control mode, so the output of the program arrives unchanged. There is no status line, and no key is intercepted.
- **Without a node** the server ends each shell after 24 hours.

Differences to a shell without `tmux`:

- After a restart of the node, links lose their URL, pictures are missing, and long lines are wrapped again.
- A slow reader does not slow down the program. `tmux` would buffer the output without a limit, so the node lets it discard old output and redraws the screen.
- The last output can be missing if a shell writes much and exits immediately, as after `cat large; exit`. `tmux` before 3.7 closes the terminal before it has read everything. A dummy pipe makes this rare.
- `tmux` on Debian and Ubuntu can miss that a shell exited. The node checks this itself.
- A program that queries the terminal type gets `tmux`, and is not notified about a later change of the theme.

## A shell on the phone itself

The Android app opens `/system/bin/sh` on its own phone, without a computer and without the hub. It is listed only on this phone and is not in `GET /terminals`.

- **It runs as the app.** It has the tools of Android (toybox) and sees what the app sees: its own files, and no files of other apps. Android runs no program from a folder that an app can write to, so nothing can be installed there. The home folder is `files/home` in the storage of the app.
- **Its prompt is only the name of the folder,** after the exit code of a command that failed. Android's own prompt shows the whole path, which is wider than a phone, and its shell does not wrap a line. A start file in the code cache, named in `ENV`, reads `/system/etc/mkshrc` first. The shell with root keeps the prompt of Android, so root runs no file that the app can write.
- **The native module owns it** (`shell/` in `tsynapse-native`): one pseudo-terminal, one thread that reads and writes, and the latest 256 to 512 KiB of output in memory. The app follows the same rules as with a node: a replay, acknowledgements with a window of 256 KiB, and a new screen size after a replay that was cut.
- **It lives as long as the process of the app.** While a shell is open, a foreground service with a notification keeps that process running, also after a swipe from Recents. **Close all** in the notification ends every shell. Without an open shell there is no service.
- **An open shell delays the automatic update of the app,** because an update ends it. **Install now** still works.
- **Closing one ends everything in its session,** also what was started with `nohup`.
- **On a rooted phone there is a second button for a shell with root.** It starts `su` in the same kind of pseudo-terminal, in the folder `/`. The app asks before each one, and the root app of the phone decides as well. The notification says how many of the open shells have root. A program that was started there with `nohup` can go on after the shell is closed, because the app may not end a program of root.

## The owner's tmux sessions

A node with the capability `terminal` also lists the sessions of the user's own `tmux`. Attaching opens a terminal, and closing that only detaches.

- **Sessions are addressed by `tmux` IDs,** never by name, and no option or key binding is changed.
- **Agents in them** are detected by the foreground program of a pane. The app shows no requests and no history for them, because the hub did not start them. They can [report that they wait](#an-agent-that-somebody-started-by-hand).
- **`tmux` has one window size for all clients.** A terminal of tsynapse adapts while another client has the same session open. "Fit to this screen" takes the size anyway.

## An agent that somebody started by hand

Claude Code and Codex can notify your devices when they wait for an answer or have finished, also in an ordinary terminal. [How to turn it on](../computers.md#notify-when-an-agent-in-a-terminal-waits). This adds hooks to the user settings of both programs. The switch and `off` remove them and keep everything else in the file.

| Hook of Claude Code | Message on your devices |
| --- | --- |
| `Notification` | "waits for your answer", after 6 seconds without input, or "is done", after a minute without input |
| `StopFailure` | "failed" |
| `UserPromptSubmit`, `SessionEnd` | the message is removed |

| Hook of Codex | Message on your devices |
| --- | --- |
| `PermissionRequest` | "waits for your answer", after 6 seconds without an answer |
| `Stop` | "is done", after a minute without a new prompt |
| `UserPromptSubmit`, `Interrupt`, `SessionEnd` | the message is removed |

Codex runs both hooks immediately, also when somebody sits there. So `tsyn` implements the delay and checks whether the transcript changes.

- **The hook runs `tsyn agent-hook`,** which notifies the hub (`PUT /terminal-agents/{agentId}`) and exits. After "waits" it keeps running until the transcript changes, and then removes the message. A long command that was allowed only changes the transcript at its end.
- **Questions and answers never leave the computer,** only the name of the session, of its folder and of its `tmux` window. A window title is only used if it starts with the symbol that Claude Code adds, because a shell can write a whole command there. Codex writes the prompt there, so its messages only contain the name of the folder. A name that looks like a secret is omitted. (`TestTheNameComesFromTheTerminalAndHoldsNoSecret`)
- **No message outlives its agent.** The waiting process removes it before it exits: when the agent has ended, when its `tmux` window or its terminal is closed, and on a signal. This also works if the hub restarted and does not remember the message. Only after a power failure of the computer does the message stay, for at most 12 hours.
- **Without the hub the process retries,** with intervals of up to a minute. Each message has its own ID, so the process of an older message exits as soon as there is a newer one. At the end of a session, and when Codex is interrupted, it only tries once, because the program waits for that.
- **It does not block the agent.** Claude Code does not wait for it, and it never fails. Only these two wait, for at most 5 seconds, if a message is open and the hub does not respond.
- **Agents of tsynapse are excluded,** because their session already sends these messages.
- **A running session of Claude Code** uses the hooks immediately.
- **Codex uses them after its next start,** and asks then: "Hooks need review". Without that confirmation it reports nothing. The node reads from the Codex settings whether it was given, and the switch in the app shows when it is missing. Another version of `tsyn` at the same path needs no new confirmation.
- **Not supported:** errors of Codex, because it has no hook for them, and Codex on Windows.
- **An agent that is installed later** needs the switch to be turned off and on again. The app says so.
- **The `tmux` window of Codex** is found by its folder, because all sessions of Codex share one service with one environment. `tsyn agent-hook` looks for the only window with Codex in the folder of the session. If there are two, the message names no window.
- **A press on the message opens the `tmux` window** in a terminal of the app. For an agent in another terminal it opens the page Agents.
- **The node repairs hooks that call a missing program** when it connects, for example after the desktop app was moved.
- **The hub keeps this only in memory,** at most 100 agents per computer, for 12 hours.
