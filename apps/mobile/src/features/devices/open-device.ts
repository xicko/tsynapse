import type { Device } from '@tsynapse/api';
import { router } from 'expo-router';
import { create } from 'zustand';

import { opensElsewhere } from '@/navigation/elsewhere';
import { hasDetails } from '@/navigation/layout-store';
import { openOnTab } from '@/navigation/places';

type WantedScreen = { readonly deviceId: string | undefined };

export const useWantedScreenStore = create<WantedScreen>(() => ({ deviceId: undefined }));

export function openDevice({ id }: Pick<Device, 'id'>, opensScreen = false): void {
  if (opensElsewhere({ category: 'devices', deviceId: id })) return;
  useWantedScreenStore.setState({ deviceId: opensScreen ? id : undefined });
  if (hasDetails()) openOnTab({ pathname: '/devices', params: { show: id } });
  else router.push({ pathname: '/devices/[deviceId]', params: { deviceId: id } });
}
