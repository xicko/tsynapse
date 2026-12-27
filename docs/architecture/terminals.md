# Terminals

How a shell of a computer reaches the apps, and how it survives lost connections and restarts. The reasons are in [terminals.md](../decisions/terminals.md) of the decisions.

## A terminal lives on its computer

The shell and its newest 256 KiB of output belong to the node. A lost link, a restart of the hub, a closed app or a phone that sleeps ends nothing. The hub stores id, computer, owner and folder, and no output.

A terminal ends when

- somebody closes it, or its shell ends,
- its node stops, unless it [runs in tmux](#a-shell-that-outlives-its-node),
- terminals are turned off on the computer or [taken back in the app](../security.md#trust-from-the-app),
- nobody looked at it for an hour at its prompt, or for 24 hours while a program runs. The clock on the wall counts, so sleep does, too.

A node ends its terminals only after an answer of the hub, never because the hub does not answer.

**A slow reader** holds the program back only while somebody looks. Otherwise it runs on, and the newest output is kept. **What is typed while the computer is away is dropped,** because a command that runs hours later would surprise.

## The stream

`GET /terminals/{id}/stream` is a WebSocket, which is not in the OpenAPI document. Binary frames are bytes in both directions, text frames are JSON:

| Frame | From | Meaning |
| --- | --- | --- |
| `{"columns":80,"rows":24}` | client | the size |
| `{"acknowledged":4096}` | client | so many bytes were shown. With `?window=<bytes>` the hub sends no more than that ahead, because a browser cannot pause a WebSocket |
| `{"replay":{"bytes":4096,"complete":true,"modes":""}}` | hub | what follows was sent before, so questions in it are not answered again. When it is not complete, the client resets its terminal and writes `modes` first |
| `{"input":1048576}` | hub | so many more bytes may be typed |
| `{"node":"away"}`, `{"node":"linked"}` | hub | the computer left or is back. The socket stays open |
| `{"exitCode":0}` | hub | the shell ended, after the rest of its output |

One socket at a time shows a terminal, and a newer one takes over. A client that connects again by itself adds `takeover=false` and its `viewer`, so it takes nothing from another one.

| Close code | Meaning | Client does |
| --- | --- | --- |
| 1000 | the shell ended | nothing |
| 1008 | a text frame was not valid | fixes the frame |
| 4001 | the terminal is open on another socket | waits for the person to take it back |
| 4004 | the terminal is gone | opens a new one |
| any other | the connection failed | connects again |

**A line that waits for Enter:** `POST /terminals` with `typed` types one line into the new shell. It takes no control character, so nobody but the person at the screen can start it.

**A pasted picture** goes to the computer as a file, and its path is typed, because programs such as Claude Code take a picture that way. After an `ssh` to another computer, or in a container, the path leads nowhere. A browser gives a page the picture only on `https` and `localhost`.

## A shell that outlives its node

Where `tmux` 3.3 or newer is installed, a new shell runs in a `tmux` that belongs to tsynapse. It goes on through a restart, an update and a crash of the node. Otherwise it ends with the node, as on Windows.

- **It has a server of its own,** with a socket in the settings folder and no configuration. The `tmux` of the owner is not touched.
- **It looks like no `tmux` at all.** The node uses the control mode, so the bytes of the program arrive as they are. There is no status line, and no key is taken.
- **Without any node** the server ends each shell after 24 hours.

What differs from a shell without `tmux`:

- After a restart of the node, links lose their address, pictures are gone, and long lines are wrapped again.
- A slow reader does not hold the program back. `tmux` would keep the output without a limit, so the node lets it drop what waits for long and draws the screen again.
- The last output can be missing when a shell writes much and ends at once, as after `cat large; exit`. `tmux` before 3.7 closes the terminal before it has read everything. A pipe that leads nowhere makes this rare.
- `tmux` on Debian and Ubuntu can miss that a shell ended. The node looks for itself.
- A program that asks which terminal this is hears `tmux`, and a later change of the theme is not told to it.

## The tmux sessions of the owner

A node that offers `terminal` also lists the sessions in the account's own `tmux`. Attaching opens a terminal, and closing that only detaches.

- **Sessions are chosen by the ids of `tmux`,** never by a name, and no option or key of it is changed.
- **Agents in them** are found by the program in front of a pane. They have no approvals and no timeline, because the hub did not start them. They can [say that they wait](#an-agent-that-somebody-started-by-hand).
- **`tmux` gives a window one size for all screens.** A terminal of tsynapse gives way while another screen has the same session open. "Fit to this screen" takes the size anyway.

## An agent that somebody started by hand

Claude Code and Codex can tell the devices when they wait for an answer or are done, also in an ordinary terminal. One yes turns it on: "Tell me when they wait" beside the agents in `tmux`, the switch in the settings of the computer in the app, or `tsyn watch-agents on` there. It adds hooks to the settings of both programs in the home folder. The switch and `off` take them out, and everything else in the file stays.

| Hook of Claude Code | What the devices hear |
| --- | --- |
| `Notification` | "waits for your answer", when nobody typed for 6 seconds, or "is done", when nobody typed for a minute after the answer |
| `StopFailure` | "failed" |
| `UserPromptSubmit`, `SessionEnd` | the message goes away |

| Hook of Codex | What the devices hear |
| --- | --- |
| `PermissionRequest` | "waits for your answer", when nobody answered for 6 seconds |
| `Stop` | "is done", when no prompt followed for a minute |
| `UserPromptSubmit`, `Interrupt`, `SessionEnd` | the message goes away |

Codex says both at once, also to somebody who sits there. So `tsyn` waits itself and looks whether the record of the conversation changes.

- **The hook runs `tsyn agent-hook`,** which tells the hub (`PUT /terminal-agents/{agentId}`) and ends. After "waits" it stays until the record of the conversation changes, looks at it every 5 seconds, and then takes the message back. A long command that was allowed changes it only at its end.
- **Nothing that was asked or answered leaves the computer,** only the name of the session, of its folder and of its window in tmux. The title of a window counts only with the sign that Claude Code puts before it, because a shell can write a whole command there. Codex writes the prompt there, so its messages have only the name of the folder. A name that looks like a secret is left out.
- **No message outlives its agent.** The program that waits takes it back before it ends: when the agent is gone, when its window in `tmux` or its terminal is closed, and at a signal. The hub takes it back also when it was started anew and does not remember it. Only when the computer loses its power does it stay, for 12 hours at most.
- **Without the hub the helper keeps trying,** with pauses that grow to a minute, whatever it has to tell. Each message has a mark of its own, so the helper of an older one ends as soon as there is a newer one. Only at the end of a session it tries once, because Claude Code waits for that.
- **It does not hold the agent up.** Claude Code does not wait for it, and it never fails. Only the end of a session waits, for 5 seconds at most, when a message is open and the hub does not answer.
- **An agent of tsynapse is left out,** because its session tells the same already.
- **A session of Claude Code that already runs** takes the hooks at once.
- **Codex takes them at its next start,** and asks then: "Hooks need review". Without that yes it tells nothing. The node sees in the settings of Codex whether the yes is there, and the switch in the app says when it is missing. Another version of `tsyn` at the same place needs no new yes.
- **Not told:** that Codex failed, because it has no hook for it, and Codex on Windows.
- **An agent that was installed after the yes** tells nothing until another one. The switch and the offer in the app say so.
- **Which window Codex runs in** the node finds itself, because all sessions of Codex share one service with one environment: the only window with Codex in the folder of the session. With two of them the message names no window.
- **A press on the message opens the window of `tmux`** in a terminal of the app. An agent in another terminal has no such way, so there the page Agents opens.
- **Hooks that call a program that is gone are repaired** by the node when it links, for example after the desktop app moved.
- **The hub remembers it only in memory,** at most 100 agents of one computer, for 12 hours.
