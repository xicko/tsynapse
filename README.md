<div align="center">

# tsynapse ✧\*:･ﾟ

**your devices, one nervous system.**

a self-hosted hub, mobile app and desktop app for every phone and computer on your tailnet.

[![Go](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white&style=flat-square)](https://go.dev/)
[![Expo](https://img.shields.io/badge/Expo-58-000020?logo=expo&logoColor=white&style=flat-square)](https://expo.dev/)
[![React Native](https://img.shields.io/badge/React_Native-0.88-61DAFB?logo=react&logoColor=black&style=flat-square)](https://reactnative.dev/)
[![Tauri](https://img.shields.io/badge/Tauri-2-24C8DB?logo=tauri&logoColor=white&style=flat-square)](https://tauri.app/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-18-4169E1?logo=postgresql&logoColor=white&style=flat-square)](https://www.postgresql.org/)
[![Tailscale](https://img.shields.io/badge/Tailscale-networking-4B23D1?logo=tailscale&logoColor=white&style=flat-square)](https://tailscale.com/)
[![License: MIT](https://img.shields.io/badge/license-MIT-green?style=flat-square)](LICENSE)

<img src="docs/pictures/devices.webp" width="19%" alt="the list of devices with their batteries" />
<img src="docs/pictures/agent.webp" width="19%" alt="a coding agent that asks before it runs a command" />
<img src="docs/pictures/notifications.webp" width="19%" alt="notifications of all devices in one list" />
<img src="docs/pictures/terminal.webp" width="19%" alt="a terminal of a computer on the phone" />
<img src="docs/pictures/files.webp" width="19%" alt="files that were sent between devices" />

<img src="docs/pictures/desktop.webp" width="97%" alt="the projects of coding agents in the desktop app" />

</div>

---

you have a phone, a laptop, a computer under the desk and a server somewhere. [tailscale](https://tailscale.com) puts them into one private network. **tsynapse lets them work together:** one app shows them all, moves things between them and works on any of them from any other.

there are no accounts, no passwords and no cloud of ours. one small server of your own is the hub, and only your tailnet can reach it.

## features

- **devices**: who is online and how full the batteries are, with a message when one goes away or comes back. wake a computer, put it to sleep, restart or lock it.
- **notifications**: what arrives on your android phone shows on your other devices, with search, block rules and a button for one-time codes. read it once, and it is gone everywhere.
- **files**: send files and folders from the share sheet, the app or a script with `tsyn send`. they go straight to a computer that is on, and go on after an interruption. an android phone can send its new screenshots to a computer by itself.
- **terminals**: a shell on every computer, also from the phone. it stays open when the connection breaks, and it knows your `tmux` sessions. paste a picture, and it lands on that computer.
- **coding agents**: run [claude code](https://code.claude.com) and [codex](https://openai.com/codex/) on your own computers, from anywhere. watch them live, answer when they ask, look through the changes, talk instead of typing, plan work for the night.
- **android control**: see and touch the screen of a phone, unlock it, open apps and run `adb` commands over the tailnet. more is possible with root, nothing needs it.
- **notes and broadcasts**: a line from one device to all others, typed or spoken.
- **open it there**: share a link on the phone, and a message on your computer opens it with one press.
- **tell me when it is done**: `tsyn tell pnpm build` runs a command and sends one message with how it went.
- **schedules**: reminders, day counters, health checks, and prompts for agents.
- **it looks after itself**: a backup every night with a copy on one of your computers, signed updates, and a list of what needs your attention.

---

## how it is built

```mermaid
flowchart LR
  apps[phone, desktop and web app] -->|REST and events| hub[tsyn hub]
  laptop[tsyn node on a laptop] -->|link| hub
  server[tsyn node on a server] -->|link| hub
  hub --> postgres[(postgres)]
  hub -->|who is calling?| tailscale
  hub -->|push| push[firebase, bark or ntfy]
```

| part | what it does | made with |
| :--- | :--- | :--- |
| **hub** | one per tailnet. keeps the data, serves the api and the web app, sends push messages | go, postgres, docker |
| **node** | runs on each computer that should do something. calls the hub, so no port has to be open | the same go program, `tsyn` |
| **mobile and web app** | all screens, for android, ios and browsers | expo, react native, tamagui |
| **desktop app** | the web app in a window of its own, with a node, a tray icon and notifications | tauri |

more in [docs/architecture.md](docs/architecture.md).

---

## requirements

- **network**: [tailscale](https://tailscale.com/download) on every device, signed in with your account.
- **hub**: one linux computer that is always on, with [docker](https://docs.docker.com/engine/install/) 25 or newer and the compose plugin. it can stand at home or be a rented server.
- **to build a release**: git, [go](https://go.dev/dl/) 1.27, [node.js](https://nodejs.org) 24 with [pnpm](https://pnpm.io), about 8 gb of free disk, and the android sdk if you want the android app.
- **push messages (optional)**: a free [firebase](https://firebase.google.com/) project of your own for android. an iphone needs only the free app [bark](https://github.com/Finb/Bark), or [ntfy](https://ntfy.sh).

## platforms

this is a young project, so here is how far each part was really tried:

| | used every day | tried | only built |
| :--- | :--- | :--- | :--- |
| **hub** | linux with docker | | |
| **node** | linux, macos (apple silicon) | windows | macos 12 (intel) |
| **app** | android | web, macos, windows | linux |

on an **iphone** the web app works in safari, and push messages come through bark or ntfy. a native app is not ready.

---

## installation

there are no finished downloads yet, so you build a release once, on any linux computer or mac:

```bash
git clone https://github.com/xicko/tsynapse.git
cd tsynapse
pnpm install
pnpm release
```

that makes one file. the first time takes about a quarter of an hour, and it also makes the keys that sign your releases, in `~/.tsynapse-release`. keep a copy of that folder in a safe place.

copy the file to the computer that becomes the hub, and there:

```bash
tar -xzf tsynapse-*.tar.gz
tsynapse-*/hub.sh install
```

it prints the address of your hub. open it on any device. under **settings** you find

1. **computers**, where the plus shows the one command that adds a computer,
2. **get the android app**, when it is in your release, and
3. **connect another device**, with a code to scan that connects the phone.

[docs/setup.md](docs/setup.md) has the details: what a computer may do, push messages, updates, backups, moving to a new server and removing everything again.

---

## good to know

> [!WARNING]
> tsynapse is made for **one person**. everybody whose login you allow can run commands on all devices that you connect. read [docs/security.md](docs/security.md) before you let somebody else in.

- **shells, agents, received files and mirrored notifications are off** on every computer until you turn them on there. shells and agents also need a yes on your phone.
- **the desktop apps have no certificate**, so macos and windows warn before the first start.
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

[CONTRIBUTING.md](CONTRIBUTING.md) has the rest. found a hole? please report it [in private](SECURITY.md).

## license

[MIT](LICENSE). the font, the logos, the server part of scrcpy and the snapshot helper of agent-device [belong to others](THIRD_PARTY.md).
