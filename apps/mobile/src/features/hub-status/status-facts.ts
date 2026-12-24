import type { HubStatus } from '@tsynapse/api';

import { timeAgo } from '@/time/format-time';

type Way = HubStatus['push'][number];
type Told = HubStatus['devices'][number];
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
  jobs: 'Crons',
  notes: 'Notes',
  devices: 'Devices',
  audit: 'Audit log',
  imports: 'Import from tsync',
  changes: 'Change log of the database',
  database: 'Database itself',
} satisfies Record<Stored['kind'], string>;

export const storedText = ({ kind }: Stored) => stores[kind] ?? kind;

export const wayText = ({ state }: Way) => ways[state];

export function deviceLines(told: Told, now: number): readonly string[] {
  const ago = (at: string | undefined) => (at ? timeAgo(at, now) : 'not yet');
  return [
    `Last request: ${told.heardAt ? ago(told.heardAt) : 'none since the hub started'}`,
    `Battery: ${ago(told.batteryAt)}`,
    `Notifications: ${ago(told.notificationsAt)}`,
  ];
}
