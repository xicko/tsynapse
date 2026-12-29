<div align="center">

# tsynapse ✧\*:･ﾟ

**your devices, one nervous system.**

control your phones and computers from one app, over [tailscale](https://tailscale.com).
self-hosted, made for one person.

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

## features

**devices**

- see what's online, battery levels, and whether a device is at home.
- wake, sleep, restart, shut down or lock a computer (macs only wake, sleep and lock).
- get told about a full disk, a power cut or a computer that went quiet.

**coding agents**

- run [claude code](https://code.claude.com) and [codex](https://openai.com/codex/) on your own computers, with your own subscription.
- follow the work live, approve commands and review the diff from your phone.
- message an agent while its computer is off. it gets the message when it's back.
- schedule a prompt for the night, set a goal, or hand the task to the other agent when a usage limit hits.
- ask for a fingerprint before dangerous commands like `sudo` or `rm -rf ~`.
- one agent in one chat is the default. for bigger work, it can manage others across your computers.

**notifications**

- your android and windows notifications on every device. dismiss one, and it's gone everywhere.
- login codes get a copy button. android 15+ needs one command for that, the app shows it.
- reply to a chat from another device.
- block an app, one kind of its notifications, or a word.

**files**

- send from the share sheet, the app or a script. it goes straight to the other computer when both are online.
- transfers resume after a lost connection or a restart.
- sync folders between computers, built on [syncthing](https://syncthing.net). replaced files are kept for 30 days.

**terminals**

- a real shell on any computer, from your phone or browser.
- it runs in tmux on macOS and linux, so it's still there after a lost connection.
- get a message when a long command is done.

**android control**

- see and control the screen over `adb`, no root needed.
- unlock it, open apps or run `adb` commands.
- let an agent install and try your android app on a spare phone.

**automation**

- rules: "when this happens, do that". for example, wake the pc when your phone gets home.
- reminders, health checks and commands on a schedule.
- nfc tags that start a rule, a command or an agent.

**and the basics**

- a shared clipboard with pinned texts, and a chat between your devices.
- nightly backups, with a copy on another computer if you want.
- updates signed with your own key.

---

## who it's for

**good fit**: you own several phones and computers, build things on them, and want to keep an eye on them while you're out.

**skip it if**:

- you have one laptop and one phone.
- you need it for a team. everyone you let in can do nearly everything.
- you don't want tailscale, or have no linux machine that's always on.

## why

i own too many devices. it's a problem i made for myself, so i built the solution.

---

## platform support

| platform | status | limits |
| :--- | :--- | :--- |
| **android** | used daily | no play store, you build it with your hub |
| **macOS** 12+ | used daily on apple silicon, tested on intel with macOS 12 | can't share its notifications, or be restarted or shut down remotely |
| **windows** 10+ | tested | shells end when `tsyn` restarts |
| **linux** | hub and computers used daily, desktop app untested | the desktop app shares the clipboard on x11 only |
| **iphone** | untested | web app only, push through [bark](https://github.com/Finb/Bark) |

the desktop apps aren't signed by a known publisher, so macOS and windows may warn you.

---

## try it on one computer

works on linux or macOS. you need git, [go](https://go.dev/dl/) 1.27, [node.js](https://nodejs.org) 24, [pnpm](https://pnpm.io), [docker](https://docs.docker.com/engine/install/) and `make`.

```bash
git clone https://github.com/xicko/tsynapse.git tsynapse-source
cd tsynapse-source
pnpm install
pnpm server:db     # postgres in docker
pnpm server:hub    # the hub, keeps running
```

in a second terminal, same folder:

```bash
pnpm --filter @tsynapse/mobile web
```

open `http://localhost:8081` and enter `http://127.0.0.1:7420` as the hub address. files, chat, schedules and settings work. terminals, agents and notifications need the full install.

this hub only listens on your computer, and trusts every program on it.

to stop, press ctrl+c in both, then run `docker compose -f server/compose.dev.yml down`. add `--volumes` to delete the data too.

---

## install

> [!WARNING]
> everyone you let in can read most of what the hub stores and run commands on your devices. start with only your own login and one computer without sensitive data. read [the risks](#the-risks) first.

you need tailscale on every device, and one linux computer that's always on, with docker 25+ and the compose plugin.

there are no downloads yet, so you build it yourself on linux or macOS. same tools as above, about 8 GB of free space, and the android sdk if you want the android app.

1. **build a release**, about 15 minutes the first time

   ```bash
   git clone https://github.com/xicko/tsynapse.git tsynapse-source
   cd tsynapse-source
   pnpm install
   pnpm release
   ```

   this also creates your signing keys in `~/.tsynapse-release`. back that folder up.

2. **install the hub**. copy the archive to the always-on computer and use the name that the build printed

   ```bash
   archive=tsynapse-2026-12-27-0123456789ab.tar.gz
   tar -xzf "$archive"
   "./${archive%.tar.gz}/hub.sh" install
   ```

3. **open the address it prints**, then

   - add a computer: **devices**, the plus
   - get the android app: **settings > this browser > get the Android app**
   - connect a phone: **settings > hub > connect another device**

more: [setup](docs/setup.md), [computers](docs/computers.md), [updates](docs/updates.md), [backups](docs/backups.md), [troubleshooting](docs/troubleshooting.md).

---

## the risks

it connects all your devices, so whoever gets into one may reach the others. terminals and agents stay off on a computer until you turn them on there. full details in [docs/security.md](docs/security.md).

| risk | what can happen | what helps |
| :--- | :--- | :--- |
| **your tailscale login** | whoever has it, or holds your unlocked phone, can do nearly everything you can | turn on 2fa and the app lock. if you lose a phone, take its access away from another device and remove it from tailscale |
| **terminals** | a shell can do everything your user can | enable them only where you need them |
| **coding agents** | a web page or a package can trick them into running bad commands | keep the `ask` policy, and use folders you can restore |
| **your data** | the hub can read your notifications, login codes, chat and files. so can whoever controls that computer | host it yourself on a computer you trust, and block apps you don't want stored |
| **backups** | they aren't encrypted | encrypt the disk they're on |
| **other services** | google, apple, bark or ntfy can read push messages. anthropic or openai get what your agents read | both are optional |
| **phone control** | a computer paired over `adb` can see and use the phone | remove the pairing on the phone when you're done |

> [!NOTE]
> young project, one maintainer, no outside audit. expect bugs.

---

## development

[CONTRIBUTING.md](CONTRIBUTING.md) for the workflow, [docs/architecture.md](docs/architecture.md) for how it works. found a security hole? [report it privately](SECURITY.md).

## license

[MIT](LICENSE). the font, the logos, the server part of scrcpy and the snapshot helper of agent-device [have their own licenses](THIRD_PARTY.md). not affiliated with tailscale, anthropic, openai or google.
