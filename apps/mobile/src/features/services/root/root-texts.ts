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

type Deed = RootDeed['deed'];
type DeedWithNumber = 'app-installed' | 'adb-opened' | 'adb-closed';

const deeds: Readonly<Record<Exclude<Deed, DeedWithNumber>, string>> = {
  access: t`Allowed itself to read notifications`,
  messages: t`Allowed itself to show notifications`,
  battery: t`Allowed itself to work while the phone sleeps`,
  'background-data': t`Allowed itself data in the background`,
  codes: t`Allowed itself to read one-time codes`,
  updates: t`Allowed itself to install updates`,
  unused: t`Keeps its permissions while it is unused`,
  tailscale: t`Allowed Tailscale to work while the phone sleeps`,
  'bubbles-allowed': t`Allowed the bubbles of agent sessions`,
  'tailscale-started': t`Restarted Tailscale, and the hub was online again`,
  'listener-bound': t`Got the notifications back that Android had stopped`,
  'shell-opened': t`Asked for a shell with root`,
  'copies-read': t`Began to read what you copy`,
  'mock-location': t`Allowed itself to set a mock location`,
  'module-installed': t`Installed its module for ADB after a restart`,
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
