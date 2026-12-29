<div align="center">

# tsynapse ✧\*:･ﾟ

**your devices, one nervous system.**

for one person with several phones and computers on a [Tailscale](https://tailscale.com) network.
see all of them in one app, share files and notifications between them, open a terminal on any computer from the phone,
and let coding agents work there while you are out. it runs on a small server of your own and keeps its data there,
without an account for tsynapse. push messages and coding agents are optional and use [services of others](docs/security.md#what-leaves-the-tailnet).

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

## who it is for

for you, if you have several computers and phones and build things: mobile apps above all, but also desktop apps and servers.

- **one app for all your devices.** see what is online, send a file, wake a computer or open a terminal on it, from the device in your hand.
- **the work goes on while you are out.** a long command tells you when it has finished, and a coding agent that needs an answer asks on your phone.
- **notifications and login codes come to you.** what arrives on an Android phone in another room is also on the device that you use now.
- **the server is your own.** there is no account and no subscription for tsynapse.

you do not need it, if

- you have one laptop and one phone. what their makers give you is enough, and much less work.
- you are a team. it is made for one person, and everyone you let in can do nearly everything.
- you do not want to use Tailscale, or have no small Linux computer that is always on. it needs both.

## why it exists

i had so many phones and computers that looking after them had become work of its own. nobody gave me this problem, i made it myself. so i built something for it, and this is it. if you have made the same problem for yourself, maybe it helps you too.

## what it does

- **devices**: online status and battery levels. wake a computer, put it to sleep or lock it.
- **notifications**: the notifications of your Android phone appear on your other devices, with a button to copy one-time codes. Android 15 and newer hides codes until you run one command that the app shows. dismiss one, and it is gone everywhere.
- **files**: send files from the share sheet, and whole folders from the app or a script. transfers go directly to a computer that is online, and resume after an interruption.
- **terminals**: a shell on every computer, also from the phone. it survives a lost connection.
- **coding agents**: run [Claude Code](https://code.claude.com) and [Codex](https://openai.com/codex/) on your own computers from anywhere. follow their work, answer their requests, review the changes and schedule prompts for the night.
- **Android control**: see and control the screen of a phone, unlock it, open apps and run `adb` commands. no root required.
- **and more**: a chat between your devices, a shared clipboard, folder sync, reminders, health checks, and a notification when a long command has finished.
- **maintenance**: nightly backups, copies of them on another computer if you choose one, signed updates, and a list of problems that need your attention.

### coding agents

one chat with one agent is the normal way. you choose a folder on a computer, write what you want, and answer from anywhere when it asks. one computer is enough for it.

when a project has a lot to do, you can ask its agent to manage others. it gives work to more agents, on the same computer or on your other ones, and you talk only to it. that is a choice for each project, and nobody needs it. each agent uses your own subscription, so you also reach its limit sooner.

## what works where

this is a young project, and most of it was tried by one person.

| | what you get | what does not work |
| :--- | :--- | :--- |
| **Android**<br>used every day | all features above, also in the background | it is not in the Play Store, you build it together with your hub |
| **iPhone**<br>not tried yet | the web app in Safari, and push messages through the free app [Bark](https://github.com/Finb/Bark) | there is no native app yet, so nothing runs in the background, and the iPhone does not share its own notifications |
| **macOS** 12 and newer<br>every day on Apple silicon, only built for Intel and macOS 12 | terminals, agents and files on the Mac, and a desktop app | macOS lets no app read the notifications of other apps. remote sleep and lock work, remote shutdown does not |
| **Windows** 10 and newer<br>tried | the same, and it shares its notifications | shells end when `tsyn` restarts, because there is no tmux. updates of the desktop app need one click |
| **Linux**<br>hub and computers every day, the desktop app only built | the hub itself, and all features for a computer | the desktop app shares the clipboard only on X11, and its updates need one click |

the desktop apps are not signed by a known publisher, so macOS and Windows warn about a copy that came through a browser. the command that adds a Mac or a Windows computer installs the app, too. on Linux you download it from your hub.

---

## try it on one computer

you can look around before you connect anything. on Linux or a Mac you need Git, [Go](https://go.dev/dl/) 1.27, [Node.js](https://nodejs.org) 24, [pnpm](https://pnpm.io), [Docker](https://docs.docker.com/engine/install/) and `make`.

```bash
git clone https://github.com/xicko/tsynapse.git tsynapse-source
cd tsynapse-source
pnpm install
pnpm server:db     # Postgres in Docker
pnpm server:hub    # the hub. it keeps running in this terminal
```

in a second terminal, in the same folder:

```bash
pnpm --filter @tsynapse/mobile web
```

open `http://localhost:8081` and enter `http://127.0.0.1:7420` as the address of the hub. the first start takes about a minute. files, the chat, schedules and all settings work. terminals, agents and notifications need the installation below, and the list of devices stays empty without Tailscale.

this hub only listens on your computer and treats every program there as its owner.

Ctrl+C stops the hub and the app. the database keeps running: `docker compose -f server/compose.dev.yml down` stops it, and with `--volumes` it also deletes the data.

## before you install

> [!WARNING]
> tsynapse is made for **one person**. everyone whose login you allow can read most of what the hub stores and run commands on the devices that you connect.

**start small:** only your own login, one computer without sensitive data, and only the features that you need. a new computer offers its battery level, Wake-on-LAN, sleep and shutdown, and `adb`. everything else is off until you turn it on there. [the risks](#the-risks), and what limits each of them, are further down.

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

copy the archive to the computer that will run the hub, and install it there. in the first line, use the name that the build printed:

```bash
archive=tsynapse-2026-12-27-0123456789ab.tar.gz
tar -xzf "$archive"
"./${archive%.tar.gz}/hub.sh" install
```

it prints the address of your hub. open it in a browser on any device. there you find

1. **devices**, where the plus shows the command that adds a computer,
2. **settings > this browser > get the Android app**, when your release includes it, and
3. **settings > hub > connect another device**, with a QR code that connects the phone.

[docs/setup.md](docs/setup.md) covers each step in detail, also without SSH, with the Android app and with push messages. after that: [computers](docs/computers.md), [updates](docs/updates.md), [backups](docs/backups.md) and [troubleshooting](docs/troubleshooting.md).

## the risks

tsynapse connects your devices, and that is also its risk: whoever gets into one place may reach the others. this is what can go wrong. [docs/security.md](docs/security.md) has every detail.

- **your Tailscale login is the key to everything.** tsynapse has no password of its own. whoever takes over that login, or holds one of your phones unlocked, can do nearly everything that you can.<br>**what limits it:** use a second factor for that login, and the app lock on phones. from another device you can take the access of a lost phone away. remove it from Tailscale, too.
- **a shell on your computers.** a terminal can do everything that your user can do there.<br>**what limits it:** it is off until you enable it on that computer and allow it on your phone. a program on one computer cannot open a shell on another one without a yes on your phone.
- **agents run commands, and can be tricked.** a web page, an issue or a package can contain instructions for them. an approved command runs as your user, also outside of the folder of the project.<br>**what limits it:** agents are off at first, and need the same two steps. with the policy `ask`, an agent asks before it changes anything, except for what you or your own settings have already allowed. in `auto` a model of its maker decides, and it can be wrong. use a folder that you can restore.
- **the hub knows a lot.** it stores notifications, also those with codes, your chat, your sessions with agents and the files that went through it. it can read all of it, and so can whoever controls that computer.<br>**what limits it:** it is your own computer, and the hub answers only in your Tailscale network, and only the logins that you allow. notifications are deleted after 30 days, the output of agents after 90. you can block an app or a word.
- **backups are not encrypted.** whoever has one can read everything in it.<br>**what limits it:** other users of that computer cannot open them. encrypt the disk, also on a computer that keeps copies.
- **some things leave your network.** push messages go through Google, or through Bark and Apple, or ntfy, and these can read the text. what an agent reads goes to Anthropic or OpenAI.<br>**what limits it:** between your devices, Tailscale encrypts everything. push messages and agents are optional, and tsynapse itself sends nothing to its maker.
- **control of a phone over `adb`.** a computer that a phone has paired with has a shell on it, and can see and use its screen.<br>**what limits it:** `adb` works only after you allowed it for that computer, and the phone has to accept the computer as well. to end it, remove the computer on the phone, too.
- **a young project with one maintainer.** nobody from outside has audited it, and there are surely mistakes in it that nobody has found.<br>**what limits it:** many of the promises in the security documents have a test that fails when they break. updates install only with your own signature. it is MIT licensed, so it comes without a warranty.

---

## development

the commands of [try it on one computer](#try-it-on-one-computer) are also the way to work on it. [docs/architecture.md](docs/architecture.md) describes the architecture, and [CONTRIBUTING.md](CONTRIBUTING.md) the development workflow. found a vulnerability? please report it [privately](SECURITY.md).

## license

[MIT](LICENSE). the font, the logos, the server part of scrcpy and the snapshot helper of agent-device [have their own licenses](THIRD_PARTY.md). tsynapse is not affiliated with or endorsed by Tailscale, Anthropic, OpenAI or Google.
