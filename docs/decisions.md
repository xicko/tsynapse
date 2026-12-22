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
