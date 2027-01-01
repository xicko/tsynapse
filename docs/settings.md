# Settings

Most options are in the app. The settings on this page are environment variables that you set once, on the computer itself. Each one is a line `NAME=value`, and lists are separated by commas. An invalid value stops the program with a message that names the setting.

## The hub

They are in `~/tsynapse/hub.env`. After a change run `~/tsynapse/hub.sh start`.

| Setting | What it does | Default |
| --- | --- | --- |
| `TSYN_ALLOWED_LOGINS` | The Tailscale logins that may use the hub. Each of them can run commands on all devices | set by `hub.sh install` |
| `TSYN_ALLOWED_TAGS` | Tags of the tailnet whose devices may call the hub too, such as `tag:server` | none |
| `TSYN_TRUSTED_NODES` | Capabilities that are approved for a node independently of the app: `terminal:nEXAMPLE1CNTRL,agent:laptop.example.ts.net`. Possible values are `adb`, `terminal`, `agent`, `folders`, `explorer`, `camera` and `backup`. `hub.sh trust` adds to it | only what was approved in the app |
| `TSYN_TRUST_FROM` | Which devices may approve capabilities in the app: `phones`, `any`, `none` or a list of device IDs. See [security.md](security.md#trust-from-the-app) | phones and tablets while one login is allowed, nobody with several |
| `TSYN_NOTIFICATION_RETENTION` | How long mirrored notifications, those that one device shows from another, are kept, in hours: `168h` is a week | `720h`, 30 days |
| `TSYN_APP_ALIASES` | Clones of an app that are treated as the original app: `com.example.copy:com.example.app` | none |
| `TSYN_FCM_CREDENTIALS_FILE` | Which Firebase key to use when `~/tsynapse/credentials` contains several: `/etc/tsynapse/credentials/<name>` | the only one there |
| `TSYN_NTFY_URL`, `TSYN_NTFY_TOPIC` | Push messages through [ntfy](https://ntfy.sh): the server, and a long random topic | off |
| `TSYN_NTFY_TOKEN` | The access token of the ntfy server, if it requires one | none |
| `TSYN_NTFY_MIRRORED` | Which mirrored notifications go through ntfy: `some`, `all` or `none`. Choose `all` only for a server without a low daily limit | `some` |
| `TSYN_MAP_PLACES_URL` | The server that finds a place by its name for the map: one with [Nominatim](https://nominatim.org), or `none` | `https://nominatim.openstreetmap.org` |
| `TSYN_MAP_ROUTES_URL` | The server that finds a route along roads for the map: one with [OSRM](https://project-osrm.org) under `/routed-foot`, `/routed-bike` and `/routed-car`, or `none` | `https://routing.openstreetmap.de` |
| `TSYN_LOG_LEVEL` | `debug`, `info`, `warn` or `error` | `info` |
| `TSYN_ALLOWED_HOSTS` | Additional host names under which a browser may open the hub, for example your own DNS name. Its names and addresses in the tailnet always work | none |
| `TSYN_ALLOWED_ORIGINS` | Additional origins that may call the API. A value replaces the default for the desktop app, so include it | `tauri://localhost,http://tauri.localhost` |

`hub.sh` and the Docker image set these, and a hub from a release needs no other value: `TSYN_DATABASE_URL`, `TSYN_LISTEN`, `TSYN_FILES_DIR`, `TSYN_CREDENTIALS_DIR`, `TSYN_WEB_DIR`, `TSYN_PROGRAMS_DIR` and `TSYN_MAC_APPS_DIR`. `TSYN_ENV=development` is for a hub that only listens on localhost, as `pnpm server:hub` starts it.

`hub.sh` itself reads `TSYNAPSE_HOME` from the environment, for an installation outside of `~/tsynapse`. Set it for the first installation and for every update, otherwise the update goes to `~/tsynapse`. `pnpm release --install` does not pass it on. If the Tailscale socket is not in `/var/run/tailscale`, set its directory as `TSYNAPSE_TAILSCALE_DIR` in `~/tsynapse/.env`. `hub.sh` manages the rest of that file.

## The node

The install command writes them to `node.env`: in `~/.config/tsynapse` on Linux, `~/Library/Application Support/tsynapse` on macOS and `%APPDATA%\tsynapse` on Windows. To change a setting that has an option, run `tsyn install` with it. All other settings stay. Only when `--hub` names another hub, every capability except `battery` is turned off, and you have to list them again. After you edit the file, run `tsyn install` without options. The desktop app has switches instead and does not read this file.

| Setting | Option | What it does | Default |
| --- | --- | --- | --- |
| `TSYN_HUB_URL` | `--hub` | The address of the hub | set by the command that the hub prints |
| `TSYN_HUB_DEVICE` | `--hub-device` | The device ID of the hub. The node refuses another device at its address | set by the command that the hub prints |
| `TSYN_NODE_CAPABILITIES` | `--capabilities` | The capabilities of the node: `battery`, `wake`, `adb`, `power`, `terminal`, `agent`, `notifications`, `files`, `folders`, `explorer`, `camera`. The log of the node names a word that does not exist | `battery,wake,adb,power` for a new installation |
| `TSYN_AGENT_ROOTS` | `--agent-roots` | The folders where AI agents may work. `tsyn install` creates a missing one inside the home folder | none, and no agents |
| `TSYN_RECEIVE_DIR` | `--receive-dir` | The folder for files that are sent to this computer. `tsyn install` creates a missing one inside the home folder | none, and no files |
| `TSYN_RECEIVE_PORT` | | A fixed port for direct file transfers to or from this computer, for firewall rules | a random free port, only while a transfer is active |
| `TSYN_NODE_STAY_AWAKE` | `--stay-awake` | Keep the computer awake while something runs | `true` |
| `TSYN_NODE_KEEP_BACKUPS` | `--keep-backups` | Allow this computer to be chosen as a place for copies of the backups | `true` |
| `TSYN_NODE_UPDATE` | `--update` | Update automatically to the version of the hub | `true` |
| `TSYN_NODE_LIMIT_AGENTS` | | Apply the resource limits for agents that the app sets, and run them with a lower priority than other programs | `true` |
| `TSYN_NODE_HEAVY_PLACES` | | How many commands of `tsyn heavy` may run in parallel while the computer has enough free resources. Only for a computer that is dedicated to agents: leave it at 1 where you work yourself. It takes effect immediately, without `tsyn install` | `1` |
| `TSYN_RELEASE_KEY` | `--release-key` | The public keys that may sign an update | the keys of the hub at the time of the installation |
| `TSYN_NODE_SHELL` | | The program that a terminal starts | the login shell, on Windows PowerShell |
| `TSYN_NODE_PATH` | | The `PATH` of the node. On Linux and macOS each `tsyn install` adds the folders of the `PATH` of its shell, in their order, and before the others when one is new. Others stay, except one that does not exist any more, that is not a full path or that everybody may write to | the `PATH` of the system |
| `TSYN_ADB_PATH`, `TSYN_CLAUDE_PATH`, `TSYN_CODEX_PATH` | | The full path of a program that is not detected automatically | detected |
| `TSYN_LOG_LEVEL` | | `debug`, `info`, `warn` or `error` | `info` |
| `TSYN_LOG_FILE` | | The path of the log file | `node.log` next to the settings |
| `TSYN_TAILSCALE_SOCKET` | | The Tailscale socket. For the hub in Docker, set `TSYNAPSE_TAILSCALE_DIR` instead | detected |

The desktop app sets `TSYN_NODE_STOP_WITH_INPUT`, `TSYN_NOTIFICATION_READER`, `TSYN_NEWS_SILENT` and `TSYN_NEWS_CLIPBOARD` for the programs that it starts. They are internal.

`pnpm release` reads `TSYN_RELEASE_DIR` and `TSYN_RELEASE_HOST`, see [updates.md](updates.md).
