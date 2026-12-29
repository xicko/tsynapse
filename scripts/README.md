# Scripts of the repository

You start none of them by hand. `package.json` gives each one a name, and `pnpm verify --quick` picks those that your change needs.

| Command | What it does | Where |
| --- | --- | --- |
| `pnpm verify` | runs the checks that a change needs, or all of them with `--all` | `verify` |
| `pnpm merge` | checks a pull request together with the newest `main` and merges it. For maintainers | `merge` |
| `pnpm map` | shows the folders, routes, documents and decisions of a part | `map` |
| `pnpm reason` | shows the commit and the pull request behind a line | `reason` |
| `pnpm check:private` | looks for real addresses, devices and keys in a text | `private` |
| `pnpm check:contract` | compares the API, the link and the tables with the last release | `contract` |
| `pnpm check:last-release` | lets the last release and this one work together | `check-last-release.mjs` |
| `pnpm check:comments` | refuses comments and switched off checks | `comments.mjs`, `suppressions.mjs` |
| `pnpm check:size` | refuses files that are too long | `check-size.mjs` |
| `pnpm check:shell`, `pnpm check:powershell` | the usual linters for shell scripts and PowerShell | `check-shell.mjs`, `check-powershell.mjs` |

What has no command of its own:

| Path | What |
| --- | --- |
| `lint` | rules for ESLint that no package has. The tests `lint-*.test.mjs` show what each one refuses |
| `licenses` | collects the licenses of all libraries for the programs and the app |
| `need.mjs` | says which tool is missing before a command starts, such as Docker or Go |
| `check-shape.mjs` | refuses a feature of the server that imports another one, a migration that was changed after its release, and one whose number is not the next of its day |
| `check-commit.mjs` | the hook that reads the message of a commit |
| `check-program-size.mjs` | compares the size of `tsyn` with `server/program-sizes.json` |
| `documents.test.mjs`, `ways-in-documents.test.mjs` | look for files, commands and buttons in the documents that are not there |

Scripts that belong to one app are in its own folder, such as `apps/mobile/scripts`.
