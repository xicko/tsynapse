import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import type { MenuItem } from '@tsynapse/ui';

import { adbAddress, takesControl } from '@/features/devices/device-facts';
import { openSheet } from '@/sheets/open-sheet';

import { useRemoteStore } from './remote-store';

export const phonesTitle = t`Select device`;

async function choose(deviceId: string, ready: boolean) {
  if (!ready) {
    const saved = await openSheet('adb-port-sheet', { deviceId });
    if (!saved?.adbPort) return;
  }
  useRemoteStore.getState().selectDevice(deviceId);
}

export function phoneChoices(
  phones: readonly Device[],
  chosenId: string | undefined,
  onCable: ReadonlySet<string> | undefined,
): readonly MenuItem[] {
  const onlineFirst = [
    ...phones.filter(({ online }) => online),
    ...phones.filter(({ online }) => !online),
  ];
  return onlineFirst.map((phone) => {
    const address = adbAddress(phone);
    const plugged = onCable?.has(phone.id) ?? false;
    const ready = plugged || takesControl(phone);
    const isOff = phone.wirelessDebuggingIsOff === true;
    const hint = address ?? (isOff ? t`Wireless debugging is off` : t`Set an ADB port first`);
    const overTailscale = phone.online ? hint : t`${hint} (offline)`;
    return {
      name: phone.id,
      label: phone.displayName,
      detail: plugged ? t`By cable` : overTailscale,
      chosen: phone.id === chosenId && ready,
      run: () => void choose(phone.id, ready),
    };
  });
}
