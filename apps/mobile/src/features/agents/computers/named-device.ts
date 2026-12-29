import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';

import { tailnetNameOf } from '@/features/devices/device-facts';
import { useDevices } from '@/features/devices/devices-queries';
import { useItemsOf } from '@/queries/items-of';

type Named = Pick<Device, 'id' | 'name' | 'displayName'>;

export function deviceNamed<Known extends Named>(
  wanted: string,
  devices: readonly Known[],
): Known | undefined {
  const known = devices.find(({ id }) => id === wanted);
  if (known) return known;
  const name = wanted.toLowerCase();
  const matches = devices.filter((device) =>
    [device.name, tailnetNameOf(device), device.displayName].some(
      (own) => own.toLowerCase() === name,
    ),
  );
  return matches.length === 1 ? matches[0] : undefined;
}

export function useNamedDevice(name: string): Device | undefined {
  return deviceNamed(name, useItemsOf(useDevices(), t`devices`));
}
