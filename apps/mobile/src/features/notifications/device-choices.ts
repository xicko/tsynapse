import type { Device } from '@tsynapse/api';

import { platforms, type Platform } from './notification-filter';

function platformOf({ os }: Pick<Device, 'os'>): Platform | undefined {
  return platforms.find(({ value }) => value === os.toLowerCase())?.value;
}

export function deviceChoices(
  devices: readonly Device[],
  { platform, chosen }: { readonly platform?: Platform; readonly chosen: readonly string[] },
) {
  const mirroring = devices.filter((device) => {
    const own = platformOf(device);
    return own !== undefined && (platform === undefined || own === platform);
  });
  const shown = devices.filter(
    (device) => mirroring.includes(device) || chosen.includes(device.id),
  );
  const gone = chosen.filter((deviceId) => !devices.some(({ id }) => id === deviceId));
  return [
    ...shown.map(({ id, displayName }) => ({ value: id, label: displayName || id })),
    ...gone.map((id) => ({ value: id, label: 'Removed device' })),
  ];
}
