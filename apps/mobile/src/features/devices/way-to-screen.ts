import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';

import { openDevice } from './open-device';
import { openRemoteDesktop, remoteDesktopOf, type WaysToScreens } from './remote-desktop';
import { canBeWoken } from './waking/can-be-woken';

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
    blocked: device.online || wakes ? undefined : t`Offline`,
    open: () => (wakes ? openDevice(device, true) : void openRemoteDesktop(remoteDesktop)),
  };
}
