import type { HubStatus } from '@tsynapse/api';
import type { PictureName } from '@tsynapse/ui';

import { timeAgo } from '@/time/format-time';

type Way = HubStatus['push'][number];
type Told = HubStatus['devices'][number];
type Installed = HubStatus['computers'][number];
type Stored = NonNullable<HubStatus['storage']>[number];

const ways: Readonly<Record<Way['state'], string>> = {
  unknown: 'Nothing sent yet',
  works: 'Works',
  fails: 'Does not get through',
  refused: 'Refuses the key of the hub',
};

type Store = { readonly label: string; readonly icon: PictureName };

const stores: Readonly<Partial<Record<string, Store>>> = {
  files: { label: 'Files', icon: 'folder' },
  backups: { label: 'Backups', icon: 'backup' },
  notifications: { label: 'Notifications', icon: 'notifications' },
  agents: { label: 'Agents', icon: 'agents' },
  jobs: { label: 'Schedules', icon: 'schedule' },
  notes: { label: 'Notes', icon: 'messages' },
  devices: { label: 'Devices', icon: 'devices' },
  audit: { label: 'Audit log', icon: 'security' },
  changes: { label: 'Change log', icon: 'history' },
  database: { label: 'Database itself', icon: 'table' },
} satisfies Record<Stored['kind'], Store>;

const somethingElse: Store = { label: 'Something else', icon: 'info' };

export const storeOf = ({ kind }: Stored) => stores[kind] ?? somethingElse;

export const wayText = ({ state }: Way) => ways[state];

export const installedText = ({ version, linked }: Installed) =>
  linked ? version : `${version} · not linked`;

export function deviceLines(told: Told, now: number): readonly string[] {
  const { heardAt, batteryAt, notificationsAt } = told;
  return [
    `Last request: ${heardAt ? timeAgo(heardAt, now) : 'none since the hub started'}`,
    ...(batteryAt ? [`Battery: ${timeAgo(batteryAt, now)}`] : []),
    ...(notificationsAt ? [`Notifications: ${timeAgo(notificationsAt, now)}`] : []),
  ];
}
