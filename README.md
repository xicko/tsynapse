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

## what it's good for

- **leave your desk, not your work.** start [claude code](https://code.claude.com) or [codex](https://openai.com/codex/) on your own computer and walk away. your phone shows what it's doing and asks when it needs you.
- **get to any desktop in one tap.** tap a windows pc or a mac, and its screen opens in your RDP or VNC app. no address to look up, and if it's asleep, it gets woken up first. tsynapse doesn't do the remote desktop itself, it gets you there.
- **put every computer to work.** give one agent a big job, and it can split it between agents on all your computers. you only talk to one.
- **stop hunting for the phone with the sim.** login codes and notifications from your android phones show up on the device in your hand. copy the code, dismiss it once, and it's gone everywhere.
- **fix it from the couch.** open a real terminal on any computer from your phone. close the app, come back later, and it's still running.
- **get a file across in seconds.** no cable, no cloud, no messaging yourself. big ones pick up where they stopped.
- **copy here, paste there.** copy a text or a screenshot on one device and paste it on another. pin the texts you use all the time. things that look like a password are held back.
- **have the same folder everywhere.** pick a folder on two computers and they keep each other up to date, straight between them. a deleted or replaced file stays around for 30 days, so a mistake isn't final.
- **use the phone in the drawer.** see and control an android phone from any screen, or let an agent test your app on it.
- **let things happen by themselves.** wake the pc when you get home, run a prompt at night, get told when a server goes quiet.

also in there: reminders, health checks, nightly backups and signed updates.

---

## who it's for

**good fit**: you own several phones and computers, build things on them, and want to keep an eye on them while you're out.

**skip it if**:

- you have one laptop and one phone.
- you need it for a team. everyone you let in can do nearly everything.
- you don't want tailscale, or have no linux machine that's always on.

## why

building for mobile, web or desktop means owning a bit of everything: a mac, a windows pc, a linux box, a few phones. each one is useful, but they don't work together. every device has its own files, its own notifications and its own way in, and a coding agent only sees the machine it runs on.

[tailscale](https://tailscale.com) already solves the hard part: it puts all of them on one private network, wherever they are. tsynapse builds on that and turns the network into one workspace.

an agent on one computer can use the others, build where there's room, and test on a real browser or phone. it works well next to tools like [argent](https://github.com/software-mansion/argent), [maestro](https://maestro.dev), [simslim](https://github.com/MobAI-App/simslim) and [apksim](https://github.com/aglose/apksim).

**fun fact:** most of tsynapse was built with tsynapse, using this exact flow. one agent handed out the work, others built it on several computers and tried it on a real phone, and the owner steered it all from a chat on another phone.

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

works on linux or macOS, with docker running. you need git, [go](https://go.dev/dl/) 1.27, [node.js](https://nodejs.org) 24, [pnpm](https://pnpm.io), [docker](https://docs.docker.com/engine/install/) and `make`.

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

- **a new computer offers its battery level, Wake-on-LAN, sleep and shutdown, and `adb`.** shells, agents, received files, synced folders, the file explorer and shared notifications are off until you enable them there. `adb`, shells, agents, synced folders and the file explorer also need your approval on your phone.
- **an agent runs with the permissions of your user** on that computer, and with your own subscription. the folder that you choose limits where it starts, not what an approved command can reach.
- **the hub collects private things:** notifications with one-time codes, your chat, your sessions with agents. backups are not encrypted.
- **start small:** only your own login, a computer without sensitive data, and only what you need. [docs/security.md](docs/security.md) says who can do what, and what is not protected.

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
