# Contributing

Thank you for helping. A bug report with clear steps is worth as much as code.

- **A bug or an idea:** open an issue. For a vulnerability, see [SECURITY.md](SECURITY.md).
- **A small fix:** open a pull request.
- **A larger change:** open an issue first to discuss whether it fits the project.

## Start

You need Git, [Go](https://go.dev/dl/) 1.27, [Node.js](https://nodejs.org) 24 with [pnpm](https://pnpm.io), Docker and `make`. The tests of the server also need a C compiler, such as `gcc`. `pnpm look` and the checks of whole pages need Google Chrome, the desktop app needs [Rust](https://rustup.rs), and the Android app needs the Android SDK with Java 17 or newer.

Follow [try it on one computer](README.md#try-it-on-one-computer): it starts the database, a hub and the app in a browser, and says how to stop them. Commands on this page run in the root of the repository.

Tell Git once who you are here. A commit takes only a masked address, because what is pushed stays public. GitHub shows yours in its settings, under Emails:

```bash
git config user.email 1234567+ada@users.noreply.github.com
```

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

After the clone, the test in the second line is green in about five minutes, most of them for `pnpm install`. The first `pnpm verify --quick` can take a quarter of an hour, and the first commit on the server two minutes, because Go compiles everything once.

`pnpm look devices` takes pictures of that page with example data, in both themes and on two screen sizes.

## Before a pull request

```bash
pnpm generate                               # after a change of an api.go or a queries.sql
pnpm texts                                  # after a change of a text in the app
pnpm verify --quick                         # all checks that your change affects
```

The last one is enough. With a change of the server it needs the database of `pnpm server:db`. Say in the pull request what you ran and what you did not.

**A text that people read** is in English and Mongolian. You need no Mongolian: write the English there once more, and say in the pull request that the translation is missing. The app has its texts in `apps/mobile/src/language/mn.po`, the hub its answers in `server/internal/wording/mongolian-answers.json`.

**On a small computer,** with 4 processors and 8 GB of memory, `pnpm verify --quick` takes about this long. The first run also builds the tools:

| After a change of | First run | Next runs | Memory |
| --- | --- | --- | --- |
| a document | 2 minutes | under a minute | 1 GB |
| the app | 4 minutes | up to 4 minutes | 2.5 GB |
| the server | 11 minutes | 2 minutes | 5 GB |

`pnpm server:test` runs every test of the server, which takes 16 minutes and nearly all of the 8 GB there. Name the packages to run only theirs: `make -C server test PACKAGES="./internal/tags ./internal/jobs"`.

A command that lacks a tool says so in one line, before it starts.

## What fits

[AGENTS.md](AGENTS.md) has the rules for people and for coding agents. These are the least common ones:

- **The code has no comments,** and `pnpm check:comments` keeps it that way. It is a choice of this project, so please do not take it as a judgement of yours. The reasons are not lost: `pnpm reason <file>:<line>` shows the commit that explains a line, and [decisions.md](docs/decisions.md) says why something was chosen. Write yours into the body of your commit.
- **No suppressed checks,** such as `eslint-disable`, `nolint` or `@ts-ignore`.
- **Commits** look like `fix(server): keep the address of a phone`, and a fix explains the cause in the body.
- **Examples use fictional names** and addresses such as `me@example.com`, `hub.example.ts.net` and `100.64.0.1`. Do not put real devices, logins or keys into code, tests, screenshots or issues. `pnpm check:private <file>` scans a text for them.

[docs/architecture.md](docs/architecture.md) explains the architecture, and [docs/security.md](docs/security.md) the security model.

You may use a coding agent. You are responsible for the result, so review it before you open a pull request.

Contributions are licensed under the [MIT license](LICENSE).
