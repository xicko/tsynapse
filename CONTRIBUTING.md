# Contributing

Thank you for helping. A bug report with clear steps is worth as much as code.

- **A bug or an idea:** open an issue. For a vulnerability, see [SECURITY.md](SECURITY.md).
- **A small fix:** open a pull request.
- **A larger change:** open an issue first to discuss whether it fits the project.

## Start

You need [Go](https://go.dev/dl/) 1.27, [Node.js](https://nodejs.org) 24 with [pnpm](https://pnpm.io), Docker and `make`. The tests of the server also need a C compiler, such as `gcc`. The desktop app needs [Rust](https://rustup.rs), and the Android app needs the Android SDK with Java 17 or newer.

Follow [try it on one computer](README.md#try-it-on-one-computer): it starts the database, a hub and the app in a browser, and says how to stop them. Commands on this page run in the root of the repository.

`go env -w GOFLAGS=-trimpath` lets several worktrees share the Go build cache.

The app asks for the address of a hub: `http://127.0.0.1:7420`. The hub of `pnpm server:hub` listens only on localhost and treats every local caller as its owner. If Tailscale runs on this computer, the app shows the real devices of your tailnet, but none of them connects to this hub.

## Find your way

| I want to change | Start here |
| --- | --- |
| a screen of the app | `apps/mobile/src/features` |
| a shared component | `packages/ui/src`, and [components.md](docs/components.md) |
| the API of the hub | `server/internal`, one folder for each feature |
| what a computer does | `server/internal/node` |
| the generated API client | nothing by hand: `pnpm generate` writes `packages/api` |
| the desktop app | `apps/desktop/src-tauri/src` |
| the Android services | `apps/mobile/modules/tsynapse-native/android` |
| installation and releases | `deploy` |

**An example:** the battery of a device shows something wrong.

```bash
pnpm map battery                            # where it lives: hub, node, app and the document to read
pnpm --filter @tsynapse/mobile exec jest src/features/devices/battery-facts.test.ts
pnpm verify --quick                         # after your change
```

`pnpm look devices` takes pictures of that page with example data, in both themes and on two screen sizes.

## Before a pull request

```bash
pnpm verify --quick                         # all checks that your change affects
pnpm check                                  # types, lint, format and the tests of the apps
pnpm server:test                            # the tests of the server, with Postgres
pnpm generate                               # after a change of an api.go or a queries.sql
```

You can run only the checks for your change. Say in the pull request what you ran and what you did not.

## What fits

[AGENTS.md](AGENTS.md) has the rules for people and for coding agents. These are the least common ones:

- **The code has no comments,** and `pnpm check:comments` keeps it that way. It is a choice of this project, so please do not take it as a judgement of yours. The reasons are not lost: `pnpm reason <file>:<line>` shows the commit that explains a line, and [decisions.md](docs/decisions.md) says why something was chosen. Write yours into the body of your commit.
- **No suppressed checks,** such as `eslint-disable`, `nolint` or `@ts-ignore`.
- **Commits** look like `fix(server): keep the address of a phone`, and a fix explains the cause in the body.
- **Examples use fictional names** and addresses such as `me@example.com`, `hub.example.ts.net` and `100.64.0.1`. Do not put real devices, logins or keys into code, tests, screenshots or issues. `pnpm check:private <file>` scans a text for them.

[docs/architecture.md](docs/architecture.md) explains the architecture, and [docs/security.md](docs/security.md) the security model.

You may use a coding agent. You are responsible for the result, so review it before you open a pull request.

Contributions are licensed under the [MIT license](LICENSE).
