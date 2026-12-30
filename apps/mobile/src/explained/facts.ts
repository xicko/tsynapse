import { t } from '@lingui/core/macro';
type Facts = readonly [string, string, string, string?, string?];

export const explained = {
  root: [
    t`tsynapse allows itself to read notifications, also those with one-time codes, and to work in the background.`,
    t`It installs its updates without a question.`,
    t`It keeps ADB open if you open it here, and finds the network cards of computers nearby.`,
    t`It changes no other app and no other module, but lets Tailscale work while the phone sleeps.`,
    t`What you turn off in the settings of Android stays off.`,
  ],
  connection: [
    t`The phone looks for the hub about every 15 minutes, and sooner when its network changes.`,
    t`With the Tailscale app it also turns Tailscale on when the hub is not there.`,
    t`With root it restarts Tailscale when it hangs, at most twice an hour.`,
    t`After you press Disconnect in tsynapse, Tailscale stays off until you press Connect.`,
  ],
  files: [
    t`Your other devices can choose this phone when they send a file.`,
    t`Files arrive by themselves, also with the app closed.`,
    t`Pictures go to Pictures/tsynapse, videos to Movies/tsynapse and everything else to Download/tsynapse.`,
    t`More than 100 MB waits for Wi-Fi, unless you allow mobile data for it. A hotspot counts as mobile data.`,
    t`Screenshots go to the folder Screenshots on the computer. Deleting one here keeps it there.`,
  ],
  camera: [
    t`What the camera takes goes straight to the computer, unchanged. Each photo goes once, also after the switch was off.`,
    t`The computer sorts photos and videos into folders for the year and the month.`,
    t`A hotspot counts as mobile data, so they wait for Wi-Fi.`,
    t`Nothing is deleted on this phone. What you delete here stays on the computer.`,
    t`Android says when there is a new photo, so waiting needs next to no battery.`,
  ],
  adb: [
    t`It needs root, USB debugging and Tailscale.`,
    t`The port opens only for the address of this phone on your tailnet.`,
    t`A new computer has to be allowed on the screen of this phone.`,
    t`After a restart the port opens again by itself, on some phones only after you unlock them.`,
  ],
  desktop: [
    t`Everyone who can use this hub gets what you turn on, also while nobody sits here.`,
    t`A shell runs with your rights. An agent starts in the folders you choose, but its commands have your rights, too.`,
    t`A received file never replaces another one.`,
    t`On battery the computer stays awake only above 20%. With a closed lid it sleeps.`,
    t`When you change the hub, everything that the old one could do here turns off.`,
  ],
  folders: [
    t`Your other devices choose the folders, and only inside of your home folder.`,
    t`A deleted or replaced file stays 30 days on the other computers, in .stversions in the same folder.`,
    t`Folders like .ssh and .config in it never leave their computer.`,
    t`Do not keep keys or passwords in a synced folder.`,
  ],
  copied: [
    t`A computer with the app sends each copy by itself, but not Linux with Wayland. Elsewhere you press Send.`,
    t`An Android phone also sends from the share menu, the menu of a marked text and a tile.`,
    t`The hub keeps a text for a day in memory, never on its disk. A pinned one stays on the disk.`,
    t`A picture stays an hour in memory. Nobody looks for a password in it.`,
    t`What looks like a password or a code waits until you send it. A password of plain words looks like any other text.`,
  ],
  notifications: [
    t`When a device missed 10 messages or more, an agent on one of your computers sums them up.`,
    t`With the second switch you can ask an agent about your messages, but not one in auto, read only or without checks.`,
    t`Codes, passwords and news about money are left out. Long numbers and links are removed.`,
    t`You choose the apps under Apps for agents. Banks and payments that the hub knows are never sent.`,
  ],
  backups: [
    t`A backup has the database and all files of the hub, and it is checked after it is made.`,
    t`The hub keeps as many as you chose, and fewer when the disk gets full. The last two good ones always stay.`,
    t`A computer that you choose fetches each new backup by itself and keeps the last 14.`,
    t`Neither the backups nor the copies are encrypted.`,
  ],
  rights: [
    t`Ask me first: it reads files, and asks before each change.`,
    t`Change files on its own: Claude Code asks for everything else. Codex also runs commands in its folder.`,
    t`Auto: Claude Code or Codex looks at risky commands, and stops them or asks you. This check can be wrong.`,
    t`Only read: it changes nothing and never asks.`,
    t`A session that exists keeps what it has. You can choose something else for each new one.`,
  ],
  security: [
    t`A kind of login sends at most 3 messages a day for each computer. The list has all of them.`,
    t`Only computers with Linux or macOS notice logins.`,
    t`On a Mac these are screen sharing and SSH with a terminal. It keeps no failed ones.`,
    t`To see failed logins and to know your own computers, tsynapse has to read the system journal on Linux.`,
    t`On that computer, run sudo usermod -aG systemd-journal with the name of its account. Then restart it.`,
  ],
  load: [
    t`100% is the whole computer with every processor at work.`,
    t`What an agent started counts as its own, also builds. What runs in Docker does not, and a pause does not stop it.`,
    t`A pause ends nothing. Agents continue where they were, and each computer gets its own limit back.`,
    t`A limit is for all agents on a computer together. Projects that work at the same time share it evenly.`,
    t`Some systems have no exact limit, so there it is approximate. Without a slider, tsynapse there cannot limit agents.`,
  ],
  worktrees: [
    t`Once a day, each computer removes the Git worktrees of agents that are surely done. Not on Windows.`,
    t`All work in it is merged, nothing changed for a day, and no session uses it.`,
    t`You can bring one back for 30 days, on the page of the computer.`,
    t`One that you made by hand stays, unless an agent worked in it.`,
  ],
  ringing: [
    t`The other phones show the message without a sound.`,
    t`Urgent messages ring on every phone.`,
    t`Each phone has to allow it on its own page under Devices.`,
  ],
} as const satisfies Readonly<Record<string, Facts>>;

export type Topic = keyof typeof explained;
