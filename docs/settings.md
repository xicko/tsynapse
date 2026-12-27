# Settings

Most things are switched in the app. What is here is set once, on the computer itself. Every setting is one line, `NAME=value`, and a list is separated by commas. A wrong value stops the program with a message that names the setting.

## The hub

They are in `~/tsynapse/hub.env`. After a change run `~/tsynapse/hub.sh start`.

| Setting | What it does | Without it |
| --- | --- | --- |
| `TSYN_ALLOWED_LOGINS` | The logins at Tailscale that may use the hub. Each of them can run commands on all devices | set by `hub.sh install` |
| `TSYN_ALLOWED_TAGS` | Tags of the tailnet whose devices may call the hub too, such as `tag:server` | none |
| `TSYN_TRUSTED_NODES` | What the hub may use on which computer, whatever the app says: `terminal:nEXAMPLE1CNTRL,agent:laptop.example.ts.net`. Possible are `adb`, `terminal`, `agent`, `folders` and `backup`. `hub.sh trust` adds to it | only what was allowed in the app |
| `TSYN_TRUST_FROM` | Who may allow that in the app: `phones`, `any`, `none` or a list of device ids. See [security.md](security.md#trust-from-the-app) | phones and tablets while one login is allowed, nobody with several |
| `TSYN_NOTIFICATION_RETENTION` | How long mirrored notifications are kept, in hours: `168h` is a week | `720h`, 30 days |
| `TSYN_APP_ALIASES` | Copies of an app that count as the app: `com.example.copy:com.example.app` | none |
| `TSYN_FCM_CREDENTIALS_FILE` | Which key of Firebase to use when `~/tsynapse/credentials` has several: `/etc/tsynapse/credentials/<name>` | the only one there |
| `TSYN_NTFY_URL`, `TSYN_NTFY_TOPIC` | Push messages through [ntfy](https://ntfy.sh): the server, and a long random topic | off |
| `TSYN_NTFY_TOKEN` | The access token of a server of ntfy that asks for one | none |
| `TSYN_NTFY_MIRRORED` | Which mirrored notifications go through ntfy: `some`, `all` or `none` | `some` |
| `TSYN_LOG_LEVEL` | `debug`, `info`, `warn` or `error` | `info` |
| `TSYN_ALLOWED_HOSTS` | More names under which a browser may open the hub, for a name of your own in DNS. Its names and addresses in the tailnet always work | none |
| `TSYN_ALLOWED_ORIGINS` | Which pages other than the one of the hub may call it. A value replaces the one for the desktop app, so repeat that | `tauri://localhost,http://tauri.localhost` |

`hub.sh` and the image set these, and a hub from a release needs no other value: `TSYN_DATABASE_URL`, `TSYN_LISTEN`, `TSYN_FILES_DIR`, `TSYN_CREDENTIALS_DIR`, `TSYN_WEB_DIR`, `TSYN_PROGRAMS_DIR` and `TSYN_MAC_APPS_DIR`. `TSYN_ENV=development` is for a hub that is reached only from its own computer, as `pnpm server:hub` starts it.

`hub.sh` itself reads `TSYNAPSE_HOME`, another folder than `~/tsynapse`, from the environment. When the socket of Tailscale is not in `/var/run/tailscale`, add its folder as `TSYNAPSE_TAILSCALE_DIR` to `~/tsynapse/.env`. The rest of that file belongs to `hub.sh`.

## A computer

The install command writes them to `node.env`: in `~/.config/tsynapse` on Linux, `~/Library/Application Support/tsynapse` on macOS and `%APPDATA%\tsynapse` on Windows. Where there is an option, run `tsyn install` with it, and everything else stays. After a change in the file run `tsyn install` without one. The desktop app has switches instead and does not read this file.

| Setting | Option | What it does | Without it |
| --- | --- | --- | --- |
| `TSYN_HUB_URL` | `--hub` | The address of the hub | the command that the hub prints names it |
| `TSYN_HUB_DEVICE` | `--hub-device` | The device id of the hub. Another device at its address is refused | learned at the installation |
| `TSYN_NODE_CAPABILITIES` | `--capabilities` | What the hub may use here: `battery`, `wake`, `adb`, `power`, `terminal`, `agent`, `notifications`, `files`, `folders` | `battery,wake,adb,power` for a new installation |
| `TSYN_AGENT_ROOTS` | `--agent-roots` | The folders where coding agents may work | none, and no agents |
| `TSYN_RECEIVE_DIR` | `--receive-dir` | The folder for files that are sent to this computer | none, and no files |
| `TSYN_RECEIVE_PORT` | | A fixed port for files that go straight to or from this computer, for a firewall | a free one, only while a file is expected or sent |
| `TSYN_NODE_STAY_AWAKE` | `--stay-awake` | Keep the computer awake while something runs | `true` |
| `TSYN_NODE_KEEP_BACKUPS` | `--keep-backups` | Let a phone of yours choose this computer to keep copies of the backups | `true` |
| `TSYN_NODE_UPDATE` | `--update` | Follow the hub to its version | `true` |
| `TSYN_NODE_LIMIT_AGENTS` | | Hold agents under the limit that the app sets, with less priority than other programs | `true` |
| `TSYN_NODE_HEAVY_PLACES` | | How many commands of `tsyn heavy` may run at a time while the computer has room for them. Only for a computer that is there for agents: where you work yourself, leave it at 1. It holds at once, without another `tsyn install` | `1` |
| `TSYN_RELEASE_KEY` | `--release-key` | The public keys that may sign an update | those of the hub at the installation |
| `TSYN_NODE_SHELL` | | The program that a terminal starts | the login shell |
| `TSYN_NODE_PATH` | | The `PATH` of the node. On Linux and macOS each `tsyn install` writes the one of its shell here again | the one of the system |
| `TSYN_ADB_PATH`, `TSYN_CLAUDE_PATH`, `TSYN_CODEX_PATH` | | The full path of a program that is not found by itself | looked for |
| `TSYN_LOG_LEVEL` | | `debug`, `info`, `warn` or `error` | `info` |
| `TSYN_LOG_FILE` | | Where the log goes | `node.log` beside the settings |
| `TSYN_TAILSCALE_SOCKET` | | The socket of Tailscale, also for the hub | looked for |

The desktop app starts its own node with `TSYN_NODE_STOP_WITH_INPUT`, `TSYN_NOTIFICATION_READER`, `TSYN_NEWS_SILENT` and `TSYN_NEWS_CLIPBOARD`. Nobody else needs them.

For a release there are `TSYN_RELEASE_DIR` and `TSYN_RELEASE_HOST`, see [setup.md](setup.md#1-build-a-release).
