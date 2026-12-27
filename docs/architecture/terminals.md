# Terminals

How a shell of a computer reaches the apps, and how it survives lost connections and restarts. The reasons are in [terminals.md](../decisions/terminals.md) of the decisions.

## A terminal lives on its computer

The node owns the shell and its latest 256 KiB of output. A lost link, a restart of the hub, a closed app or a sleeping phone ends nothing. The hub stores ID, computer, owner and folder, but no output.

A terminal ends when

- somebody closes it, or its shell exits,
- its node stops, unless it [runs in tmux](#a-shell-that-outlives-its-node),
- terminals are turned off on the computer or [taken back in the app](../security.md#trust-from-the-app),
- its computer was away for 24 hours,
- nobody looked at it for an hour at its prompt, or for 24 hours while a program runs. The clock on the wall counts, so sleep does, too.

A node ends its terminals only after a response of the hub, never because the hub does not respond.

**Backpressure:** a slow reader only slows down the program while somebody looks at the terminal. Otherwise the program runs on, and the latest output is kept. **Input is dropped while the computer is offline,** because a command that runs hours later would be a surprise.

## The stream

`GET /terminals/{id}/stream` is a WebSocket, which is not part of the OpenAPI document. Binary frames are raw bytes in both directions, text frames are JSON:

| Frame | From | Meaning |
| --- | --- | --- |
| `{"columns":80,"rows":24}` | client | the size |
| `{"acknowledged":4096}` | client | the number of bytes that were rendered. With `?window=<bytes>` the hub never sends more than that ahead, because a browser cannot pause a WebSocket |
| `{"replay":{"bytes":4096,"complete":true,"modes":""}}` | hub | the following bytes were sent before, so terminal queries in them must not be answered again. If the replay is not complete, the client resets its terminal and writes `modes` first |
| `{"input":1048576}` | hub | the number of additional bytes that the client may send |
| `{"node":"away"}`, `{"node":"linked"}` | hub | the node disconnected or is back. The socket stays open |
| `{"exitCode":0}` | hub | the shell exited, after the rest of its output |

`replay`, `node` and `input` go only to a client that gave `window`, from 32768 to 1048576 bytes. In `replay`, `skipped` says how many bytes nobody saw.

One socket at a time shows a terminal, and a newer one takes over. A client that connects again by itself adds `takeover=false` and its `viewer`, so it takes nothing from another one.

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

Where `tmux` 3.3 or newer is installed, a new shell runs in a `tmux` that belongs to tsynapse. It goes on through a restart, an update and a crash of the node. Otherwise it ends with the node, as on Windows, and on wish (`withoutTmux`).

- **It uses its own `tmux` server,** with a socket in the settings folder and without a configuration file. The owner's `tmux` is not affected.
- **`tmux` is invisible.** The node uses control mode, so the output of the program arrives unchanged. There is no status line, and no key is intercepted.
- **Without a node** the server ends each shell after 24 hours.

Differences to a shell without `tmux`:

- After a restart of the node, links lose their URL, pictures are missing, and long lines are wrapped again.
- A slow reader does not slow down the program. `tmux` would buffer the output without a limit, so the node lets it discard old output and redraws the screen.
- The last output can be missing if a shell writes much and exits immediately, as after `cat large; exit`. `tmux` before 3.7 closes the terminal before it has read everything. A dummy pipe makes this rare.
- `tmux` on Debian and Ubuntu can miss that a shell exited. The node checks this itself.
- A program that queries the terminal type gets `tmux`, and is not notified about a later change of the theme.

## The owner's tmux sessions

A node with the capability `terminal` also lists the sessions of the user's own `tmux`. Attaching opens a terminal, and closing that only detaches.

- **Sessions are addressed by `tmux` IDs,** never by name, and no option or key binding is changed.
- **Agents in them** are detected by the foreground program of a pane. They have no requests and no timeline, because the hub did not start them. They can [report that they wait](#an-agent-that-somebody-started-by-hand).
- **`tmux` has one window size for all clients.** A terminal of tsynapse adapts while another client has the same session open. "Fit to this screen" takes the size anyway.

## An agent that somebody started by hand

Claude Code and Codex can notify your devices when they wait for an answer or have finished, also in an ordinary terminal. There are three ways to enable this: "Tell me when they wait" next to the agents in `tmux`, the switch in the settings of the computer in the app, or `tsyn watch-agents on`. This adds hooks to the user settings of both programs. The switch and `off` remove them and keep everything else in the file.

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

- **The hook runs `tsyn agent-hook`,** which tells the hub (`PUT /terminal-agents/{agentId}`) and ends. After "waits" it stays until the record of the conversation changes, and then takes the message back. A long command that was allowed changes it only at its end.
- **Nothing that was asked or answered leaves the computer,** only the name of the session, of its folder and of its window in tmux. The title of a window counts only with the sign that Claude Code puts before it, because a shell can write a whole command there. Codex writes the prompt there, so its messages have only the name of the folder. A name that looks like a secret is left out.
- **No message outlives its agent.** The program that waits takes it back before it ends: when the agent is gone, when its window in `tmux` or its terminal is closed, and at a signal. The hub takes it back also when it was started anew and does not remember it. Only when the computer loses its power does it stay, for 12 hours at most.
- **Without the hub the helper keeps trying,** with pauses that grow to a minute, whatever it has to tell. Each message has a mark of its own, so the helper of an older one ends as soon as there is a newer one. Only at the end of a session, and when Codex is interrupted, it tries once, because the program waits for that.
- **It does not hold the agent up.** Claude Code does not wait for it, and it never fails. Only these two wait, for 5 seconds at most, when a message is open and the hub does not answer.
- **An agent of tsynapse is left out,** because its session tells the same already.
- **A session of Claude Code that already runs** takes the hooks at once.
- **Codex takes them at its next start,** and asks then: "Hooks need review". Without that yes it tells nothing. The node sees in the settings of Codex whether the yes is there, and the switch in the app says when it is missing. Another version of `tsyn` at the same place needs no new yes.
- **Not told:** that Codex failed, because it has no hook for it, and Codex on Windows.
- **An agent that was installed after the yes** tells nothing until another one. The switch and the offer in the app say so.
- **Which window Codex runs in** `tsyn agent-hook` finds itself, because all sessions of Codex share one service with one environment: the only window with Codex in the folder of the session. With two of them the message names no window.
- **A press on the message opens the window of `tmux`** in a terminal of the app. An agent in another terminal has no such way, so there the page Agents opens.
- **Hooks that call a program that is gone are repaired** by the node when it links, for example after the desktop app moved.
- **The hub remembers it only in memory,** at most 100 agents of one computer, for 12 hours.
