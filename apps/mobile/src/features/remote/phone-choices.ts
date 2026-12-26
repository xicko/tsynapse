import type { Device } from '@tsynapse/api';
import type { MenuItem } from '@tsynapse/ui';
import { SheetManager } from 'react-native-actions-sheet';

import { adbAddress } from '@/features/devices/device-facts';

import { useRemoteStore } from './remote-store';

export const phonesTitle = 'Select device';

async function choose(deviceId: string, ready: boolean) {
  if (!ready) {
    const saved = await SheetManager.show('adb-port-sheet', { payload: { deviceId } });
    if (!saved?.adbPort) return;
  }
  useRemoteStore.getState().selectDevice(deviceId);
}

export function phoneChoices(
  phones: readonly Device[],
  chosenId: string | undefined,
): readonly MenuItem[] {
  const onlineFirst = [
    ...phones.filter(({ online }) => online),
    ...phones.filter(({ online }) => !online),
  ];
  return onlineFirst.map((phone) => {
    const address = adbAddress(phone);
    const hint = address ?? 'Set an ADB port first';
    return {
      name: phone.id,
      label: phone.displayName,
      detail: phone.online ? hint : `${hint} (offline)`,
      chosen: phone.id === chosenId && address !== undefined,
      run: () => void choose(phone.id, address !== undefined),
    };
  });
}
