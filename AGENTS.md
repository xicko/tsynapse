# tsynapse

A self-hosted hub, mobile app and desktop app for every device on one person's tailnet. These rules are for people and coding agents. What a tool checks is not here, its message says it.

```bash
pnpm map <word>            # where a part lives: hub, node, app, pages, document
pnpm reason <file>:<line>  # why a line is as it is
pnpm look <page>           # pictures of the app with made-up data, and what is wrong
pnpm server:db             # Postgres for the tests of the server
pnpm generate              # after a change of an api.go, a queries.sql or the link
pnpm verify --quick        # what your change touches. Stacked: --base origin/<branch>
pnpm merge <number>        # the only way into main
```

Read [security.md](docs/security.md) before a change reaches a device, [security-of-agents.md](docs/security-of-agents.md) before it touches agents, and [places.md](docs/architecture/places.md) and [components.md](docs/components.md) before it can be seen. Look into [decisions.md](docs/decisions.md) before you turn something around.

## Code

- **Libraries and standards first.** Check the license, last release and size of a library, and whether it runs on Safari 15.6 and macOS 12. Own code for a solved problem needs a row in `docs/decisions` that says what the library cannot do.
- **Code reads like its language and its framework.** We differ on purpose in three things: no doc comments, full names also in Go (`deviceID`, not `did`), and `type` instead of `interface` in TypeScript. Unusual code for speed needs a measurement and such a row.
- **The reason for a change** goes into the commit or `docs/`. A document changes with a part, a promise, a reason or a step for the owner, not with each behaviour.
- **An error carries context and is handled once:** returned or logged, never both.
- **Never log** a PIN, password, token, notification body, shell input or agent prompt.
- **Test what can really break:** rules, data, security, a race. Wait for the thing itself, never for a time. In Go with `until`, so each wait has an end.

## Every feature

- **It works without setup.** It finds addresses, ports, programs and devices, uses them and says where they come from. It asks only for the rest. A value typed by hand wins.
- **It repairs itself** when an address, a port or a network changes.
- **A switch exists** only for what costs money, battery or privacy, or reaches further into a device. Convenience never weakens security.

## Server

- **The caller is whoever Tailscale says it is:** `identity.FromContext`, never a header, a body field or a query parameter.
- **v1 only grows,** for the apps and nodes of [the last 90 days](docs/versions.md). In the database: add now, drop when no served version needs it.
- **What a feature needs of another one** is a small interface in `internal/core`. `internal/hub` connects them.
- **A list that can grow without an end** takes `limit` and `cursor`, answers `items` and `nextCursor`.
- **Tests** use `databasetest.New(t)` and `t.Parallel()`. One with its own `HOME` or `PATH` begins with `if apart.Ran(t) { return }`. By hand: `go test -trimpath`, so worktrees share what is compiled.

## Apps

- Read `https://docs.expo.dev/versions/v<major>.0.0/` of the version in `apps/mobile/package.json`. Install with `npx expo install`.
- A socket event only updates or invalidates a query that has a REST source.
- Every screen handles loading, empty, error and offline.
- On a rooted phone the app works [with root](docs/security.md#root-on-android) after one yes. Every such feature has a way without.
- Everything in the JavaScript bundle is public.

## Git

- **Write for strangers:** nothing about the habits, devices, places or people of anybody here. Run `pnpm check:private <file>` on an issue or a comment first.
- One small, useful change for each pull request. Merge commits only. A stacked one targets the branch below and begins with `Stacked on #N.`
- **Not checked** says plainly what nobody tried, and names a test outside your change that failed once and passed alone.
- An issue says **Now**, **Want**, **Where**, **Done when** and **Source**.
