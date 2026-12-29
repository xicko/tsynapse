# Contributing

Thank you for helping. A bug report with clear steps is worth as much as code.

- **A bug or an idea:** open an issue. For a vulnerability, see [SECURITY.md](SECURITY.md).
- **A small fix:** open a pull request. **A larger change:** open an issue first.

## The first change

You need Git, [Go](https://go.dev/dl/) 1.27, [Node.js](https://nodejs.org) 24 with [pnpm](docs/setup.md#the-tools), [Docker](https://docs.docker.com/engine/install/), `make` and a C compiler such as `gcc`. Fork the repository. With your login instead of `ada`:

```bash
git clone https://github.com/ada/tsynapse.git tsynapse-source
cd tsynapse-source
git config user.email 1234567+ada@users.noreply.github.com   # yours, as below
pnpm install                                                 # a few minutes
pnpm server:db                                               # Postgres for the hub and the tests

git switch -c fix/battery
pnpm map battery                                             # where a part lives, and what to read
git commit -a -m "fix(devices): show the battery of a phone that sleeps" \
  -m "It was hidden after a minute, although the last value is still right."
pnpm verify --quick                                          # looks at what is committed
git push -u origin fix/battery
```

- **A commit says why.** The title has the form `type(scope): what is right now`. One to three sentences below it say what was wrong, and why you solved it this way. A `fix`, `perf`, `refactor` or `revert` without them is refused.
- **The address in your commits** stays public, so a commit takes only a masked one. GitHub shows yours in its settings, under Emails.
- **`pnpm verify --quick` is the only check you need.** It runs what your change touches. The first run builds its tools: 4 minutes for the app and 11 for the server on a computer with 4 processors and 8 GB. Later ones take 2 to 4 minutes.
- **A command that lacks a tool** says so before it starts.
- **To see your change,** [start the hub and the app](README.md#try-it-on-one-computer). `pnpm look devices` takes pictures of a page with example data and needs Google Chrome.

## Where things are

| I want to change | Start here |
| --- | --- |
| a screen of the app | `apps/mobile/src/features` |
| a shared component | `packages/ui/src`, and [components.md](docs/components.md) |
| the hub | `server/internal`, one folder for each feature |
| what a computer does | `server/internal/node` |
| the desktop app | [apps/desktop](apps/desktop/README.md), needs [Rust](https://rustup.rs) |
| the Android services | `apps/mobile/modules/tsynapse-native/android`, needs the [Android SDK and Java](docs/setup.md#the-android-app) |
| installation and releases | `deploy` |

**What is generated:** `pnpm generate` after a change of an `api.go` or a `queries.sql`, `pnpm texts` after a change of a text in the app.

## What fits

- **The code has no comments.** That is a choice of this project, not a judgement of your code. The reason is in the body of the commit, and `pnpm reason <file>:<line>` finds it. [decisions.md](docs/decisions.md) has the choices that somebody could undo by mistake and do harm.
- **Do not switch off a check,** for example with `eslint-disable`, `nolint` or `@ts-ignore`.
- **A text that people read** is in English and Mongolian. You need no Mongolian: write the English twice, and say so in the pull request. The app has its texts in `apps/mobile/src/language/mn.po`, the hub its answers in `server/internal/wording/mongolian-answers.json`.
- **Nothing real in code, tests, pictures and issues:** no devices, logins or keys. Use `me@example.com`, `hub.example.ts.net` and `100.64.0.1`. `pnpm check:private <file>` scans a text.
- **You may use a coding agent.** You are responsible for the result, so review it first. [AGENTS.md](AGENTS.md) has all rules, for people too.

[docs/architecture.md](docs/architecture.md) and [docs/security.md](docs/security.md) explain how it all works. Contributions are licensed under the [MIT license](LICENSE).
