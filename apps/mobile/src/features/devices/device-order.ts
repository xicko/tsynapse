import type { Device } from '@tsynapse/api';

export const deviceFilters = ['all', 'online', 'offline'] as const;
export type DeviceFilter = (typeof deviceFilters)[number];

function lastSeen({ online, lastSeenAt }: Device): number {
  if (online) return Infinity;
  return lastSeenAt === undefined ? 0 : Date.parse(lastSeenAt);
}

function compare(first: Device, second: Device): number {
  const firstLevel = first.battery?.level ?? Infinity;
  const secondLevel = second.battery?.level ?? Infinity;
  if (firstLevel !== secondLevel) return firstLevel < secondLevel ? -1 : 1;
  const firstSeen = lastSeen(first);
  const secondSeen = lastSeen(second);
  if (firstSeen !== secondSeen) return firstSeen > secondSeen ? -1 : 1;
  return first.name.localeCompare(second.name);
}

export function orderDevices(devices: readonly Device[], filter: DeviceFilter): readonly Device[] {
  return devices
    .filter(({ online }) => filter === 'all' || online === (filter === 'online'))
    .sort(compare);
}
