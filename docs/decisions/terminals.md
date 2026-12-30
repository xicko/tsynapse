# Terminals

What would lose output, type into a shell or change the owner's `tmux` when somebody changed it by mistake. How it all works is in [terminals.md](../architecture/terminals.md) of the architecture.

## Between the shell and the app

| Decision | Why |
| --- | --- |
| What is typed while the computer is away is dropped | A command that runs hours later, in another state of the computer, would surprise |
| The hub says how much of a replay was shown before | A program asks the terminal what it is, and the answer is typed. Without the mark each reconnect answers again and types garbage into the shell |
| A client with a window acknowledges what it has shown, and the hub tells it how many bytes it may type | A WebSocket cannot pause in a browser or in React Native, so `yes` would grow the queue of a phone until the app dies. Acknowledgements travel behind a paste in the same socket, so without the second limit the hub and the program wait for each other |
| The hub measures how long a byte waits until the screen has shown it, and sends less ahead when that takes over a second. As much may wait in the hub, and the node sends 32 frames ahead | What is on its way still comes after Ctrl+C, and with fixed windows that was 0.9 MB, 9 seconds at 100 kB/s. The time tells a slow connection from a distant one, bytes per second do not. Dropping the output would be faster, but would lose lines |
| A client that connects again by itself does not take a terminal that another client shows | A phone that wakes up took a running `vim` away from the desk |
| On a touch screen, the text field of the terminal is a password field for a moment | Only then Chromium gives it the input type for which Android keyboards correct nothing. Asking for no suggestions was ignored |
| The app reaches into xterm.js (6.0) to clear what it remembers of drawn cells and to count its links | It never forgets them: 40 MB of changing colours took 200 MB, and 10 MB of links 340 MB. A test fails when a new version moves these parts |

## Shells in our own tmux

| Decision | Why |
| --- | --- |
| The node uses control mode instead of attaching to `tmux` in a pseudo-terminal | An attached `tmux` draws the screen itself. The app would lose the text to scroll back to, and the mouse. Measured with 3.0a to 3.8a |
| At least `tmux` 3.3 | 3.2 loses a shell that ends at once and does not say which signal ended it |
| Our `tmux` has a socket in the settings folder and reads no configuration | A named socket depends on `TMUX_TMPDIR`, which differs between a service and a shell. The owner's configuration could change keys, the shell or the size |
| Each shell has a pipe to a `cat` that throws everything away | `tmux` before 3.7 drops unread output when a shell ends, unless its pane has a pipe. With 3.4 most shells that wrote 2,500 lines and ended were cut, and with the pipe 6 of 1,000 |
| After 16 KiB of output and 100 ms of silence the node sends a command that does nothing | `tmux` (seen with 3.4) can keep the last 50 kB, with the prompt in them, until it has something else to write. Only an answer on the same connection releases them |
| After 2 seconds `tmux` drops what a slow reader did not take, and the node draws the screen again | It keeps the backlog in its memory without a limit: 3.7b took 35 MB in a second |
| `tmux` keeps 5,000 lines, as many as the app | They are drawn again when a slow reader fell behind. With 3,000 the app lost the rest |
| The node writes the process id of a shell into `tmux` (`@leader`) | From 3.8 on `tmux` no longer names the process of an ended shell, and what the shell left in the background kept running |
| The questions that `tmux` answers are filtered out by a table with versions | Otherwise two answers arrive, and the second ends up as typed text in the shell |

## The owner's tmux

| Decision | Why |
| --- | --- |
| A terminal attaches with `ignore-size` only while another screen has the same session open, and the size is sent again after each change of the flag | Without the flag a phone shrinks the window on the desk. With the flag always on, `tmux` keeps an old size when nobody else is there. 3.3 and 3.5 work out the size only with the next event. Setting `window-size` would change the owner's `tmux` |
| A random mark stands between the fields that `tmux` prints | A title can contain any fixed text. `gotmux` 0.5.0 uses one, and chooses sessions by name |
| Attaching makes no grouped session, so another window changes on all screens | One for each terminal would leave sessions behind in the owner's list |

## Agents in a terminal, and the shell of a phone

| Decision | Why |
| --- | --- |
| `hujson` changes the settings of Claude Code | `encoding/json` sorts the file of the owner anew and loses its comments. `sjson` loses them, too |
| The shell on the phone has a foreground service of the type `specialUse`, only while one is open | Without it Android ends the app, and the shell, soon after the app is left. `dataSync` ends after 6 hours, `shortService` after 3 minutes |
| That shell uses `forkpty` with about 100 lines of our own C++ | The app of Termux is under GPL-3.0, and in its `terminal-emulator` (Apache-2.0) the pseudo-terminal is private |
