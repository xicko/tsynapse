import type { RootResult } from 'tsynapse-native';

const changedNothing: Readonly<Record<Exclude<RootResult, 'done'>, string>> = {
  refused: 'Root was not allowed, so nothing changed. You can allow tsynapse in your root app.',
  'no-answer': 'Root gave no answer in time. The switches show what is true now.',
  'no-tailnet':
    'Connect Tailscale first. The port opens only for the address of this phone on your tailnet.',
  unprotected:
    'On this phone ADB lets every computer in without asking you, so tsynapse does not open the port.',
  'debugging-off': 'Turn on USB debugging in the developer options first.',
  'not-limited': 'This phone could not limit the port to your tailnet, so the port was closed.',
  'not-listening': 'ADB does not answer on this port.',
  'still-open': 'The port could not be closed. Try again, or restart the phone.',
  'other-port':
    'ADB already uses another port on this phone, so nothing changed. The right one is shown now.',
  'port-taken': 'Another app on this phone uses this port, not ADB.',
  'no-magisk': 'This needs Magisk, which was not found on this phone.',
  'other-module':
    'Another module already opens ADB after a restart, so tsynapse did not install its own.',
  'wrong-module': 'This build of the app is damaged, so nothing ran as root. Install it again.',
  'not-installed': 'Magisk did not install the module. The port closes when the phone restarts.',
  failed: 'This did not work. The switches show what is true now.',
};

export function problemOf(result: RootResult): string | undefined {
  return result === 'done' ? undefined : changedNothing[result];
}
