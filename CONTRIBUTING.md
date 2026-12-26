# Contributing

Thank you for helping. A bug report with clear steps is worth as much as code.

- **A bug or an idea:** open an issue. For a hole in the security, see [SECURITY.md](SECURITY.md).
- **A small fix:** open a pull request.
- **Something bigger:** open an issue first, so that nobody builds what does not fit.

## Start

You need [Go](https://go.dev/dl/) 1.27, [Node.js](https://nodejs.org) 24 with [pnpm](https://pnpm.io), Docker and `make`. The tests of the server also need a C compiler, such as `gcc`. The desktop app needs [Rust](https://rustup.rs), and the Android app needs the Android SDK with Java 17 or newer.

```bash
pnpm install
pnpm server:db                              # Postgres in Docker, only for this computer
pnpm server:hub                             # a hub on http://127.0.0.1:7420
pnpm --filter @tsynapse/mobile web          # the app in a browser
```

The app asks for the address of a hub: `http://127.0.0.1:7420`. The hub of `pnpm server:hub` listens only on this computer and takes everybody here for its owner. When Tailscale runs on this computer, the app shows the real devices of your tailnet, but none of them links to this hub.

## Before a pull request

```bash
pnpm check                                  # types, lint, format and the tests of the apps
pnpm server:test                            # the tests of the server, with Postgres
pnpm server:lint
pnpm generate                               # after a change of an api.go or a queries.sql
```

Running only what belongs to your change is fine. Say in the pull request what you ran and what you did not.

## What fits

[AGENTS.md](AGENTS.md) has the rules for people and for coding agents. These surprise most often:

- **No comments in the code.** `pnpm check:comments` fails on one. The reason for a change belongs in the commit or in `docs/`.
- **No switched off checks,** such as `eslint-disable`, `nolint` or `@ts-ignore`.
- **A library before own code,** and a published standard before an invented format.
- **A feature works without setup.** What can be found is not asked for.
- **Commits** look like `fix(server): keep the address of a phone`, and a repair says below why it was needed.
- **Examples use invented names** and addresses such as `me@example.com`, `hub.example.ts.net` and `100.64.0.1`. No real device, login or key goes into code, tests, pictures or issues. `pnpm check:private <file>` looks through a text.

[docs/architecture.md](docs/architecture.md) explains how the parts work together, [docs/security.md](docs/security.md) what must stay safe.

You may use a coding agent. You answer for the result, so read it before you send it.

Your contribution is under the [MIT license](LICENSE), like the rest.
