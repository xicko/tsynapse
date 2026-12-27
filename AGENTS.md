# tsynapse

A self-hosted hub, mobile app and desktop app for every device on one person's tailnet.

These are the rules for everybody who changes the code, people and coding agents.

Read [docs/architecture.md](docs/architecture.md) first, then [docs/decisions.md](docs/decisions.md). Realtime work also needs [docs/realtime.md](docs/realtime.md), anything that reaches a device needs [docs/security.md](docs/security.md), and anything for coding agents [docs/security-of-agents.md](docs/security-of-agents.md).

## Layout

| Path | What |
|---|---|
| `server/` | the Go module. One binary, `tsyn`, with `hub` and `node` modes |
| `server/internal/<feature>/` | one feature: `api.go` (contract), `service.go`, `queries.sql`, `store/` (generated), tests |
| `packages/api/` | the OpenAPI document and the TypeScript client generated from it |
| `packages/ui/` | the theme, fonts and shared components of the apps |
| `apps/mobile/` | the Expo app: Android, iOS and the web export |
| `apps/desktop/` | the Tauri shell around the web export, with `tsyn node` as a sidecar |
| `scripts/` | the checks of the repository. `verify/plan.mjs` lists what `pnpm verify` runs |
| `deploy/` | Docker Compose and deployment settings |
| `docs/` | what stays true: how the parts work, what is protected, why something was chosen. No plans and no measurements of one day |

## Commands

Run from the root.

```bash
pnpm install
pnpm map <word>       # where a part lives: hub, routes, node, app, pages, document. Without a word all parts
pnpm check            # everything CI runs that needs no database
pnpm server:db        # Postgres for development on 127.0.0.1:54820, and for tests in memory on 54821
pnpm server:test      # Go tests, with the race detector
pnpm server:hub       # the hub on 127.0.0.1:7420 with the development identity
pnpm generate         # sqlc, the OpenAPI document, the link of the nodes and the TypeScript client
pnpm check:contract   # whether the last release still works with both contracts
pnpm check:last-release # runs the last release beside this version, once on main before a release
pnpm verify --quick   # what your change touches
pnpm look <page>      # opens a page of the app with made-up data, takes pictures into .look/, says what is wrong
pnpm merge <number>   # the only way into main: joins the newest main, checks that tree, merges it
pnpm verify --all     # everything the workflows run, once on main before a release
pnpm reason <file>:<line> # why a line is as it is: its commit, its pull request, later repairs
```

## Verify

`pnpm verify --quick` is the check for a pull request. It compares the branch with `origin/main` and ends with `QUICK CHECK PASSED`, the tested tree and the names of the parts it left out. It runs:

- **always** the rules for commits, comments, file sizes and format, and the search for secrets,
- **for the server** the linter, also for the files of macOS and Windows, a build for both, and the tests of the Go packages you changed,
- **for the apps** lint of the changed files, also of those in `scripts` and `deploy`, the types of the app, and the tests that import a changed file and lie in the same folder,
- **for the contract** `pnpm generate`, which must not change a file, after any change in `server/` or `packages/api/`,
- **for shell scripts, PowerShell and the workflows** their linters, when such a file is touched,
- the tests of scripts, deployment, Rust and Kotlin, when those are touched. The rules are in `scripts/verify/quick.mjs`.

`pnpm verify --all` runs the commands of `.github/workflows`. It runs once on `main` before a release. It ends with `VERIFY PASSED` and the tested tree, or with `VERIFY FAILED` and the reason.

For both:

- **The output** of each check stays in `.verify/`.
- **A server test that failed** runs once more alone. When it passes then, the last line names it as failed by chance. Write that name in the pull request. A second failure or a data race is a failure.
- **They need** Go, Google Chrome, Postgres from `pnpm server:db` and a connection to GitHub and Expo. A check that cannot run is a failure.
- **They refuse** files that are not committed, source files that Git ignores, files marked `skip-worktree` or `assume-unchanged`, and a branch that lacks commits of `origin/main`. For a stacked pull request, name the branch below: `pnpm verify --base origin/<branch>`.
- **The desktop app and the Kotlin tests** need Rust, and the Android SDK with Java 17. Without `--all` and `--quick` they run when the change touches the paths in `desktop.yml` or `android.yml`.
- **The linter for PowerShell** needs Docker and runs the same way, for the paths in `powershell.yml`. It downloads an image of about 350 MB and removes it afterwards.
- **Two quick checks at a time on a computer,** each with half of it. A small computer runs one. A check without `--quick` runs alone. The others wait, and who waited longest is next. Builds with Rust or Gradle run one at a time. Ports 17429 to 17434 on loopback keep the runs apart.
- **App tests of agents take turns,** with two helpers each and two runs at a time on a computer, also when Jest is started by hand. The others wait and say so. Inside of `tsyn heavy` they have their turn already and do not wait again. `packages/ui/jest/in-turn.js` does it wherever `AGENT_SESSION_ID` is set. People and GitHub are not limited.
- **On a computer in use,** `--gentle` runs a check without `--quick` with half of the computer, too.
- **To add or change a check,** edit the workflow and `scripts/verify/plan.mjs`. A test compares them.
- **It does not cover** the title of a pull request, which `node scripts/check-commit.mjs --title "<title>"` checks, and the other systems: a computer compiles the server for all of them but tests it only on its own, and builds the desktop app only for itself. The linter also reads only the files of its own system.

## Words for strangers

**Every commit, pull request, issue and document is written as if a stranger read it:** neutral and generic, with nothing about the habits, devices, places, accounts or people of anybody who uses or builds this. Notes for one computer or one person go into a file such as `notes.local.md`, which Git ignores.

- The hooks and `pnpm merge` look for private words in changed lines, messages, pull requests and the issues that they name. **Before you send an issue or a comment,** run `pnpm check:private <file>` on its text.
- The real names to look for stand in `~/.config/private-words.txt` on each computer, one on each line, and never in the repository.

## Code

- **No comments.** Not in code, SQL, YAML, shell, styles, markup or settings files. They go stale and mislead later work. Tool directives (`//go:build`, `//go:embed`, `-- +goose`, `-- name:`, shebangs) are allowed. `pnpm check:comments` fails on anything else. The reason for a change goes in the commit body, the pull request or `docs/`. If code needs explaining, rename or split it.
- **Documents hold what the code cannot show:** how the parts fit together, why something is as it is, what must stay safe, and how to operate it. What a function does, with its steps and numbers, stays in the code and its tests.
- **A document changes with a part, a promise, a reason or a step for the owner,** not with each behaviour. Shorten a page before you add a paragraph.
- **Libraries first.** Do not write by hand what a well-known, maintained library already does. Use what the repository has: TanStack Query for server state, Zustand for client state, Expo Router, Tamagui, Reanimated, Gesture Handler, Huma, sqlc, goose and pgx. For something new, look for the usual library before writing code, and check its license, its last release, its size and that it runs on Safari 15.6 and macOS 12. Own code for a solved problem needs a row in [docs/decisions](docs/decisions.md) that names the library and what it cannot do.
- **Standards first.** Where a published standard fits, follow it instead of inventing a format or a protocol.
- **No suppressions.** Fix the finding instead of adding `nolint`, `eslint-disable`, `@ts-ignore`, `any`, `@SuppressLint`, `#[allow]` or a cast through `never` or `unknown`. `scripts/suppressions.mjs` counts the few of today, and its numbers only go down.
- **No god files.** A source file stays under 500 lines. Split by responsibility.
- **Names over abbreviations.** `deviceID`, not `did`. Never build a name from another project or person.
- **Errors carry context** and are handled once. Never log and return the same error.
- **Never log** a PIN, password, token, notification body, shell input or agent prompt.

## Convenience

**A feature works without setup.** Addresses, ports, hubs, network cards, programs, folders and devices are found by the app, the node or the hub, never asked for first. This holds for every new feature:

- **Find it, then offer it.** Look at what is already known: Tailscale, the node, ADB, the network beside a device, and what was used before. Ask only for what cannot be found.
- **The found value is used right away** and says where it comes from. A value typed by hand always wins and can be taken back.
- **It repairs itself.** When an address, a port or a network changes, it is found again without a press.
- **The default is the useful choice.** A switch exists for what costs money, battery or privacy, or reaches further into a device.
- **Convenience never weakens** a check in [docs/security.md](docs/security.md) or [docs/security-of-agents.md](docs/security-of-agents.md).

## Server

- **REST is the source of truth.** Every route lives under `/api/v1`, is registered with Huma and appears in the OpenAPI document. A breaking change gets a new version, never an edit to v1. Older apps and nodes are served for 90 days, see [docs/versions.md](docs/versions.md).
- **Contract first.** `api.go` defines the operations and types. Changing it means running `pnpm generate`, committing the result, and `pnpm check:contract`. The messages between a node and the hub have a contract too, in `server/internal/linkcontract`.
- **Errors are RFC 9457 problem details**, through `huma.Error4xx` helpers.
- **Lists use cursors**: `limit` and `cursor` in, `items` and `nextCursor` out.
- **Timestamps are RFC 3339 in UTC.** IDs are UUIDv7, except Tailscale's own device ids.
- **The caller is whoever Tailscale says it is.** Take it from `identity.FromContext`. Never trust a forwarding header, a body field or a query parameter for identity.
- **The schema changes only through migrations** in `server/internal/database/migrations`, named `<timestamp>_<feature>_<what>.sql`. Never edit a migration that is on `main`. When the version before cannot run after it, because it drops, renames or tightens something, it also has `INSERT INTO breaking_migrations (version) VALUES (<its own timestamp>);`. A test finds the usual cases. Better: add now, and drop when no served version needs it any more.
- **SQL goes through sqlc.** Queries live in the feature's `queries.sql`.
- **A feature package imports no other feature package.** It takes a small interface from `internal/core` instead, and `internal/hub` wires them.
- **Tests run against real Postgres** through `databasetest.New(t)`. External services sit behind an interface with a fake.
- **Go by hand gets `-trimpath`,** as `make` and `pnpm verify` give it. Without it each worktree compiles everything again and adds a copy of its own to the cache. `go env -w GOFLAGS=-trimpath` sets it once for a computer.
- **A script that fills a folder which Git ignores marks it** with `markAsCache` from `scripts/mark-cache.mjs`, when everything in it can be made again. Without the mark, a finished worktree with such a folder is kept. So put nothing of your own into a marked folder.
- **Tests run in parallel** with `t.Parallel()`. A test that needs its own `HOME`, `PATH` or other environment begins with `if apart.Ran(t) { return }` and runs in a process of its own.

## Apps

- Expo changes every release. Read the version in `apps/mobile/package.json` and use the matching docs at `https://docs.expo.dev/versions/v<major>.0.0/`.
- Install native packages with `npx expo install`, never `pnpm add`.
- All server access goes through `@tsynapse/api`. No hand-written `fetch` calls to the hub.
- Server state lives in TanStack Query, client state in Zustand. A socket event only updates or invalidates a query that already has a REST source.
- **Before you add something that can be seen,** read [docs/architecture/places.md](docs/architecture/places.md): which page has the job already, and which kind of part it is.
- Every screen handles loading, empty, error and offline.
- **On a rooted phone the Android app works with root.** Where root does something faster, more reliably or without a dialog, that is the way it goes, after one yes from the owner for all of it. Every such feature also has a way without root, for the other phones. A root command is fixed in the app: no text from the hub, a push message, a web page or an agent becomes part of one, except values that were checked. Root never changes other apps, other Magisk modules, partitions or SELinux. See [docs/security.md](docs/security.md#root-on-android).
- Touch targets are at least 44 pt. Text meets WCAG 2.2 AA contrast.
- A shared component follows [docs/components.md](docs/components.md): where it lives, its states, its look and its example in the gallery.
- Everything in the JavaScript bundle is public: no secrets, tokens or private addresses.

## Git

- **Commits:** `type(scope): concise message`, at most 100 characters after the colon. Types: `feat`, `fix`, `refactor`, `perf`, `docs`, `test`, `chore`, `build`, `ci`, `style`, `revert`. The body says in one to three sentences what was wrong and why it is done this way. `fix`, `perf`, `refactor` and `revert` need one.
- **Keys,** alone in the last paragraph of a commit, and no others: `Refs: #12`, `Fixes: <commit that brought the fault>`, and `Upstream: <link>` for a cause outside, where other projects write a comment.
- **The address** of a commit is the masked one of GitHub.
- **No attribution trail.** No `Co-Authored-By` and no "Generated with" lines, in commits or pull requests.
- **Branches:** `type/short-kebab-name`.
- **One logical change per commit.** Merge commits only, never squash or rebase a merged branch.
- **Stacked pull requests** each pass `pnpm verify --quick` on their own, target the branch below, and say so in the first line: `Stacked on #N.`

## Pull requests

**A pull request is merged only with `pnpm merge <number>`.** It joins the change with the newest `main` in a folder of its own, `.worktrees/merge`, runs the check on that tree and merges exactly this. When only words, tests or styles changed, that is `pnpm verify --static`, the quick check without its tests. Everything else gets `--quick`. Both flags can be given by hand, and `--only-check` tries it without a merge. The last line names what was left out. After the merge it removes the local branch, unless a worktree has it checked out: an agent that rests goes on in that folder with the next message. GitHub Actions runs no jobs here for now, so nothing else checks it. **A release is made only from a commit of `main` on which `pnpm verify --all` passed.**

- **A failing test outside your change** does not hold you up. Run it once more alone. When it passes, write its name in the pull request and go on.
- **Write tests for what can really break:** rules, data, security, a race. Not for every line and every look.
- **Keep pull requests small** and useful on their own, so that they get in early.

Title in commit form. Body in this order:

- **Why:** one or two sentences.
- **Ideas weighed:** only when there was a real choice.
- **Where it belongs:** only when something new can be seen. The questions are in the template.
- **Change:** short bullets.
- **Checked:** what was actually run, and where.
- **Not checked:** said plainly.
- `Closes: #N` or `Refs: #N` as the last paragraph. With the colon Git reads it, too.

`pnpm merge` writes this text into the merge commit, where `git log` finds it.

## Issues

Title in plain words. Body: **Now**, **Want**, **Where**, **Done when** (testable), **Source**.
