import type { Device } from '@tsynapse/api';

import { useDevices } from '@/features/devices/devices-queries';

type TailnetDevices = {
  readonly devices: readonly Device[];
  readonly current: Device | undefined;
  readonly nameOf: (deviceId: string) => string | undefined;
};

export function useTailnetDevices(): TailnetDevices {
  const { data } = useDevices();
  const devices = data ?? [];
  return {
    devices,
    current: devices.find((device) => device.current),
    nameOf: (deviceId) => {
      if (!data) return undefined;
      return devices.find(({ id }) => id === deviceId)?.displayName ?? 'Removed device';
    },
  };
}
