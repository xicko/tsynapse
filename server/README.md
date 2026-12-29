# Server

`tsyn` is one Go program: the hub, the node that runs on every computer, and the commands around both. [architecture.md](../docs/architecture.md) explains how they work together. This page says where things are and what may look strange at first.

```bash
pnpm server:db                              # Postgres for the hub and the tests
pnpm server:hub                             # the hub at http://127.0.0.1:7420

cd server
go run ./cmd/tsyn --help                    # every command of tsyn
go test -trimpath ./internal/devices        # the tests of one package
make lint PACKAGES=./internal/devices       # its lint, also for the other systems
```

## Where to begin

| File | What it shows |
| --- | --- |
| `cmd/tsyn/main.go` | the commands of `tsyn` |
| `internal/hub/modules.go` | every feature of the hub, and what it gets from the others |
| `internal/settings` | a small feature with all its parts: `api.go`, `service.go`, `queries.sql` and tests |
| `internal/node/node.go` | the node, and `Executor`, which everything that a computer can do implements |
| `internal/nodelink` | the messages between both |

`pnpm map <word>` finds the folders, routes and documents of a part.

## Where things are

| Path | What |
| --- | --- |
| `cmd/tsyn` | the program |
| `cmd/link-contract`, `cmd/macos-minimum` | tools for the build: one describes the link between hub and node, one reads which macOS a program needs |
| `internal` | everything else. Names that do not say what is inside are explained in [architecture.md](../docs/architecture.md#the-server) |
| `internal/database/migrations` | the tables, one file for each change, see [below](#a-new-migration) |
| `monterey` | older versions of the libraries for macOS 12, which is called Monterey. The code is the same, see [macos-12.md](../docs/macos-12.md) |
| `tools` | the versions of the linter, sqlc and other tools, apart from the libraries of `tsyn` |
| `compose.dev.yml` | two databases: one for the hub on your computer, and a faster one for the tests, which is empty after each start |
| `program-sizes.json` | the size of `tsyn` in MB on each system. `make cross` fails when it grows by more than 2 MB |

## A new migration

The name is `<day><counter>_<words>.sql`: today in UTC, then six digits that count the migrations of this day. After `20260104000002` comes `20260104000003`, and the first of the next day is `20260105000001`. Never put a time of day there.

When another branch brings the same number to main first, yours gets the next one. `node scripts/check-shape.mjs` names it, and it runs before each commit and in `make lint`.

## What may look strange

- **There are no comments,** also not above a package. This is [a choice of the project](../CONTRIBUTING.md#what-fits), and `pnpm reason <file>:<line>` finds the reason for a line.
- **Folders named `store`** and `internal/linkcontract/link.json` are generated. Change `queries.sql` or the types of the link, and run `pnpm generate`.
- **Folders that end in `test`** hold what tests need, such as a made-up agent or an empty database.
- **Small packages take the place of a usual way** that fails here. For the first four the linter says so:

| Package | Use it for |
| --- | --- |
| `clock` | how old something is, also when the computer slept in between |
| `printed` | the output of another program, with a limit |
| `logfile` | a log without names of files and folders |
| `until` | waiting in a test for the thing itself and not for a time |
| `apart` | a test that needs its own `HOME` or `PATH` |
| `poke` | waking a goroutine without waiting for it |
| `deadline` | ending a read or a write when its context ends |
| `webaddress` | calling an address that somebody typed, but none that leads back into the server of the hub |
| `wording` | an answer in the language of the reader |
