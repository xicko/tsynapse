import { t } from '@lingui/core/macro';
import type { HubStatus } from '@tsynapse/api';
import type { PictureName } from '@tsynapse/ui';

import { timeAgo } from '@/time/format-time';

type Way = HubStatus['push'][number];
type Told = HubStatus['devices'][number];
type Installed = HubStatus['computers'][number];
type Stored = NonNullable<HubStatus['storage']>[number];

const ways: Readonly<Record<Way['state'], string>> = {
  unknown: t`Nothing sent yet`,
  works: t`Works`,
  fails: t`Does not get through`,
  refused: t`Refuses the key of the hub`,
};

type Store = { readonly label: string; readonly icon: PictureName };

const stores: Readonly<Partial<Record<string, Store>>> = {
  files: { label: t`Files`, icon: 'folder' },
  backups: { label: t`Backups`, icon: 'backup' },
  notifications: { label: t`Notifications`, icon: 'notifications' },
  agents: { label: t`Agents`, icon: 'agents' },
  jobs: { label: t`Schedules`, icon: 'schedule' },
  notes: { label: t`Chat`, icon: 'messages' },
  devices: { label: t`Devices`, icon: 'devices' },
  audit: { label: t`Audit log`, icon: 'security' },
  changes: { label: t`Change log`, icon: 'history' },
  database: { label: t`Database itself`, icon: 'table' },
} satisfies Record<Stored['kind'], Store>;

const somethingElse: Store = { label: t`Something else`, icon: 'info' };

export const storeOf = ({ kind }: Stored) => stores[kind] ?? somethingElse;

export const wayText = ({ state }: Way) => ways[state];

export const installedText = ({ version, linked }: Installed) =>
  linked ? version : t`${version} · not linked`;

export function deviceLines(told: Told, now: number): readonly string[] {
  const { heardAt, batteryAt, notificationsAt } = told;
  const heard = heardAt && timeAgo(heardAt, now);
  const battery = batteryAt && timeAgo(batteryAt, now);
  const notifications = notificationsAt && timeAgo(notificationsAt, now);
  return [
    heard ? t`Last request: ${heard}` : t`Last request: none since the hub started`,
    ...(battery ? [t`Battery: ${battery}`] : []),
    ...(notifications ? [t`Notifications: ${notifications}`] : []),
  ];
}
