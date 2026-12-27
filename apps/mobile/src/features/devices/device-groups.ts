import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';

function byName(first: Device, second: Device): number {
  return first.displayName.localeCompare(second.displayName);
}

function seenAt({ lastSeenAt }: Device): number {
  return lastSeenAt === undefined ? 0 : Date.parse(lastSeenAt);
}

export function ownDevices(devices: readonly Device[]): readonly Device[] {
  return devices.filter(({ belongsToOther }) => !belongsToOther);
}

export function deviceGroups(devices: readonly Device[]) {
  const others = ownDevices(devices).filter(({ current }) => !current);
  return [
    { label: t`This device`, items: devices.filter(({ current }) => current) },
    { label: t`Online`, items: others.filter(({ online }) => online).sort(byName) },
    {
      label: t`Offline`,
      items: others
        .filter(({ online }) => !online)
        .sort((first, second) => seenAt(second) - seenAt(first) || byName(first, second)),
    },
    {
      label: t`Other people`,
      items: devices
        .filter(({ belongsToOther, current }) => belongsToOther && !current)
        .sort(
          (first, second) => Number(second.online) - Number(first.online) || byName(first, second),
        ),
    },
  ];
}
