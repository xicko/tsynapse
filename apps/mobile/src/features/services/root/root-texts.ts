import type { RootDeed, RootStep } from 'tsynapse-native';

const steps: Readonly<Record<RootStep, string>> = {
  access: 'Notification access',
  messages: 'Showing notifications',
  battery: 'Work while the phone sleeps',
  'background-data': 'Data in the background',
  codes: 'One-time codes',
  updates: 'Installing updates',
  unused: 'Permissions while the app is unused',
  tailscale: 'Tailscale while the phone sleeps',
};

export const nameOf = (step: RootStep): string => steps[step];

const deeds: Readonly<Record<RootDeed['deed'], string>> = {
  access: 'Allowed itself to read notifications',
  messages: 'Allowed itself to show notifications',
  battery: 'Allowed itself to work while the phone sleeps',
  'background-data': 'Allowed itself data in the background',
  codes: 'Allowed itself to read one-time codes',
  updates: 'Allowed itself to install updates',
  unused: 'Keeps its permissions while it is unused',
  tailscale: 'Allowed Tailscale to work while the phone sleeps',
  'bubbles-allowed': 'Allowed the bubbles of agent sessions',
  'listener-bound': 'Got the notifications back that Android had stopped',
  'app-installed': 'Installed version',
  'adb-opened': 'Opened ADB on port',
  'adb-closed': 'Closed ADB on port',
  'module-installed': 'Installed its module for ADB after a restart',
};

const again = 'again';

export function textOf({ deed, detail }: RootDeed): string {
  if (detail === null) return deeds[deed];
  return detail === again ? `${deeds[deed]} ${again}` : `${deeds[deed]} ${detail}`;
}
