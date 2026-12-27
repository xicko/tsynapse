import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';

import { useDevices } from '@/features/devices/devices-queries';

import { useTellMissing } from './missing-parts';

type TailnetDevices = {
  readonly devices: readonly Device[];
  readonly current: Device | undefined;
  readonly nameOf: (deviceId: string) => string | undefined;
};

export function useTailnetDevices(): TailnetDevices {
  const query = useDevices();
  const { data } = query;
  useTellMissing(query, t`devices`);
  const devices = data ?? [];
  return {
    devices,
    current: devices.find((device) => device.current),
    nameOf: (deviceId) => {
      if (!data) return undefined;
      return devices.find(({ id }) => id === deviceId)?.displayName ?? t`Removed device`;
    },
  };
}
