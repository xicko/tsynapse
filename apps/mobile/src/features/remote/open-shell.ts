import { openOnTab } from '@/navigation/places';

import { useRemoteStore } from './remote-store';

export function openShell(deviceId: string): void {
  useRemoteStore.getState().selectDevice(deviceId);
  openOnTab('/shell');
}

export function openScreen(deviceId: string): void {
  const { selectDevice, askForScreen } = useRemoteStore.getState();
  selectDevice(deviceId);
  askForScreen(deviceId);
  openOnTab({ pathname: '/shell', params: { section: 'screen' } });
}
