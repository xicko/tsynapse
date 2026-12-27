import { t } from '@lingui/core/macro';
import type { RootDeed, RootStep } from 'tsynapse-native';

const steps: Readonly<Record<RootStep, string>> = {
  access: t`Notification access`,
  messages: t`Showing notifications`,
  battery: t`Work while the phone sleeps`,
  'background-data': t`Data in the background`,
  codes: t`One-time codes`,
  updates: t`Installing updates`,
  unused: t`Permissions while the app is unused`,
  tailscale: t`Tailscale while the phone sleeps`,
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
  'tailscale-started': 'Started Tailscale again, and the hub was back',
  'listener-bound': 'Got the notifications back that Android had stopped',
  'app-installed': 'Installed version',
  'adb-opened': 'Opened ADB on port',
  'adb-closed': 'Closed ADB on port',
  'module-installed': 'Installed its module for ADB after a restart',
};

const deedsWithNumber: Readonly<Record<DeedWithNumber, (detail: string) => string>> = {
  'app-installed': (version) => t`Installed version ${version}`,
  'adb-opened': (port) => t`Opened ADB on port ${port}`,
  'adb-closed': (port) => t`Closed ADB on port ${port}`,
};

const hasNumber = (deed: Deed): deed is DeedWithNumber => deed in deedsWithNumber;

export function textOf({ deed, detail }: RootDeed): string {
  if (hasNumber(deed)) return deedsWithNumber[deed](detail ?? '');
  const text = deeds[deed];
  return detail === null ? text : t`${text} again`;
}
