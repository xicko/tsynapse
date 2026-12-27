import type { Device } from '@tsynapse/api';
import { router } from 'expo-router';
import { create } from 'zustand';

import { opensElsewhere } from '@/navigation/elsewhere';
import { hasDetails } from '@/navigation/layout-store';
import { openOnTab } from '@/navigation/places';

type WantedScreen = { readonly deviceId: string | undefined };

export const useWantedScreenStore = create<WantedScreen>(() => ({ deviceId: undefined }));

type Known = Pick<Device, 'id'>;

function show({ id }: Known, tab: { readonly tab?: string } = {}): void {
  if (hasDetails()) openOnTab({ pathname: '/devices', params: { show: id, ...tab } });
  else router.push({ pathname: '/devices/[deviceId]', params: { deviceId: id, ...tab } });
}

export function openDevice(device: Known, opensScreen = false): void {
  if (opensElsewhere({ category: 'devices', deviceId: device.id })) return;
  useWantedScreenStore.setState({ deviceId: opensScreen ? device.id : undefined });
  show(device);
}

export function openDeviceSettings(device: Known): void {
  if (opensElsewhere({ category: 'computers', deviceId: device.id })) return;
  show(device, { tab: 'settings' });
}
