# Terminals

How a shell of a computer reaches the apps, and how it survives lost connections and restarts.

## The stream

`POST /terminals` starts the login shell of the node's account, which [lives there](#a-terminal-lives-on-its-computer). `GET /terminals/{id}/stream` is its WebSocket, which is not in the OpenAPI document.

- Binary frames are bytes, in both directions. A client sends at most 1 MiB in one frame. The hub sends an empty frame now and then to test the connection.
- A client sends its size as the text frame `{"columns":80,"rows":24}`, from 1 to 1000 each.
- When the shell exits, the hub sends the rest of the output and then the text frame `{"exitCode":0}`. A shell that a signal ended reports 128 plus the signal.
- Every socket starts with a replay of the last 256 KiB, so a client clears its screen when it connects. A replay can come again on the same socket, when a computer was away and printed more than that.
- With `?window=<bytes>`, from 32768 to 1048576, the hub sends at most that many bytes ahead of the client, which reports what it has shown with the text frame `{"acknowledged":4096}`. A browser cannot pause a WebSocket, so without a window a program that prints a lot fills the memory of a phone. The exit code waits for the output before it.
- A socket with a window starts with the text frame `{"replay":{"bytes":4096,"complete":true,"modes":""}}`. That many of the first bytes were sent to an earlier socket, so the client does not answer the questions that programs asked the terminal in them.
- If `complete` is false, the replay starts in the middle of the output. `modes` then holds the escape sequences for what a program had switched on before that: the alternate screen, the mouse, the kind of arrow keys, bracketed paste and the like. The client resets its terminal and writes them first. Colours, the title and a scroll region from before the cut are lost until the program sets them again. `skipped` is the number of bytes before the replay that nobody saw and that are gone.
- A socket with a window gets the text frame `{"node":"away"}` when the computer is not connected, and `{"node":"linked"}` when it is back. The socket stays open. What is typed in between is dropped, because a command that runs hours later would surprise.
- A socket with a window is told how much it may type: the text frame `{"input":1048576}` adds that many bytes. A client keeps the rest of a long paste until there is room. Otherwise its acknowledgements would wait behind the paste, and the hub and the program would wait for each other.
- One socket at a time. A newer one takes over. What the older one sent before is typed first, and nothing it sends later.
- A client that connects again by itself adds `takeover=false`, and then it does not take a terminal that another client shows: the hub closes the socket with 4001. `viewer=<name>`, 1 to 64 letters, digits and hyphens, tells the hub which sockets are of the same client, so a client can always replace the socket it lost.
- Input waits in the hub while the program does not read it. From 1 MiB on, the hub stops reading the socket. A client that keeps to the room it was given never gets there. A new size does not wait behind input.
- A socket that does not answer a test within 2 minutes is lost, unless the program is still taking input from it. That includes an answer the hub cannot read because the input is full.
- A program is held back only while somebody looks and cannot follow. Without a socket it runs on, and the newest 256 KiB are kept.
- **A lost answer opens nothing twice.** `POST /terminals` takes an `Idempotency-Key`. The same key answers with the terminal that it opened, as long as that one is in the list, also after a restart of the hub. For another computer or folder it gets a 409. With a key the opening goes on when the client is gone.
- A login has at most 32 terminals. `POST /terminals` then answers 409 until one is closed.
- `terminals.updated` tells the apps to read the list again when a terminal opens, ends or is closed, and when its computer goes away or comes back. `ended` marks a terminal whose shell is over but which is still in the list.

| Close code | Meaning                                                       | Client does                          |
| ---------- | ------------------------------------------------------------- | ------------------------------------ |
| 1000       | the shell exited                                              | nothing                              |
| 1008       | a text frame was not valid                                    | fixes the frame                      |
| 4001       | the terminal is open on another socket                        | waits for the person to take it back |
| 4004       | the terminal is gone: closed, left alone, or ended with its node | opens a new one                   |
| any other  | the connection failed, also 1012 when the hub starts again    | connects again                       |

### A line that waits for Enter

`POST /terminals` with `typed` types one line into the new shell and never presses Enter, so a person reads it there and starts it. The hub does this (`terminals/prompt.go`), so it also works when the app is closed right after.

- It waits until the shell printed something and was then quiet for 300 ms, at most 5 seconds. Text that comes before the prompt would stand there twice.
- When somebody types first, the line is left out. An answer of the screen, which begins with an escape, does not count as typing.
- A line with a control character is refused with 422, so no caller can add an Enter. A phone and a session of the owner's `tmux` cannot be given one.

### Pasting a picture

A program in a terminal, such as Claude Code, takes a picture as a path on its own computer. So the app sends the picture of its clipboard there and pastes the path.

- **`POST /terminals/{id}/pictures`** takes PNG, JPEG, GIF or WebP up to 10 MB. The hub passes it to the node with `terminal.picture`, in the parts that builds for phones have, and stores nothing. It holds at most three pictures in its memory at once. The next one waits up to 20 seconds and then gets 503.
- **The node decides by the content** whether it is a picture. It writes it to `pasted-pictures` in `tsynapse-node` in the cache folder of the user, and answers with the path, quoted for its shell. A picture is deleted after a day: the node looks each hour while it is linked, and with each new picture.
- **A text wins.** When the clipboard has both, as after copying cells of a table, the text is pasted.
- **Ctrl+Shift+V** gives a page only the text, so the app then looks into the clipboard itself. A browser allows that only on `https` and `localhost`. On a hub with `http`, Shift+Insert and the menu of the browser paste a picture.
- **The path is one of the computer of the terminal.** After an `ssh` to another one, or in a container, it leads nowhere. A phone that is shown live takes no picture.

### Several side by side

In a window from 700 points the page shows up to four terminals at once (`features/terminals/split`). Two buttons in its header divide the chosen one to the right or downwards, for a new terminal in the same folder, one that is open already, or another computer. Phones show one, as before.

- **The layout stands in the address.** `id` is the chosen terminal and `view` the whole, such as `r50(<id>,d30(<id>,<id>))`: to the right at 50 percent, then down at 30. So a reload, a link and the desktop app that opens its page again bring back the same view. An address that nobody wrote shows only `id`.
- **No terminal moves in the page.** All live ones are drawn beside each other in one list, each at its place in percent, and the hidden ones without a place. So dividing, hiding and showing again never builds an emulator or a socket anew.
- **Only the chosen one takes the keys.** A click, Alt and an arrow (⌥⌘ on a Mac), or its title chooses another one. Ctrl+Shift+D and E divide (⌘D and ⌘E).
- **Hiding ends nothing.** The cross in a title only takes the terminal out of the view.
- **Each keeps room for 40 columns and 10 rows.** Without that room a button says so. When the window becomes too small for the whole view, it shows only the chosen terminal, and all again when there is room.
- A shell is told its new size once, after the line between two terminals rests for 60 ms.

### A terminal lives on its computer

The shell and its newest 256 KiB of output belong to the node (`node/terminal`, `scrollback`). A lost link, a restart of the hub, a closed app or a phone that sleeps ends nothing.

- `terminal.open` with `keepAs`, the id that the hub chose, opens such a terminal. The first frame of the node then has `kept`, the place in the output where the stream goes on. The stream is only a view: when it ends, the shell goes on.
- `terminal.join` takes the terminal up again after a break. The hub says up to where it has the output, and the node goes on there, or at the oldest that it kept, with the modes of the program.
- The hub says with `watched` whether somebody looks. Only then does output cross the link, and only then can a slow reader hold the program back. Otherwise the node keeps the newest and says what runs in front of the shell, which `GET /terminals` returns as `running`.
- The hub stores id, computer, owner and folder in the table `terminals`, and no output. After a restart it lists them as `away` until their computer is back, and joins them again.
- After each new link the node sends its ids with `terminal.sync`. The hub answers which ones to close: those that were closed while the computer was away, and those that it does not know. A node ends its terminals only after such an answer, never because the hub does not answer.

A terminal ends when:

- somebody closes it. For a computer that is away this happens with its next link.
- its shell ends. The exit code waits up to an hour for somebody to see it.
- the node stops, unless the shell [runs in tmux](#a-shell-that-outlives-its-node).
- terminals are turned off on the computer or [taken back in the app](../security.md#trust-from-the-app).
- nobody looked at it for an hour while the shell waits at its prompt, or for 24 hours while a program runs. A job in the background counts as a program. The node measures this with the clock on the wall, so the time in which a laptop sleeps counts. The hub gives up a terminal whose computer is away for 24 hours.

**Older versions.** A node that does not know `keepAs` answers without `kept`. Its terminals end with the link and with the hub, and the hub closes them after 24 hours without a socket. A node that keeps terminals behaves like an older one when the hub does not send `keepAs`. If a hub goes back to a version that does not know `terminal.sync`, the node ends what it kept, because nobody could reach it any more.

### A shell that outlives its node

Where `tmux` 3.3 or newer is installed, a new shell runs in a `tmux` that belongs to tsynapse. It then goes on through a restart, an update and a crash of the node, with the same process id. The node decides this when the terminal opens. On Windows, without `tmux`, with an older one, with one whose version cannot be read, or when it does not start, the shell runs as before and ends with the node. So does one that is opened with `withoutTmux`, which is the switch **Go on when the node restarts** in the options of a terminal.

- **A server of its own.** `node/tmux/keeper.go` starts it with the socket `terminals/tmux` in the settings folder and without a configuration. The owner's `tmux`, its settings and its list of sessions are not touched, and our sessions are not in that list. Each terminal is one session with one window, named by the id of the terminal. The server ends with its last session.
- **A terminal waits at most 5 seconds for it.** Then the shell runs without `tmux`, well within the 15 seconds of the hub. A shell that `tmux` starts later is ended, and until that is certain, or for 5 minutes when `tmux` never answers, the next terminals do not wait at all (`starting.go`).
- **It looks like no `tmux` at all.** The node uses the control mode (`tmux -C`). `tmux` then draws nothing and sends the bytes of the program as they are, so the app shows them as before: colours, links, mouse, titles and the text to scroll back to. There is no status line, and no key is taken.
- **The shell gets the environment of a normal terminal.** `tmux` starts `tsyn terminal-shell`, which becomes the shell and gives it exactly those variables, so `TMUX` is not among them.
- **One answer to a question.** A program can ask a terminal for its cursor, its name or its colours. `tmux` answers some of these, and the app would answer again. `questions.go` takes those questions out of the output. Which ones depends on the version of `tmux`. For the colours, `POST /terminals` carries `foreground` and `background`.
- **After a restart** the node lists its sessions before it offers `terminal`, and takes them up. The output from before is gone with the memory of the node, so `restore.go` draws it again from the copy in `tmux`: up to 3,000 lines, the screen, the cursor and the modes. When the program was cut in the middle of a colour code or another sequence, `tmux` hands over the piece it holds (`capture-pane -P`), so the rest does not appear as text. The piece goes through `questions.go` like all output. The place in the output is chosen so that the hub starts its replay again and the app answers no old question. Then `terminal.sync` compares the ids as after every new link.
- **A shell that ended while no node ran** still tells its exit code, and what it left in the background is ended then.
- **Without any node** the server ends each shell 24 hours after the last node was there. The node moves that time on every hour. It does so with a call of its own, because `tmux` forgets a delayed command together with the client that gave it.

What differs from a shell without `tmux`:

- After a restart of the node, text and colours are what `tmux` keeps of them. Links lose their address, pictures are gone, and a line that was wrapped is wrapped again. Without a restart nothing differs.
- **A slow reader does not hold the program back.** `tmux` takes the output of a program faster than the node gets it, and keeps the rest in its memory without a limit. An endless program and a phone that stood still filled 35 MB in a second. So the node lets it drop what waited longer than 2 seconds (`pause-after`), and then draws the screen again from the copy in `tmux`, up to 3,000 lines (`catchUp` in `kept_shell.go`). The reader goes on with the newest output, and a full-screen program looks right. A shell without `tmux` holds the program back and loses nothing.
- `tmux` drops the output that still waits for a slow reader when the shell itself ends. The node then compares the last 3,000 lines with what it got and adds the lines that are missing (`ending.go`). Older lines that did not arrive are gone.
- **The end of the output can be missing when a shell writes much and ends at once,** as after `cat large; exit`. `tmux` before 3.7 closes the terminal when it hears that the shell ended, also when it has not read everything. Only while a pane has a pipe does it look for unread output first. So each shell gets a pipe that leads nowhere (`pipe-pane` in `keeper.go`), one `cat` for each terminal. This makes the loss rare, but does not end it: Linux can say that nothing is left while it still holds output back. With `tmux` 3.4 on a very busy computer 6 of 1,000 shells with 2,500 lines were cut, and most of them without the pipe. The repair in `tmux` itself is newer than 3.8a. A shell without `tmux` shows everything.
- `tmux` on Debian and Ubuntu can miss that a shell ended, because its helper for the login records throws the signal away. The node looks every 2 seconds whether the shell still runs, and lets `tmux` start an empty command when it ended. `tmux` then collects both (`watch` in `guard.go`).
- A program that asks which terminal this is hears `tmux`.
- The colours are those of the app at the time the terminal opened. A later change of the theme is not told to the program. An app or a hub that does not send them leaves `tmux` 3.4 and newer to say that the background is black.
- A shell whose variables are larger than 370 KiB together runs without `tmux`.
- Not tested: macOS asks for access to folders such as Documents in the name of the program that is responsible for a process. While the node that started the shell runs, that should be the node. After a restart it may be `tmux`, and macOS may then ask once more.

### The tmux sessions of a computer

A node that offers `terminal` finds `tmux` like its other tools and lists the sessions of the account's own server, the one that `tmux` without options uses. `node/tmux` runs the program and hands its arguments over as a list, without a shell. Without `tmux`, without a server, on Windows and with an older node the list is empty, and nothing is logged. A `tmux` that is there and does not answer is an error of its own and never an empty list. On a computer with much to do the server of `tmux` closes the output of a finished call late, so the node waits up to 4 seconds for that. A node answers within 12 seconds, the hub waits 15, the app 20.

- `GET /tmux-sessions` asks every connected computer that is trusted with `terminal`: name, windows, what runs in front, last activity, and how many other screens have the session open. `complete` is false when a computer did not answer, and `silentNodeIds` names it. The app then keeps what it last saw there, marked "not answering", until the computer answers or its link ends. It asks every 15 seconds while the page is open, and there is no event.
- One call of `tmux` reads everything. A mark that is random for each call stands between the fields, so a name, a title or a folder cannot pretend to be another field. The text that `tmux` prints for people is never read.
- A session is named by the process id and the start of the server and by its number in it, a window by its number. A name never chooses anything, and an id of a server that ended is `404`.
- `agents` of a window names the known coding agents in its panes, found by the program in front of the pane and not by what is on its screen. `title` is what the program called its pane. The Agents page shows them in a part of its own, without approvals and without a timeline, because the hub did not start them. For the same reason they cannot be named, pinned or archived. The search finds one when its title, its session, its folder and its computer hold all the words. The app looks for that itself, and the texts of such an agent are not searched.
- `POST /terminals` with `tmux` opens a terminal that runs `tmux attach-session` instead of a shell. Closing it, leaving it for an hour or stopping the node only detaches. `terminalIds` names the terminals that show a session already, also one in which somebody typed `tmux attach`, so the app shows that one again instead of opening a second.
- `PATCH /terminals/{id}` shows another window or changes who decides about the size. A session has one current window for everybody, so another window changes on the other screens too.
- `DELETE /tmux-sessions/{nodeId}/{sessionId}` ends a session with everything in it. The app asks first and names what runs there.

**The size of a window.** `tmux` gives a window one size for all screens. A terminal of tsynapse attaches with `ignore-size` while another screen has the same session open, so nothing shrinks there, and takes its own size when it is the only one. The node looks at this when the terminal opens, when somebody starts or stops looking at it, and every 15 seconds while somebody looks. "Fit to this screen" takes the size anyway until the person gives it back or leaves. The flag belongs to the client, so no option and no setting of the owner changes. `tmux` before 3.2 does not know it: the hub then answers 409 with `terminals:would-resize` when another screen has the session open, and the app asks before it goes on.
