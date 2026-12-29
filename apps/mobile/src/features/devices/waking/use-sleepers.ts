import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';

import { useNow } from '@/time/use-now';
import { useItemsOf } from '@/queries/items-of';

import { useDevices } from '../devices-queries';
import { whoIsMissing, whoWakes } from '../wake-help';

import { canBeWoken } from './can-be-woken';
import { doubtAbout } from './readiness';

export type Sleepers = {
  readonly mayWake: (deviceId: string) => boolean;
  readonly outlookOf: (deviceId: string) => string | undefined;
};

function outlook(device: Device, devices: readonly Device[], now: number): string | undefined {
  if (!canBeWoken(device)) {
    return device.online || device.hostsHub ? undefined : whoIsMissing(device, devices, now);
  }
  return [whoWakes(device, devices, now), doubtAbout(device)].filter(Boolean).join('. ');
}

export function useSleepers(): Sleepers {
  const devices = useItemsOf(useDevices(), t`devices`);
  const now = useNow();
  const find = (deviceId: string) => devices.find(({ id }) => id === deviceId);
  return {
    mayWake: (deviceId) => canBeWoken(find(deviceId)),
    outlookOf: (deviceId) => {
      const device = find(deviceId);
      return device && outlook(device, devices, now);
    },
  };
}
