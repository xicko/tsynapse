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
| `pnpm verify` runs on one computer | It needs no service and gives an answer without a queue. A test keeps the command and the workflows equal, so either one can be the gate later |
| A pull request needs only `pnpm verify --quick`, which checks what the change touches. `pnpm verify --all` runs once on `main` before a release | The full check takes about 20 minutes and runs one at a time, so several branches would wait for hours. The price is that a fault between two parts shows only before the release |
| The tests have a Postgres of their own that keeps everything in memory. The one for development stays on the disk | Each test makes and drops a database, and each drop writes a checkpoint. That was hundreds of GB in a day, and under load a request of a test took longer than the hub waits. In memory each database takes about 11 MB, and stopped runs left theirs behind until the memory was full. So each test holds a lock on its database, and the first test of a package removes the ones that nobody holds |
| A failed server test runs once more alone, with `gotestsum`, and is named as failed by chance when it passes then | On a busy computer some test fails by chance in most full checks. The name stays visible, so that the test gets repaired. A data race and a second failure still fail the check |
| `pnpm verify` takes no test, lint or build result from the caches of Go and Turborepo | The key of a cached result can miss something: `lint` of the app does not count the types of another package, and Go does not see Postgres. It costs about a minute per run |
| Two quick checks run at a time, each with half of the computer. A full check runs alone | A quick check has long parts that use one or two threads, and a short one waited behind the build of a desktop app. More than two at a time would need more than 16 GB. The runs already keep apart: each has its own folder and databases, and the tests take free ports |
| All worktrees of a computer share the files that Babel compiled for the Jest tests | Babel puts the whole path into its key, so each new worktree compiled about 2,600 files again, for minutes on a busy computer. The key now has the path inside the repository, the source, the lock file, the Babel and Jest settings and the version of Node. The source maps hold no folder, so an error still names the file of the right worktree |
| `pnpm verify` refuses a branch that lacks commits of its base | The merge would make a tree that nobody tested |
| The web files carry a hash of their content as `ETag` and no date | The date said that an older version is not newer, so after `hub.sh back` a browser kept the newer app |
| The rules for safe names are one package that the hub and the node use | The zip of the hub is unpacked on the same systems on which the node writes files |
| The hub turns off `jit` on its connections, unless the address of the database sets it | Postgres never analyzes a table with fewer than 50 changes. It guesses millions of rows for a list of a dozen devices, and compiles that query for half a second on each call. All queries of the hub are short |
| Notifications have no index for searching parts of words | It took 8.7 MB for 5.5 MB of notifications, and every dismissal wrote all indexes again. Reading a month of them takes 6 ms |
| The API compresses JSON with gzip. Files and sockets are left alone | Events shrink to about a sixth. Files are mostly packed already, and a range of a file has to keep its place |
| Parts whose releases are at most 90 days apart work together. Then the old way goes, together with its fallbacks | Without an end every fallback stays for ever, because nobody knows what strangers run. Computers and apps that are online follow the hub by themselves, so 90 days are for what was off |
| `oasdiff` (Apache 2.0, 1.46.0) compares both contracts with the last release, and the link of the nodes is described as OpenAPI for it | It knows the rules of what breaks and of a planned end, reads OpenAPI 3.1 and Git, and sends nothing anywhere. Its rules expect strict answers, so three levels are set by us. An own snapshot of the Go types would need the same rules by hand |
| What acts by itself uses one list of actions in `core`, not calls of its own | Tags, rules and lights need the same few actions with the same checks. A new action is written once |
