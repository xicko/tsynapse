type Facts = readonly [string, string, string, string?, string?];

export const explained = {
  root: [
    'tsynapse allows itself to read notifications, also those with one-time codes, and to work in the background.',
    'It installs its updates without a question.',
    'It keeps ADB open if you open it here, and finds the network cards of computers nearby.',
    'It changes no other app and no other module.',
    'What you take away in the settings of Android stays away.',
  ],
  connection: [
    'The phone looks for the hub about every 15 minutes.',
    'With the Tailscale app it also turns Tailscale on when the hub is not there.',
    'After you press Disconnect in tsynapse, Tailscale stays off until you press Connect.',
  ],
  files: [
    'Your other devices can choose this phone when they send a file.',
    'Files arrive by themselves, also with the app closed.',
    'Pictures go to Pictures/tsynapse, videos to Movies/tsynapse and everything else to Download/tsynapse.',
    'More than 100 MB waits for Wi-Fi, unless you allow mobile data for it. A hotspot counts as mobile data.',
    'Screenshots go to the folder Screenshots on the computer. Deleting one here keeps it there.',
  ],
  adb: [
    'It needs root, USB debugging and Tailscale.',
    'The port opens only for the address of this phone on your tailnet.',
    'A new computer has to be allowed on the screen of this phone.',
    'After a restart the port opens again by itself, on some phones only after you unlock them.',
  ],
  desktop: [
    'Everyone who can use this hub gets what you turn on, also while nobody sits here.',
    'A shell runs with your rights. An agent starts in the folders you choose, but its commands have your rights, too.',
    'A received file never replaces another one.',
    'On battery the computer stays awake only above 20%. With a closed lid it sleeps.',
    'When you change the hub, everything that the old one could do here turns off.',
  ],
  folders: [
    'Your other devices choose the folders, and only inside of your home folder.',
    'A deleted or replaced file stays 30 days on the other computers, in .stversions in the same folder.',
    'Folders like .ssh and .config in it never leave their computer.',
    'Do not keep keys or passwords in a synced folder.',
  ],
  chats: [
    'What you write to Everyone reaches every device on your tailnet.',
    'A chat with one device is listed on these two only, and only there it rings.',
    'That keeps order, it is no secret. The hub and its backups hold the text readable.',
    'A device that is off gets the message later.',
    'A deleted message is gone on all devices.',
  ],
  copied: [
    'A computer with the app sends each copy by itself. On a phone or in a browser you press Send.',
    'An Android phone also sends from the share menu, the menu of a marked text and a tile.',
    'The hub keeps a text for a day in memory, never on its disk. A pinned one stays on the disk.',
    'A picture stays an hour in memory. Nobody looks for a password in it.',
    'What looks like a password or a code waits until you send it. A password of plain words looks like any other text.',
  ],
  notifications: [
    'When a device was away, an agent on one of your computers says in a few sentences what matters.',
    'With the second switch you can ask an agent about your messages. Agents in auto or read only cannot do this.',
    'Codes, passwords and news about money are left out. Long numbers and links are taken out.',
    'You choose the apps under Apps for agents. Banks and payments are never sent.',
  ],
  backups: [
    'A backup has the database and all files of the hub, and it is checked after it is made.',
    'Older ones go when the disk gets full. The last two good ones always stay.',
    'A computer that you choose fetches each new backup by itself and keeps the last 14.',
    'Neither the backups nor the copies are encrypted.',
  ],
  rights: [
    'Ask me first: it looks around and asks before each change.',
    'Change files on its own: it asks for everything beyond a change in its folder.',
    'Auto: Claude Code or Codex looks at risky commands, and stops them or asks you. This check can be wrong.',
    'Only read: it changes nothing and never asks.',
    'A session that exists keeps what it has. You can choose something else for each new one.',
  ],
  security: [
    'A kind of login sends at most 3 messages a day for each computer. The list has all of them.',
    'Only computers with Linux notice logins so far.',
    'For failed logins, the account of tsynapse there has to be in the group systemd-journal.',
  ],
  load: [
    '100% is the whole computer with every processor at work.',
    'What an agent started counts as its own, also builds. What runs in Docker does not, and a pause does not stop it.',
    'A pause ends nothing. Agents go on where they were, and each computer gets its own limit back.',
    'A limit is for all agents on a computer together. Projects that work at the same time share it evenly.',
    'Some systems have no exact limit, so there it is approximate. Without a slider, tsynapse there cannot limit agents.',
  ],
  worktrees: [
    'Once a day, each computer removes the Git worktrees of agents that are surely done. Not on Windows.',
    'All work in it is merged, nothing changed for a day, and no session goes on in it.',
    'You can bring one back for 30 days, on the page of the computer.',
    'One that you made by hand stays.',
  ],
  ringing: [
    'The other phones show the message without a sound.',
    'Urgent messages ring on every phone.',
    'Each phone has to allow it on its own page under Devices.',
  ],
} as const satisfies Readonly<Record<string, Facts>>;

export type Topic = keyof typeof explained;
