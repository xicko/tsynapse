# Computers

What you can do with a computer after its node is installed, see [setup.md](setup.md#3-a-computer).

## Send files from a computer or a script

`tsyn` is installed on every computer where you ran the install command, and it is configured for your hub. It is in `~/.local/bin`, on Windows in `%LOCALAPPDATA%\Programs\tsynapse`. If a terminal does not find it, write the whole path or add this folder to the `PATH`. The install command says so, too.

```bash
tsyn send report.pdf --to desk
tsyn send holiday/ --to desk
tsyn send *.log
pg_dump notes | tsyn send - --name notes.sql --keep 7d
```

A folder keeps its structure and appears as one entry in the app. So do more than 3 files. Without `--to`, every device can download the file from the hub. `--to` takes the name of a device in the app, or its first letters. A file is sent directly to a computer that is online, and otherwise waits on the hub. After an interruption, run the same command again to resume. The exit code is 0 only when everything has arrived. On a computer with only the desktop app, set the hub with `--hub` or `TSYN_HUB_URL`.

**From Windows Explorer:** select files or folders, then **Send to > tsynapse** in their menu. On Windows 11 it is under **Show more options**. The desktop app opens its upload dialog with the files. On a computer without the app, a console window lists your devices and preselects the last one. It closes when everything has arrived, and stays open after an error. The install command creates this second entry, so run it again on a computer with an older installation. `tsyn send --ask` asks the same in any terminal.

**From macOS Finder:** the desktop app has to be in Applications. Select files or folders, then **Send to tsynapse** in their menu, or under **Services** there. If it is missing, enable it in the macOS settings under **Keyboard > Shortcuts > Services**.

## Notify when a command has finished

```bash
tsyn tell pnpm build
tsyn tell --quiet ./sync-photos.sh
```

The command runs as usual. Afterwards you get one message with its result, its duration and its last line of output. `--quiet` omits that line. Phones stay silent while you use a computer that shows the message, too. `tsyn tell` returns the exit code of the command, so it also works in scripts. After Ctrl+C nothing is sent.

## Notify when an agent in a terminal waits

```bash
tsyn watch-agents on
```

Or press **Tell me when they wait** in the app, next to the agents in tmux. From then on, your devices get a message when a Claude Code or Codex session that you started yourself on this computer waits for your answer or has finished. The message is only sent if nobody answers there within some seconds. The command adds hooks to the settings of both programs. Codex asks once at its next start whether to trust them. `tsyn watch-agents off` removes the hooks. [More about it](architecture/terminals.md#an-agent-that-somebody-started-by-hand).

## More about nodes

**Shut down a Linux server remotely.** By default, polkit only lets a local user shut down the computer. Allow it for your user in `/etc/polkit-1/rules.d/50-tsynapse.rules`, and replace `me` with your user name:

```js
polkit.addRule(function (action, subject) {
  var allowed = ['suspend', 'power-off', 'power-off-multiple-sessions', 'reboot', 'reboot-multiple-sessions'];
  var name = action.id.replace('org.freedesktop.login1.', '');
  if (subject.user === 'me' && allowed.indexOf(name) >= 0) return polkit.Result.YES;
});
```

**Reinstalling restarts the node.** This would interrupt active work, so the command checks the node first. If there are active agents, terminals or transfers, it lists them and asks whether to wait, to stop them or to cancel. It changes nothing before you answer. In a script it exits with code 75 and names the options:

| Option | What it does |
|---|---|
| `--when-busy wait` | waits until active sessions and transfers have finished, then installs. It has no time limit, also while the node does not answer, so set your own, such as `timeout 2h` |
| `--when-busy end` | stops the active work and installs now |
| `--when-busy stop` | cancels when something is active, also in an interactive shell |

Idle agents do not count, because the next message starts them again. Terminals in [tmux](architecture/terminals.md#a-shell-that-outlives-its-node) survive the restart and do not count either.

**The node keeps the computer awake** while an agent works, a terminal is in use or a file arrives, on battery only above 20 percent. `--stay-awake false` disables this.

**The desktop app** includes its own node. If both are installed, the one from this command runs and the app says so. The app starts its node when you remove the other one with `tsyn uninstall`.

**To uninstall,** run `~/.local/bin/tsyn uninstall`. On Windows, as administrator: `& "$env:LOCALAPPDATA\Programs\tsynapse\tsyn.exe" uninstall`. If agents or terminals are active, it lists them and asks first. In a script, add `--when-busy end`, otherwise it exits with code 75.
