import type { Device } from '@tsynapse/api';

function byName(first: Device, second: Device): number {
  return first.displayName.localeCompare(second.displayName);
}

function seenAt({ lastSeenAt }: Device): number {
  return lastSeenAt === undefined ? 0 : Date.parse(lastSeenAt);
}

export function deviceGroups(devices: readonly Device[]) {
  const others = devices.filter(({ current }) => !current);
  return [
    { label: 'This device', items: devices.filter(({ current }) => current) },
    { label: 'Online', items: others.filter(({ online }) => online).sort(byName) },
    {
      label: 'Offline',
      items: others
        .filter(({ online }) => !online)
        .sort((first, second) => seenAt(second) - seenAt(first) || byName(first, second)),
    },
  ];
}
