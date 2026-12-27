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
} as const satisfies Readonly<Record<string, Facts>>;

export type Topic = keyof typeof explained;
