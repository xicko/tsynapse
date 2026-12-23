# Setup

First the hub, then each computer, then the phone. Everything needs [Tailscale](https://tailscale.com/download), signed in on every device.

## 1. Build a release

On the computer with this repository, after `pnpm install`:

```bash
pnpm release
```

It takes a few minutes and prints the path of one file, `deploy/dist/tsynapse-<version>.tar.gz`. The file holds the hub, the web app and `tsyn` for every system. It needs a clean Git tree, because the version is named after the commit.

## 2. The hub

The hub runs on one Linux computer that is always on. It needs Docker 25 or newer with the compose plugin, and your user must be allowed to use Docker. Docker on macOS and Windows does not work for this, because it hides from the hub which device calls.

Copy the file to that computer. There:

```bash
tar -xzf tsynapse-<version>.tar.gz
tsynapse-<version>/hub.sh install
```

The hub belongs to the login of that computer in Tailscale, and only this login may use it. A computer with a tag has no login, so name yours: `hub.sh install me@example.com`. The login is `TSYN_ALLOWED_LOGINS` in `~/tsynapse/hub.env`. To let more people in, separate their logins with commas and run `~/tsynapse/hub.sh start`. Everybody in the list can run commands on your devices.

The script ends with the address of the hub. Open it in a browser on any of your devices. The unpacked folder can go now, the hub lives in `~/tsynapse`.

## 3. A computer

The hub prints one command for each system. They are also in the app, under **Settings > Computers > Add a computer**, and `~/tsynapse/hub.sh computer` prints them again. Run the command on the new computer as your own user, never with `sudo`.

| System | Good to know |
| --- | --- |
| Linux | The node starts with the computer. If the command asks for `sudo loginctl enable-linger`, it starts only after you log in until you do that |
| macOS 12 and newer | The node starts when you log in. If `tailscale` is not found, run `alias tailscale=/Applications/Tailscale.app/Contents/MacOS/Tailscale` first |
| Windows 10 and newer | Open PowerShell with **Run as administrator**. The node itself runs without those rights |

The command ends with `linked to http://…`, or says what is wrong. Run it again at any time: it updates `tsyn` and keeps your settings.

**Choose what the hub may do there.** Without a choice it is `battery,wake,adb`. `terminal`, `agent`, `notifications` and `files` are off until you name them. `agent` needs the folders where agents may work, and `files` needs the folder for what you send to this computer:

```bash
… | sh -s -- --capabilities battery,wake,terminal,agent,files --agent-roots ~/code --receive-dir ~/Downloads
```

In PowerShell, the options go before the last `}`:

```powershell
… 'http://…/api/v1/install.ps1'))) --capabilities battery,wake,terminal }
```

**Allow it on the hub too.** The hub uses `adb`, `terminal` and `agent` only on computers that you trust with them. In the app on your phone, open **Settings > Computers** and press **Allow**. It works at once.

You can also do it on the computer of the hub. This always counts, and the app cannot change it. The command above prints the line, with the id of the computer:

```bash
~/tsynapse/hub.sh trust terminal:nEXAMPLE1CNTRL
```

It adds to `TSYN_TRUSTED_NODES` in `~/tsynapse/hub.env`. To take trust away, edit that file and run `~/tsynapse/hub.sh start`. `TSYN_TRUST_FROM` in the same file says who may allow something in the app: `phones`, `any`, `none` or a list of device ids. See [security.md](security.md#trust-from-the-app).

**A computer stays awake** while an agent works, a terminal is in use or a file arrives, on battery only above 20 percent. To let it sleep anyway, add `--stay-awake false`.

**The desktop app** brings a node of its own. When both are on one computer, the one from this command works and the app says so. The app takes over when you remove it with `tsyn uninstall`.

**To remove everything again,** run `~/.local/bin/tsyn uninstall`. On Windows, as administrator: `& "$env:LOCALAPPDATA\Programs\tsynapse\tsyn.exe" uninstall`.

## 4. The phone

Connect the phone with USB debugging to the computer with this repository:

```bash
cd apps/mobile
npx expo run:android --variant release --device
```

Turn on Tailscale on the phone. On a device that is already connected, open **Settings > Connect Another Device**, scan the code with the camera of the phone and press **Open in the app**, then **Connect**. Typing the address of the hub works too. The app then leads once through the three permissions it needs. They stay under **Settings > Background Services**.

For push messages the app and the hub need a Firebase project, see [the app](../apps/mobile/README.md#push-messages). Put its key file in `~/tsynapse/credentials/` and run `~/tsynapse/hub.sh stop` and then `~/tsynapse/hub.sh start`. The hub finds the key by itself. With several keys in that folder it uses none and names them in its log, until `~/tsynapse/hub.env` says which one: `TSYN_FCM_CREDENTIALS_FILE=/etc/tsynapse/credentials/<name of the file>`.

An iPhone gets push messages through the app of [ntfy](https://ntfy.sh). Set `TSYN_NTFY_URL` and `TSYN_NTFY_TOPIC` on the hub, install that app and subscribe to the same topic in it. Everybody who knows the topic can read the messages, so choose a long random one. A tap on a message opens the item in the browser. ntfy.sh takes 250 messages a day, so the hub sends it only some of the mirrored notifications. With a server of your own that allows more, set `TSYN_NTFY_MIRRORED=all`. `none` leaves them out.

## Update

Build a release, copy it to the hub and run `hub.sh install` in it, without a login. It stops the hub for some seconds and saves the data first. If the new version does not fit the data, or you press Ctrl+C, the old one goes on. Only after a power cut in the middle you have to run `~/tsynapse/hub.sh start` yourself.

Then run the command from step 3 on each computer. The app shows the version of each node.

## Go back

```bash
~/tsynapse/hub.sh back
```

This starts the version before the last update and keeps the data. If the update changed the database, the older version cannot read it. The script says so and changes nothing. Then you can go back together with the data from before the update:

```bash
~/tsynapse/hub.sh back --restore
```

**What happened since the update is lost to the hub**, but it is saved in a backup of its own first.

## Coming from tsync

`~/tsynapse/hub.sh import-tsync` copies settings, jobs, files and recent notifications, and only reads from tsync. See [Import from tsync](import-tsync.md).

## Backups

**The hub saves its data every night by itself,** at 04:00 UTC until you choose another hour in the app under **Settings > Backup choices**. There you also choose how many backups stay, turn them off, or make one now. The app shows when the last good one was made. If there was none for 36 hours, you get a message with the reason.

Each backup is checked after it was written, and one a week is restored into a database of its own to see that it works. It lies beside the files of the hub and only adds what changed: a compressed copy of the database, and nothing for files that were saved before. When the disk gets full, the oldest ones go first. The last two good ones always stay.

```bash
~/tsynapse/hub.sh backups
~/tsynapse/hub.sh restore <name>
```

The first command lists the backups, the second one puts one back. It checks everything before it changes anything, and saves what the hub holds now. If that cannot be saved, it stops. Add `--without-backup` to go on and lose it. If the content of a file is damaged or gone, it names the file and stops. Add `--without-missing` to bring back everything else.

**These backups are on the same disk as the hub,** so they do not help when that disk breaks. For one complete file that you can copy to another place:

```bash
~/tsynapse/hub.sh backup
```

This writes it to `~/tsynapse/backups`, while the hub runs, and keeps the last 7. To keep another number of these files, run `~/tsynapse/hub.sh keep 30` once. `hub.sh restore <file>` puts it back, also on a new computer after step 2.

**A backup is private and not encrypted.** It contains your notes and files, the notifications of your phones, what you asked coding agents and what they answered, and the tokens for push messages. It does not contain `hub.env` and `credentials/`, because they hold passwords and keys. Copy those two yourself, to a place that is safe for secrets. A restore names the settings that you have to set again.

## When something does not work

| You see | Do this |
| --- | --- |
| The command from step 3 ends without a word | Tailscale is off on that computer, or signed in to another tailnet than the hub |
| `403` while downloading the script | The computer is signed in to Tailscale with a login that the hub does not know. See step 2 |
| `is not reached through Tailscale` | Connect Tailscale on that computer. The node tries again by itself |
| `another computer answers at the address of the hub` | You moved the hub to another computer. Run the command from step 3 again |
| A computer is not allowed to do something yet | Press **Allow** in the app on your phone, or run `hub.sh trust`, as in step 3 |
| The hub does not start | `~/tsynapse/hub.sh logs` |
| A node does not link | Read its log: `node.log` in `~/.config/tsynapse`, in `~/Library/Application Support/tsynapse` or in `%APPDATA%\tsynapse` |

To remove the hub, run `~/tsynapse/hub.sh remove`. The data stays until you add `--with-data`, which also deletes the backups. If you have a line with `hub.sh backup` in `crontab -e`, take it out too.
