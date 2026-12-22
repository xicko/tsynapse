import { router } from 'expo-router';

import { useRemoteStore } from './remote-store';

export function openShell(deviceId: string): void {
  useRemoteStore.getState().selectDevice(deviceId);
  if (router.canDismiss()) router.dismissAll();
  router.navigate('/shell');
}
