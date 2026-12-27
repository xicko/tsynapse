# Versions side by side

The hub, the computers, the phones and the desktop apps are never all of the same age. A laptop was off for three weeks, a phone waits for a press, and after a bad update the hub goes back.

## The rule

**Parts whose releases are at most 90 days apart work together.** What the older one cannot do is missing and said in plain words. Nothing breaks, and nothing is allowed that was not allowed before.

- **90 days** count from the release that brings the replacement to the release that takes the old way out.
- Beyond that, an update is asked for. Computers and apps that are online follow the hub by themselves, so this concerns what was off for a long time.
- The hub after `hub.sh back` is the older part, and the same rule holds for it.

## Add something

| Where | How |
|---|---|
| **An answer of the API** | Add it. Apps ignore fields that they do not know, and treat an unknown value as unknown, never as permission |
| **A request to the API** | The new field is optional. An older hub refuses it with 422, so the app sends it only when it is used, and says then that the hub is older |
| **The link of the nodes** | The new field has `omitempty`, because the other side may not have it. Both sides ignore what they do not know |
| **The link, when ignoring it would be dangerous** | A method of its own, such as `agent.startPlanned`. An older node answers `unknown_method` instead of doing the work without the limit |
| **The database** | Add tables and columns. A migration that stops the version before says so with `INSERT INTO breaking_migrations (version) VALUES (<its own timestamp>);`. A test finds the usual cases. A migration that was released stays as it is, also its name, because every backup of that version is restored with it |

## Take something out

1. Bring the new way, and let every part of tsynapse use it.
2. Mark the old one with the day on which it ends: `core.ServedUntil("2027-06-30", core.Operation(…))` in the API, `.until("2027-06-30")` in `server/internal/linkcontract/methods.go`. Choose a day at least 120 days away, because the next release has to be 90 days before it.
3. After that day, take it out together with the code that falls back to it. A fallback is a check for `CodeUnknownMethod`, or for 404, 405 or 422 in the app.

A single field has no such mark. When 90 days have passed since the release in which nothing used it any more, take it out and write the line that the check prints into `scripts/contract/accepted.txt`, with the date. Lines from before the last release can go.

## What checks it

`pnpm check:last-release` builds `tsyn` of the last release and runs it. It takes about a minute, needs `pnpm server:db`, and belongs before each release, after `pnpm verify --all`. It checks that

- the old node links to the new hub and answers a question, and the new node does the same with the old hub,
- the old hub either refuses the data that the new version prepared, or answers every question of its own API that needs no parameter without an error.

So a column that was dropped without a mark in the migration is found here. The database is nearly empty, and nothing is written with the old version.

`pnpm check:contract` compares the contract of the API, `packages/api/openapi.json`, and that of the link, `server/internal/linkcontract/link.json`, with the last release. It needs a few seconds, and `pnpm check:scripts` runs it too. [`oasdiff`](https://github.com/oasdiff/oasdiff) judges both, and the files in `scripts/contract` hold the levels that differ from its own.

- **The last release** is the newest tag `v*` or `released/*` below the present commit. `pnpm release --install` sets `released/<version>` on the computer where it runs. Without any tag, the last commit that the branch shares with `origin/main` takes its place.
- **The migrations** of the last release have to be here unchanged. Otherwise the hub may refuse every backup of that version, because its tables are not those that the migrations make now. What was wrong in one is repaired in a new one. Without a tag this is not checked.
- **The link** is described in `methods.go`: what each method asks, answers and streams. `make generate` writes `link.json`, and fails when a method or a type is missing. The fixed words of the link, such as `sleep` or `unavailable`, are in it too.
- **Not covered:** words that are no constants of the link, such as the kinds of events of an agent, and what the parts do with the same field. The Kotlin code and the Go programs that call the API by hand are not compared with the contract either.
