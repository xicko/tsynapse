import { router } from 'expo-router';

import { useRemoteStore } from './remote-store';

export function openShell(deviceId: string): void {
  useRemoteStore.getState().selectDevice(deviceId);
  router.navigate('/shell');
}

export function openScreen(deviceId: string): void {
  const { selectDevice, askForScreen } = useRemoteStore.getState();
  selectDevice(deviceId);
  askForScreen(deviceId);
  router.navigate({ pathname: '/shell', params: { section: 'screen' } });
}
