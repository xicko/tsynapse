import type { HubStatus } from '@tsynapse/api';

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

const stores: Readonly<Partial<Record<string, string>>> = {
  files: 'Files',
  backups: 'Backups',
  notifications: 'Notifications',
  agents: 'Agents',
  jobs: 'Schedules',
  notes: 'Notes',
  devices: 'Devices',
  audit: 'Audit log',
  changes: 'Change log of the database',
  database: 'Database itself',
} satisfies Record<Stored['kind'], string>;

export const storedText = ({ kind }: Stored) => stores[kind] ?? 'Something else';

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
