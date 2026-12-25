# Foundations

The shape of the whole: programs, data, contract, checks.

| Decision | Why |
| --- | --- |
| A new system instead of a new version of `tsync` and `tsync-server`, which stay as they are | Server, contract and data are all different here, so little could be carried over in steps. The old ones work and stay for whoever uses them |
| One Go binary with two modes: `hub` serves the API, `node` runs on each computer | Battery, ADB, wake-on-LAN, terminals and agents all need something local. One binary is one thing to install and update |
| Nodes dial the hub, never the reverse | Laptops sleep and roam. An outbound socket needs no open port on the node |
| The caller's identity comes from Tailscale `WhoIs` on the connection's address | A header such as `X-Forwarded-For` can be forged by any client |
| Postgres is the only datastore. No MongoDB, no Redis | One backup, one migration path, real constraints. The data is small and a single hub needs no shared cache |
| Code-first OpenAPI with Huma | The document cannot drift from the handlers, validation comes from the same types, and errors are RFC 9457 by default |
| Plain WebSocket with a typed event envelope, not Socket.IO | There is no official Go server for Socket.IO, and none of its fallbacks are needed on a tailnet |
| The desktop app is Tauri around the Expo web export, although it does not save memory | One set of screens. In an Electron renderer dozens of native modules would need a stub, and features would break without a word. The price is known: on macOS the page takes a little more memory than in Electron. The app is much smaller on the disk |
| No code comments anywhere | They go stale and harm later work. Reasons live in commits, pull requests and `docs/` |
| `pnpm verify` on one computer can be the gate before a merge | It needs no service and gives an answer without a queue. A test keeps the command and the workflows equal, so either one can be the gate later |
| `pnpm verify` takes no test, lint or build result from the caches of Go and Turborepo | The key of a cached result can miss something: `lint` of the app does not count the types of another package, and Go does not see Postgres. It costs about a minute per run |
| `pnpm verify` refuses a branch that lacks commits of its base | The merge would make a tree that nobody tested |
| The web files carry a hash of their content as `ETag` and no date | The date said that an older version is not newer, so after `hub.sh back` a browser kept the newer app |
| The rules for safe names are one package that the hub and the node use | The zip of the hub is unpacked on the same systems on which the node writes files |
| The hub turns off `jit` on its connections, unless the address of the database sets it | Postgres never analyzes a table with fewer than 50 changes. It guesses millions of rows for a list of a dozen devices, and compiles that query for half a second on each call. All queries of the hub are short |
| Notifications have no index for searching parts of words | It took 8.7 MB for 5.5 MB of notifications, and every dismissal wrote all indexes again. Reading a month of them takes 6 ms |
| The API compresses JSON with gzip. Files and sockets are left alone | Events shrink to about a sixth. Files are mostly packed already, and a range of a file has to keep its place |
