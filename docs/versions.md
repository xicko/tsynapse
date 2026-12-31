# Version compatibility

The hub, the nodes, the phones and the desktop apps never all run the same version. A laptop was off for three weeks, a phone waits for a confirmation, and after a bad update the hub is rolled back.

## The rule

**Components whose releases are at most 90 days apart are compatible.** A feature that the older one does not support is unavailable, and the app says so. Nothing breaks, and no permission becomes wider.

- **The 90 days** start with the release that introduces the replacement and end with the release that removes the old behavior.
- After that, an update is required. Nodes and apps that are online update automatically, so this only affects devices that were off for a long time.
- After `hub.sh back` the hub is the older component, and the same rule applies.

## Adding

| Where | How |
|---|---|
| **An API response** | Add the field. Apps ignore unknown fields, and never treat an unknown value as permission |
| **An API request** | The new field is optional. An older hub rejects it with 422, so the app only sends it when it is used, and then says that the hub needs an update |
| **The node link** | The new field has `omitempty`, because the other side may not support it. Both sides ignore unknown fields |
| **The node link, when ignoring the field would be unsafe** | Add a separate method, such as `agent.startPlanned`. An older node answers `unknown_method` instead of running without the restriction |
| **The database** | Add tables and columns. A migration that is not compatible with the previous version declares it with `INSERT INTO breaking_migrations (version) VALUES (<its own number>);`. A test detects the common cases. Never change or rename a released migration, because restoring a backup of that version needs it |
| **The database, when an older hub would read too much into a row** | Put such rows into a table of their own, such as `notification_limited_rules`, and read both through a view. An older hub does not see a new column, so it would take a rule with a limit for one without |

## Removing

1. Introduce the replacement, and migrate every component of tsynapse to it.
2. Mark the old one with its end date: `core.ServedUntil("2027-06-30", core.Operation(…))` in the API, `.until("2027-06-30")` in `server/internal/linkcontract/methods.go`. Choose a date at least 120 days away, because the next release has to be 90 days before it.
3. After that date, remove it together with its fallbacks. A fallback is a check for `CodeUnknownMethod`, or for 404, 405 or 422 in the app.

Single fields have no such mark. Remove a field 90 days after the release in which nothing used it any more, and add the line that the check prints to `scripts/contract/accepted.txt`, with the date. You can delete lines that are older than the last release.

## Automated checks

`pnpm check:last-release` builds and runs `tsyn` of the last release. It takes about a minute and needs `pnpm server:db`. Run it before each release, after `pnpm verify --all`. It checks that

- the old node connects to the new hub and answers a request, and the new node does the same with the old hub, unless the old hub refuses the migrated database,
- the old hub either refuses the migrated database, or answers every parameterless `GET` request of its own API without an error, and does not block an app of which this version blocks only some messages.

This detects a column that was dropped without the declaration above. The database is nearly empty, and the check does not test writes of the old version.

`pnpm check:contract` compares the API contract, `packages/api/openapi.json`, and the node link contract, `server/internal/linkcontract/link.json`, with the last release. It takes a few seconds, and `pnpm check:scripts` includes it. It uses [`oasdiff`](https://github.com/oasdiff/oasdiff) for both. The files in `scripts/contract` override its severity levels.

- **The last release** is the newest tag `v*` or `released/*` that is an ancestor of the current commit. `pnpm release --install` sets `released/<version>` on the computer where it runs. Without a tag, the merge base with `origin/main` is used.
- **The migrations** of the last release have to be unchanged. Otherwise the hub may refuse every backup of that version, because its schema differs from the one that the migrations create now. Fix a migration with a new migration. Without a tag this is not checked, and neither is a release whose migrations are not counted yet.
- **The node link** is described in `methods.go`: request, response and stream of each method. `make generate` writes `link.json`, and fails when a method or a type is missing. It also contains the enum values of the link, such as `sleep` or `unavailable`.
- **Not covered:** values that are not constants of the link, such as the event kinds of an agent, and changes in the meaning of a field. The Kotlin code and the Go programs that call the API without a generated client are not covered either.
