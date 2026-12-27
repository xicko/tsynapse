<div align="center">

# tsynapse ✧\*:･ﾟ

**your devices, one nervous system.**

for one person with several phones and computers on a [tailscale](https://tailscale.com) network.
see them all in one app, move files and notifications between them, open a terminal on any computer from the phone,
and let coding agents work there while you are out. one small server of your own keeps it together: no account, no cloud.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/pictures/devices-dark.webp" />
  <img src="docs/pictures/devices-light.webp" width="19%" alt="the list of devices with their batteries" />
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

- **devices**: who is online and how full the batteries are. wake a computer, put it to sleep or lock it.
- **notifications**: what arrives on your android phone shows on your other devices, with a button for one-time codes. read it once, and it is gone everywhere.
- **files**: send files and folders from the share sheet, the app or a script. they go straight to a computer that is on, and go on after an interruption.
- **terminals**: a shell on every computer, also from the phone. it stays open when the connection breaks.
- **coding agents**: run [claude code](https://code.claude.com) and [codex](https://openai.com/codex/) on your own computers from anywhere. watch them, answer when they ask, look through the changes, plan work for the night.
- **android control**: see and touch the screen of a phone, unlock it, open apps and run `adb` commands. nothing needs root.
- **the small things**: a chat between your devices, a shared clipboard, folders that stay equal, reminders and health checks, a message when a long command has ended.
- **it looks after itself**: a backup every night with a copy on another computer, signed updates, and a list of what needs your attention.

## what works where

this is a young project, and most of it was tried by one person.

| | what you get | what does not work |
| :--- | :--- | :--- |
| **android**<br>used every day | an app with everything above, also in the background | it is not in the play store, you build it with your hub |
| **iphone**<br>not tried yet | made for it: the web app in safari, and push messages through the free app [bark](https://github.com/Finb/Bark) | there is no app yet. so nothing runs in the background, and it does not hand over its own notifications |
| **macos** 12 and newer<br>every day on apple silicon, only built for intel and macos 12 | terminals, agents and files on the mac, and a desktop app | macos lets no app read the notifications of others. it can sleep and lock, but not shut down from afar |
| **windows** 10 and newer<br>tried | the same, and it hands over its notifications | a shell does not outlive a restart of `tsyn`, because there is no tmux. a new version of the desktop app takes one press |
| **linux**<br>hub and computers every day, the desktop app only built | the hub itself, and everything for a computer | the desktop app shares the clipboard only with x11, and its updates take one press |

the desktop apps have no certificate, so macos and windows warn before the first start.

---

## the way in

you need [tailscale](https://tailscale.com/download) on every device, and one linux computer that is always on, with [docker](https://docs.docker.com/engine/install/) 25 or newer and the compose plugin.

there are no finished downloads yet, so you build a release once, on any linux computer or mac with git, [go](https://go.dev/dl/) 1.27, [node.js](https://nodejs.org) 24, [pnpm](https://pnpm.io) and about 8 gb of free disk. with the android sdk the android app is in it too.

```bash
git clone https://github.com/xicko/tsynapse.git tsynapse-source
cd tsynapse-source
pnpm install
pnpm release
```

that makes one file. the first time takes about a quarter of an hour, and it also makes the keys that sign your releases, in `~/.tsynapse-release`. keep a copy of that folder in a safe place.

copy the file to the computer that becomes the hub, and there:

```bash
tar -xzf tsynapse-*.tar.gz
tsynapse-*/hub.sh install
```

it prints the address of your hub. open it in a browser on any device. there you find

1. **devices**, where the plus shows the one command that adds a computer,
2. **settings > this browser > get the android app**, when it is in your release, and
3. **settings > hub > connect another device**, with a code to scan that connects the phone.

[docs/setup.md](docs/setup.md) has the details: what a computer may do, push messages, updates, backups, moving to a new server and removing everything again.

---

## good to know

> [!WARNING]
> tsynapse is made for **one person**. everybody whose login you allow can run commands on all devices that you connect. read [docs/security.md](docs/security.md) before you let somebody else in.

- **shells, agents, received files and mirrored notifications are off** on every computer until you turn them on there. shells and agents also need a yes on your phone.
- **coding agents use your own subscription** and run with your account on that computer.
- tsynapse is not made or approved by tailscale, anthropic, openai or google.

## development

with docker and `make` on your computer:

```bash
pnpm install
pnpm server:db                        # postgres for development and tests, in docker
pnpm server:hub                       # a hub on this computer only
pnpm --filter @tsynapse/mobile web    # the app in the browser. its hub is http://127.0.0.1:7420
```

[docs/architecture.md](docs/architecture.md) shows how it is built, and [CONTRIBUTING.md](CONTRIBUTING.md) has the rest. found a hole? please report it [in private](SECURITY.md).

## license

[MIT](LICENSE). the font, the logos, the server part of scrcpy and the snapshot helper of agent-device [belong to others](THIRD_PARTY.md).
