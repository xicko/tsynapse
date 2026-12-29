# Foundations

What would let a stranger in, make a check lie or break an update of a library when somebody changed it by mistake. The shape of the whole is in [architecture.md](../architecture.md).

| Decision | Why |
| --- | --- |
| Who calls comes from Tailscale `WhoIs` on the address of the connection, never from a header | Any client can forge `X-Forwarded-For` |
| The hub turns off `jit` on its connections | Postgres never analyzes a table with fewer than 50 changes. It guessed millions of rows for a dozen devices, and compiled that query for half a second on each call |
| The web files have a hash of their content as `ETag` and no date | A date says that an older version is not newer, so after `hub.sh back` a browser kept the newer app |
| `pnpm verify` takes no result from the caches of Go and Turborepo | `lint` of the app does not count the types of another package, and Go does not see Postgres |
| Only a folder that can be made again completely is marked with `markAsCache` | tsynapse deletes a finished worktree with everything in such a folder |
| Private words are found by a script of our own beside `gitleaks`. Their list lies outside of Git and is never printed | `gitleaks` reads no commit message and no pull request, takes its rules from the repository, and prints what it found |
| Dependabot leaves out React, React Native and the packages around it, and Tamagui | Expo names one version of each. Tamagui works only when all its packages have the same version, and two have a patch |
| Reanimated (4.8.1) and its worklets (0.14.3) are newer than the ones that Expo 58 names, and `expo.install.exclude` keeps them | The older ones (4.7.1) ask for the next picture forever, also when nothing moves. The entry goes with the Expo that names these or newer ones |
| The crate `windows` stays at the version that Tauri uses, and the types of Node at the oldest Node that we allow | A second `windows` would put the whole Windows API into the app twice. Newer types offer functions that Node 24 does not have |
| The table `tsync_imports` stays, although nothing reads it | A release of 25 December 2026 deletes old entries from it. It can go when that version is no longer served, see [versions.md](../versions.md#removing) |
