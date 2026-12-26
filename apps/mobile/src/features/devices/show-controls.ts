import type { Device } from '@tsynapse/api';
import { SheetManager } from 'react-native-actions-sheet';

import { openRemoteDesktop, remoteDesktopOf, type WaysToScreens } from './remote-desktop';
import { canBeWoken } from './waking/can-be-woken';

export function showControls({ id }: Pick<Device, 'id'>, opensScreen = false): void {
  void SheetManager.show('device-control-sheet', { payload: { deviceId: id, opensScreen } });
}

type WayToScreen = {
  readonly wakes: boolean;
  readonly blocked: string | undefined;
  readonly open: () => void;
};

export function wayToScreen(device: Device, ways: WaysToScreens): WayToScreen | undefined {
  const remoteDesktop = remoteDesktopOf(device, ways);
  if (!remoteDesktop) return undefined;
  const wakes = canBeWoken(device);
  return {
    wakes,
    blocked: device.online || wakes ? undefined : 'Offline',
    open: () => (wakes ? showControls(device, true) : void openRemoteDesktop(remoteDesktop)),
  };
}
