<div align="center">

# tsynapse ✧\*:･ﾟ

**your devices, one nervous system.**

for one person with several phones and computers on a [Tailscale](https://tailscale.com) network.
see all of them in one app, share files and notifications between them, open a terminal on any computer from the phone,
and let coding agents work there while you are out. it runs on one small server of your own: no account, no cloud.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/pictures/devices-dark.webp" />
  <img src="docs/pictures/devices-light.webp" width="19%" alt="the list of devices with their battery levels" />
</picture>
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/pictures/agent-dark.webp" />
  <img src="docs/pictures/agent-light.webp" width="19%" alt="a coding agent that asks before it adds a package" />
</picture>
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/pictures/notifications-dark.webp" />
  <img src="docs/pictures/notifications-light.webp" width="19%" alt="notifications of all devices in one list" />
</picture>
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/pictures/terminal-dark.webp" />
  <img src="docs/pictures/terminal-light.webp" width="19%" alt="a terminal of a computer on the phone" />
</picture>
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/pictures/files-dark.webp" />
  <img src="docs/pictures/files-light.webp" width="19%" alt="files that were sent between devices" />
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/pictures/desktop-dark.webp" />
  <img src="docs/pictures/desktop-light.webp" width="97%" alt="projects of coding agents in a wide window" />
</picture>

[![License: MIT](https://img.shields.io/badge/license-MIT-green?style=flat-square)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white&style=flat-square)](https://go.dev/)
[![Expo](https://img.shields.io/badge/Expo-58-000020?logo=expo&logoColor=white&style=flat-square)](https://expo.dev/)
[![Tauri](https://img.shields.io/badge/Tauri-2-24C8DB?logo=tauri&logoColor=white&style=flat-square)](https://tauri.app/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-18-4169E1?logo=postgresql&logoColor=white&style=flat-square)](https://www.postgresql.org/)

</div>

---

## what it does

- **devices**: online status and battery levels. wake a computer, put it to sleep or lock it.
- **notifications**: the notifications of your Android phone appear on your other devices, with a button to copy one-time codes. dismiss one, and it is gone everywhere.
- **files**: send files and folders from the share sheet, the app or a script. transfers go directly to a computer that is online, and resume after an interruption.
- **terminals**: a shell on every computer, also from the phone. it survives a lost connection.
- **coding agents**: run [Claude Code](https://code.claude.com) and [Codex](https://openai.com/codex/) on your own computers from anywhere. follow their work, answer their requests, review the changes and schedule prompts for the night.
- **Android control**: see and control the screen of a phone, unlock it, open apps and run `adb` commands. no root required.
- **and more**: a chat between your devices, a shared clipboard, folder synchronization, reminders, health checks, and a notification when a long command has finished.
- **maintenance**: nightly backups with a copy on another computer, signed updates, and a list of problems that need your attention.

## what works where

this is a young project, and most of it was tried by one person.

| | what you get | what does not work |
| :--- | :--- | :--- |
| **Android**<br>used every day | all features above, also in the background | it is not in the Play Store, you build it together with your hub |
| **iPhone**<br>not tried yet | the web app in Safari, and push messages through the free app [Bark](https://github.com/Finb/Bark) | there is no native app yet, so nothing runs in the background, and the iPhone does not share its own notifications |
| **macOS** 12 and newer<br>every day on Apple silicon, only built for Intel and macOS 12 | terminals, agents and files on the Mac, and a desktop app | macOS lets no app read the notifications of other apps. remote sleep and lock work, remote shutdown does not |
| **Windows** 10 and newer<br>tried | the same, and it shares its notifications | shells end when `tsyn` restarts, because there is no tmux. updates of the desktop app need one click |
| **Linux**<br>hub and computers every day, the desktop app only built | the hub itself, and all features for a computer | the desktop app shares the clipboard only on X11, and its updates need one click |

the desktop apps are not signed by a known publisher, so macOS and Windows warn before the first start.

---

## installation

you need [Tailscale](https://tailscale.com/download) on every device, and one Linux computer that is always on, with [Docker](https://docs.docker.com/engine/install/) 25 or newer and the Compose plugin.

there are no prebuilt downloads yet, so you build a release yourself, on any Linux computer or Mac with Git, [Go](https://go.dev/dl/) 1.27, [Node.js](https://nodejs.org) 24, [pnpm](https://pnpm.io) and about 8 GB of free disk space. with the Android SDK it includes the Android app.

```bash
git clone https://github.com/xicko/tsynapse.git tsynapse-source
cd tsynapse-source
pnpm install
pnpm release
```

this creates one archive. the first build takes about 15 minutes, and it also creates the signing keys of your releases in `~/.tsynapse-release`. keep a backup of that folder in a safe place.

copy the archive to the computer that will run the hub, and install it there:

```bash
tar -xzf tsynapse-*.tar.gz
tsynapse-*/hub.sh install
```

it prints the address of your hub. open it in a browser on any device. there you find

1. **devices**, where the plus shows the command that adds a computer,
2. **settings > this browser > get the Android app**, when your release includes it, and
3. **settings > hub > connect another device**, with a QR code that connects the phone.

[docs/setup.md](docs/setup.md) covers the details: capabilities of a computer, push messages, updates, backups, moving to a new server and uninstalling.

---

## good to know

> [!WARNING]
> tsynapse is made for **one person**. everyone whose login you allow can run commands on all devices that you connect. read [docs/security.md](docs/security.md) before you give somebody else access.

- **shells, agents, received files and shared notifications are off** on every computer until you enable them there. shells and agents also need your approval on your phone.
- **coding agents use your own subscription** and run with the permissions of your user on that computer.
- tsynapse is not affiliated with or endorsed by Tailscale, Anthropic, OpenAI or Google.

## development

with Docker and `make` on your computer:

```bash
pnpm install
pnpm server:db                        # Postgres for development and tests, in Docker
pnpm server:hub                       # a hub on this computer only
pnpm --filter @tsynapse/mobile web    # the app in the browser. its hub is http://127.0.0.1:7420
```

[docs/architecture.md](docs/architecture.md) describes the architecture, and [CONTRIBUTING.md](CONTRIBUTING.md) the development workflow. found a vulnerability? please report it [privately](SECURITY.md).

## license

[MIT](LICENSE). the font, the logos, the server part of scrcpy and the snapshot helper of agent-device [have their own licenses](THIRD_PARTY.md).
