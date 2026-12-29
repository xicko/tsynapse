# Installation and releases

How a commit becomes a release, and how a release gets onto the computer of the hub. The steps for you are in [setup.md](../docs/setup.md) and [updates.md](../docs/updates.md). How it works inside is in [operation.md](../docs/architecture/operation.md).

```bash
pnpm release                            # an archive in deploy/dist
pnpm release:keys                       # the keys that may sign your releases
node --test "deploy/**/*.test.mjs"      # two of them need Docker, the others a made-up one
```

| Path | What |
| --- | --- |
| `hub.sh` | installs, updates, saves and removes the hub. The only script here that somebody starts |
| `backups.sh`, `image.sh`, `macos.sh` | functions of `hub.sh`, which reads them at its start |
| `compose.yml` | the containers: the database, the hub, and `once` for a single command such as a backup |
| `image.conf` | the settings of the image, one `docker import --change` for each line. There is no Dockerfile |
| `release/build.mjs` | `pnpm release`. The other files there are one step or one app each |
| `testing` | a made-up Docker, a made-up disk and a folder that plays the computer |

`install.sh` in the root of the repository installs from GitHub instead: it downloads a published release, checks its signature and then installs the hub or adds a computer, see [security.md](../docs/security.md#the-command-from-github).
