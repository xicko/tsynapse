import type { Device } from '@tsynapse/api';

import { macAddressOf } from '../mac-address';
import { whyNobodyWakes } from '../wake-help';
import { wakeResultOf } from '../wake-result';

export function canBeWoken(device: Device | undefined): boolean {
  if (!device || device.online || device.current || device.hostsHub) return false;
  if (!macAddressOf(device)) return false;
  return !whyNobodyWakes(device) || wakeResultOf(device)?.open === true;
}
