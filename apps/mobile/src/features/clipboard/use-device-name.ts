import { useCallback } from 'react';

import { useTailnetDevices } from '@/features/devices/use-tailnet-devices';

export type FromDevice = { readonly deviceId: string; readonly deviceName: string };

export function useDeviceName() {
  const { devices } = useTailnetDevices();
  return useCallback(
    ({ deviceId, deviceName }: FromDevice) =>
      devices.find(({ id }) => id === deviceId)?.displayName ?? deviceName,
    [devices],
  );
}
