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
    'When you change the hub, files, the shell, agents, folders and notifications turn off here.',
  ],
  folders: [
    'Your other devices choose the folders, and only inside of your home folder.',
    'A deleted or replaced file stays 30 days on the other computers, in .stversions in the same folder.',
    'Folders like .ssh and .config in it never leave their computer.',
    'Do not keep keys or passwords in a synced folder.',
  ],
  copied: [
    'A computer with the app sends each copy by itself. On a phone or in a browser you press Send.',
    'An Android phone also sends from the share menu, the menu of a marked text and a tile.',
    'The hub keeps a text for a day in memory, never on its disk. A pinned one stays on the disk.',
    'What looks like a password or a code waits until you send it. A password of plain words looks like any other text.',
  ],
} as const satisfies Readonly<Record<string, Facts>>;

export type Topic = keyof typeof explained;
