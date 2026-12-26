import type { Device } from '@tsynapse/api';

import { macAddressOf } from '../devices/mac-address';

function isOfAnother(device: Device, devices: readonly Device[]): boolean {
  if (device.belongsToOther) return true;
  const me = devices.find(({ current }) => current)?.ownerLogin;
  const owner = device.ownerLogin;
  return Boolean(me && owner) && owner?.toLowerCase() !== me?.toLowerCase();
}

export function canWakeLater(devices: readonly Device[], deviceId: string | undefined): boolean {
  const device = devices.find(({ id }) => id === deviceId);
  if (!device || device.hostsHub || isOfAnother(device, devices)) return false;
  return macAddressOf(device) !== undefined && device.wakeHelp?.chance !== 'turned-off';
}
