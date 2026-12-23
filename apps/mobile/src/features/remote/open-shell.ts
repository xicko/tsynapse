import { openOnTab } from '@/navigation/places';

import { useRemoteStore } from './remote-store';

export function openShell(deviceId: string): void {
  useRemoteStore.getState().selectDevice(deviceId);
  openOnTab('/shell');
}
