import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';

import { useTellMissing } from '@/queries/missing-parts';

import { useDevices } from './devices-queries';

type TailnetDevices = {
  readonly devices: readonly Device[];
  readonly current: Device | undefined;
  readonly isLoading: boolean;
  readonly nameOf: (deviceId: string) => string | undefined;
};

export function useTailnetDevices(): TailnetDevices {
  const query = useDevices();
  const { data, isLoading } = query;
  useTellMissing(query, t`devices`);
  const devices = data ?? [];
  return {
    devices,
    current: devices.find((device) => device.current),
    isLoading,
    nameOf: (deviceId) => {
      if (!data) return undefined;
      return devices.find(({ id }) => id === deviceId)?.displayName ?? t`Removed device`;
    },
  };
}
