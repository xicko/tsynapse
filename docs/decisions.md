# Decisions

Settled choices with the reason. Do not reopen one without a new reason. Add a row in the change that makes the decision.

| Date | Decision | Why |
|---|---|---|
| 2026-12-22 | A new repository. `tsync` and `tsync-server` stay untouched and in daily use | They work. The new system can grow beside them and take over when it is ready |
| 2026-12-22 | One Go binary with two modes: `hub` serves the API, `node` runs on each computer | Battery, ADB, wake-on-LAN, terminals and agents all need something local. One binary is one thing to install and update |
| 2026-12-22 | Nodes dial the hub, never the reverse | Laptops sleep and roam. An outbound socket needs no open port on the node |
| 2026-12-22 | The caller's identity comes from Tailscale `WhoIs` on the connection's address | A header such as `X-Forwarded-For` can be forged by any client |
| 2026-12-22 | Postgres is the only datastore. No MongoDB, no Redis | One backup, one migration path, real constraints. The data is small and a single hub needs no shared cache |
| 2026-12-22 | Code-first OpenAPI with Huma | The document cannot drift from the handlers, validation comes from the same types, and errors are RFC 9457 by default |
| 2026-12-22 | Plain WebSocket with a typed event envelope, not Socket.IO | There is no official Go server for Socket.IO, and none of its fallbacks are needed on a tailnet |
| 2026-12-22 | The desktop app is Tauri around the Expo web export | One set of screens. tsync's Electron renderer had to replace 33 modules with one stub, which silently broke features |
| 2026-12-22 | Push goes through FCM and ntfy. OneSignal is dropped | One service less that sees notification contents. ntfy covers self-hosting |
| 2026-12-22 | Push messages wait in memory, not in Postgres | A crash loses a few notifications but no data, because the app reads everything over REST. A stored queue would keep more notification text |
| 2026-12-22 | No code comments anywhere | They go stale and harm later work. Reasons live in commits, pull requests and `docs/` |
| 2026-12-22 | The app has one query cache per hub address and drops it when the address changes | Data of one hub can never show up under another |
| 2026-12-22 | The app reads the network state with `expo-network`, not NetInfo | NetInfo asks a public server whether the internet works. A tailnet needs no such request |
| 2026-12-22 | The app replaces an events socket that was quiet for a minute, then refetches what is on screen | A socket whose hub lost power looks open for ever, and the hub's pings never reach JavaScript. A heartbeat event from the hub would make this cheaper |
| 2026-12-22 | The web export is a single page, not static files for each route | The hub answers every path with it, and the saved theme and hub are only known in the browser |
| 2026-12-22 | A terminal holds its shell back instead of dropping output, also while nobody is connected | Lost or reordered bytes break a full-screen program. The price is that a long build pauses once 256 KiB of its output is unseen |
| 2026-12-22 | A terminal ends with its node link and with the hub. It is not stored or resumed | The shell's output is sensitive and a second place to buffer it on the node adds failure cases. Work that must survive belongs in `tmux` or an agent session |
| 2026-12-22 | The hub reads cron schedules with its own parser. A job with a fixed hour runs exactly once on a day the clock changes; one with `*` in the hour field follows real time | The common Go library skips the times in the missing hour and runs those in the repeated hour twice |
| 2026-12-22 | A health check may reach private and tailnet addresses, but never loopback, link-local or cloud metadata addresses | Services at home are what it is for. The refused ones belong to the hub's own computer or its cloud provider |
| 2026-12-22 | A health change is pushed first and stored after. If the hub and the database stop in between, the message comes twice | The other order could lose the message |
| 2026-12-22 | A scheduled job that is due while the database is away starts when it is back, up to 5 minutes late. After that the time is skipped | A short restart should not swallow a daily reminder, and a reminder that is hours late misleads |
| 2026-12-22 | At most 100 jobs, and 20 health checks at the same time | Even if every check times out, all of them fit into one minute, and the hub stays responsive |
| 2026-12-22 | ADB subcommands are allowed by name, not refused by name | adb has many subcommands and options that act on the node, and some run another command after them. A list of refused names would miss the next one |
| 2026-12-22 | The Android services have no foreground service. WorkManager runs the battery and connection work, and the notification listener is started by Android | Android stops a `dataSync` service after 6 hours a day and does not let it start after a restart. The price is that the work runs about every 15 minutes and later while the phone sleeps |
| 2026-12-22 | On Android the native module holds the hub address, and the app reads it from there | The services need it while the app is closed. Two copies could name two hubs |
| 2026-12-22 | A phone keeps at most 200 notifications for at most 24 hours while the hub is away, and drops them when the hub address changes | Old notifications are noise, and text for one hub must not reach another |
| 2026-12-22 | A phone does not mirror notifications of tsynapse, tsync and ntfy | They show pushed messages. Two phones would send each other the same one forever |
| 2026-12-22 | For a hub on the tailnet, the Android services send only to a tailnet address and only while the tailnet is connected | The hub speaks plain HTTP. Otherwise a stranger's network that answers for the hub's name could read the request |
| 2026-12-22 | The push token is replaced when the hub address changes | The old hub still knows the old token and could go on sending messages |
| 2026-12-22 | The hub tells a repeated notification by when the device posted it, not by when it arrived, and remembers a fingerprint of it for 25 hours | A phone that was offline sends hours of notifications at once, and sends one again when the answer was lost. The arrival time drops real ones in the first case and stores one twice in the second |
| 2026-12-22 | Phones hash files in a small native module, browsers with `@noble/hashes` | A file can be 64 GiB, so it is hashed in pieces. `expo-crypto` and `crypto.subtle` only take a whole one, and `crypto.subtle` is missing on a plain HTTP page. JavaScript in Hermes hashed about 7 MB/s on a fast computer |
| 2026-12-22 | A phone keeps the copy of an unfinished upload and its downloads in the cache folder | They stay out of backups. If the system removes a copy, the upload goes on once the same file is chosen again |
| 2026-12-22 | A file that is chosen again continues an upload only if its SHA-256 is the same | A name and a size can match while the content differs. The hub would only notice after the last byte |
| 2026-12-22 | In a browser and on the desktop, the browser itself downloads files, and the app does not check the hash | To check it, the app would have to hold the whole file, or need HTTPS to write to disk. The browser pauses and resumes through `Range` and `ETag`. The sheet shows the SHA-256 to compare |
| 2026-12-22 | Transfers run only while the app is open and go on when it opens again | The background tasks of iOS and Android send a file in one request and cannot follow the offset of the hub |
| 2026-12-22 | How long a file is kept counts from its last byte, with `keepSeconds`. An unfinished upload always has 24 hours | Counted from the start, a slow or paused upload with a short time was discarded before it could finish |
| 2026-12-22 | An upload belongs to the browser tab that has its file. Tabs ask each other over a `BroadcastChannel` when they open | Only that tab can go on, and removing the upload in another one would end it. Web Locks would fit better but need HTTPS |
| 2026-12-22 | Agents run through their own programs, `claude` and `codex`, not through a vendor SDK | The programs keep their login, settings and permission checks. The SDKs start the same programs and exist for other languages than Go |
| 2026-12-22 | Claude Code asks through a `PermissionRequest` HTTP hook | It is the documented way to answer a permission prompt from outside. The input of a `--permission-prompt-tool` is not documented |
| 2026-12-22 | A node writes agent events to disk and holds the agent back when the file is full | A dropped event would leave a gap that nobody can see. A waiting agent is visible and harmless |
| 2026-12-22 | Project settings of Claude Code and Codex are not loaded | They can allow tools and run hooks, so a cloned repository could approve its own commands |
| 2026-12-22 | Codex is started with every folder from the project up to the root marked as untrusted | Codex otherwise trusts a folder for good as soon as a session may write in it, and then starts the commands from its `.codex/config.toml` outside the sandbox |
| 2026-12-22 | A `read_only` Claude session has only the tools that read, without a shell | Plan mode still runs what the user's own settings allow. The price is that it cannot look at the Git history |
| 2026-12-22 | A trusted node is listed by device id, or by a name that is tied to the first device that links under it | A computer picks its own name and can take one that is free again. Ids alone would be safe but are hard to read in a setting |
| 2026-12-22 | While somebody reads a list of notifications or notes, new items wait behind a button instead of moving the list. A refresh reads only the first page | FlatList can hold the position natively, but not on the web and not in every case on Android. Reading every loaded page again would cost dozens of requests for each event. The price is that an item deleted elsewhere can stay in the older part until the reader is back at the newest |
| 2026-12-22 | The app offers common schedules and stores only the cron expression. An expression that no choice can show stays as it was written | The hub knows one format, and a second field for the choice could contradict it |
| 2026-12-22 | The desktop app starts the node itself instead of using Tauri's shell plugin | The plugin has no restarts and would give the page a command that starts programs. The node also has to end when the app is killed |
| 2026-12-22 | A node links only to a device on its tailnet or to its own computer, also over https | Laptops roam. On another network the hub's name can lead to a stranger, who could then use the shell, agents and adb. The hub needs Tailscale to know its callers anyway |
| 2026-12-22 | The desktop app reads what is new from the lists of the hub, not from its events | An event only says when to look. That way a lost connection, a failed request or a flood of events loses nothing and costs one request per list |
| 2026-12-22 | The desktop app needs macOS 14 | Before that, macOS stops a page a few minutes after its window is hidden, and the notifications with it |
| 2026-12-22 | The desktop app hides its window on close and keeps the page running | Notifications come from the page's events socket. A second client in Rust would need its own copy of the hub's API |
| 2026-12-22 | An agent's request is answered only on its own page, not from a list or a notification | A yes runs a command on a computer. One place can make sure that the whole request was read |
