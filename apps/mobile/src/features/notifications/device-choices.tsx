import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';

import { chipOf, FaceInChip } from '@/features/devices/face-in-chip';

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
    ...shown.map(chipOf),
    ...gone.map((id) => ({
      value: id,
      label: t`Removed device`,
      icon: <FaceInChip device={undefined} />,
    })),
  ];
}
