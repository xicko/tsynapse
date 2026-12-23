import type { HubStatus } from '@tsynapse/api';

import { timeAgo } from '@/time/format-time';

type Way = HubStatus['push'][number];
type Told = HubStatus['devices'][number];

const ways: Readonly<Record<Way['state'], string>> = {
  unknown: 'Nothing sent yet',
  works: 'Works',
  fails: 'Does not get through',
  refused: 'Refuses the key of the hub',
};

export const wayText = ({ state }: Way) => ways[state];

export function deviceLines(told: Told, now: number): readonly string[] {
  const ago = (at: string | undefined) => (at ? timeAgo(at, now) : 'not yet');
  return [
    `Last request: ${told.heardAt ? ago(told.heardAt) : 'none since the hub started'}`,
    `Battery: ${ago(told.batteryAt)}`,
    `Notifications: ${ago(told.notificationsAt)}`,
  ];
}
